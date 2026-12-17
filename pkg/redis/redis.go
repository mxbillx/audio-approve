// Package redis — общий клиент Redis монорепо: создание клиента, проверка
// доступности при старте и базовые таймауты. Что именно хранить в Redis —
// решает каждый сервис в своём internal, используя *redis.Client напрямую.
package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/mxbillx/audio-approve/pkg/config"
)

const (
	dialTimeout  = 5 * time.Second
	readTimeout  = 3 * time.Second
	writeTimeout = 3 * time.Second
)

// New создаёт Redis-клиент и дожидается ответа на PING (локально контейнер
// Redis может стартовать чуть позже сервиса). При ошибке клиент закрывается.
func New(ctx context.Context, cfg config.RedisConfig) (*redis.Client, error) {
	if cfg.Addr == "" {
		return nil, errors.New("redis config is incomplete: addr is required")
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  dialTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	})

	if err := waitReady(ctx, rdb); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping redis %q: %w", cfg.Addr, err)
	}
	return rdb, nil
}

// waitReady ждёт доступности Redis: локально сервис может подняться раньше
// контейнера Redis.
func waitReady(ctx context.Context, rdb *redis.Client) error {
	const attempts = 15
	for i := 0; ; i++ {
		err := rdb.Ping(ctx).Err()
		if err == nil {
			return nil
		}
		if i >= attempts-1 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
