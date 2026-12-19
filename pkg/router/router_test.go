package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mxbillx/audio-approve/pkg/middleware"
	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
)

const (
	testSecret = "test-router-secret"
	testUserID = "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2c"
)

func token(t *testing.T, role accesstoken.Role) string {
	t.Helper()
	token, err := accesstoken.Generate(testSecret, testUserID, role)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	return token
}

// newTestServer собирает mux как main сервиса: /healthz вне группы, остальные
// маршруты — в группе /api/v1, каждые со своим правом доступа. who пишет в
// ответ id из токена или «guest».
func newTestServer() http.Handler {
	who := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims, ok := middleware.UserFrom(r.Context()); ok {
			w.Write([]byte(claims.Subject))
			return
		}
		w.Write([]byte("guest"))
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	api := New(mux, "/api/v1", middleware.NewAuth(testSecret))
	api.HandleFunc("GET", "/rooms/{room_id}", func(w http.ResponseWriter, r *http.Request) {
		who(w, r)
		w.Write([]byte(" " + r.PathValue("room_id")))
	})
	api.Public("POST", "/auth/refresh", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	api.Optional("GET", "/s/{share_slug}", who)
	api.AdminOnly("POST", "/admin/block-user", who)
	return mux
}

func TestGroup(t *testing.T) {
	srv := newTestServer()
	user, admin := "Bearer "+token(t, accesstoken.RoleUser), "Bearer "+token(t, accesstoken.RoleAdmin)

	tests := []struct {
		name       string
		method     string
		target     string
		authHeader string
		wantStatus int
		wantBody   string // непусто — тело ответа; иначе проверяется только статус
	}{
		{"healthz вне группы без токена", http.MethodGet, "/healthz", "", http.StatusOK, ""},
		{"вне группы без токена — обычный 404", http.MethodGet, "/nothing", "", http.StatusNotFound, ""},

		{"публичный маршрут без токена", http.MethodPost, "/api/v1/auth/refresh", "", http.StatusNoContent, ""},
		{"публичный маршрут с токеном тоже проходит", http.MethodPost, "/api/v1/auth/refresh", user, http.StatusNoContent, ""},
		{"публичный маршрут по другому методу без токена закрыт", http.MethodGet, "/api/v1/auth/refresh", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},

		{"защищённый маршрут без токена", http.MethodGet, "/api/v1/rooms/abc", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"защищённый маршрут с токеном и PathValue", http.MethodGet, "/api/v1/rooms/abc", user, http.StatusOK, testUserID + " abc"},
		{"защищённый маршрут по другому методу без токена закрыт", http.MethodPost, "/api/v1/rooms/abc", "", http.StatusUnauthorized, ""},

		{"Optional без токена — гость", http.MethodGet, "/api/v1/s/x", "", http.StatusOK, "guest"},
		{"Optional с невалидным токеном — гость", http.MethodGet, "/api/v1/s/x", "Bearer not-a-jwt", http.StatusOK, "guest"},
		{"Optional с токеном — пользователь", http.MethodGet, "/api/v1/s/x", user, http.StatusOK, testUserID},
		{"Optional по другому методу без токена закрыт", http.MethodPost, "/api/v1/s/x", "", http.StatusUnauthorized, ""},

		{"админский маршрут без токена", http.MethodPost, "/api/v1/admin/block-user", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"user на админском маршруте", http.MethodPost, "/api/v1/admin/block-user", user, http.StatusForbidden, `{"error":"forbidden"}`},
		{"admin на админском маршруте", http.MethodPost, "/api/v1/admin/block-user", admin, http.StatusOK, testUserID},

		{"неизвестный маршрут группы без токена неотличим от чужого", http.MethodGet, "/api/v1/nothing", "", http.StatusUnauthorized, `{"error":"unauthorized"}`},
		{"неизвестный маршрут группы с токеном — 404", http.MethodGet, "/api/v1/nothing", user, http.StatusNotFound, ""},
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

func TestGroupUnauthenticatedCarriesWWWAuthenticate(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/rooms/abc", nil))
	if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
	}
}

// Неканонический путь не доходит до хендлеров группы: ServeMux сначала
// чистит путь и отвечает редиректом на канонический, где доступ решает
// зарегистрированный маршрут.
func TestGroupNonCanonicalPath(t *testing.T) {
	srv := newTestServer()
	user := "Bearer " + token(t, accesstoken.RoleUser)

	for _, tt := range []struct{ target, canonical string }{
		{"//api/v1/rooms/abc", "/api/v1/rooms/abc"},
		{"/api/v1/auth/../rooms/abc", "/api/v1/rooms/abc"},
		{"/healthz/../api/v1/rooms/abc", "/api/v1/rooms/abc"},
	} {
		for _, authHeader := range []string{"", user} {
			req := httptest.NewRequest(http.MethodGet, "http://example.com"+tt.target, nil)
			if authHeader != "" {
				req.Header.Set("Authorization", authHeader)
			}
			rec := httptest.NewRecorder()

			srv.ServeHTTP(rec, req)

			// Код редиректа выбирает ServeMux — важен только адрес.
			if rec.Code < 300 || rec.Code > 399 || rec.Header().Get("Location") != tt.canonical || strings.Contains(rec.Body.String(), testUserID) {
				t.Errorf("GET %s (token %v) = %d %q, body %q; want a redirect to %s without handler output",
					tt.target, authHeader != "", rec.Code, rec.Header().Get("Location"), rec.Body.String(), tt.canonical)
			}
		}
	}

	// Со слешем на конце адрес защищённого маршрута не совпадает с ним и
	// уходит на заглушку группы.
	for _, tc := range []struct {
		authHeader string
		want       int
	}{{"", http.StatusUnauthorized}, {user, http.StatusNotFound}} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/rooms/abc/", nil)
		req.Header.Set("Authorization", tc.authHeader)
		srv.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("GET /api/v1/rooms/abc/ (token %v) status = %d, want %d", tc.authHeader != "", rec.Code, tc.want)
		}
	}
}
