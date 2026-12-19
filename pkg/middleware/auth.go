// Package middleware — общие HTTP-мидлвари сервисов монорепо.
//
// Auth проверяет access-токен пользователя локально, не обращаясь к auth:
// подпись HMAC общим ключом JWT_TOKEN и срок действия проверяются самим
// сервисом, роль берётся из токена. Блокировку пользователя это не видит —
// она действует до истечения его access-токена (15 минут).
package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
)

// Auth пропускает запрос дальше только с валидным access-токеном.
// Маршруты собираются при создании, поэтому Wrap безопасно переиспользовать.
type Auth struct {
	secret string
	// public, admin — маршруты по паттернам http.ServeMux — тем же, которыми
	// сервис регистрирует хендлеры ("POST /auth/refresh", "GET /healthz").
	public *http.ServeMux
	admin  *http.ServeMux
}

// Option настраивает Auth в NewAuth.
type Option func(*Auth)

// Public перечисляет маршруты, которым access-токен не нужен: healthz,
// вход, refresh. Всё, что не попало сюда, защищено — новый эндпоинт
// по умолчанию требует токен.
func Public(patterns ...string) Option {
	return func(a *Auth) { register(a.public, patterns...) }
}

// AdminOnly перечисляет маршруты, на которые пускает только роль admin;
// остальным — 403. Маршрут при этом всё равно требует access-токен.
func AdminOnly(patterns ...string) Option {
	return func(a *Auth) { register(a.admin, patterns...) }
}

// NewAuth создаёт мидлварь поверх общего HMAC-ключа (JWT_TOKEN).
func NewAuth(secret string, opts ...Option) *Auth {
	a := &Auth{secret: secret, public: http.NewServeMux(), admin: http.NewServeMux()}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Wrap оборачивает роутер сервиса: непубличные маршруты требуют
// Authorization: Bearer <access-токен>, claims попадают в контекст запроса
// (см. UserFrom).
func (a *Auth) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if matches(a.public, r) {
			next.ServeHTTP(w, r)
			return
		}
		raw, ok := bearerToken(r)
		if !ok {
			unauthorized(w)
			return
		}
		claims, err := accesstoken.Parse(raw, a.secret)
		if err != nil {
			unauthorized(w)
			return
		}
		if matches(a.admin, r) && claims.Role != accesstoken.RoleAdmin {
			respondError(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims)))
	})
}

// claimsKey — ключ claims в контексте; свой тип, чтобы не пересечься
// с другими значениями.
type claimsKey struct{}

// UserFrom возвращает claims access-токена из контекста. ok == false
// возможно только на маршрутах из Public — там токен не проверяется.
func UserFrom(ctx context.Context) (*accesstoken.Claims, bool) {
	claims, ok := ctx.Value(claimsKey{}).(*accesstoken.Claims)
	return claims, ok && claims != nil
}

// register вешает на mux заглушку по каждому паттерну: сам обработчик
// не важен, mux нужен только для матчинга маршрутов.
func register(mux *http.ServeMux, patterns ...string) {
	noop := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, p := range patterns {
		mux.Handle(p, noop)
	}
}

// matches сообщает, подпадает ли запрос под один из паттернов mux.
// Тот же матчинг, каким роутер сервиса выбирает хендлер, — в том числе
// по методу и с нормализацией пути.
func matches(mux *http.ServeMux, r *http.Request) bool {
	_, pattern := mux.Handler(r)
	return pattern != ""
}

// bearerToken достаёт токен из заголовка Authorization: Bearer <токен>.
func bearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	respondError(w, http.StatusUnauthorized, "unauthorized")
}

// respondError отдаёт машинный код ошибки — тот же формат {"error":"..."},
// что и в хендлерах сервисов.
func respondError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": code})
}
