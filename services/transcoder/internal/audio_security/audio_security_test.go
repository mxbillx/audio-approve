package audio_security

import (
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
