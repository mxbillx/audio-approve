package upload

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	uploadtoken "github.com/mxbillx/audio-approve/pkg/token/upload_token"
)

const (
	// usedTokenKeyPrefix — пространство ключей в Redis для использованных upload JWT.
	usedTokenKeyPrefix = "upload:token:used:"
	// tokenOpTimeout — потолок ожидания ответа Redis при проверке/бане токена.
	tokenOpTimeout = 3 * time.Second
)

// TokenStore хранит в Redis идентификаторы (jti) уже использованных
// upload-токенов. Ключи автоматически удаляются Redis по TTL.
type TokenStore struct {
	rdb *redis.Client
}

// NewTokenStore создаёт хранилище использованных upload-токенов поверх Redis.
func NewTokenStore(rdb *redis.Client) (*TokenStore, error) {
	if rdb == nil {
		return nil, errors.New("redis client is required")
	}
	return &TokenStore{rdb: rdb}, nil
}

// IsBanned проверяет, был ли токен с таким jti уже использован.
func (s *TokenStore) IsBanned(ctx context.Context, tokenID string) (bool, error) {
	if tokenID == "" {
		return false, errors.New("token id is required")
	}
	n, err := s.rdb.Exists(ctx, usedTokenKey(tokenID)).Result()
	if err != nil {
		return false, fmt.Errorf("redis exists %s: %w", tokenID, err)
	}
	return n > 0, nil
}

// Ban добавляет tokenID в список использованных на время ttl.
// Если ttl <= 0, используется uploadtoken.DefaultTTL (в go-redis 0 означает
// «без срока истечения», поэтому передавать 0 нельзя).
func (s *TokenStore) Ban(ctx context.Context, tokenID string, ttl time.Duration) error {
	if tokenID == "" {
		return errors.New("token id is required")
	}
	if ttl <= 0 {
		ttl = uploadtoken.DefaultTTL
	}
	if err := s.rdb.Set(ctx, usedTokenKey(tokenID), "1", ttl).Err(); err != nil {
		return fmt.Errorf("redis set %s: %w", tokenID, err)
	}
	return nil
}

// Consume атомарно проверяет, свободен ли tokenID, и сразу же сжигает его
// (добавляет в бан на время ttl). Возвращает true, если токен использован
// впервые и теперь сожжён; false — если он уже был в бане.
//
// Один SET NX вместо пары Exists + Set исключает гонку при двух одновременных
// запросах с одним и тем же X-Upload-Token.
func (s *TokenStore) Consume(ctx context.Context, tokenID string, ttl time.Duration) (bool, error) {
	if tokenID == "" {
		return false, errors.New("token id is required")
	}
	if ttl <= 0 {
		ttl = uploadtoken.DefaultTTL
	}
	ok, err := s.rdb.SetNX(ctx, usedTokenKey(tokenID), "1", ttl).Result()
	if err != nil {
		return false, fmt.Errorf("redis setnx %s: %w", tokenID, err)
	}
	return ok, nil
}

// tokenBanTTL возвращает TTL ключа бана в Redis: до истечения самого токена,
// чтобы записи сами удалялись сразу после того, как JWT перестанет быть валидным.
// Если до exp время уже вышло (гонка на границе секунды), подстраховываемся
// uploadtoken.DefaultTTL.
func tokenBanTTL(claims *uploadtoken.UploadClaims) time.Duration {
	if claims != nil && claims.ExpiresAt != nil {
		if remaining := time.Until(claims.ExpiresAt.Time); remaining > 0 {
			return remaining
		}
	}
	return uploadtoken.DefaultTTL
}

func usedTokenKey(tokenID string) string {
	return usedTokenKeyPrefix + tokenID
}
