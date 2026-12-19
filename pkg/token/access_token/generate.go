package accesstoken

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mxbillx/audio-approve/pkg/uuid"
)

// AccessTTL — время жизни access-токена. Токен stateless — нигде не хранится
// и проверяется без обращения к auth, поэтому блокировка пользователя
// действует на остальных сервисах не сразу, а до истечения его токена.
const AccessTTL = 15 * time.Minute

// Generate подписывает access JWT: кому выдан (sub), с какой ролью (role)
// и до какого момента (exp); jti делает каждый выпуск уникальным
// (случайный v4 — время выпуска токена не раскрывает). Проверяют
// его сервисы через pkg/middleware.
func Generate(secret string, userID string, role Role) (string, error) {
	now := time.Now()
	claims := Claims{
		Role:      role,
		ID:        uuid.NewV4(),
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(AccessTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}
