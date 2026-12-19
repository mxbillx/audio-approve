package audio

import "time"

// События: имена и payload-ы уведомлений о жизненном цикле аудио
// (subject audio.events, стрим AUDIO_EVENTS).

// Имена событий (поле "event" в payload).
const (
	EventAudioProcessing = "audio.processing"
	EventAudioReady      = "audio.ready"
	EventAudioFailed     = "audio.failed"
)

// AudioProcessing — payload события "обработка началась".
type AudioProcessing struct {
	Event     string    `json:"event"`
	RoomID    string    `json:"room_id"`
	AudioID   string    `json:"audio_id"`
	UserID    string    `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

// AudioReady — payload события "аудио готов, лежит в S3".
type AudioReady struct {
	Event       string    `json:"event"`
	RoomID      string    `json:"room_id"`
	AudioID     string    `json:"audio_id"`
	UserID      string    `json:"user_id"`
	ManifestKey string    `json:"manifest_key"`
	DurationSec float64   `json:"duration_sec"`
	Lufs        float64   `json:"lufs"`
	Peaks       []float64 `json:"peaks"`
	Timestamp   time.Time `json:"timestamp"`
}

// AudioFailed — payload события "обработка не удалась".
type AudioFailed struct {
	Event        string    `json:"event"`
	RoomID       string    `json:"room_id"`
	AudioID      string    `json:"audio_id"`
	UserID       string    `json:"user_id"`
	ErrorCode    ErrorCode `json:"error_code"`
	ErrorMessage string    `json:"error_message"`
	Timestamp    time.Time `json:"timestamp"`
}

// ErrorCode — машинно-читаемая причина отказа в событии audio.failed.
// Значения — контракт для консьюмеров: существующие не переименовывать.
type ErrorCode string

// Коды audio.failed. Каждый код называет реальный этап, на котором задача
// сломалась, — по нему сразу видно, чья это проблема.
const (
	// Исходник не получен из S3: объекта нет либо скачать не удалось.
	CodeSourceNotFound       ErrorCode = "source_not_found"
	CodeSourceDownloadFailed ErrorCode = "source_download_failed"
	// Исходник не прошёл проверку (формат, размер, длительность) — деталь в error_message.
	CodeInvalidSource ErrorCode = "invalid_source"
	// Этап обработки.
	CodeLufsCheckFailed ErrorCode = "lufs_check_failed"
	CodePeaksFailed     ErrorCode = "peaks_failed"
	CodeCutFailed       ErrorCode = "cut_failed"
	CodeS3UploadFailed  ErrorCode = "s3_upload_failed"
	// Прочее.
	CodeInternalPanic ErrorCode = "internal_panic"
	CodeMaxDeliveries ErrorCode = "max_deliveries_exceeded"
)
