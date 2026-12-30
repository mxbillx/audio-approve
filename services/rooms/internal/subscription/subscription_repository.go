package subscription

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mxbillx/audio-approve/pkg/postgres"
)

// Columns — колонки rooms.user_subscriptions в порядке полей Subscription.
const Columns = `user_id, plan_tier, max_rooms, max_versions, max_storage_bytes, max_file_size_bytes,
	max_audio_duration_ms, total_uploads_used, sub_updated_at, updated_at`

// ErrNotFound — записи о подписке нет: пользователь ещё не дошёл до rooms.
var ErrNotFound = errors.New("subscription not found")

// Repository — таблица rooms.user_subscriptions в Postgres и пересчёт лимитов.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Usage — сколько из лимитов тарифа уже занято.
type Usage struct {
	// Rooms — активные комнаты (замороженные лимит не занимают).
	Rooms int
	// StorageBytes — вес живых версий во всех живых комнатах, вместе с замороженными.
	StorageBytes int64
}

// Ensure возвращает подписку пользователя, при первом обращении заводя запись
// с лимитами Free: пока subscription service не прислал событие, пользователь
// считается бесплатным.
func (r *Repository) Ensure(ctx context.Context, userID string) (Subscription, error) {
	return EnsureLock(ctx, r.pool, userID)
}

// Usage считает занятое под лимиты пользователя.
func (r *Repository) Usage(ctx context.Context, userID string) (Usage, error) {
	rooms, err := ActiveRooms(ctx, r.pool, userID)
	if err != nil {
		return Usage{}, err
	}
	storage, err := StorageUsed(ctx, r.pool, userID)
	if err != nil {
		return Usage{}, err
	}
	return Usage{Rooms: rooms, StorageBytes: storage}, nil
}

// EnsureLock возвращает подписку пользователя внутри транзакции с блокировкой
// строки (при первом обращении заводит Free): изменения одного пользователя
// применяются по очереди — события тарифа, подтверждения загрузок.
func EnsureLock(ctx context.Context, q postgres.Querier, userID string) (Subscription, error) {
	const insert = `INSERT INTO rooms.user_subscriptions (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`
	if _, err := q.Exec(ctx, insert, userID); err != nil {
		return Subscription{}, fmt.Errorf("rooms.user_subscriptions: ensure %s: %w", userID, err)
	}
	const selectLock = `SELECT ` + Columns + ` FROM rooms.user_subscriptions WHERE user_id = $1 FOR UPDATE`
	return ScanRow(q.QueryRow(ctx, selectLock, userID))
}

// AddUpload списывает одну загрузку (total_uploads_used).
func AddUpload(ctx context.Context, q postgres.Querier, userID string) error {
	const stmt = `UPDATE rooms.user_subscriptions
		SET total_uploads_used = total_uploads_used + 1, updated_at = now()
		WHERE user_id = $1`
	if _, err := q.Exec(ctx, stmt, userID); err != nil {
		return fmt.Errorf("rooms.user_subscriptions: add upload %s: %w", userID, err)
	}
	return nil
}

// ActiveRooms — сколько активных комнат у пользователя.
func ActiveRooms(ctx context.Context, q postgres.Querier, userID string) (int, error) {
	const query = `SELECT count(*) FROM rooms.rooms
		WHERE owner_id = $1 AND deleted_at IS NULL AND access_status = 'active'`
	var n int
	if err := q.QueryRow(ctx, query, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("rooms.rooms: count active for %s: %w", userID, err)
	}
	return n, nil
}

// StorageUsed — суммарный вес живых версий во всех живых комнатах пользователя,
// в байтах. Замороженные считаются: их файлы лежат в S3.
func StorageUsed(ctx context.Context, q postgres.Querier, userID string) (int64, error) {
	const query = `SELECT COALESCE(SUM(av.file_size_bytes), 0)
		FROM rooms.audio_versions av
		JOIN rooms.rooms r ON r.id = av.room_id
		WHERE r.owner_id = $1 AND r.deleted_at IS NULL AND av.deleted_at IS NULL`
	var used int64
	if err := q.QueryRow(ctx, query, userID).Scan(&used); err != nil {
		return 0, fmt.Errorf("rooms.audio_versions: storage used for %s: %w", userID, err)
	}
	return used, nil
}

