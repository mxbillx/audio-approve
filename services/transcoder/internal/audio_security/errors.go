package audio_security

import "fmt"

// ErrorCode — машинно-читаемая причина отказа: уходит кодом в событие
// audio.failed.
type ErrorCode string

const (
	CodeTooLarge    ErrorCode = "too_large"    // размер превысил max_upload_bytes из задачи
	CodeEmpty       ErrorCode = "empty_file"   // файл пустой или меньше 1 КБ
	CodeBadMagic    ErrorCode = "bad_format"   // первые байты не похожи на аудио
	CodePlaylist    ErrorCode = "playlist"     // плейлист/SSRF-формат под видом аудио
	CodeNotAllowed  ErrorCode = "bad_format"   // контейнер или кодек вне разрешённых
	CodeNoAudio     ErrorCode = "no_audio"     // аудиостримов нет (видео, обложка без звука)
	CodeProbeFailed ErrorCode = "probe_failed" // ffprobe не смог разобрать файл
	CodeTooLong     ErrorCode = "too_long"     // длительность больше лимита
	CodeInternal    ErrorCode = "internal"     // проблема на нашей стороне (диск, ffprobe и т.п.)
)

// ValidationError — типизированная ошибка проверки файла.
// Code идёт в событие, Detail — в лог.
type ValidationError struct {
	Code   ErrorCode
	Detail string
}

func (e *ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Detail) }

func fail(code ErrorCode, format string, args ...any) *ValidationError {
	return &ValidationError{Code: code, Detail: fmt.Sprintf(format, args...)}
}
