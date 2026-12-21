package room

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"time"

	guuid "github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mxbillx/audio-approve/pkg/nats"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	"github.com/mxbillx/audio-approve/pkg/postgres"
	"github.com/mxbillx/audio-approve/pkg/uuid"
	"github.com/mxbillx/audio-approve/services/rooms/internal/subscription"
)

// versionColumns — колонки rooms.audio_versions в порядке полей Version
// (lufs — после duration_ms, allow_download — перед CreatedAt).
const versionColumns = `id, room_id, slot_label, position, display_name, s3_original_key, s3_stream_key, waveform_peaks,
	duration_ms, lufs, file_size_bytes, processing_status, access_status, allow_download, created_at`

// VersionRepository — таблица rooms.audio_versions в Postgres.
type VersionRepository struct {
	pool *pgxpool.Pool
}

func NewVersionRepository(pool *pgxpool.Pool) *VersionRepository {
	return &VersionRepository{pool: pool}
}

// Get возвращает живую версию по id; удалённой считается нет.
func (r *VersionRepository) Get(ctx context.Context, id string) (Version, error) {
	const q = `SELECT ` + versionColumns + ` FROM rooms.audio_versions WHERE id = $1 AND deleted_at IS NULL`
	return scanVersion(r.pool.QueryRow(ctx, q, id))
}

