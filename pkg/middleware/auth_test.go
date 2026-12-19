package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
)

const (
	testSecret = "test-middleware-secret"
	testUserID = "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2c"
)

// ok пишет в ответ id и роль из контекста; без claims — 500.
var ok = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	claims, ok := UserFrom(r.Context())
	if !ok {
		http.Error(w, "no claims in context", http.StatusInternalServerError)
		return
	}
	w.Write([]byte(claims.Subject + " " + string(claims.Role)))
})

func token(t *testing.T, role accesstoken.Role) string {
	t.Helper()
	token, err := accesstoken.Generate(testSecret, testUserID, role)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	return token
}

func serve(h http.Handler, method, target, authHeader string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRequired(t *testing.T) {
	srv := NewAuth(testSecret).Required(ok)

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
		wantBody   string
	}{
		{"без токена", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"другая схема авторизации", "Basic dXNlcjpwYXNz", http.StatusUnauthorized, ""},
		{"битый токен", "Bearer not-a-jwt", http.StatusUnauthorized, ""},
		{"токен без значения", "Bearer ", http.StatusUnauthorized, ""},
		{"Bearer без пробела перед токеном", "Bearer" + token(t, accesstoken.RoleUser), http.StatusUnauthorized, ""},
		{"схема регистронезависима", "bearer " + token(t, accesstoken.RoleUser), http.StatusOK, testUserID + " user"},
		{"user", "Bearer " + token(t, accesstoken.RoleUser), http.StatusOK, testUserID + " user"},
		{"admin проходит пользовательский маршрут", "Bearer " + token(t, accesstoken.RoleAdmin), http.StatusOK, testUserID + " admin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(srv, http.MethodGet, "/me", tt.authHeader)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body %q)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantBody != "" && strings.TrimSpace(rec.Body.String()) != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestUnauthorizedCarriesWWWAuthenticate(t *testing.T) {
	rec := serve(NewAuth(testSecret).Required(ok), http.MethodGet, "/me", "")
	if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
	}
}

func TestAdminOnly(t *testing.T) {
	srv := NewAuth(testSecret).AdminOnly(ok)

	for _, tt := range []struct {
		name       string
		authHeader string
		wantStatus int
		wantBody   string
	}{
		{"без токена", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"user", "Bearer " + token(t, accesstoken.RoleUser), http.StatusForbidden, `{"error":"forbidden"}`},
		{"admin", "Bearer " + token(t, accesstoken.RoleAdmin), http.StatusOK, testUserID + " admin"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(srv, http.MethodPost, "/block", tt.authHeader)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body %q)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantBody != "" && strings.TrimSpace(rec.Body.String()) != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

// Optional — «Public / Auth»: с валидным токеном claims попадают в контекст,
// без токена и с невалидным запрос проходит анонимно.
func TestOptional(t *testing.T) {
	srv := NewAuth(testSecret).Optional(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims, ok := UserFrom(r.Context()); ok {
			w.Write([]byte("user " + claims.Subject))
			return
		}
		w.Write([]byte("guest"))
	}))

	for _, tt := range []struct{ name, authHeader, want string }{
		{"без токена — анонимно", "", "guest"},
		{"с невалидным токеном — анонимно", "Bearer not-a-jwt", "guest"},
		{"с валидным токеном — пользователь", "Bearer " + token(t, accesstoken.RoleUser), "user " + testUserID},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(srv, http.MethodGet, "/share/abc", tt.authHeader)
			if rec.Code != http.StatusOK || rec.Body.String() != tt.want {
				t.Errorf("response = %d %q, want 200 %q", rec.Code, rec.Body.String(), tt.want)
			}
		})
	}
}

func TestUserFromWithoutClaims(t *testing.T) {
	if _, ok := UserFrom(context.Background()); ok {
		t.Errorf("UserFrom(empty context) ok = true, want false")
	}
}
