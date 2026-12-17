// Package upload — HTTP-эндпоинт POST /upload. Хендлер валидирует загрузку
// (audio_security), кладёт исходник в S3 (raw/<audio_id>) и ставит задачу
// в очередь воркеров; нарезка, выгрузка в S3 и события публикуются
// асинхронно, поэтому клиент сразу получает 202 Accepted.
package upload

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
	uploadtoken "github.com/mxbillx/audio-approve/pkg/token/upload_token"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_security"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/core/workers"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/storage"
)

// retryAfterSeconds — сколько секунд клиенту подождать до повтора при 429.
const retryAfterSeconds = "5"

// tokenBanner — минимальный контракт для сжигания upload-токенов
// (в проде это *TokenStore поверх Redis; интерфейс упрощает тестирование handler).
type tokenBanner interface {
	Consume(ctx context.Context, tokenID string, ttl time.Duration) (bool, error)
}

// Handler обрабатывает загрузку аудио. Все зависимости создаются один раз.
type Handler struct {
	uploadToken string
	tokens      tokenBanner
	validator   *audio_security.Validator
	pool        *workers.Pool
	store       *pkgstorage.Client
}

// NewHandler собирает хендлер.
func NewHandler(uploadToken string, tokens *TokenStore, v *audio_security.Validator, pool *workers.Pool, store *pkgstorage.Client) *Handler {
	return &Handler{
		uploadToken: uploadToken,
		tokens:      tokens,
		validator:   v,
		pool:        pool,
		store:       store,
	}
}

// Register добавляет маршрут в mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /upload", h.handle)
}

// acceptedResponse — тело ответа 202: аудио принят в обработку.
type acceptedResponse struct {
	RoomID  string `json:"room_id"`
	AudioID string `json:"audio_id"`
	UserID  string `json:"user_id"`
	Status  string `json:"status"`
}

// handle: проверка и сжигание upload-токена -> валидация -> выгрузка исходника
// в S3 -> постановка в очередь -> 202.
// Токен сжигается в Redis до чтения тела и валидации, поэтому повторно
// использовать его нельзя даже при ошибке загрузки.
func (h *Handler) handle(w http.ResponseWriter, r *http.Request) {
	rawToken := r.Header.Get("X-Upload-Token")
	if rawToken == "" {
		respondError(w, &audio_security.ValidationError{
			Code:   audio_security.CodeUnauthorized,
			Detail: "upload token is missing",
		})
		return
	}
	claims, err := uploadtoken.ParseUploadToken(rawToken, h.uploadToken)
	if err != nil {
		respondError(w, &audio_security.ValidationError{
			Code:   audio_security.CodeUnauthorized,
			Detail: fmt.Sprintf("invalid upload token: %v", err),
		})
		return
	}

	tokenCtx, cancel := context.WithTimeout(r.Context(), tokenOpTimeout)
	consumed, err := h.tokens.Consume(tokenCtx, claims.ID, tokenBanTTL(claims))
	cancel()
	if err != nil {
		respondError(w, &audio_security.ValidationError{
			Code:   audio_security.CodeInternal,
			Detail: fmt.Sprintf("consume upload token: %v", err),
		})
		return
	}
	if !consumed {
		respondError(w, &audio_security.ValidationError{
			Code:   audio_security.CodeUnauthorized,
			Detail: "upload token already used",
		})
		return
	}

	// Файл получен и проверен — теперь он наш, и его судьба не должна
	// зависеть от того, отвалится ли клиент: всё до 202 идёт на Background.
	ctx := context.Background()

	meta, src, vErr := h.validator.Inspect(ctx, w, r, claims)
	if vErr != nil {
		respondError(w, vErr)
		return
	}
	defer audio_security.CleanupDir(src)

	// Исходник — в S3 до постановки в очередь: иначе воркер может взять
	// задачу раньше, чем объект долетел.
	if err := storage.UploadRaw(ctx, h.store, meta.AudioID, src); err != nil {
		log.Printf("upload: audio %s: upload raw: %v", meta.AudioID, err)
		http.Error(w, `{"error":"service_unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	if err := h.pool.Submit(audio.Job{Meta: meta}); err != nil {
		// Задача не принята: исходник в S3 и временный файл больше никому не нужны.
		storage.RemoveRaw(ctx, h.store, meta.AudioID)
		log.Printf("upload: submit rejected: %v", err)
		switch {
		case errors.Is(err, workers.ErrQueueFull):
			// Очередь временно забита — клиенту стоит повторить позже.
			w.Header().Set("Retry-After", retryAfterSeconds)
			http.Error(w, `{"error":"queue_full"}`, http.StatusTooManyRequests)
		default: // workers.ErrPoolStopped и прочее — сервис останавливается.
			http.Error(w, `{"error":"service_unavailable"}`, http.StatusServiceUnavailable)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(acceptedResponse{
		RoomID:  meta.RoomID,
		AudioID: meta.AudioID,
		UserID:  meta.UserID,
		Status:  "processing",
	})
}

// respondError маппит ошибку проверки на HTTP-статус и машинный код.
func respondError(w http.ResponseWriter, vErr *audio_security.ValidationError) {
	log.Printf("upload: validation failed: %v", vErr)
	status := http.StatusBadRequest
	switch vErr.Code {
	case audio_security.CodeUnauthorized:
		status = http.StatusUnauthorized
	case audio_security.CodeTooLarge:
		status = http.StatusRequestEntityTooLarge
	case audio_security.CodeInternal:
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json")
	http.Error(w, `{"error":"`+string(vErr.Code)+`"}`, status)
}
