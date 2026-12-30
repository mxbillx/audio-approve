package room

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	"github.com/mxbillx/audio-approve/pkg/postgres"
)

// Columns — колонки rooms.rooms для SELECT и RETURNING в порядке полей Room.
const Columns = `id, owner_id, title, share_slug, plan_tier, access_mode, access_status, password_hash, theme, created_at, updated_at`

// Repository — таблица rooms.rooms в Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Create вставляет комнату. Лимит Free держит база: уникальный индекс
// uq_rooms_free_single_active не даёт завести вторую активную комнату — его
// нарушение возвращается как ErrLimitReached.
func (r *Repository) Create(ctx context.Context, rm Room) (Room, error) {
	const q = `INSERT INTO rooms.rooms (owner_id, title, share_slug, plan_tier, access_mode, password_hash, theme)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)
		RETURNING ` + Columns
	created, err := ScanRow(r.pool.QueryRow(ctx, q,
		rm.OwnerID, rm.Title, rm.ShareSlug, string(rm.PlanTier), string(rm.AccessMode), rm.PasswordHash, string(rm.Theme)))
	if uniqueViolation(err, "uq_rooms_free_single_active") {
		return Room{}, ErrLimitReached
	}
	return created, err
}

// Get возвращает живую комнату по id; удалённой считается нет.
func (r *Repository) Get(ctx context.Context, id string) (Room, error) {
	const q = `SELECT ` + Columns + ` FROM rooms.rooms WHERE id = $1 AND deleted_at IS NULL`
	return ScanRow(r.pool.QueryRow(ctx, q, id))
}

// GetBySlug возвращает живую комнату по идентификатору публичной ссылки.
func (r *Repository) GetBySlug(ctx context.Context, slug string) (Room, error) {
	const q = `SELECT ` + Columns + ` FROM rooms.rooms WHERE share_slug = $1 AND deleted_at IS NULL`
	return ScanRow(r.pool.QueryRow(ctx, q, slug))
}

// List возвращает живые комнаты владельца, новые сверху (id — uuidv7,
// время в нём).
func (r *Repository) List(ctx context.Context, ownerID string) ([]Room, error) {
	const q = `SELECT ` + Columns + ` FROM rooms.rooms
		WHERE owner_id = $1 AND deleted_at IS NULL
		ORDER BY id DESC`
	rows, err := r.pool.Query(ctx, q, ownerID)
	if err != nil {
		return nil, fmt.Errorf("rooms.rooms: list for %s: %w", ownerID, err)
	}
	defer rows.Close()

	rooms := []Room{}
	for rows.Next() {
		rm, err := ScanRow(rows)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, rm)
	}
	return rooms, rows.Err()
}

// Patch — что меняется в комнате; nil — оставить как есть.
type Patch struct {
	Title      *string
	AccessMode *AccessMode
	Theme      *Theme
	// PasswordHash — хеш нового пароля; имеет смысл только для ModePassword.
	PasswordHash string
}

// Update меняет настройки комнаты и возвращает её. Пароль хранится только у
// ModePassword: при уходе с него хеш сбрасывается.
func (r *Repository) Update(ctx context.Context, id string, p Patch) (Room, error) {
	const q = `UPDATE rooms.rooms SET
		title         = COALESCE($2, title),
		access_mode   = COALESCE($3, access_mode),
		password_hash = CASE
			WHEN COALESCE($3, access_mode) <> 'password' THEN NULL
			WHEN $4 <> '' THEN $4
			ELSE password_hash
		END,
		theme         = COALESCE($5, theme),
		updated_at    = now()
	WHERE id = $1 AND deleted_at IS NULL
	RETURNING ` + Columns

	var mode any // nil — режим не меняется
	if p.AccessMode != nil {
		mode = string(*p.AccessMode)
	}
	var theme any // nil — оформление не меняется
	if p.Theme != nil {
		theme = string(*p.Theme)
	}
	return ScanRow(r.pool.QueryRow(ctx, q, id, p.Title, mode, p.PasswordHash, theme))
}

// Delete мягко удаляет комнату вместе с её версиями и возвращает файлы
// версий — их осталось убрать из S3 задачей transcoder-у.
func (r *Repository) Delete(ctx context.Context, id, ownerID string) ([]audio.File, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `UPDATE rooms.rooms SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`, id, ownerID)
	if err != nil {
		return nil, fmt.Errorf("rooms.rooms: delete %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}

	rows, err := tx.Query(ctx, `UPDATE rooms.audio_versions SET deleted_at = now()
		WHERE room_id = $1 AND deleted_at IS NULL
		RETURNING id, s3_original_key`, id)
	if err != nil {
		return nil, fmt.Errorf("rooms.audio_versions: delete by room %s: %w", id, err)
	}
	defer rows.Close()

	files := []audio.File{}
	for rows.Next() {
		var versionID, originalKey string
		if err := rows.Scan(&versionID, &originalKey); err != nil {
			return nil, fmt.Errorf("rooms.audio_versions: %w", err)
		}
		files = append(files, audio.File{S3OriginalKey: originalKey, S3StreamPrefix: audio.StreamPrefix(versionID)})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rooms.audio_versions: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return files, nil
}

// lockRoom читает комнату с блокировкой строки до конца транзакции: слоты и
// версии комнаты меняются по очереди, а не наперебой.
func lockRoom(ctx context.Context, q postgres.Querier, id string) (Room, error) {
	const stmt = `SELECT ` + Columns + ` FROM rooms.rooms WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`
	return ScanRow(q.QueryRow(ctx, stmt, id))
}

// ScanRow читает строку rooms.rooms. Отсутствие строки превращает в ErrNotFound.
func ScanRow(row pgx.Row) (Room, error) {
	var (
		rm   Room
		hash *string
	)
	err := row.Scan(
		&rm.ID, &rm.OwnerID, &rm.Title, &rm.ShareSlug, &rm.PlanTier, &rm.AccessMode, &rm.AccessStatus,
		&hash, &rm.Theme, &rm.CreatedAt, &rm.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Room{}, ErrNotFound
	}
	if err != nil {
		return Room{}, fmt.Errorf("rooms.rooms: %w", err)
	}
	if hash != nil {
		rm.PasswordHash = *hash
	}
	return rm, nil
}

// uniqueViolation сообщает, что ошибка — нарушение именованного ограничения
// уникальности.
func uniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}
