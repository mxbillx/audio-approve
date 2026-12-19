package comment

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Columns — колонки rooms.audio_comments в порядке полей Comment.
const Columns = `id, room_id, version_id, author_id, guest_name, timestamp_ms, body, is_resolved, created_at`

// Repository — таблица rooms.audio_comments в Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// List возвращает комментарии комнаты по хронологии таймкодов;
// versionID непусто — только этой версии.
func (r *Repository) List(ctx context.Context, roomID string, versionID *string) ([]Comment, error) {
	q := `SELECT ` + Columns + ` FROM rooms.audio_comments WHERE room_id = $1`
	args := []any{roomID}
	if versionID != nil {
		q += ` AND version_id = $2`
		args = append(args, *versionID)
	}
	rows, err := r.pool.Query(ctx, q+` ORDER BY timestamp_ms, id`, args...)
	if err != nil {
		return nil, fmt.Errorf("rooms.audio_comments: list in %s: %w", roomID, err)
	}
	defer rows.Close()

	comments := []Comment{}
	for rows.Next() {
		c, err := ScanRow(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

// Create вставляет комментарий и возвращает его с id и временем.
func (r *Repository) Create(ctx context.Context, c Comment) (Comment, error) {
	const q = `INSERT INTO rooms.audio_comments (room_id, version_id, author_id, guest_name, timestamp_ms, body)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + Columns
	return ScanRow(r.pool.QueryRow(ctx, q, c.RoomID, c.VersionID, c.AuthorID, c.GuestName, c.TimestampMS, c.Body))
}

// SetResolved отмечает правку выполненной или возвращает её в открытые.
func (r *Repository) SetResolved(ctx context.Context, id, roomID string, resolved bool) (Comment, error) {
	const q = `UPDATE rooms.audio_comments SET is_resolved = $3 WHERE id = $1 AND room_id = $2
		RETURNING ` + Columns
	return ScanRow(r.pool.QueryRow(ctx, q, id, roomID, resolved))
}

// Delete удаляет комментарий. Может его удалить владелец комнаты или автор.
func (r *Repository) Delete(ctx context.Context, id, roomID, userID string) error {
	const q = `DELETE FROM rooms.audio_comments
		WHERE id = $1 AND room_id = $2
		  AND (author_id = $3 OR $3 = (SELECT owner_id FROM rooms.rooms WHERE id = $2 AND deleted_at IS NULL))`
	tag, err := r.pool.Exec(ctx, q, id, roomID, userID)
	if err != nil {
		return fmt.Errorf("rooms.audio_comments: delete %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ScanRow читает строку rooms.audio_comments. Отсутствие строки превращает
// в ErrNotFound.
func ScanRow(row pgx.Row) (Comment, error) {
	var c Comment
	err := row.Scan(&c.ID, &c.RoomID, &c.VersionID, &c.AuthorID, &c.GuestName, &c.TimestampMS, &c.Body, &c.IsResolved, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Comment{}, ErrNotFound
	}
	if err != nil {
		return Comment{}, fmt.Errorf("rooms.audio_comments: %w", err)
	}
	return c, nil
}