// Apply применяет смену тарифа в одной транзакции: обновляет выжимку подписки
// и приводит комнаты и версии к лимитам тарифа. Событие старше последнего
// применённого (sub_updated_at) игнорируется — сообщения доставляются повторно
// и порядок не гарантирован, откатить тариф должно только более новое.
// applied сообщает, что тариф действительно изменился.
func (r *Repository) Apply(ctx context.Context, userID string, plan Plan, changedAt time.Time) (applied bool, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	current, err := EnsureLock(ctx, tx, userID)
	if err != nil {
		return false, err
	}
	if !changedAt.After(current.SubUpdatedAt) {
		return false, nil // defer Rollback: менять нечего
	}

	const upsert = `INSERT INTO rooms.user_subscriptions
		(user_id, plan_tier, max_rooms, max_versions, max_storage_bytes, max_file_size_bytes, max_audio_duration_ms, sub_updated_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
		ON CONFLICT (user_id) DO UPDATE SET
		plan_tier             = EXCLUDED.plan_tier,
		max_rooms             = EXCLUDED.max_rooms,
		max_versions          = EXCLUDED.max_versions,
		max_storage_bytes     = EXCLUDED.max_storage_bytes,
		max_file_size_bytes   = EXCLUDED.max_file_size_bytes,
		max_audio_duration_ms = EXCLUDED.max_audio_duration_ms,
		sub_updated_at        = EXCLUDED.sub_updated_at,
		updated_at            = now()`
	if _, err := tx.Exec(ctx, upsert, userID, string(plan.Tier), plan.MaxRooms, plan.MaxVersions,
		plan.MaxStorageBytes, plan.MaxFileSizeBytes, plan.MaxAudioDurationMS, changedAt); err != nil {
		return false, fmt.Errorf("rooms.user_subscriptions: apply %s for %s: %w", plan.Tier, userID, err)
	}

	if plan.Tier == TierFree {
		// На Free остаётся самая свежая комната, в ней — версии, влезающие в лимит.
		if err := freezeRooms(ctx, tx, userID, plan.MaxRooms); err != nil {
			return false, err
		}
		err = fitVersions(ctx, tx, userID, plan)
	} else {
		err = unfreezeAll(ctx, tx, userID, plan)
	}
	if err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// RefitFree пересчитывает заморозку версий пользователя на Free. Вызывается
// после удаления версии: освободившегося места может хватить, чтобы разморозить
// следующую.
func (r *Repository) RefitFree(ctx context.Context, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := fitVersions(ctx, tx, userID, Free); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// freezeRooms оставляет активными не больше maxRooms самых свежих комнат
// (id — uuidv7, время в нём), остальные замораживает; всем ставит тариф Free.
func freezeRooms(ctx context.Context, tx pgx.Tx, userID string, maxRooms int) error {
	const stmt = `WITH keep AS (
		SELECT id FROM rooms.rooms
		WHERE owner_id = $1 AND deleted_at IS NULL
		ORDER BY id DESC
		LIMIT $2
	)
	UPDATE rooms.rooms r
	SET plan_tier     = 'free',
	    access_status = CASE WHEN r.id IN (SELECT id FROM keep) THEN 'active' ELSE 'frozen' END,
	    updated_at    = now()
	WHERE r.owner_id = $1 AND r.deleted_at IS NULL`
	if _, err := tx.Exec(ctx, stmt, userID, maxRooms); err != nil {
		return fmt.Errorf("rooms.rooms: freeze for %s: %w", userID, err)
	}
	return nil
}

// fitVersions оставляет активными первые maxVersions версий активных комнат
// (по слоту), пока их суммарный вес укладывается в maxStorageBytes; остальные
// замораживает и ставит дату, после которой файлы можно убрать из S3 — в том
// числе версии замороженных комнат. Дата уже замороженных не сдвигается:
// повторный пересчёт не продлевает им жизнь.
func fitVersions(ctx context.Context, tx pgx.Tx, userID string, plan Plan) error {
	const stmt = `WITH ranked AS (
		SELECT av.id,
		       ROW_NUMBER() OVER (ORDER BY av.created_at, av.id) AS slot_num,
		       SUM(av.file_size_bytes) OVER (ORDER BY av.created_at, av.id) AS cumulative_bytes
		FROM rooms.audio_versions av
		JOIN rooms.rooms r ON r.id = av.room_id
		WHERE r.owner_id = $1 AND r.deleted_at IS NULL AND r.access_status = 'active'
		  AND av.deleted_at IS NULL
		  AND (av.delete_scheduled_at IS NULL OR av.delete_scheduled_at > now())
	),
	fit AS (
		SELECT id FROM ranked WHERE slot_num <= $2 AND cumulative_bytes <= $3
	)
	UPDATE rooms.audio_versions av
	SET access_status = CASE WHEN av.id IN (SELECT id FROM fit) THEN 'active' ELSE 'frozen' END,
	    delete_scheduled_at = CASE
	        WHEN av.id IN (SELECT id FROM fit) THEN NULL
	        ELSE COALESCE(av.delete_scheduled_at, now() + make_interval(days => $4))
	    END
	FROM rooms.rooms r
	WHERE av.room_id = r.id AND r.owner_id = $1 AND av.deleted_at IS NULL`
	if _, err := tx.Exec(ctx, stmt, userID, plan.MaxVersions, plan.MaxStorageBytes, frozenGraceDays); err != nil {
		return fmt.Errorf("rooms.audio_versions: fit for %s: %w", userID, err)
	}
	return nil
}

// frozenGraceDays — сколько замороженные файлы остаются в S3 после заморозки:
// у владельца есть время вернуться на Pro и вернуть их, не загрузив заново.
const frozenGraceDays = 46

// unfreezeAll размораживает все комнаты и версии пользователя и ставит тариф.
// Версии, у которых дата уборки уже прошла, остаются замороженными: их файлов
// в S3 может уже не быть.
func unfreezeAll(ctx context.Context, tx pgx.Tx, userID string, plan Plan) error {
	const roomsStmt = `UPDATE rooms.rooms
		SET plan_tier = $2, access_status = 'active', updated_at = now()
		WHERE owner_id = $1 AND deleted_at IS NULL`
	if _, err := tx.Exec(ctx, roomsStmt, userID, string(plan.Tier)); err != nil {
		return fmt.Errorf("rooms.rooms: unfreeze for %s: %w", userID, err)
	}

	const versionsStmt = `UPDATE rooms.audio_versions av
		SET access_status = 'active', delete_scheduled_at = NULL
		FROM rooms.rooms r
		WHERE av.room_id = r.id AND r.owner_id = $1 AND av.deleted_at IS NULL
		  AND (av.delete_scheduled_at IS NULL OR av.delete_scheduled_at > now())`
	if _, err := tx.Exec(ctx, versionsStmt, userID); err != nil {
		return fmt.Errorf("rooms.audio_versions: unfreeze for %s: %w", userID, err)
	}
	return nil
}

// ScanRow читает строку rooms.user_subscriptions. Отсутствие строки
// превращает в ErrNotFound.
func ScanRow(row pgx.Row) (Subscription, error) {
	var s Subscription
	err := row.Scan(
		&s.UserID, &s.PlanTier, &s.MaxRooms, &s.MaxVersions, &s.MaxStorageBytes, &s.MaxFileSizeBytes,
		&s.MaxAudioDurationMS, &s.TotalUploadsUsed, &s.SubUpdatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Subscription{}, ErrNotFound
	}
	if err != nil {
		return Subscription{}, fmt.Errorf("rooms.user_subscriptions: %w", err)
	}
	return s, nil
}
