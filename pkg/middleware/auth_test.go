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

// newTestServer собирает типичный роутер сервиса и оборачивает его в Auth.
// ok пишет в ответ id и роль из контекста.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := UserFrom(r.Context())
		if !ok {
			http.Error(w, "no claims in context", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(claims.Subject + " " + string(claims.Role)))
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("POST /auth/refresh", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.Handle("GET /auth/me", ok)
	mux.Handle("POST /admin/block-user", ok)

	auth := NewAuth(testSecret,
		Public("GET /healthz", "POST /auth/refresh"),
		AdminOnly("POST /admin/block-user"),
	)
	return auth.Wrap(mux)
}

func token(t *testing.T, role accesstoken.Role) string {
	t.Helper()
	token, err := accesstoken.Generate(testSecret, testUserID, role)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	return token
}

func TestAuthWrap(t *testing.T) {
	srv := newTestServer(t)

	tests := []struct {
		name       string
		method     string
		target     string
		authHeader string
		wantStatus int
		wantBody   string // непусто — тело ответа; иначе проверяется только статус
	}{
		{"публичный маршрут без токена", http.MethodGet, "/healthz", "", http.StatusOK, ""},
		{"публичный маршрут с токеном тоже проходит", http.MethodGet, "/healthz", "Bearer " + token(t, accesstoken.RoleUser), http.StatusOK, ""},
		{"публичный маршрут защищён по другому методу", http.MethodGet, "/auth/refresh", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"защищённый маршрут без токена", http.MethodGet, "/auth/me", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"другая схема авторизации", http.MethodGet, "/auth/me", "Basic dXNlcjpwYXNz", http.StatusUnauthorized, ""},
		{"битый токен", http.MethodGet, "/auth/me", "Bearer not-a-jwt", http.StatusUnauthorized, ""},
		{"токен без значения", http.MethodGet, "/auth/me", "Bearer ", http.StatusUnauthorized, ""},
		{"неизвестный маршрут без токена", http.MethodGet, "/nothing", "", http.StatusUnauthorized, ""},
		{"Bearer без пробела перед токеном", http.MethodGet, "/auth/me", "Bearer" + token(t, accesstoken.RoleUser), http.StatusUnauthorized, ""},
		{"user на своём маршруте", http.MethodGet, "/auth/me", "Bearer " + token(t, accesstoken.RoleUser), http.StatusOK, testUserID + " user"},
		{"admin на пользовательском маршруте", http.MethodGet, "/auth/me", "Bearer " + token(t, accesstoken.RoleAdmin), http.StatusOK, testUserID + " admin"},
		{"схема регистронезависима", http.MethodGet, "/auth/me", "bearer " + token(t, accesstoken.RoleUser), http.StatusOK, testUserID + " user"},
		{"user на админском маршруте", http.MethodPost, "/admin/block-user", "Bearer " + token(t, accesstoken.RoleUser), http.StatusForbidden, `{"error":"forbidden"}`},
		{"admin на админском маршруте", http.MethodPost, "/admin/block-user", "Bearer " + token(t, accesstoken.RoleAdmin), http.StatusOK, testUserID + " admin"},
		{"админский маршрут без токена", http.MethodPost, "/admin/block-user", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()

			srv.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body %q)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantBody != "" && strings.TrimSpace(rec.Body.String()) != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestAuthWrapUnauthenticatedRequestCarriesWWWAuthenticate(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()

	newTestServer(t).ServeHTTP(rec, req)

	if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
	}
}

// Неканонический путь к публичному маршруту не должен стать лазейкой:
// запрос уходит на редирект к каноническому пути, а не на защищённый хендлер.
func TestAuthWrapNonCanonicalPath(t *testing.T) {
	srv := newTestServer(t)

	// К публичному маршруту — редирект на канонический путь, как и без мидлвари.
	req := httptest.NewRequest(http.MethodGet, "http://example.com//healthz", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code < 300 || rec.Code > 399 || rec.Header().Get("Location") != "/healthz" {
		t.Errorf("GET //healthz = %d %q, want redirect to /healthz", rec.Code, rec.Header().Get("Location"))
	}

	// К защищённому — 401: чистка пути не превращает его в публичный.
	for _, target := range []string{"//auth/me", "/auth/me/", "/auth/../auth/me", "/healthz/../auth/me"} {
		t.Run(target, func(t *testing.T) {
			rec := httptest.NewRecorder()
			// Абсолютный URL: путь из двух слешей иначе разбирается как host.
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://example.com"+target, nil))
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("GET %s status = %d, want %d", target, rec.Code, http.StatusUnauthorized)
			}
		})
	}
}

func TestUserFromWithoutClaims(t *testing.T) {
	if _, ok := UserFrom(context.Background()); ok {
		t.Errorf("UserFrom(empty context) ok = true, want false")
	}
}

func TestPublicWithoutOptionsProtectsEverything(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
	srv := NewAuth(testSecret).Wrap(next)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusUnauthorized || called {
		t.Errorf("status = %d, handler called = %v; want 401 and not called", rec.Code, called)
	}
}
