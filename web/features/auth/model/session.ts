"use client";

// Сессия: access-токен и пользователь — в памяти модуля (не в localStorage:
// оттуда токен читает любой скрипт). Refresh-токен — httpOnly cookie, JS
// его не видит. После перезагрузки страницы сессию восстанавливает silent
// refresh по cookie. Стор — useSyncExternalStore, без библиотек.

import { useSyncExternalStore } from "react";
import { api } from "@/shared/api/client";
import { me, refresh as refreshRequest } from "../api/requests";
import type { User } from "../api/contracts";

export type SessionState = {
  // status — где мы: "anonymous" (не входил), "authenticated" (есть user),
  // "restoring" (страница загрузилась, проверяем cookie).
  status: "anonymous" | "restoring" | "authenticated";
  user: User | null;
};

let accessToken: string | null = null;
// refreshing — идущий запрос /auth/refresh. Refresh-токены одноразовые
// (ротация GETDEL): два параллельных запроса столкнулись бы — второй пришёл
// бы с уже сожжённой кукой и получил 401, и пользователь вылетел на логин
// (ровно это случалось при обновлении страницы сразу после входа: у React
// StrictMode эффект монтирования срабатывает дважды). Поэтому все желающие
// обновления ждут один и тот же промис.
let refreshing: Promise<string> | null = null;
let state: SessionState = { status: "anonymous", user: null };
const listeners = new Set<() => void>();

function set(next: SessionState) {
  state = next;
  listeners.forEach((l) => l());
}

function subscribe(l: () => void) {
  listeners.add(l);
  return () => {
    listeners.delete(l);
  };
}

// getSession — текущий state и токен для тех, кто вне React (HttpClient).
export function getAccessToken(): string | null {
  return accessToken;
}

// refreshSession — обновляет пару по refresh-cookie и кладёт новый access в
// память. Параллельные вызовы делят один запрос (см. refreshing выше).
// Rejects при 401 — cookie нет или отозвана: сессии больше нет.
export function refreshSession(): Promise<string> {
  if (!refreshing) {
    refreshing = refreshRequest()
      .then((tokens) => {
        accessToken = tokens.access_token;
        return accessToken;
      })
      .finally(() => {
        refreshing = null;
      });
  }
  return refreshing;
}

// restore — при загрузке страницы: пробуем refresh по cookie. Не вышло —
// остаёмся анонимом, это не ошибка.
export async function restoreSession(): Promise<void> {
  set({ status: "restoring", user: null });
  try {
    await refreshSession();
    const user = await me();
    set({ status: "authenticated", user });
  } catch {
    set({ status: "anonymous", user: null });
  }
}

// signIn — после verify-code: сервер уже поставил refresh-cookie, кладём
// access в память, подтягиваем пользователя.
export async function signIn(tokens: { access_token: string }): Promise<void> {
  accessToken = tokens.access_token;
  const user = await me();
  set({ status: "authenticated", user });
}

// signOut — очищает стор; серверную сессию отзывает вызывающий (logout).
export function signOut(): void {
  accessToken = null;
  set({ status: "anonymous", user: null });
}

// endSession — вызывается HttpClient, когда refresh не удался: токена больше
// нет, пользователь разлогинен.
export function endSession(): void {
  accessToken = null;
  set({ status: "anonymous", user: null });
}

// useSession — подписка на стор.
export function useSession(): SessionState {
  return useSyncExternalStore(subscribe, () => state, () => state);
}

// Связываем HttpClient с этим стором: где брать токен, как обновлять, что
// делать при конце сессии.
api.configure({
  getAccessToken,
  refresh: refreshSession,
  onSessionEnd: endSession,
});

// Запускаем тихое восстановление сессии один раз при загрузке модуля в браузере
if (typeof window !== "undefined") {
  void restoreSession();
}