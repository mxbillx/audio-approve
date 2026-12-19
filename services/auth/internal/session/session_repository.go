// Package session — фича сессий: пары access + refresh токенов и эндпоинты
// POST /api/v1/auth/refresh, POST /api/v1/auth/logout. Сессия — это refresh-токен: сам
// токен у клиента в HttpOnly-cookie, его jti — в Redis (auth:refresh:<jti>).
package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"

	refreshtoken "github.com/mxbillx/audio-approve/pkg/token/refresh_token"
)

// refreshKeyPrefix — пространство активных сессий: auth:refresh:<jti>.
const refreshKeyPrefix = "auth:refresh:"

// Repository — активные сессии в Redis. Запись живёт ровно столько же,
// сколько подпись refresh-токена, поэтому просроченный токен здесь не найти.
type Repository struct {
	rdb *redis.Client
}

func NewRepository(rdb *redis.Client) *Repository {
	return &Repository{rdb: rdb}
}

// Save регистрирует сессию jti пользователя userID.
func (r *Repository) Save(ctx context.Context, jti, userID string) error {
	if err := r.rdb.Set(ctx, sessionKey(jti), userID, refreshtoken.RefreshTTL).Err(); err != nil {
		return fmt.Errorf("redis set session %s: %w", jti, err)
	}
	return nil
}

// Take атомарно забирает сессию (GETDEL) и возвращает id её пользователя.
// ok == false — сессии уже нет: токен использован, отозван или истёк.
func (r *Repository) Take(ctx context.Context, jti string) (userID string, ok bool, err error) {
	userID, err = r.rdb.GetDel(ctx, sessionKey(jti)).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("redis getdel session %s: %w", jti, err)
	}
	return userID, true, nil
}

// Revoke удаляет сессию.
func (r *Repository) Revoke(ctx context.Context, jti string) error {
	if err := r.rdb.Del(ctx, sessionKey(jti)).Err(); err != nil {
		return fmt.Errorf("redis del session %s: %w", jti, err)
	}
	return nil
}

func sessionKey(jti string) string {
	return refreshKeyPrefix + jti
}
