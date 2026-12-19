package user

import (
	"errors"
	"log"
	"net/http"

	"github.com/mxbillx/audio-approve/pkg/middleware"
	"github.com/mxbillx/audio-approve/pkg/router"
	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
	"github.com/mxbillx/audio-approve/services/auth/internal/core/httputil"
)

// Handler — эндпоинты фичи: GET /api/v1/auth/me (защищён access-токеном).
type Handler struct {
	users *Repository
}

func NewHandler(users *Repository) *Handler {
	return &Handler{users: users}
}

// Register добавляет маршруты фичи в группу API.
func (h *Handler) Register(api *router.Group) {
	api.HandleFunc("GET", "/auth/me", h.me)
}

// meResponse — тело ответа GET /api/v1/auth/me.
type meResponse struct {
	ID    string           `json:"id"`
	Email string           `json:"email"`
	Role  accesstoken.Role `json:"role"`
}

// me отвечает, кто это и можно ли ему работать. Access-токен уже проверен
// мидлварью, здесь остаётся взглянуть в БД: пользователь ещё существует
// и не заблокирован. Роль берётся из БД, а не из токена — токен живёт
// 15 минут и роль в нём могла устареть.
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFrom(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	u, err := h.users.GetByID(r.Context(), claims.Subject)
	switch {
	case errors.Is(err, ErrNotFound):
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
	case err != nil:
		log.Printf("me: get user %s: %v", claims.Subject, err)
		httputil.Error(w, http.StatusInternalServerError, "internal")
	case u.IsBlocked:
		httputil.Error(w, http.StatusForbidden, "user_blocked")
	default:
		httputil.JSON(w, http.StatusOK, meResponse{ID: u.ID, Email: u.Email, Role: u.Role})
	}
}
