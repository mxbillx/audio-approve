package admin

import (
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"

	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/services/auth/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/auth/internal/user"
)

// Handler — эндпоинты фичи: POST /api/auth/admin/block-user (только роль admin).
type Handler struct {
	users *Repository
}

func NewHandler(users *Repository) *Handler {
	return &Handler{users: users}
}

// Register добавляет маршруты фичи в группу API. Маршрут лежит под /auth:
// nginx выбирает сервис по префиксу пути, а admin — роль, а не сервис.
func (h *Handler) Register(api *router.Group) {
	api.AdminOnly("POST", "/auth/admin/block-user", h.blockUser)
}

// blockRequest — кого блокировать: ровно одно из полей.
type blockRequest struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
}

// blockResponse — тело ответа: заблокированный пользователь.
type blockResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	IsBlocked bool   `json:"is_blocked"`
}

// blockUser ставит is_blocked = true. Заблокированный пользователь сразу
// перестаёт проходить auth (me, verify-code, refresh); на остальных сервисах
// бан догоняет его с истечением access-токена — через 15 минут.
func (h *Handler) blockUser(w http.ResponseWriter, r *http.Request) {
	var req blockRequest
	if !httputil.Decode(w, r, &req) {
		return
	}

	var (
		u   user.User
		err error
	)
	switch {
	case req.UserID != "" && req.Email == "":
		if _, err := uuid.Parse(req.UserID); err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid_user_id")
			return
		}
		u, err = h.users.BlockByID(r.Context(), req.UserID)
	case req.Email != "" && req.UserID == "":
		email, nErr := user.NormalizeEmail(req.Email)
		if nErr != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid_email")
			return
		}
		u, err = h.users.BlockByEmail(r.Context(), email)
	default:
		httputil.Error(w, http.StatusBadRequest, "user_id_or_email_required")
		return
	}

	switch {
	case errors.Is(err, user.ErrNotFound):
		httputil.Error(w, http.StatusNotFound, "user_not_found")
	case err != nil:
		log.Printf("block-user: %v", err)
		httputil.Error(w, http.StatusInternalServerError, "internal")
	default:
		httputil.JSON(w, http.StatusOK, blockResponse{ID: u.ID, Email: u.Email, IsBlocked: u.IsBlocked})
	}
}
