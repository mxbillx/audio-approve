package uploadtoken

import (
	"fmt"
	"math"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mxbillx/audio-approve/pkg/uuid"
)

// DefaultTTL — время жизни upload-токена по умолчанию.
// Используется при выпуске токена (если ttl <= 0) и как запасной TTL
// для записи об использовании токена, если до exp почти не осталось времени.
const DefaultTTL = 15 * time.Minute

// GenerateUploadToken подписывает upload JWT тем же форматом, который
// ожидает ParseUploadToken: HMAC, exp обязателен, max_upload_bytes > 0,
// max_duration_sec > 0.
// maxUploadBytes — лимит размера загрузки в байтах, maxDurationSec — лимит
// длительности аудио в секундах, ttl — время жизни (если <= 0, берётся DefaultTTL).
func GenerateUploadToken(secret string, maxUploadBytes int64, maxDurationSec float64, ttl time.Duration) (string, error) {
	if secret == "" {
		return "", fmt.Errorf("secret is required")
	}
	if maxUploadBytes <= 0 {
		return "", fmt.Errorf("maxUploadBytes must be positive")
	}
	if maxDurationSec <= 0 || math.IsNaN(maxDurationSec) || math.IsInf(maxDurationSec, 0) {
		return "", fmt.Errorf("maxDurationSec must be positive and finite")
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}

	claims := UploadClaims{
		ID:             uuid.NewV4(), // jti — без привязки ко времени выпуска
		ExpiresAt:      jwt.NewNumericDate(time.Now().Add(ttl)),
		IssuedAt:       jwt.NewNumericDate(time.Now()),
		MaxUploadBytes: maxUploadBytes,
		MaxDurationSec: maxDurationSec,
		UserID:         uuid.NewV7(),
		RoomID:         uuid.NewV7(),
		AudioID:        uuid.NewV7(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}
