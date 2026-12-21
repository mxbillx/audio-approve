// Package admin — фича админских операций: POST /api/auth/admin/block-user.
// Доступ только роли admin — проверяет pkg/middleware, здесь бизнес-логика.
package admin

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mxbillx/audio-approve/services/auth/internal/user"
)

// Repository — административные изменения auth.users.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// BlockByID блокирует пользователя по id; если его нет — user.ErrNotFound.
func (r *Repository) BlockByID(ctx context.Context, id string) (user.User, error) {
	const q = `UPDATE auth.users SET is_blocked = true WHERE id = $1 RETURNING ` + user.Columns
	return user.ScanRow(r.pool.QueryRow(ctx, q, id))
}

// BlockByEmail блокирует пользователя по email; если его нет — user.ErrNotFound.
func (r *Repository) BlockByEmail(ctx context.Context, email string) (user.User, error) {
	const q = `UPDATE auth.users SET is_blocked = true WHERE email = $1 RETURNING ` + user.Columns
	return user.ScanRow(r.pool.QueryRow(ctx, q, email))
}
