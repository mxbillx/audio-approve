package uploadtoken

import (
	"errors"
	"fmt"
	"math"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

// UploadClaims — содержимое upload JWT. Сервис сам выдаёт такие токены,
// поэтому поля ровно те, что нужны для проверки загрузки.
type UploadClaims struct {
	UserID         string  `json:"user_id"`  // Кому принадлежит квота (для пересчета в Auth/Quota)
	RoomID         string  `json:"room_id"`  // В какую комнату с аудио грузится (для роутинга в Notification Service)
	AudioID        string  `json:"audio_id"` // Конкретный слот A/B/C (используется как <uuid> папки в S3)
	MaxUploadBytes int64   `json:"max_upload_bytes"`
	MaxDurationSec float64 `json:"max_duration_sec"` // Максимальная длительность аудио в секундах
	jwt.RegisteredClaims
}

// ParseUploadToken проверяет подпись upload JWT (HMAC) и возвращает claims.
func ParseUploadToken(tokenString, secret string) (*UploadClaims, error) {
	claims := &UploadClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return []byte(secret), nil
	}, jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	if _, err := uuid.Parse(claims.UserID); err != nil {
		return nil, errors.New("invalid or missing user_id")
	}
	if _, err := uuid.Parse(claims.RoomID); err != nil {
		return nil, errors.New("invalid or missing room_id")
	}
	if _, err := uuid.Parse(claims.AudioID); err != nil {
		return nil, errors.New("invalid or missing audio_id")
	}
	if _, err := uuid.Parse(claims.ID); err != nil { // проверка jti
		return nil, errors.New("invalid or missing jti")
	}
	if claims.MaxUploadBytes <= 0 {
		return nil, errors.New("max_upload_bytes missing or non-positive")
	}
	if claims.MaxDurationSec <= 0 || math.IsNaN(claims.MaxDurationSec) || math.IsInf(claims.MaxDurationSec, 0) {
		return nil, errors.New("max_duration_sec missing or non-positive")
	}
	if claims.ExpiresAt != nil && !claims.ExpiresAt.After(time.Now()) {
		return nil, errors.New("token expired")
	}
	return claims, nil
}
