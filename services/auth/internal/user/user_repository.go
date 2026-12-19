package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Columns — колонки auth.users для SELECT и RETURNING в порядке полей User.
const Columns = `id, email, role, is_blocked`

// Repository — таблица auth.users в Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// FindOrCreateByEmail возвращает пользователя по email, создавая его при
// первом входе. last_login_at обновляется при каждом входе, включая первый.
func (r *Repository) FindOrCreateByEmail(ctx context.Context, email string) (User, error) {
	const q = `
		INSERT INTO auth.users (email, last_login_at) VALUES ($1, now())
		ON CONFLICT (email) DO UPDATE SET last_login_at = now()
		RETURNING ` + Columns
	return ScanRow(r.pool.QueryRow(ctx, q, email))
}

// GetByID возвращает пользователя по id; если его нет — ErrNotFound.
func (r *Repository) GetByID(ctx context.Context, id string) (User, error) {
	const q = `SELECT ` + Columns + ` FROM auth.users WHERE id = $1`
	return ScanRow(r.pool.QueryRow(ctx, q, id))
}

// ScanRow читает строку auth.users. Отсутствие строки превращает в ErrNotFound.
func ScanRow(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.Role, &u.IsBlocked)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("auth.users: %w", err)
	}
	return u, nil
}
