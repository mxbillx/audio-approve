package comment

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/mxbillx/audio-approve/pkg/middleware"
	"github.com/mxbillx/audio-approve/pkg/ratelimit"
	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/services/rooms/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/rooms/internal/room"
)

const (
	// commentsPerMinute — комментариев в минуту с одного адреса: публичная
	// ручка, без лимита её заливают спамом и рекламой.
	commentsPerMinute = 10
	commentsWindow    = time.Minute
	// commentKeyPrefix — пространство ключей лимита: rl:comment:<ip>.
	commentKeyPrefix = "rl:comment:"
)

// Handler — эндпоинты фичи. Список и добавление идут по ссылке комнаты
// («Public / Auth»: гость или авторизованный пользователь); сменить статус
// правки и удалить — владельцу комнаты (защищены access-токеном).
type Handler struct {
	rooms    *room.Repository
	versions *room.VersionRepository
	access   *room.Access
	comments *Repository
	limits   *ratelimit.Limiter
}

func NewHandler(rooms *room.Repository, versions *room.VersionRepository, access *room.Access, comments *Repository, limits *ratelimit.Limiter) *Handler {
	return &Handler{rooms: rooms, versions: versions, access: access, comments: comments, limits: limits}
}

// Register добавляет маршруты фичи в группу API.
func (h *Handler) Register(api *router.Group) {
	api.Optional("GET", "/s/{share_slug}/comments", h.list)
	api.Optional("POST", "/s/{share_slug}/comments", h.create)
	api.HandleFunc("PATCH", "/rooms/{room_id}/comments/{comment_id}/status", h.setStatus)
	api.HandleFunc("DELETE", "/rooms/{room_id}/comments/{comment_id}", h.delete)
}

// list возвращает комментарии комнаты; ?version_id= оставляет только
// комментарии одной версии.
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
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

	var versionID *string
	if raw := r.URL.Query().Get("version_id"); raw != "" {
		if _, err := uuid.Parse(raw); err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid_version_id")
			return
		}
		versionID = &raw
	}

	comments, err := h.comments.List(r.Context(), rm.ID, versionID)
	if err != nil {
		fail(w, r, err)
		return
	}
	responses := make([]Response, 0, len(comments))
	for _, c := range comments {
		responses = append(responses, NewResponse(c))
	}
	httputil.JSON(w, http.StatusOK, responses)
}

// createRequest — тело POST /api/s/{share_slug}/comments.
type createRequest struct {
	VersionID   string  `json:"version_id"`
	ParentID    *string `json:"parent_id"`
	TimestampMS int     `json:"timestamp_ms"`
	Body        string  `json:"body"`
	// GuestName — как подписать комментарий; нужно гостю, авторизованному
	// подпись не нужна — он подписан собой.
	GuestName string `json:"guest_name"`
}

