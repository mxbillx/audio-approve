package audio

// Раскладка файлов одной версии аудио в бакете — общий контракт rooms
// (собирает ключи в задачу) и transcoder (читает их из задачи).
const (
	originalPrefix = "audio-original"
	streamPrefix   = "audio-stream"
)

// OriginalKey — ключ оригинала: audio-original/<audio_id><ext>, где ext —
// расширение с точкой (".wav"), как в имени файла клиента.
func OriginalKey(audioID, ext string) string {
	return originalPrefix + "/" + audioID + ext
}

// StreamPrefix — префикс нарезки HLS: audio-stream/<audio_id>
// (внутри index.m3u8, init.mp4 и сегменты .m4s).
func StreamPrefix(audioID string) string {
	return streamPrefix + "/" + audioID
}

// TranscodeJob — задача на нарезку (subject audio.jobs.transcode). Сам файл
// не передаётся: воркер берёт исходник из S3 по ключу и сам проверяет его —
// в хранилище файл положил клиент по presigned URL, поэтому здесь только
// идентификаторы и пределы из проверенного rooms-ом transcode-токена.
type TranscodeJob struct {
	JobID   string `json:"job_id"`
	UserID  string `json:"user_id"`
	RoomID  string `json:"room_id"`
	AudioID string `json:"audio_id"`
	// S3OriginalKey — что нарезать: audio-original/<audio_id><ext>.
	S3OriginalKey string `json:"s3_original_key"`
	// S3StreamPrefix — куда сложить нарезку: audio-stream/<audio_id>.
	S3StreamPrefix string `json:"s3_stream_prefix"`
	// MaxUploadBytes и MaxDurationSec — пределы файла: воркер отвергает
	// исходник, который их превышает (длительность — через ffprobe).
	MaxUploadBytes int64   `json:"max_upload_bytes"`
	MaxDurationSec float64 `json:"max_duration_sec"`
}

// FileDeleteJob — задача удалить из S3 файлы версий (subject
// audio.jobs.file.delete): комнату удалили целиком, удалили версию или
// загрузку отвергли.
type FileDeleteJob struct {
	JobID  string `json:"job_id"`
	UserID string `json:"user_id"`
	RoomID string `json:"room_id"`
	Files  []File `json:"files"`
}

// File — файлы одной версии аудио в S3: оригинал и префикс нарезки.
type File struct {
	S3OriginalKey  string `json:"s3_original_key"`
	S3StreamPrefix string `json:"s3_stream_prefix"`
}
