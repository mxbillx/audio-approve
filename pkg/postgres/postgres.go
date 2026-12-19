// Package postgres — общий пул подключений к Postgres (pgxpool) монорепо:
// сборка пула по DSN из конфига и ожидание готовности БД при старте.
// Запросы и схема живут в конкретных сервисах.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mxbillx/audio-approve/pkg/config"
)

// Querier — *pgxpool.Pool или pgx.Tx: один и тот же запрос работает и сам
// по себе, и внутри транзакции. Так репозиторию одной фичи можно вызвать
// запрос другой, не выходя из своей транзакции.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// New создаёт pgxpool.Pool по cfg.DSN() и дожидается успешного Ping
// (локально контейнер Postgres может стартовать чуть позже сервиса).
// При ошибке пул закрывается.
func New(ctx context.Context, cfg config.PostgresConfig) (*pgxpool.Pool, error) {
	if cfg.Host == "" || cfg.Port == "" || cfg.User == "" || cfg.Password == "" || cfg.DB == "" {
		return nil, errors.New("postgres config is incomplete: host, port, user, password and db are required")
	}

	pool, err := pgxpool.New(ctx, cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	if err := waitReady(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres %s:%s/%s: %w", cfg.Host, cfg.Port, cfg.DB, err)
	}
	return pool, nil
}

// waitReady ждёт доступности Postgres: локально сервис может подняться
// раньше готовности базы принимать соединения.
func waitReady(ctx context.Context, pool *pgxpool.Pool) error {
	const attempts = 15
	for i := 0; ; i++ {
		err := pool.Ping(ctx)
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
