// HttpClient — обёртка над fetch: JSON и бинарные ответы, обработка 401 через refresh.
// Один экземпляр на приложение (`api`). Вместо axios — сам fetch: для JSON
// и одного refresh на очередь библиотека не нужна.

import { ApiError } from "./api-error";

export type RequestOptions = {
  method?: "GET" | "POST" | "PATCH" | "DELETE";
  // body — объект; уйдёт как JSON. GET без тела.
  body?: unknown;
  // auth — послать Authorization: Bearer <token>. По умолчанию true: защищённых
  // ручек больше, публичные отключают явно.
  auth?: boolean;
  // skipAuthRefresh — не ходить на refresh при 401. Так ходят сами refresh и
  // logout: иначе их 401 запускал бы ещё один refresh.
  skipAuthRefresh?: boolean;
  headers?: Record<string, string>;
};

// parseError — вытаскивает машинный код ошибки из неуспешного Response.
async function parseError(resp: Response): Promise<never> {
  let code = "unknown";
  try {
    code = ((await resp.json()) as { error?: string }).error ?? code;
  } catch {
    // Тело не JSON (например, «Internal Server Error» от прокси, когда сервис
    // недоступен): для пользователя это та же недоступность сервера, что и обрыв сети.
    code = "network";
  }
  const header = resp.headers.get("Retry-After");
  const retryAfter = header === null ? null : Number(header) || null;
  throw new ApiError(resp.status, code, retryAfter);
}

// parseJson — Response → T или ApiError с машинным кодом.
async function parseJson<T>(resp: Response): Promise<T> {
  if (!resp.ok) return parseError(resp);
  return resp.status === 204 ? (undefined as T) : ((await resp.json()) as T);
}

// TokenStore — откуда брать access-токен и как обновлять пару. Класс не знает
// ни о storage, ни о сторе сессии: их подключает фича auth через configure().
export type TokenStore = {
  getAccessToken: () => string | null;
  // refresh — обновляет пару токенов и возвращает новый access; rejects, если
  // сессия кончилась (refresh-куки нет или она отозвана).
  refresh: () => Promise<string>;
  // onSessionEnd — сессия закончилась: очистить стор и разлогинить.
  onSessionEnd: () => void;
};

export class HttpClient {
  private readonly baseUrl: string;
  private store: TokenStore | null = null;
  // refreshing — идущий refresh. Все запросы, получившие 401, ждут именно его:
  // поэтому refresh уходит строго один, по первому упавшему.
  private refreshing: Promise<string> | null = null;

  constructor(baseUrl = "/api") {
    this.baseUrl = baseUrl;
  }

  // configure подключает хранилище токенов. До вызова клиент работает, но 401
  // не обрабатывает.
  configure(store: TokenStore) {
    this.store = store;
  }

  // Отдаёт текущий access-токен (удобно для Hls.js xhrSetup).
  getAccessToken(): string | null {
    return this.store?.getAccessToken() ?? null;
  }

  private async sendWithAuth(
    path: string,
    options: RequestOptions,
    defaultAccept: string
  ): Promise<Response> {
    const {
      method = "GET",
      body,
      auth = true,
      skipAuthRefresh = false,
      headers: extraHeaders,
    } = options;

    // send читает токен в момент вызова, поэтому после refresh повтор уйдёт
    // уже с новым токеном.
    const send = async (): Promise<Response> => {
      const headers: Record<string, string> = {
        Accept: defaultAccept,
        ...extraHeaders,
      };
      if (body !== undefined) headers["Content-Type"] = "application/json";
      const token = this.store?.getAccessToken() ?? null;
      if (auth && token) headers["Authorization"] = `Bearer ${token}`;

      try {
        return await fetch(this.baseUrl + path, {
          method,
          headers,
          body: body === undefined ? undefined : JSON.stringify(body),
          credentials: "same-origin",
        });
      } catch {
        throw new ApiError(0, "network");
      }
    };

    let resp = await send();
    if (resp.status === 401 && auth && !skipAuthRefresh && this.store) {
      await this.refresh();
      // store.refresh() уже положил новый токен в стор — send() возьмёт его оттуда.
      resp = await send();
    }
    return resp;
  }

  async request<T>(path: string, options: RequestOptions = {}): Promise<T> {
    const resp = await this.sendWithAuth(path, options, "application/json");
    return parseJson<T>(resp);
  }

  // Для бинарных файлов вроде wave.bin (4096 байт) с тем же Bearer-токеном и 401-рефрешем.
  async getArrayBuffer(
    path: string,
    options: Omit<RequestOptions, "method" | "body"> = {}
  ): Promise<ArrayBuffer> {
    const resp = await this.sendWithAuth(
      path,
      { ...options, method: "GET" },
      "application/octet-stream"
    );
    if (!resp.ok) return parseError(resp);
    return resp.arrayBuffer();
  }

  // refresh возвращает новый access-токен. Первый вызвавший запускает refresh,
  // остальные ждут того же промиса — поэтому refresh уходит строго один. При
  // неудаче сессия заканчивается у всех ждущих, а refreshing сбрасывается,
  // чтобы следующий запрос снова мог попробовать.
  private refresh(): Promise<string> {
    if (!this.refreshing) {
      const store = this.store!;
      const attempt = store.refresh().catch((err: unknown) => {
        store.onSessionEnd();
        throw err;
      });
      // pending — тот же промис, но после его завершения refreshing
      // сбрасывается: следующий 401 снова сможет запустить refresh.
      const pending: Promise<string> = attempt.finally(() => {
        if (this.refreshing === pending) this.refreshing = null;
      });
      this.refreshing = pending;
    }
    return this.refreshing;
  }

  // post/get — короткие алиасы для типичных вызовов.
  post<T>(path: string, body?: unknown, options: RequestOptions = {}) {
    return this.request<T>(path, { ...options, method: "POST", body });
  }

  get<T>(path: string, options: RequestOptions = {}) {
    return this.request<T>(path, { ...options, method: "GET" });
  }
}

export const api = new HttpClient("/api");
