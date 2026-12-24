// ApiError — ошибка API с машинным кодом бэкенда ({error: "<код>"}). Когда
// сервер недоступен (сеть, CORS, прокси отвечает не-JSON), status = 0 и
// code = "network".

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  // retryAfter — секунды из заголовка Retry-After (лимиты 429 и cooldown).
  readonly retryAfter: number | null;

  constructor(status: number, code: string, retryAfter: number | null = null) {
    super(code);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.retryAfter = retryAfter;
  }
}

// isApiError — сужение типа после catch.
export function isApiError(err: unknown): err is ApiError {
  return err instanceof ApiError;
}
