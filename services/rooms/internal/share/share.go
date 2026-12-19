// Package share — фича публичной ссылки на комнату: карточка комнаты для
// гостя (GET /api/v1/s/{share_slug}) и открытие пароля (unlock). Доступ гостя
// к остальному — stream/download и комментариям — проверяет room.Access.
package share

import (
	"log"
	"net/http"
	"time"

	"github.com/mxbillx/audio-approve/pkg/ratelimit"
	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/services/rooms/internal/comment"
	"github.com/mxbillx/audio-approve/services/rooms/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/rooms/internal/room"
)

const (
	// unlockAttempts — попыток ввода пароля в минуту с одного адреса на
	// комнату: пароль комнаты короткий, без лимита его перебирают.
	unlockAttempts = 5
	unlockWindow   = time.Minute
	// unlockKeyPrefix — пространство ключей лимита: rl:unlock:<ip>:<share_slug>.
	unlockKeyPrefix = "rl:unlock:"
)

// Handler — публичные эндпоинты ссылки на комнату: GET /api/v1/s/{share_slug}
// и POST /api/v1/s/{share_slug}/unlock.
type Handler struct {
	rooms    *room.Repository
	versions *room.VersionRepository
	comments *comment.Repository
	access   *room.Access
	limits   *ratelimit.Limiter
}

func NewHandler(rooms *room.Repository, versions *room.VersionRepository, comments *comment.Repository,
	access *room.Access, limits *ratelimit.Limiter) *Handler {
	return &Handler{rooms: rooms, versions: versions, comments: comments, access: access, limits: limits}
}

// Register добавляет маршруты фичи в группу API.
func (h *Handler) Register(api *router.Group) {
	api.Optional("GET", "/s/{share_slug}", h.view)
	api.Optional("POST", "/s/{share_slug}/unlock", h.unlock)
}

// viewResponse — комната глазами гостя: карточка, доступные версии (с
// волнами) и комментарии.
type viewResponse struct {
	room.Response
	Versions []room.VersionResponse `json:"versions"`
	Comments []comment.Response     `json:"comments"`
}

// view открывает комнату по ссылке. Гость видит только доступные версии —
// замороженные остаются владельцу.
func (h *Handler) view(w http.ResponseWriter, r *http.Request) {
	rm, ok := room.BySlug(w, r, h.rooms)
	if !ok {
		return
	}
	if !h.access.RequireView(w, r, rm) {
		return
	}
	if rm.AccessStatus == room.StatusFrozen {
		httputil.Error(w, http.StatusPaymentRequired, "room_frozen")
		return
	}

	versions, err := h.versions.ListByRoom(r.Context(), rm.ID, true)
	if err != nil {
		fail(w, r, err)
		return
	}
	comments, err := h.comments.List(r.Context(), rm.ID, nil)
	if err != nil {
		fail(w, r, err)
		return
	}
	responses := make([]comment.Response, 0, len(comments))
	for _, c := range comments {
		responses = append(responses, comment.NewResponse(c))
	}
	httputil.JSON(w, http.StatusOK, viewResponse{
		Response: room.NewResponse(rm),
		Versions: room.NewVersionResponses(versions),
		Comments: responses,
	})
}

// unlockRequest — тело POST /api/v1/s/{share_slug}/unlock.
type unlockRequest struct {
	Password string `json:"password"`
}

// unlockResponse — тело ответа unlock.
type unlockResponse struct {
	// GuestToken — предъявлять в Authorization: Bearer на публичных ручках комнаты.
	GuestToken string `json:"guest_token"`
	ExpiresIn  int    `json:"expires_in"`
}

// unlock проверяет пароль комнаты и выдаёт гостевой токен. Попытка списывается
// с адреса до проверки пароля — верные и неверные считаются одинаково.
func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) {
	rm, ok := room.BySlug(w, r, h.rooms)
	if !ok {
		return
	}
	if rm.AccessMode != room.ModePassword {
		httputil.Error(w, http.StatusBadRequest, "password_not_required")
		return
	}

	slug := r.PathValue("share_slug")
	allowed, retryAfter, err := h.limits.Allow(r.Context(),
		unlockKeyPrefix+h.limits.ClientIP(r)+":"+slug, unlockAttempts, unlockWindow)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !allowed {
		httputil.TooManyRequests(w, retryAfter)
		return
	}

	var req unlockRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	if !room.CheckPassword(rm.PasswordHash, req.Password) {
		httputil.Error(w, http.StatusUnauthorized, "invalid_password")
		return
	}

	token, err := h.access.GuestToken(rm)
	if err != nil {
		fail(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, unlockResponse{GuestToken: token, ExpiresIn: int(room.GuestTokenTTL.Seconds())})
}

// fail пишет в лог причину сбоя и отвечает 500: на нашей стороне, клиенту
// она не нужна.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	httputil.Error(w, http.StatusInternalServerError, "internal")
}
