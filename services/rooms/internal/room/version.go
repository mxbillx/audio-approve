package room

import (
	"errors"
	"time"

	"github.com/mxbillx/audio-approve/services/rooms/internal/subscription"
)

// ProcessingStatus — этап обработки версии: от подтверждения загрузки
// до готовности. Двигают события transcoder-а (audio.events).
type ProcessingStatus string

const (
	StatusPending    ProcessingStatus = "pending"    // загрузка подтверждена, задача поставлена
	StatusProcessing ProcessingStatus = "processing" // воркер взял файл
	StatusReady      ProcessingStatus = "ready"      // нарезка в S3, можно слушать
	StatusFailed     ProcessingStatus = "failed"     // воркер отказал (формат, размер, длительность, сбой)
)

// MaxDisplayNameLen — предел имени версии (VARCHAR(255)).
const MaxDisplayNameLen = 255

var (
	// ErrUploadLimit — исчерпан предел загрузок на Free.
	ErrUploadLimit = errors.New("uploads limit reached")
	// ErrStorageLimit — файл не влезает в место, оставшееся по тарифу.
	ErrStorageLimit = errors.New("storage limit reached")
	// ErrFileSize — файл больше предела тарифа.
	ErrFileSize = errors.New("file size exceeds the plan limit")
	// ErrVersionLimit — в комнате заняты все слоты тарифа.
	ErrVersionLimit = errors.New("versions limit reached")
	// ErrAlreadyExists — версия с таким id уже есть: подтверждение загрузки повторили.
	ErrAlreadyExists = errors.New("audio version already exists")
)

// Version — строка rooms.audio_versions.
type Version struct {
	ID            string
	RoomID        string
	SlotLabel     string
	Position      int
	DisplayName   string
	S3OriginalKey string
	S3StreamKey   *string // ключ плейлиста нарезки; nil, пока нарезки нет
	WaveformPeaks []float32
	DurationMS    *int
	// Lufs — интегрированная громкость (ITU-R BS.1770) из события ready;
	// nil, пока нарезки нет или она не удалась.
	Lufs             *float64
	FileSizeBytes    int64
	ProcessingStatus ProcessingStatus
	AccessStatus     AccessStatus
	// AllowDownload — владелец разрешил скачивать оригинал; по умолчанию
	// оригинал доступен только ему.
	AllowDownload bool
	CreatedAt     time.Time
}

// maxSlots — физический предел слотов в комнате: метки A..Z (slot_label VARCHAR(8)).
const maxSlots = 26

// SlotLabel — метка слота по позиции: 1 → "A", 2 → "B", ...
func SlotLabel(position int) string {
	return string(rune('A' + position - 1))
}

// SlotPosition — позиция по метке ("A" → 1); 0 — метка не из этого ряда.
func SlotPosition(label string) int {
	if len(label) != 1 || label[0] < 'A' || label[0] > 'Z' {
		return 0
	}
	return int(label[0]-'A') + 1
}

// versionLimit — сколько слотов доступно пользователю по подписке;
// неположительный лимит означает «без лимита» и упирается в maxSlots.
func versionLimit(sub subscription.Subscription) int {
	if sub.MaxVersions <= 0 || sub.MaxVersions > maxSlots {
		return maxSlots
	}
	return sub.MaxVersions
}

// VersionResponse — версия аудио в ответах API: без ключей S3 — файлы
// отдаются ссылками (stream, download).
type VersionResponse struct {
	ID               string           `json:"id"`
	SlotLabel        string           `json:"slot_label"`
	Position         int              `json:"position"`
	DisplayName      string           `json:"display_name"`
	WaveformPeaks    []float32        `json:"waveform_peaks"`
	DurationMS       *int             `json:"duration_ms"`
	Lufs             *float64         `json:"lufs"`
	FileSizeBytes    int64            `json:"file_size_bytes"`
	ProcessingStatus ProcessingStatus `json:"processing_status"`
	AccessStatus     AccessStatus     `json:"access_status"`
	AllowDownload    bool             `json:"allow_download"`
	CreatedAt        time.Time        `json:"created_at"`
}

// NewVersionResponse собирает VersionResponse из Version.
func NewVersionResponse(v Version) VersionResponse {
	return VersionResponse{
		ID:               v.ID,
		SlotLabel:        v.SlotLabel,
		Position:         v.Position,
		DisplayName:      v.DisplayName,
		WaveformPeaks:    v.WaveformPeaks,
		DurationMS:       v.DurationMS,
		Lufs:             v.Lufs,
		FileSizeBytes:    v.FileSizeBytes,
		ProcessingStatus: v.ProcessingStatus,
		AccessStatus:     v.AccessStatus,
		AllowDownload:    v.AllowDownload,
		CreatedAt:        v.CreatedAt,
	}
}

// NewVersionResponses собирает ответы для списка версий (пустой список — [],
// а не null).
func NewVersionResponses(versions []Version) []VersionResponse {
	responses := make([]VersionResponse, 0, len(versions))
	for _, v := range versions {
		responses = append(responses, NewVersionResponse(v))
	}
	return responses
}
