// Запросы auth-сервиса. Контракт — в contracts.ts, один в один с services/auth.

import { api } from "@/shared/api/client";
import type { SendCodeRequest, SendCodeResponse, TokensResponse, User, VerifyCodeRequest } from "./contracts";

// sendCode — публичный: письмо с 6-значным кодом на email.
export function sendCode(body: SendCodeRequest) {
  return api.request<SendCodeResponse>("/auth/send-code", { method: "POST", body, auth: false });
}

// verifyCode — публичный: код верен → новая сессия. Refresh уходит в httpOnly-
// cookie (ставит сервер), access — телом.
export function verifyCode(body: VerifyCodeRequest) {
  return api.request<TokensResponse>("/auth/verify-code", {
    method: "POST",
    body,
    auth: false,
    // 401 здесь значит «неверный код», а не «протух токен» — refresh не нужен.
    skipAuthRefresh: true,
  });
}

// refresh — публичный: новый access по refresh-cookie. 401 = сессия кончилась.
export function refresh() {
  return api.request<TokensResponse>("/auth/refresh", {
    method: "POST",
    auth: false,
    skipAuthRefresh: true,
  });
}

// me — защищённый: кто это. Роль берётся из БД, не из токена.
export function me() {
  return api.request<User>("/auth/me", { method: "GET" });
}

// logout — защищённый: отзывает сессию и затирает cookie. 204 без тела.
export function logout() {
  return api.request<void>("/auth/logout", { method: "POST", skipAuthRefresh: true });
}
