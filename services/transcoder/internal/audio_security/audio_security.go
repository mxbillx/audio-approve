// Package audio_security проверяет загружаемые аудиофайлы до того, как они
// попадут в обработку: upload JWT, лимит размера, magic bytes, ffprobe,
// разрешённые контейнеры/кодеки и длительность.
package audio_security

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	uploadtoken "github.com/mxbillx/audio-approve/pkg/token/upload_token"
)

// minFileSize — файлы меньше этого размера считаем пустышками.
const minFileSize = 1024 // 1 КБ

// tmpDirPattern — каталог для временных файлов одной загрузки. Создаётся
// и при проверке, и при обработке воркером; удаляется в CleanupDir.
const tmpDirPattern = "audio-approve-upload-*"

// Validator проверяет загрузки по уже проверенным claims upload JWT.
// Создаётся один раз на сервис.
type Validator struct{}

// NewValidator возвращает Validator.
func NewValidator() *Validator {
	return &Validator{}
}

// Inspect проверяет загрузку против claims и возвращает метаданные
// (audio.AudioMeta) и путь к безопасному временному файлу. При любом отказе
// возвращает *ValidationError, временный файл при этом удаляется.
//
// Вызывающий обязан удалить временный каталог:
//
//	meta, src, vErr := v.Inspect(ctx, w, r, claims)
//	if vErr != nil { ... }
//	defer CleanupDir(src)
func (v *Validator) Inspect(ctx context.Context, w http.ResponseWriter, r *http.Request, claims *uploadtoken.UploadClaims) (*audio.AudioMeta, string, *ValidationError) {
	if claims == nil {
		return nil, "", fail(CodeUnauthorized, "upload claims are missing")
	}

	// 3. Заявленный размер проверяем до чтения: присланное Content-Length
	// больше лимита — отказываем, не тратя ни байта на чтение.
	if r.ContentLength > claims.MaxUploadBytes {
		return nil, "", fail(CodeTooLarge, "content length %d exceeds limit %d", r.ContentLength, claims.MaxUploadBytes)
	}

	// 3a. Тело строго в пределах max_bytes. MaxBytesReader (в отличие от
	// io.LimitReader) при переполнении сам рвёт соединение — сервер
	// закрывает его, и клиент не может висеть на сокете. Читаем на один
	// байт больше лимита: переполнение означает отказ до сохранения на диск.
	limited := http.MaxBytesReader(w, r.Body, claims.MaxUploadBytes)
	if claims.MaxUploadBytes < sniffSize {
		return nil, "", fail(CodeTooLarge, "max_upload_bytes=%d in token is below sniff size", claims.MaxUploadBytes)
	}
	buf := make([]byte, sniffSize)
	if _, err := io.ReadFull(limited, buf); err != nil {
		return nil, "", fail(CodeEmpty, "file smaller than %d bytes", sniffSize)
	}

	// 4. Magic bytes: не наш формат — отклоняем, на диск ничего не пишем.
	if !sniff(buf) {
		return nil, "", fail(CodeBadMagic, "unsupported file format (magic bytes mismatch)")
	}

	// 5-6. Дочитываем тело в temp-файл с безопасным (uuid) именем.
	path, err := TempFile()
	if err != nil {
		return nil, "", fail(CodeInternal, "create temp dir: %v", err)
	}
	if err := writeBody(path, limited, buf, claims.MaxUploadBytes, minFileSize); err != nil {
		CleanupDir(path)
		return nil, "", err
	}

	// 7-9. Глубокая инспекция через ffprobe: контейнер, кодеки, длительность.
	res, vErr := probe(ctx, path)
	if vErr != nil {
		CleanupDir(path)
		return nil, "", vErr
	}
	if vErr := validateProbe(res, claims.MaxDurationSec); vErr != nil {
		CleanupDir(path)
		return nil, "", vErr
	}

	return &audio.AudioMeta{
		DurationSec: res.DurationFloat,
		FormatName:  res.Format.FormatName,
		AudioCodecs: audioCodecs(res),
		UserID:      claims.UserID,
		RoomID:      claims.RoomID,
		AudioID:     claims.AudioID,
	}, path, nil
}

// writeBody дописывает остаток тела в файл и проверяет лимиты размера:
// минимум minSize, максимум maxBytes. Превышение ловим по факту: limited-ридер
// обрезан на maxBytes+1, поэтому written == maxBytes+1 означает выход за лимит.
func writeBody(path string, r io.Reader, head []byte, maxBytes, minSize int64) *ValidationError {
	f, err := os.Create(path)
	if err != nil {
		return fail(CodeInternal, "create temp file: %v", err)
	}

	written := int64(len(head))
	n, copyErr := io.Copy(f, r)
	written += n

	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		return fail(CodeInternal, "write temp file: %v", errors.Join(copyErr, closeErr))
	}

	switch {
	case written > maxBytes:
		return fail(CodeTooLarge, "file exceeds max_upload_bytes=%d from token", maxBytes)
	case written < minSize:
		return fail(CodeEmpty, "file is empty or smaller than %d bytes", minSize)
	}
	return nil
}

// audioCodecs собирает кодеки аудиостримов без дублей.
func audioCodecs(res *ffProbeOutput) []string {
	seen := map[string]bool{}
	var codecs []string
	for _, s := range res.Streams {
		if s.CodecType == "audio" && !seen[s.CodecName] {
			seen[s.CodecName] = true
			codecs = append(codecs, s.CodecName)
		}
	}
	return codecs
}

// TempFile создаёт временный каталог для одной загрузки и возвращает путь
// к файлу в нём. Сам файл не создаёт — его пишет вызывающий (тело запроса
// или скачивание из S3). Каталог обязан удалить CleanupDir.
func TempFile() (string, error) {
	dir, err := os.MkdirTemp("", tmpDirPattern)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, uuid.NewString()), nil
}

// CleanupDir удаляет временный каталог, в котором лежит path. Пустой path —
// файл так и не был создан, чистить нечего.
func CleanupDir(path string) {
	if path == "" {
		return
	}
	os.RemoveAll(filepath.Dir(path))
}

// CleanupStale удаляет временные каталоги, оставшиеся от предыдущих
// запусков: сервис мог упасть, не успев вызвать CleanupDir, — как при
// проверке загрузки, так и при обработке воркером.
// Вызывается при старте пула воркеров; каталоги старше maxAge считаются
// мёртвыми — задачи в очереди живут не дольше MaxAge стрима.
func CleanupStale(maxAge time.Duration) {
	dirs, err := filepath.Glob(filepath.Join(os.TempDir(), tmpDirPattern))
	if err != nil {
		log.Printf("cleanup %s: %v", tmpDirPattern, err)
		return
	}
	cutoff := time.Now().Add(-maxAge)
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() || info.ModTime().After(cutoff) {
			continue
		}
		if err := os.RemoveAll(dir); err != nil {
			log.Printf("cleanup %s: %v", dir, err)
			continue
		}
		log.Printf("cleanup: removed stale %s", dir)
	}
}
