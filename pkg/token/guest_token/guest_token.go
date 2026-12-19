package guesttoken

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	guuid "github.com/google/uuid"

	"github.com/mxbillx/audio-approve/pkg/uuid"
)

// TTL — время жизни гостевого токена: хватает на просмотр комнаты и ещё
// остаётся, чтобы вернуться к ней в тот же день.
const TTL = 24 * time.Hour

// Claims — содержимое гостевого JWT: комната, которую открыл гость, и метка
// доступа на момент открытия. Роли не несёт, поэтому как access-токен не
// пройдёт.
type Claims struct {
	RoomID string `json:"room_id"`
	// AccessTag — метка доступа комнаты (например, отпечаток её пароля):
	// сменил владелец пароль — метка ушла, и все ранее выданные токены
	// перестали действовать. Сверяет с комнатой вызывающий код.
	AccessTag string `json:"access_tag"`
	jwt.RegisteredClaims
}

// Generate подписывает гостевой JWT: его предъявляет гость, введший пароль
// комнаты, — вместо самого пароля.
func Generate(secret, roomID, accessTag string) (string, error) {
	if secret == "" {
		return "", errors.New("secret is required")
	}
	now := time.Now()
	claims := Claims{
		RoomID:    roomID,
		AccessTag: accessTag,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewV4(), // jti — без привязки ко времени выпуска
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// Parse проверяет подпись (HMAC общим ключом JWT_TOKEN), срок действия и
// обязательные поля. Подходит ли токен к конкретной комнате, решает
// вызывающий код — сверяет RoomID и AccessTag.
func Parse(tokenString, secret string) (*Claims, error) {
	if secret == "" {
		return nil, errors.New("secret is required")
	}
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if _, err := guuid.Parse(claims.RoomID); err != nil {
		return nil, errors.New("invalid or missing room_id")
	}
	return claims, nil
}
