package accesstoken

import (
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Role — роль пользователя в access-токене: от неё зависит, куда пускает
// токен. admin наследует все права user.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// Claims — содержимое access JWT: sub — id пользователя, role — его роль.
type Claims struct {
	Role Role `json:"role"`
	jwt.RegisteredClaims
}

// Parse проверяет подпись (HMAC общим ключом), срок действия и обязательные
// поля. Роль обязательна: refresh-токен подписан тем же ключом, но роли не
// несёт, поэтому как access не пройдёт.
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
	if claims.Role != RoleUser && claims.Role != RoleAdmin {
		return nil, fmt.Errorf("invalid or missing role %q", claims.Role)
	}
	return claims, nil
}
