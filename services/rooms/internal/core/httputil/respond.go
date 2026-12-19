// Package httputil — общие для фич HTTP-помощники: JSON-ответы с машинными
// кодами ошибок, разбор тела запроса и {id}-параметры пути.
package httputil

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// maxBodySize — предел тела запроса: rooms принимает названия, пароли и
// комментарии (до 2000 символов, по 4 байта на символ в худшем случае).
const maxBodySize = 16 << 10

// errorBody — тело ошибки: {"error":"<код>"}. Код машинно-читаемый,
// фронт различает по нему причины отказа.
type errorBody struct {
	Error string `json:"error"`
}

// Decode читает JSON-тело в dst. Неизвестные поля — тоже ошибка: опечатка
// в имени поля («titel») должна падать здесь, а не превращаться в пустое название.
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

// UUIDParam возвращает {name} из пути, если это UUID; иначе сам отвечает
// 400 invalid_<name> и возвращает false — битый id не должен доходить до SQL.
func UUIDParam(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	value := r.PathValue(name)
	if _, err := uuid.Parse(value); err != nil {
		Error(w, http.StatusBadRequest, "invalid_"+name)
		return "", false
	}
	return value, true
}