// ListByRoom возвращает живые версии комнаты по порядку слотов. onlyActive —
// только доступные: так комнату видит гость, замороженное видит лишь владелец.
func (r *VersionRepository) ListByRoom(ctx context.Context, roomID string, onlyActive bool) ([]Version, error) {
	q := `SELECT ` + versionColumns + ` FROM rooms.audio_versions
		WHERE room_id = $1 AND deleted_at IS NULL`
	if onlyActive {
		q += ` AND access_status = 'active'`
	}
	rows, err := r.pool.Query(ctx, q+` ORDER BY position`, roomID)
	if err != nil {
		return nil, fmt.Errorf("rooms.audio_versions: list by room %s: %w", roomID, err)
	}
	defer rows.Close()

	versions := []Version{}
	for rows.Next() {
		v, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

// CountLive — сколько живых версий в комнате, то есть занятых слотов.
func (r *VersionRepository) CountLive(ctx context.Context, roomID string) (int, error) {
	return countLive(ctx, r.pool, roomID)
}

// ConfirmInput — подтверждённая загрузка: всё из transcode-токена плюс
// фактический размер объекта в S3 (его rooms узнаёт HEAD-запросом).
type ConfirmInput struct {
	UserID        string
	RoomID        string
	AudioID       string
	S3OriginalKey string
	DisplayName   string
	FileSizeBytes int64
}

// Confirm создаёт версию в одной транзакции с проверкой лимитов и списанием
// загрузки. Проверки здесь, а не в upload-url, обязательные: запись о версии
// появляется только сейчас, значит только сейчас проверка кого-то обязывает —
// между выдачей ссылки и подтверждением место и слоты могли закончиться.
func (r *VersionRepository) Confirm(ctx context.Context, in ConfirmInput) (Version, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Version{}, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	// Порядок блокировок — как в пересчёте лимитов (subscription.Apply):
	// подписка, затем комната. Иначе две транзакции могут зажать друг друга.
	sub, err := subscription.EnsureLock(ctx, tx, in.UserID)
	if err != nil {
		return Version{}, err
	}
	rm, err := lockRoom(ctx, tx, in.RoomID)
	if err != nil {
		return Version{}, err
	}
	if rm.OwnerID != in.UserID {
		return Version{}, ErrNotFound
	}
	if rm.AccessStatus == StatusFrozen {
		return Version{}, ErrFrozen
	}

	switch {
	case sub.PlanTier == subscription.TierFree && sub.TotalUploadsUsed >= subscription.MaxUploads:
		return Version{}, ErrUploadLimit
	case in.FileSizeBytes > sub.MaxFileSizeBytes:
		return Version{}, ErrFileSize
	}
	used, err := subscription.StorageUsed(ctx, tx, in.UserID)
	if err != nil {
		return Version{}, err
	}
	if used+in.FileSizeBytes > sub.MaxStorageBytes {
		return Version{}, ErrStorageLimit
	}

	position, free, err := freeSlot(ctx, tx, in.RoomID, versionLimit(sub))
	if err != nil {
		return Version{}, err
	}
	if !free {
		return Version{}, ErrVersionLimit
	}

	v, err := scanVersion(tx.QueryRow(ctx, `INSERT INTO rooms.audio_versions
		(id, room_id, slot_label, position, display_name, s3_original_key, file_size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+versionColumns,
		in.AudioID, in.RoomID, SlotLabel(position), position, in.DisplayName, in.S3OriginalKey, in.FileSizeBytes))
	if uniqueViolation(err, "audio_versions_pkey") {
		return Version{}, ErrAlreadyExists
	}
	if err != nil {
		return Version{}, fmt.Errorf("rooms.audio_versions: confirm %s: %w", in.AudioID, err)
	}
	if err := subscription.AddUpload(ctx, tx, in.UserID); err != nil {
		return Version{}, err
	}
	return v, tx.Commit(ctx)
}

// freeSlot ищет первый свободный слот комнаты в пределах лимита версий.
// free == false — свободных слотов нет.
func freeSlot(ctx context.Context, q postgres.Querier, roomID string, maxVersions int) (position int, free bool, err error) {
	const stmt = `SELECT p FROM generate_series(1, $2::smallint) AS p
		WHERE NOT EXISTS (
			SELECT 1 FROM rooms.audio_versions av
			WHERE av.room_id = $1 AND av.deleted_at IS NULL AND av.position = p
		)
		ORDER BY p
		LIMIT 1`
	err = q.QueryRow(ctx, stmt, roomID, maxVersions).Scan(&position)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return position, err == nil, err
}

// VersionPatch — что меняется в версии; nil — оставить как есть.
type VersionPatch struct {
	DisplayName *string
	// SlotLabel — новый слот. Если он занят, версии меняются местами.
	SlotLabel *string
	// AllowDownload — разрешить (запретить) гостям скачивать оригинал.
	AllowDownload *bool
}

// Update меняет настройки версии: имя, слот, разрешение на скачивание. Слоты
// меняются под блокировкой комнаты: перестановка не должна идти параллельно с
// подтверждением другой загрузки.
func (r *VersionRepository) Update(ctx context.Context, roomID, id string, p VersionPatch) (Version, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Version{}, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := lockRoom(ctx, tx, roomID); err != nil {
		return Version{}, err
	}
	v, err := scanVersion(tx.QueryRow(ctx, `SELECT `+versionColumns+` FROM rooms.audio_versions
		WHERE id = $1 AND room_id = $2 AND deleted_at IS NULL FOR UPDATE`, id, roomID))
	if err != nil {
		return Version{}, err
	}

	if p.SlotLabel != nil && *p.SlotLabel != v.SlotLabel {
		if err := moveSlot(ctx, tx, v, *p.SlotLabel); err != nil {
			return Version{}, err
		}
	}
	if p.DisplayName != nil || p.AllowDownload != nil {
		if _, err := tx.Exec(ctx, `UPDATE rooms.audio_versions
			SET display_name   = COALESCE($3, display_name),
			    allow_download = COALESCE($4, allow_download)
			WHERE id = $1 AND room_id = $2`, id, roomID, p.DisplayName, p.AllowDownload); err != nil {
			return Version{}, fmt.Errorf("rooms.audio_versions: update %s: %w", id, err)
		}
	}

	updated, err := scanVersion(tx.QueryRow(ctx, `SELECT `+versionColumns+` FROM rooms.audio_versions
		WHERE id = $1 AND room_id = $2 AND deleted_at IS NULL`, id, roomID))
	if err != nil {
		return Version{}, err
	}
	return updated, tx.Commit(ctx)
}

// moveSlot ставит версию v на слот label. Если слот занят, обитатель
// отправляется на старый слот v — версии меняются местами. Уникальность
// (room_id, slot_label) держит индекс, и проверяет он каждую строку сразу,
// поэтому обмен идёт через временную метку: реальные метки — одна буква,
// метка с «~» столкнуться не может.
func moveSlot(ctx context.Context, tx pgx.Tx, v Version, label string) error {
	const set = `UPDATE rooms.audio_versions SET slot_label = $3, position = $4
		WHERE id = $1 AND room_id = $2 AND deleted_at IS NULL`

	target := SlotPosition(label)
	var occupant string
	err := tx.QueryRow(ctx, `UPDATE rooms.audio_versions SET slot_label = $4, position = 0
		WHERE room_id = $1 AND slot_label = $2 AND deleted_at IS NULL AND id <> $3
		RETURNING id`, v.RoomID, label, v.ID, "~"+v.ID[:7]).Scan(&occupant)
	switch {
	case err == nil:
		if _, err := tx.Exec(ctx, set, v.ID, v.RoomID, label, target); err != nil {
			return fmt.Errorf("rooms.audio_versions: move %s to %s: %w", v.ID, label, err)
		}
		_, err = tx.Exec(ctx, set, occupant, v.RoomID, v.SlotLabel, v.Position)
	case errors.Is(err, pgx.ErrNoRows): // слот свободен
		_, err = tx.Exec(ctx, set, v.ID, v.RoomID, label, target)
	}
	if err != nil {
		return fmt.Errorf("rooms.audio_versions: swap slots in room %s: %w", v.RoomID, err)
	}
	return nil
}

// SoftDelete помечает версию удалённой и возвращает её: файлы в S3 осталось
// убрать задачей transcoder-у.
func (r *VersionRepository) SoftDelete(ctx context.Context, roomID, id string) (Version, error) {
	const q = `UPDATE rooms.audio_versions SET deleted_at = now()
		WHERE id = $1 AND room_id = $2 AND deleted_at IS NULL
		RETURNING ` + versionColumns
	return scanVersion(r.pool.QueryRow(ctx, q, id, roomID))
}

// OnAudioEvent применяет событие audio.events к версии: processing, ready
// или failed. Статус только движется вперёд — повторная доставка и ределивери
// не откатывают готовую версию в обработку и не помечают её неудачной.
//
// Если ready пришло для версии, которую удалили, пока шла нарезка, возвращается
// задача на удаление её файлов: задача на удаление пришла в transcoder раньше,
// чем воркер успел создать нарезку.
func (r *VersionRepository) OnAudioEvent(ctx context.Context, data []byte) (*audio.FileDeleteJob, error) {
	var e struct {
		Event       string    `json:"event"`
		AudioID     string    `json:"audio_id"`
		ManifestKey string    `json:"manifest_key"`
		DurationSec float64   `json:"duration_sec"`
		Lufs        float64   `json:"lufs"`
		Peaks       []float64 `json:"peaks"`
	}
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("%w: audio event: %v", nats.ErrMalformed, err)
	}
	if _, err := guuid.Parse(e.AudioID); err != nil {
		return nil, fmt.Errorf("%w: audio event: invalid audio_id %q", nats.ErrMalformed, e.AudioID)
	}

	// live — только существующие и не удалённые версии.
	const live = ` WHERE id = $1 AND deleted_at IS NULL`
	switch e.Event {
	case audio.EventAudioProcessing:
		_, err := r.pool.Exec(ctx, `UPDATE rooms.audio_versions SET processing_status = 'processing'`+live+
			` AND processing_status = 'pending'`, e.AudioID)
		return nil, err
	case audio.EventAudioFailed:
		_, err := r.pool.Exec(ctx, `UPDATE rooms.audio_versions SET processing_status = 'failed'`+live+
			` AND processing_status IN ('pending', 'processing')`, e.AudioID)
		return nil, err
	case audio.EventAudioReady:
		var durationMS *int
		if e.DurationSec > 0 {
			ms := int(math.Round(e.DurationSec * 1000))
			durationMS = &ms
		}
		var peaks []float32
		if len(e.Peaks) > 0 {
			peaks = make([]float32, len(e.Peaks))
			for i, p := range e.Peaks {
				peaks[i] = float32(p)
			}
		}
		tag, err := r.pool.Exec(ctx, `UPDATE rooms.audio_versions
			SET processing_status = 'ready', s3_stream_key = $2, waveform_peaks = $3, duration_ms = $4, lufs = $5`+live+
			` AND processing_status IN ('pending', 'processing')`, e.AudioID, e.ManifestKey, peaks, durationMS, e.Lufs)
		if err != nil {
			return nil, fmt.Errorf("rooms.audio_versions: ready %s: %w", e.AudioID, err)
		}
		if tag.RowsAffected() > 0 {
			return nil, nil
		}
		return r.cleanupDeleted(ctx, e.AudioID)
	}

	log.Printf("audio event %q ignored", e.Event)
	return nil, nil
}

// cleanupDeleted разбирается, почему ready не нашло живой версии. Задача на
// удаление нужна, только если версию удалили: события по ней уже никто не
// ждёт, а нарезка в S3 осталась.
func (r *VersionRepository) cleanupDeleted(ctx context.Context, audioID string) (*audio.FileDeleteJob, error) {
	var (
		roomID, originalKey, ownerID string
		deletedAt                    *time.Time
	)
	err := r.pool.QueryRow(ctx, `SELECT av.room_id, av.s3_original_key, av.deleted_at, r.owner_id
		FROM rooms.audio_versions av
		JOIN rooms.rooms r ON r.id = av.room_id
		WHERE av.id = $1`, audioID).Scan(&roomID, &originalKey, &deletedAt, &ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // версию rooms не создавал
	}
	if err != nil {
		return nil, fmt.Errorf("rooms.audio_versions: lookup %s: %w", audioID, err)
	}
	if deletedAt == nil {
		return nil, nil // уже готова: повторное событие
	}
	log.Printf("audio %s: ready after delete, scheduling file cleanup", audioID)
	return &audio.FileDeleteJob{
		JobID:  uuid.NewV7(),
		UserID: ownerID,
		RoomID: roomID,
		Files:  []audio.File{{S3OriginalKey: originalKey, S3StreamPrefix: audio.StreamPrefix(audioID)}},
	}, nil
}

// countLive считает живые версии комнаты.
func countLive(ctx context.Context, q postgres.Querier, roomID string) (int, error) {
	var n int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM rooms.audio_versions
		WHERE room_id = $1 AND deleted_at IS NULL`, roomID).Scan(&n); err != nil {
		return 0, fmt.Errorf("rooms.audio_versions: count live in %s: %w", roomID, err)
	}
	return n, nil
}

// scanVersion читает строку rooms.audio_versions. Отсутствие строки
// превращает в ErrNotFoundVersion.
func scanVersion(row pgx.Row) (Version, error) {
	var (
		v     Version
		peaks *[]float32
	)
	err := row.Scan(
		&v.ID, &v.RoomID, &v.SlotLabel, &v.Position, &v.DisplayName, &v.S3OriginalKey, &v.S3StreamKey, &peaks,
		&v.DurationMS, &v.Lufs, &v.FileSizeBytes, &v.ProcessingStatus, &v.AccessStatus, &v.AllowDownload, &v.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Version{}, ErrNotFoundVersion
	}
	if err != nil {
		return Version{}, fmt.Errorf("rooms.audio_versions: %w", err)
	}
	if peaks != nil {
		v.WaveformPeaks = *peaks
	}
	return v, nil
}
