// Package upload — HTTP-эндпоинт POST /upload. Хендлер только валидирует
// загрузку (audio_security) и передаёт файл в пул воркеров; нарезка,
// выгрузка в S3 и события публикуются асинхронно, поэтому клиент сразу
// получает 202 Accepted.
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
	uploadtoken "github.com/mxbillx/audio-approve/pkg/token/upload_token"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_security"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/core/workers"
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
}

// NewHandler собирает хендлер.
func NewHandler(uploadToken string, tokens *TokenStore, v *audio_security.Validator, pool *workers.Pool) *Handler {
	return &Handler{
		uploadToken: uploadToken,
		tokens:      tokens,
		validator:   v,
		pool:        pool,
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

// handle: проверка и сжигание upload-токена -> валидация -> постановка в пул -> 202.
// Токен сжигается в Redis до чтения тела и валидации, поэтому повторно
// использовать его нельзя даже при ошибке загрузки. Дальнейшая обработка
// живёт в воркере и переживает HTTP-запрос, поэтому в Inspect передаём
// Background со своим таймаутом.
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

	meta, vErr := h.validator.Inspect(context.Background(), w, r, claims)
	if vErr != nil {
		respondError(w, vErr)
		return
	}

	if err := h.pool.Submit(audio.Job{Meta: meta}); err != nil {
		// Задача не принята, воркер файл не увидит — прибираемся здесь.
		audio_security.CleanupDir(meta)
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
