package session

import (
	"errors"
	"log"
	"net/http"

	"github.com/mxbillx/audio-approve/pkg/router"
	refreshtoken "github.com/mxbillx/audio-approve/pkg/token/refresh_token"
	"github.com/mxbillx/audio-approve/services/auth/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/auth/internal/user"
)

// Handler — эндпоинты фичи: POST /api/v1/auth/refresh (публичный — access-токен
// к этому моменту мог истечь) и POST /api/v1/auth/logout (защищён access-токеном).
type Handler struct {
	sessions *Service
	users    *user.Repository
}

func NewHandler(sessions *Service, users *user.Repository) *Handler {
	return &Handler{sessions: sessions, users: users}
}

// Register добавляет маршруты фичи в группу API.
func (h *Handler) Register(api *router.Group) {
	api.Public("POST", "/auth/refresh", h.refresh)
	api.HandleFunc("POST", "/auth/logout", h.logout)
}

// refresh выдаёт новую пару токенов по refresh-токену из cookie.
//
// Ротация: каждая сессия одноразова. GETDEL атомарно забирает её, и новая
// пара получает новый jti. Если ключа уже нет — этим refresh-токеном кто-то
// воспользовался раньше: считается, что токен украли, и на повторный
// запрос отвечается 401.
func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.readRefreshToken(r)
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Пользователя проверяем до того, как сжечь сессию: заблокированный или
	// удалённый токен не обновляет, а сбой БД не стоит клиенту сессии —
	// неиспользованный токен остаётся годен до следующей попытки.
	u, err := h.users.GetByID(r.Context(), claims.Subject)
	switch {
	case errors.Is(err, user.ErrNotFound):
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	case err != nil:
		log.Printf("refresh: get user %s: %v", claims.Subject, err)
		httputil.Error(w, http.StatusInternalServerError, "internal")
		return
	case u.IsBlocked:
		httputil.Error(w, http.StatusForbidden, "user_blocked")
		return
	}

	if _, ok, err := h.sessions.repo.Take(r.Context(), claims.ID); err != nil {
		log.Printf("refresh: take session %s: %v", claims.ID, err)
		httputil.Error(w, http.StatusInternalServerError, "internal")
		return
	} else if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := h.sessions.Issue(r.Context(), w, u); err != nil {
		log.Printf("refresh: user %s: %v", u.ID, err)
		httputil.Error(w, http.StatusInternalServerError, "internal")
	}
}

// logout отзывает сессию и затирает cookie. Выход завершается одинаково
// (204), был ли токен валиден — пользователь своего добился в любом случае.
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, clearedCookie())
	if claims, ok := h.readRefreshToken(r); ok {
		if err := h.sessions.repo.Revoke(r.Context(), claims.ID); err != nil {
			log.Printf("logout: revoke session %s: %v", claims.ID, err)
			httputil.Error(w, http.StatusInternalServerError, "internal")
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// readRefreshToken возвращает claims refresh-токена из cookie; false —
// cookie нет или токен битый, просрочен либо подписан не нашим ключом.
func (h *Handler) readRefreshToken(r *http.Request) (*refreshtoken.Claims, bool) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return nil, false
	}
	claims, err := h.sessions.Parse(cookie.Value)
	if err != nil {
		return nil, false
	}
	return claims, true
}