// create добавляет комментарий на таймкоде версии или ответ 1-го уровня. Лимит
// по адресу списывается до разбора тела: заблокированный запрос не должен
// тратить ни чтение, ни базу.
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	rm, ok := room.BySlug(w, r, h.rooms)
	if !ok {
		return
	}
	allowed, retryAfter, err := h.limits.Allow(r.Context(), commentKeyPrefix+h.limits.ClientIP(r), commentsPerMinute, commentsWindow)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !allowed {
		httputil.TooManyRequests(w, retryAfter)
		return
	}
	if !h.access.RequireView(w, r, rm) {
		return
	}
	if rm.AccessStatus == room.StatusFrozen {
		httputil.Error(w, http.StatusPaymentRequired, "room_frozen")
		return
	}

	var req createRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	body, err := NormalizeBody(req.Body)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid_body")
		return
	}
	if _, err := uuid.Parse(req.VersionID); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid_version_id")
		return
	}

	var parentID *string
	if req.ParentID != nil && *req.ParentID != "" {
		if _, err := uuid.Parse(*req.ParentID); err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid_parent_id")
			return
		}
		parentID = req.ParentID
	}

	v, err := h.versions.Get(r.Context(), req.VersionID)
	switch {
	case errors.Is(err, room.ErrNotFoundVersion), err == nil && (v.RoomID != rm.ID || v.AccessStatus != room.StatusActive):
		httputil.Error(w, http.StatusNotFound, "version_not_found")
		return
	case err != nil:
		fail(w, r, err)
		return
	case v.ProcessingStatus != room.StatusReady:
		httputil.Error(w, http.StatusConflict, "version_not_ready")
		return
	}

	// Для корневого комментария проверяем таймкод; для ответа он наследуется от родителя.
	if parentID == nil {
		if req.TimestampMS < 0 || v.DurationMS != nil && req.TimestampMS > *v.DurationMS {
			httputil.Error(w, http.StatusBadRequest, "invalid_timestamp")
			return
		}
	}

	c := Comment{
		RoomID:      rm.ID,
		VersionID:   &req.VersionID,
		ParentID:    parentID,
		TimestampMS: req.TimestampMS,
		Body:        body,
	}
	if claims, ok := middleware.UserFrom(r.Context()); ok {
		c.AuthorID = &claims.Subject
	} else {
		name, err := NormalizeGuestName(req.GuestName)
		if err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid_guest_name")
			return
		}
		c.GuestName = &name
	}

	created, err := h.comments.Create(r.Context(), c)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidParent):
			httputil.Error(w, http.StatusBadRequest, "invalid_parent_id")
		case errors.Is(err, ErrVersionNotFound):
			httputil.Error(w, http.StatusNotFound, "version_not_found")
		default:
			fail(w, r, err)
		}
		return
	}
	httputil.JSON(w, http.StatusCreated, NewResponse(created))
}

// setStatusRequest — тело PATCH /api/rooms/{room_id}/comments/{comment_id}/status.
type setStatusRequest struct {
	Status Status `json:"status"`
}

// setStatus меняет статус корневой правки (open, in_progress, resolved, on_hold).
func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.owner(w, r)
	if !ok {
		return
	}
	rm, ok := room.Owned(w, r, h.rooms, userID)
	if !ok {
		return
	}
	commentID, ok := httputil.UUIDParam(w, r, "comment_id")
	if !ok {
		return
	}

	var req setStatusRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	if req.Status == "" {
		httputil.Error(w, http.StatusBadRequest, "status_required")
		return
	}
	if !req.Status.IsValid() {
		httputil.Error(w, http.StatusBadRequest, "invalid_status")
		return
	}

	updated, err := h.comments.SetStatus(r.Context(), commentID, rm.ID, req.Status)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httputil.Error(w, http.StatusNotFound, "comment_not_found")
		case errors.Is(err, ErrInvalidStatus):
			httputil.Error(w, http.StatusBadRequest, "invalid_status")
		default:
			fail(w, r, err)
		}
		return
	}
	httputil.JSON(w, http.StatusOK, NewResponse(updated))
}

// delete удаляет комментарий: владелец комнаты — любой, авторизованный
// автор — только свой. Гость удалять не может: кто именно гость, неизвестно.
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.owner(w, r)
	if !ok {
		return
	}
	roomID, ok := httputil.UUIDParam(w, r, "room_id")
	if !ok {
		return
	}
	commentID, ok := httputil.UUIDParam(w, r, "comment_id")
	if !ok {
		return
	}

	if err := h.comments.Delete(r.Context(), commentID, roomID, userID); err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "comment_not_found")
			return
		}
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// owner возвращает id пользователя из access-токена; без него сам отвечает 401.
func (h *Handler) owner(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims, ok := middleware.UserFrom(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	return claims.Subject, true
}

// fail пишет в лог причину сбоя и отвечает 500: на нашей стороне, клиенту
// она не нужна.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	httputil.Error(w, http.StatusInternalServerError, "internal")
}
