package transcodetoken

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mxbillx/audio-approve/pkg/uuid"
)

// Header — заголовок, которым клиент возвращает токен при подтверждении загрузки.
const Header = "X-Transcode-Token"

// TTL — время жизни transcode-токена. Ровно столько же действует presigned
// PUT URL, выданный вместе с ним.
const TTL = 15 * time.Minute

// Generate подписывает transcode JWT: jti — случайный v4 (время выпуска токена
// не раскрывает), exp обязателен. Служебные поля заполняет сам, остальные
// вызывающий собрал в claims.
func Generate(secret string, claims Claims) (string, error) {
	if secret == "" {
		return "", errors.New("secret is required")
	}
	claims.ID = uuid.NewV4()
	if err := claims.validate(); err != nil {
		return "", err
	}
	now := time.Now()
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(TTL))
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}
