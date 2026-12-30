package room

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/mxbillx/audio-approve/pkg/middleware"
	"github.com/mxbillx/audio-approve/pkg/nats"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/pkg/uuid"
	"github.com/mxbillx/audio-approve/services/rooms/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/rooms/internal/subscription"
)

// Handler — эндпоинты владельца комнаты: POST/GET /api/rooms,
// GET/PATCH/DELETE /api/rooms/{room_id}. Все защищены access-токеном.
type Handler struct {
	rooms    *Repository
	versions *VersionRepository
	subs     *subscription.Repository
	pub      *nats.Publisher
}

func NewHandler(rooms *Repository, versions *VersionRepository, subs *subscription.Repository, pub *nats.Publisher) *Handler {
	return &Handler{rooms: rooms, versions: versions, subs: subs, pub: pub}
}

// Register добавляет маршруты фичи в группу API.
func (h *Handler) Register(api *router.Group) {
	api.HandleFunc("POST", "/rooms", h.create)
	api.HandleFunc("GET", "/rooms", h.list)
	api.HandleFunc("GET", "/rooms/{room_id}", h.get)
	api.HandleFunc("PATCH", "/rooms/{room_id}", h.update)
	api.HandleFunc("DELETE", "/rooms/{room_id}", h.delete)
}

// createRequest — тело POST /api/rooms.
type createRequest struct {
	Title      string     `json:"title"`
	AccessMode AccessMode `json:"access_mode"` // по умолчанию public
	Password   string     `json:"password"`    // обязателен для access_mode = password
	Theme      Theme      `json:"theme"`       // по умолчанию light
}

// create: валидация -> лимит комнат тарифа -> вставка. На Free вторую
// активную комнату не пустит уникальный индекс — его нарушение отдаем как 403.
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}

	var req createRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	title, err := NormalizeTitle(req.Title)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid_title")
		return
	}
	mode := req.AccessMode
	if mode == "" {
		mode = ModePublic
	}
	if !ValidAccessMode(mode) {
		httputil.Error(w, http.StatusBadRequest, "invalid_access_mode")
		return
	}
	theme := req.Theme
	if theme == "" {
		theme = DefaultTheme
	}
	if !ValidTheme(theme) {
		httputil.Error(w, http.StatusBadRequest, "invalid_theme")
		return
	}
	var passwordHash string
	switch {
	case req.Password != "" && mode != ModePassword:
		httputil.Error(w, http.StatusBadRequest, "password_not_required")
		return
	case mode == ModePassword:
		if !ValidPassword(req.Password) {
			httputil.Error(w, http.StatusBadRequest, "invalid_password")
			return
		}
		if passwordHash, err = HashPassword(req.Password); err != nil {
			fail(w, r, err)
			return
		}
	}

	sub, err := h.subs.Ensure(r.Context(), userID)
	if err != nil {
		fail(w, r, err)
		return
	}
	// Предварительная проверка даёт внятный отказ; гонку двух одновременных
	// запросов закрывает только уникальный индекс uq_rooms_free_single_active.
	if sub.MaxRooms > 0 {
		used, err := subscription.ActiveRooms(r.Context(), h.rooms.pool, userID)
		if err != nil {
			fail(w, r, err)
			return
		}
		if used >= sub.MaxRooms {
			httputil.Error(w, http.StatusForbidden, "room_limit_reached")
			return
		}
	}

	slug, err := newSlug()
	if err != nil {
		fail(w, r, err)
		return
	}
	rm, err := h.rooms.Create(r.Context(), Room{
		OwnerID:      userID,
		Title:        title,
		ShareSlug:    slug,
		PlanTier:     sub.PlanTier,
		AccessMode:   mode,
		PasswordHash: passwordHash,
		Theme:        theme,
	})
	switch {
	case errors.Is(err, ErrLimitReached):
		httputil.Error(w, http.StatusForbidden, "room_limit_reached")
	case err != nil:
		fail(w, r, err)
	default:
		httputil.JSON(w, http.StatusCreated, NewResponse(rm))
	}
}

// list возвращает все живые комнаты владельца, вместе с замороженными.
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}

	rooms, err := h.rooms.List(r.Context(), userID)
	if err != nil {
		fail(w, r, err)
		return
	}
	responses := make([]Response, 0, len(rooms))
	for _, rm := range rooms {
		responses = append(responses, NewResponse(rm))
	}
	httputil.JSON(w, http.StatusOK, responses)
}

// detailResponse — тело ответа GET /api/rooms/{room_id}: комната со всеми
// её версиями, замороженные включительно.
type detailResponse struct {
	Response
	Versions []VersionResponse `json:"versions"`
}

// get возвращает комнату владельца вместе с версиями.
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}
	rm, ok := Owned(w, r, h.rooms, userID)
	if !ok {
		return
	}

	versions, err := h.versions.ListByRoom(r.Context(), rm.ID, false)
	if err != nil {
		fail(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, detailResponse{Response: NewResponse(rm), Versions: NewVersionResponses(versions)})
}

