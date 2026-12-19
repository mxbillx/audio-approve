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

// Auth — правила доступа к маршрутам. Это обёртки: pkg/router применяет
// нужную к хендлеру при регистрации маршрута в группе.
type Auth struct {
	secret string
}

// NewAuth создаёт проверки поверх общего HMAC-ключа (JWT_TOKEN).
func NewAuth(secret string) *Auth {
	return &Auth{secret: secret}
}

// Required пускает дальше только с валидным access-токеном; его claims
// попадают в контекст запроса (см. UserFrom). Без токена — 401.
func (a *Auth) Required(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := a.Parse(r)
		if claims == nil {
			Unauthorized(w)
			return
		}
		next.ServeHTTP(w, withClaims(r, claims))
	})
}

// AdminOnly как Required, но пускает только роль admin; остальным — 403.
func (a *Auth) AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := a.Parse(r)
		if claims == nil {
			Unauthorized(w)
			return
		}
		if claims.Role != accesstoken.RoleAdmin {
			respondError(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, withClaims(r, claims))
	})
}

// Optional — маршрут «Public / Auth»: валидный токен не обязателен. С ним
// claims попадают в контекст как обычно, без него (или с невалидным) запрос
// проходит анонимно — маршрут сам решает, что делать с гостем.
func (a *Auth) Optional(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims := a.Parse(r); claims != nil {
			r = withClaims(r, claims)
		}
		next.ServeHTTP(w, r)
	})
}

// Parse возвращает claims валидного access-токена из Authorization: Bearer
// или nil — если заголовка нет или токен не прошёл проверку.
func (a *Auth) Parse(r *http.Request) *accesstoken.Claims {
	raw, ok := BearerToken(r)
	if !ok {
		return nil
	}
	claims, err := accesstoken.Parse(raw, a.secret)
	if err != nil {
		return nil
	}
	return claims
}

// Unauthorized отвечает 401 — так отвечает любой запрос без валидного
// access-токена на маршрут, который его требует.
func Unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	respondError(w, http.StatusUnauthorized, "unauthorized")
}

// claimsKey — ключ claims в контексте; свой тип, чтобы не пересечься
// с другими значениями.
type claimsKey struct{}

func withClaims(r *http.Request, claims *accesstoken.Claims) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims))
}

// UserFrom возвращает claims access-токена из контекста. ok == false
// возможно только на маршрутах Public и Optional — там токен не обязателен.
func UserFrom(ctx context.Context) (*accesstoken.Claims, bool) {
	claims, ok := ctx.Value(claimsKey{}).(*accesstoken.Claims)
	return claims, ok && claims != nil
}

// BearerToken достаёт токен из заголовка Authorization: Bearer <токен>.
func BearerToken(r *http.Request) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

// respondError отдаёт машинный код ошибки — тот же формат {"error":"..."},
// что и в хендлерах сервисов.
func respondError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": code})
}
