// Package httputil — общие для фич HTTP-помощники: JSON-ответы с машинными
// кодами ошибок и разбор тела запроса.
package httputil

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// maxBodySize — предел тела запроса: auth принимает только email, код и id.
const maxBodySize = 1 << 10

// errorBody — тело ошибки: {"error":"<код>"}. Код машинно-читаемый,
// фронт различает по нему причины отказа.
type errorBody struct {
	Error string `json:"error"`
}

// Decode читает JSON-тело в dst. Неизвестные поля — тоже ошибка: опечатка
// в имени поля («emial») должна падать здесь, а не превращаться в пустой email.
// При ошибке сам отвечает клиенту 400 и возвращает false.
func Decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		Error(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	return true
}

// JSON отвечает телом v со статусом status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Error отвечает ошибкой с машинным кодом.
func Error(w http.ResponseWriter, status int, code string) {
	JSON(w, status, errorBody{Error: code})
}

// TooManyRequests отвечает 429 и говорит в Retry-After, сколько секунд
// подождать до конца окна лимита.
func TooManyRequests(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := int64((retryAfter + time.Second - 1) / time.Second) // округление вверх
	w.Header().Set("Retry-After", strconv.FormatInt(max(seconds, 1), 10))
	Error(w, http.StatusTooManyRequests, "too_many_requests")
}
