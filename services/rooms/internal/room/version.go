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
	VersionNumber int
	DisplayName   string
	// Lufs — интегрированная громкость (ITU-R BS.1770) из события ready;
	// nil, пока нарезки нет или она не удалась.
	Lufs *float64
	// AllowDownload — владелец разрешил скачивать оригинал; по умолчанию
	// оригинал доступен только ему.
	AllowDownload    bool
	S3OriginalKey    string
	S3StreamKey      *string // ключ плейлиста нарезки; nil, пока нарезки нет
	DurationMS       *int
	FileSizeBytes    int64
	ProcessingStatus ProcessingStatus
	AccessStatus     AccessStatus
	CreatedAt        time.Time
}

// maxVersions — физический предел версий в одной комнате.
const maxVersions = 12

// versionLimit — сколько версий доступно пользователю по подписке;
// неположительный лимит означает «без лимита» и упирается в maxVersions.
func versionLimit(sub subscription.Subscription) int {
	if sub.MaxVersions <= 0 || sub.MaxVersions > maxVersions {
		return maxVersions
	}
	return sub.MaxVersions
}

// VersionResponse — версия аудио в ответах API: без ключей S3 — файлы
// отдаются ссылками (stream, download).
type VersionResponse struct {
	ID               string           `json:"id"`
	VersionNumber    int              `json:"version_number"`
	DisplayName      string           `json:"display_name"`
	Lufs             *float64         `json:"lufs"`
	AllowDownload    bool             `json:"allow_download"`
	DurationMS       *int             `json:"duration_ms"`
	FileSizeBytes    int64            `json:"file_size_bytes"`
	ProcessingStatus ProcessingStatus `json:"processing_status"`
	AccessStatus     AccessStatus     `json:"access_status"`
	CreatedAt        time.Time        `json:"created_at"`
}

// NewVersionResponse собирает VersionResponse из Version.
func NewVersionResponse(v Version) VersionResponse {
	return VersionResponse{
		ID:               v.ID,
		VersionNumber:    v.VersionNumber,
		DisplayName:      v.DisplayName,
		Lufs:             v.Lufs,
		AllowDownload:    v.AllowDownload,
		DurationMS:       v.DurationMS,
		FileSizeBytes:    v.FileSizeBytes,
		ProcessingStatus: v.ProcessingStatus,
		AccessStatus:     v.AccessStatus,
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
