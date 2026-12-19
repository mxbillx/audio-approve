package transcodetoken

import (
	"errors"
	"fmt"
	"math"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims — содержимое transcode JWT. Выдаёт rooms вместе с presigned PUT URL
// (upload-url) и там же проверяет при подтверждении загрузки: поля ровно те,
// что связывают подтверждение с выданной ссылкой и её лимитами.
type Claims struct {
	UserID         string  `json:"user_id"`         // кому принадлежит загрузка
	RoomID         string  `json:"room_id"`         // в какую комнату грузится
	AudioID        string  `json:"audio_id"`        // id будущей версии (audio_versions)
	S3OriginalKey  string  `json:"s3_original_key"` // куда клиент кладёт файл по presigned URL
	DisplayName    string  `json:"display_name"`
	MaxUploadBytes int64   `json:"max_upload_bytes"` // предел размера файла
	MaxDurationSec float64 `json:"max_duration_sec"` // предел длительности (проверяет воркер через ffprobe)
	jwt.RegisteredClaims
}

// Parse проверяет подпись (HMAC общим ключом TRANSCODE_TOKEN), срок действия
// и содержательные поля.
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
	if err := claims.validate(); err != nil {
		return nil, err
	}
	return claims, nil
}

// validate проверяет содержательные поля токена — одни и те же правила
// при выпуске и при разборе.
func (c *Claims) validate() error {
	for _, f := range []struct{ name, value string }{
		{"user_id", c.UserID},
		{"room_id", c.RoomID},
		{"audio_id", c.AudioID},
		{"jti", c.ID},
	} {
		if _, err := uuid.Parse(f.value); err != nil {
			return fmt.Errorf("invalid or missing %s", f.name)
		}
	}
	if c.S3OriginalKey == "" {
		return errors.New("s3_original_key is missing")
	}
	if c.MaxUploadBytes <= 0 {
		return errors.New("max_upload_bytes missing or non-positive")
	}
	if c.MaxDurationSec <= 0 || math.IsNaN(c.MaxDurationSec) || math.IsInf(c.MaxDurationSec, 0) {
		return errors.New("max_duration_sec missing or non-positive")
	}
	return nil
}
