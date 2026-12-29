package comment

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrInvalidParent — родительский комментарий не найден в этой комнате,
	// принадлежит удалённой версии или сам является ответом.
	ErrInvalidParent = errors.New("invalid parent comment")

	// ErrVersionNotFound — версия не найдена в этой комнате или удалена.
	ErrVersionNotFound = errors.New("audio version not found")
)

// Columns — колонки rooms.audio_comments в порядке полей Comment.
const Columns = `id, room_id, version_id, parent_id, author_id, guest_name, timestamp_ms, body, status, created_at`

const prefixedColumns = `c.id, c.room_id, c.version_id, c.parent_id, c.author_id, c.guest_name, c.timestamp_ms, c.body, c.status, c.created_at`

// Repository — таблица rooms.audio_comments в Postgres.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// List возвращает комментарии к живым версиям комнаты по хронологии таймкодов;
// versionID непусто — только этой версии.
func (r *Repository) List(ctx context.Context, roomID string, versionID *string) ([]Comment, error) {
	q := `SELECT ` + prefixedColumns + `
		FROM rooms.audio_comments c
		JOIN rooms.audio_versions v ON v.id = c.version_id AND v.deleted_at IS NULL
		WHERE c.room_id = $1`
	args := []any{roomID}
	if versionID != nil {
		q += ` AND c.version_id = $2`
		args = append(args, *versionID)
	}
	rows, err := r.pool.Query(ctx, q+` ORDER BY c.timestamp_ms, c.created_at, c.id`, args...)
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

// Create вставляет комментарий или ответ 1-го уровня и возвращает его с id и временем.
// Проверяет, что целевая версия существует в этой комнате и не удалена.
// При ответе (ParentID != nil) наследует version_id и timestamp_ms от родителя.
func (r *Repository) Create(ctx context.Context, c Comment) (Comment, error) {
	if c.ParentID == nil {
		if c.VersionID == nil {
			return Comment{}, ErrVersionNotFound
		}
		const q = `INSERT INTO rooms.audio_comments (room_id, version_id, parent_id, author_id, guest_name, timestamp_ms, body)
			SELECT $1, v.id, NULL, $3, $4, $5, $6
			FROM rooms.audio_versions v
			WHERE v.id = $2 AND v.room_id = $1 AND v.deleted_at IS NULL
			RETURNING ` + Columns

		created, err := ScanRow(r.pool.QueryRow(ctx, q, c.RoomID, *c.VersionID, c.AuthorID, c.GuestName, c.TimestampMS, c.Body))
		if errors.Is(err, ErrNotFound) {
			return Comment{}, ErrVersionNotFound
		}
		return created, err
	}

	// Для ответа version_id берём напрямую у родителя p (и проверяем, что его версия жива).
	// Если version_id всё же передали в запросе, сверяем, что он совпадает с версией родителя.
	const replyQ = `INSERT INTO rooms.audio_comments (room_id, version_id, parent_id, author_id, guest_name, timestamp_ms, body)
		SELECT $1, p.version_id, p.id, $3, $4, p.timestamp_ms, $5
		FROM rooms.audio_comments p
		JOIN rooms.audio_versions v ON v.id = p.version_id AND v.deleted_at IS NULL
		WHERE p.id = $2
		  AND p.room_id = $1
		  AND p.parent_id IS NULL
		  AND ($6::uuid IS NULL OR p.version_id = $6::uuid)
		RETURNING ` + Columns

	created, err := ScanRow(r.pool.QueryRow(ctx, replyQ, c.RoomID, *c.ParentID, c.AuthorID, c.GuestName, c.Body, c.VersionID))
	if errors.Is(err, ErrNotFound) {
		return Comment{}, ErrInvalidParent
	}
	return created, err
}

// SetStatus меняет статус корневой правки (open, in_progress, resolved, on_hold).
func (r *Repository) SetStatus(ctx context.Context, id, roomID string, status Status) (Comment, error) {
	if !status.IsValid() {
		return Comment{}, ErrInvalidStatus
	}
	const q = `UPDATE rooms.audio_comments
		SET status = $3
		WHERE id = $1 AND room_id = $2 AND parent_id IS NULL
		RETURNING ` + Columns
	return ScanRow(r.pool.QueryRow(ctx, q, id, roomID, status))
}

// Delete удаляет комментарий (если удаляется корневой — ответы уйдут по ON DELETE CASCADE).
// Может удалить владелец комнаты или автор.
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
	err := row.Scan(
		&c.ID, &c.RoomID, &c.VersionID, &c.ParentID,
		&c.AuthorID, &c.GuestName, &c.TimestampMS, &c.Body, &c.Status, &c.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Comment{}, ErrNotFound
	}
	if err != nil {
		return Comment{}, fmt.Errorf("rooms.audio_comments: %w", err)
	}
	return c, nil
}
