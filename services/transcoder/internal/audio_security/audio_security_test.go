package audio_security

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTempFileCleanup(t *testing.T) {
	path, err := TempFile()
	if err != nil {
		t.Fatalf("TempFile: %v", err)
	}
	dir := filepath.Dir(path)
	if !strings.HasPrefix(filepath.Base(dir), "audio-approve-upload-") {
		t.Fatalf("temp dir = %q, want pattern audio-approve-upload-*", dir)
	}

	CleanupDir(path)
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("temp dir %q still exists after CleanupDir", dir)
	}
}

// Пустой path — файла так и не было; CleanupDir не должен тронуть родителя
// пустого пути (текущий каталог). Поэтому его роль играет временный каталог.
func TestCleanupDirEmptyPathIsNoop(t *testing.T) {
	t.Chdir(t.TempDir())

	CleanupDir("")

	if _, err := os.Stat("."); err != nil {
		t.Fatalf("current dir is gone: %v", err)
	}
}

// Inspect до ffprobe отсекает пустые, слишком большие и «не аудио» файлы.
func TestInspectRejectsWithoutProbe(t *testing.T) {
	v := NewValidator()
	write := func(content []byte) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "src")
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatalf("write source: %v", err)
		}
		return path
	}

	tests := []struct {
		name    string
		path    func() string
		maxSize int64
		want    ErrorCode
	}{
		{"пустой файл", func() string { return write(bytes.Repeat([]byte("x"), 100)) }, 1 << 20, CodeEmpty},
		{"больше предела из задачи", func() string { return write(bytes.Repeat([]byte("x"), 2048)) }, 1024, CodeTooLarge},
		{"не похож на аудио", func() string { return write(bytes.Repeat([]byte("zzzz"), 2048)) }, 1 << 20, CodeBadMagic},
		{"файла нет на диске", func() string { return filepath.Join(t.TempDir(), "missing") }, 1 << 20, CodeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, vErr := v.Inspect(context.Background(), tt.path(), tt.maxSize, 300)
			if vErr == nil || vErr.Code != tt.want {
				t.Errorf("Inspect() = %v, want code %s", vErr, tt.want)
			}
		})
	}
}

// Файл с правильными magic bytes, но без настоящего аудио: проходит размер
// и sniff и упирается в ffprobe. То же происходит с любым файлом, если
// ffprobe недоступен — поэтому проверка контейнера, кодеков и длительности
// остаётся живому прогону.
func TestInspectGarbageWithAudioMagicFailsProbe(t *testing.T) {
	garbage := append([]byte("RIFF\x10\x00\x00\x00WAVE"), bytes.Repeat([]byte{0}, 2000)...)
	path := filepath.Join(t.TempDir(), "src")
	if err := os.WriteFile(path, garbage, 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}

	if _, vErr := NewValidator().Inspect(context.Background(), path, 1<<20, 300); vErr == nil || vErr.Code != CodeProbeFailed {
		t.Errorf("Inspect() = %v, want code %s", vErr, CodeProbeFailed)
	}
}
