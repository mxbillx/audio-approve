package refreshtoken

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims — содержимое refresh JWT: sub — id пользователя, jti — id сессии,
// ключом к которому служит auth:refresh:<jti> в Redis.
type Claims struct {
	jwt.RegisteredClaims
}

// Parse проверяет подпись (HMAC общим ключом), срок действия и обязательные
// поля. Наличие живой сессии проверяет вызывающий код — по jti в Redis.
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
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return nil, errors.New("invalid or missing sub")
	}
	if _, err := uuid.Parse(claims.ID); err != nil {
		return nil, errors.New("invalid or missing jti")
	}
	return claims, nil
}
