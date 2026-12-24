// Контракт auth-сервиса — один в один с services/auth (login_handler.go,
// session.go, user_handler.go). Бэкенд отвергает неизвестные поля
// (DisallowUnknownFields), поэтому в запросах нет ничего лишнего.

export type SendCodeRequest = { email: string };
export type SendCodeResponse = { expires_in: number; resend_after: number };

export type VerifyCodeRequest = { email: string; code: string };
// Тело ответа verify-code и refresh: refresh-токен уходит в httpOnly-cookie,
// клиенту — только access.
export type TokensResponse = { access_token: string };

export type User = { id: string; email: string; role: "user" | "admin" };

// Ошибка API: тело {"error":"<машинный код>"}, см. features/auth/model/errors.ts.
export type ErrorBody = { error: string };
