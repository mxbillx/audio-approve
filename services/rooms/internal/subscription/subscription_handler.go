package subscription

import (
	"log"
	"net/http"

	"github.com/mxbillx/audio-approve/pkg/middleware"
	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/services/rooms/internal/core/httputil"
)

// Handler — эндпоинт фичи: GET /api/v1/subscriptions/me (защищён access-токеном).
type Handler struct {
	subs *Repository
}

func NewHandler(subs *Repository) *Handler {
	return &Handler{subs: subs}
}

// Register добавляет маршруты фичи в группу API.
func (h *Handler) Register(api *router.Group) {
	api.HandleFunc("GET", "/subscriptions/me", h.me)
}

// meResponse — тело ответа GET /api/v1/subscriptions/me: тариф, его лимиты и
// сколько из них занято. -1 и null — без лимита.
type meResponse struct {
	PlanTier           Tier  `json:"plan_tier"`
	MaxRooms           int   `json:"max_rooms"`
	RoomsUsed          int   `json:"rooms_used"`
	MaxVersions        int   `json:"max_versions"`
	MaxStorageBytes    int64 `json:"max_storage_bytes"`
	StorageUsedBytes   int64 `json:"storage_used_bytes"`
	MaxFileSizeBytes   int64 `json:"max_file_size_bytes"`
	MaxAudioDurationMS int   `json:"max_audio_duration_ms"`
	UploadsUsed        int   `json:"uploads_used"`
	MaxUploads         *int  `json:"max_uploads"`
}

// me отвечает фронту, что пользователю можно: сколько комнат, какой файл и
// какой длины он ещё может загрузить.
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFrom(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	sub, err := h.subs.Ensure(r.Context(), claims.Subject)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	usage, err := h.subs.Usage(r.Context(), claims.Subject)
	if err != nil {
		h.fail(w, r, err)
		return
	}

	resp := meResponse{
		PlanTier:           sub.PlanTier,
		MaxRooms:           sub.MaxRooms,
		RoomsUsed:          usage.Rooms,
		MaxVersions:        sub.MaxVersions,
		MaxStorageBytes:    sub.MaxStorageBytes,
		StorageUsedBytes:   usage.StorageBytes,
		MaxFileSizeBytes:   sub.MaxFileSizeBytes,
		MaxAudioDurationMS: sub.MaxAudioDurationMS,
		UploadsUsed:        sub.TotalUploadsUsed,
	}
	if sub.PlanTier == TierFree {
		max := MaxUploads
		resp.MaxUploads = &max
	}
	httputil.JSON(w, http.StatusOK, resp)
}

// fail пишет в лог причину сбоя и отвечает 500: на нашей стороне, клиенту
// она не нужна.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	httputil.Error(w, http.StatusInternalServerError, "internal")
}
