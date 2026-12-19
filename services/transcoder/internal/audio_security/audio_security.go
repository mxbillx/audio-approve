// Package audio_security проверяет исходник аудио до того, как он попадёт
// в обработку: размер, magic bytes, ffprobe, разрешённые контейнеры/кодеки и
// длительность. Проверяет воркер: файл в S3 кладёт клиент по presigned URL,
// поэтому доверять ему нельзя.
package audio_security

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// minFileSize — файлы меньше этого размера считаем пустышками. Больше
// sniffSize, поэтому «голова» для проверки magic bytes есть у любого файла,
// прошедшего проверку размера.
const minFileSize = 1024 // 1 КБ

// tmpDirPattern — каталог для временных файлов одной задачи: воркер скачивает
// в него исходник из S3. Создаётся в TempFile и удаляется в CleanupDir.
const tmpDirPattern = "audio-approve-upload-*"

// Validator проверяет исходники по лимитам из задачи. Создаётся один раз
// на сервис.
type Validator struct{}

// NewValidator возвращает Validator.
func NewValidator() *Validator {
	return &Validator{}
}

// Meta — проверенная метаинформация об исходнике.
type Meta struct {
	// DurationSec — длительность аудио в секундах (с дробной частью).
	DurationSec float64
	// FormatName — контейнер по версии ffprobe (например "mp3", "mov,mp4,m4a").
	FormatName string
	// AudioCodecs — кодеки всех аудиостримов (например ["flac"]).
	AudioCodecs []string
	// SizeBytes — фактический размер файла.
	SizeBytes int64
}

// Inspect проверяет файл path против лимитов задачи: maxUploadBytes — предел
// размера, maxDurationSec — предел длительности. Возвращает метаданные файла
// или *ValidationError (код — для события audio.failed, Detail — в лог).
func (v *Validator) Inspect(ctx context.Context, path string, maxUploadBytes int64, maxDurationSec float64) (*Meta, *ValidationError) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fail(CodeInternal, "stat source: %v", err)
	}
	switch {
	case info.Size() > maxUploadBytes:
		return nil, fail(CodeTooLarge, "file size %d exceeds limit %d", info.Size(), maxUploadBytes)
	case info.Size() < minFileSize:
		return nil, fail(CodeEmpty, "file is empty or smaller than %d bytes", minFileSize)
	}

	// Magic bytes: не наш формат — отклоняем, ffprobe даже не запускаем.
	head, err := readFileHead(path, sniffSize)
	if err != nil {
		return nil, fail(CodeInternal, "read source: %v", err)
	}
	if !sniff(head) {
		return nil, fail(CodeBadMagic, "unsupported file format (magic bytes mismatch)")
	}

	// Глубокая инспекция через ffprobe: контейнер, кодеки, длительность.
	res, vErr := probe(ctx, path)
	if vErr != nil {
		return nil, vErr
	}
	if vErr := validateProbe(res, maxDurationSec); vErr != nil {
		return nil, vErr
	}

	return &Meta{
		DurationSec: res.DurationFloat,
		FormatName:  res.Format.FormatName,
		AudioCodecs: audioCodecs(res),
		SizeBytes:   info.Size(),
	}, nil
}

// readFileHead читает первые n байт файла.
func readFileHead(path string, n int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	head := make([]byte, n)
	if _, err := io.ReadFull(f, head); err != nil {
		return nil, err
	}
	return head, nil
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

// TempFile создаёт временный каталог для одной задачи и возвращает путь
// к файлу в нём. Сам файл не создаёт — его пишет воркер, скачивая исходник
// из S3. Каталог обязан удалить CleanupDir.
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
// запусков: воркер мог упасть, не успев вызвать CleanupDir.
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