// updateRequest — тело PATCH /api/rooms/{room_id}: менять можно любое
// подмножество полей.
type updateRequest struct {
	Title      *string     `json:"title"`
	AccessMode *AccessMode `json:"access_mode"`
	Password   *string     `json:"password"` // новый пароль; только для access_mode = password
	Theme      *Theme      `json:"theme"`
}

// update меняет название, режим доступа, пароль и оформление. Пароль хранится
// только у password-комнаты: перевести её на password без пароля нельзя, а при
// уходе с него хеш сбрасывается.
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}
	rm, ok := Owned(w, r, h.rooms, userID)
	if !ok {
		return
	}

	var req updateRequest
	if !httputil.Decode(w, r, &req) {
		return
	}

	patch := Patch{}
	if req.Title != nil {
		title, err := NormalizeTitle(*req.Title)
		if err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid_title")
			return
		}
		patch.Title = &title
	}
	mode := rm.AccessMode
	if req.AccessMode != nil {
		if !ValidAccessMode(*req.AccessMode) {
			httputil.Error(w, http.StatusBadRequest, "invalid_access_mode")
			return
		}
		mode = *req.AccessMode
		patch.AccessMode = req.AccessMode
	}
	// Пустое оформление — как не переданное: комната остаётся в прежнем.
	if req.Theme != nil && *req.Theme != "" {
		if !ValidTheme(*req.Theme) {
			httputil.Error(w, http.StatusBadRequest, "invalid_theme")
			return
		}
		patch.Theme = req.Theme
	}
	switch {
	case req.Password != nil && mode != ModePassword:
		httputil.Error(w, http.StatusBadRequest, "password_not_required")
		return
	case req.Password != nil:
		if !ValidPassword(*req.Password) {
			httputil.Error(w, http.StatusBadRequest, "invalid_password")
			return
		}
		hash, err := HashPassword(*req.Password)
		if err != nil {
			fail(w, r, err)
			return
		}
		patch.PasswordHash = hash
	case mode == ModePassword && rm.PasswordHash == "":
		httputil.Error(w, http.StatusBadRequest, "password_required")
		return
	}
	if patch.Title == nil && patch.AccessMode == nil && patch.Theme == nil && patch.PasswordHash == "" {
		httputil.Error(w, http.StatusBadRequest, "empty_patch")
		return
	}

	updated, err := h.rooms.Update(r.Context(), rm.ID, patch)
	if err != nil {
		fail(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, NewResponse(updated))
}

// delete мягко удаляет комнату вместе с версиями и ставит transcoder-у
// задачу убрать их файлы из S3.
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}
	rm, ok := Owned(w, r, h.rooms, userID)
	if !ok {
		return
	}

	files, err := h.rooms.Delete(r.Context(), rm.ID, userID)
	if err != nil {
		fail(w, r, err)
		return
	}
	publishFileDelete(r.Context(), h.pub, audio.FileDeleteJob{UserID: userID, RoomID: rm.ID, Files: files})
	w.WriteHeader(http.StatusNoContent)
}

// ownerID возвращает id пользователя из access-токена; без него сам
// отвечает 401.
func ownerID(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims, ok := middleware.UserFrom(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	return claims.Subject, true
}

// Owned возвращает комнату из {room_id}, если она принадлежит
// пользователю; иначе сама отвечает (400 — битый id, 404 — нет такой комнаты
// у пользователя, чужую он отличить от удалённой не должен).
func Owned(w http.ResponseWriter, r *http.Request, rooms *Repository, userID string) (Room, bool) {
	roomID, ok := httputil.UUIDParam(w, r, "room_id")
	if !ok {
		return Room{}, false
	}
	rm, err := rooms.Get(r.Context(), roomID)
	switch {
	case errors.Is(err, ErrNotFound), err == nil && rm.OwnerID != userID:
		httputil.Error(w, http.StatusNotFound, "room_not_found")
		return Room{}, false
	case err != nil:
		fail(w, r, err)
		return Room{}, false
	}
	return rm, true
}

// BySlug возвращает комнату из {share_slug} публичной ссылки; если такой
// нет, сама отвечает 404. Ею пользуются публичные фичи комнаты: share и comment.
func BySlug(w http.ResponseWriter, r *http.Request, rooms *Repository) (Room, bool) {
	rm, err := rooms.GetBySlug(r.Context(), r.PathValue("share_slug"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "room_not_found")
			return Room{}, false
		}
		fail(w, r, err)
		return Room{}, false
	}
	return rm, true
}

// publishFileDelete ставит transcoder-у задачу убрать файлы версий из S3.
// Версия (комната) к этому моменту уже удалена в базе, поэтому неудача
// публикации только логируется: повторить запрос пользователь не может.
func publishFileDelete(ctx context.Context, pub *nats.Publisher, job audio.FileDeleteJob) {
	if len(job.Files) == 0 {
		return
	}
	job.JobID = uuid.NewV7()
	if err := audio.PublishFileDelete(ctx, pub, job); err != nil {
		log.Printf("rooms: publish file delete job (room %s, %d files): %v", job.RoomID, len(job.Files), err)
	}
}

// fail пишет в лог причину сбоя и отвечает 500: на нашей стороне, клиенту
// она не нужна.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	httputil.Error(w, http.StatusInternalServerError, "internal")
}
