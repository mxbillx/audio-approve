package refreshtoken

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// RefreshTTL — время жизни refresh-токена. Ровно столько же живёт запись
// о нём в Redis (auth:refresh:<jti>): токен без записи недействителен.
const RefreshTTL = 30 * 24 * time.Hour

// Generate подписывает refresh JWT: кому выдан (sub) и уникальный id
// сессии (jti). Сам токен ничего не открывает — сервис обязан найти jti в Redis.
func Generate(secret, userID, jti string) (string, error) {
	now := time.Now()
	claims := Claims{
		ID:        jti,
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(RefreshTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}
