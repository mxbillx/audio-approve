package storage

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
)

// fakeS3 — ровно тот кусок S3, который нужен для put/get/remove одного
// объекта: для minio-клиента ведёт себя как настоящее хранилище.
type fakeS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
	// status отвечает для ключа заданным HTTP-статусом — для проверки,
	// что чужие ошибки S3 не прикидываются «файла нет».
	status map[string]int
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// path-style: /<bucket>/<key>
	_, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")

	f.mu.Lock()
	defer f.mu.Unlock()

	if code, ok := f.status[key]; ok {
		w.WriteHeader(code)
		return
	}
	switch r.Method {
	case http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		f.objects[key] = body
		w.Header().Set("ETag", `"etag"`)
	case http.MethodHead, http.MethodGet:
		body, ok := f.objects[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("ETag", `"etag"`)
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		if r.Method == http.MethodGet {
			_, _ = w.Write(body)
		}
	case http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (f *fakeS3) object(key string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return string(f.objects[key])
}

// newTestStorage поднимает fakeS3 и настоящий minio-клиент на него.
func newTestStorage(t *testing.T) (*fakeS3, *pkgstorage.Client) {
	t.Helper()
	s3 := &fakeS3{objects: map[string][]byte{}, status: map[string]int{}}
	srv := httptest.NewTLSServer(s3)
	t.Cleanup(srv.Close)

	mc, err := minio.New(srv.Listener.Addr().String(), &minio.Options{
		Creds:        credentials.NewStaticV4("key", "secret", ""),
		Region:       "ru-central-1",
		Secure:       true,
		BucketLookup: minio.BucketLookupPath,
		Transport:    srv.Client().Transport,
	})
	if err != nil {
		t.Fatalf("minio.New: %v", err)
	}
	return s3, &pkgstorage.Client{MC: mc, Bucket: "bucket-wavesync"}
}

func TestRawRoundTrip(t *testing.T) {
	s3, c := newTestStorage(t)
	const content = "audio bytes"
	src := filepath.Join(t.TempDir(), "src")
	if err := os.WriteFile(src, []byte(content), 0o600); err != nil {
		t.Fatalf("write src: %v", err)
	}

	if err := UploadRaw(context.Background(), c, "audio-1", src); err != nil {
		t.Fatalf("UploadRaw: %v", err)
	}
	if got := s3.object("raw/audio-1"); got != content {
		t.Errorf("uploaded object = %q, want %q", got, content)
	}

	dst := filepath.Join(t.TempDir(), "dst")
	if err := DownloadRaw(context.Background(), c, "audio-1", dst); err != nil {
		t.Fatalf("DownloadRaw: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != content {
		t.Errorf("downloaded file = %q, %v; want %q", got, err, content)
	}
}

func TestDownloadRawNotFound(t *testing.T) {
	_, c := newTestStorage(t)
	dst := filepath.Join(t.TempDir(), "dst")

	err := DownloadRaw(context.Background(), c, "missing", dst)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("DownloadRaw error = %v, want ErrNotFound", err)
	}
	if _, statErr := os.Stat(dst); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("partial file left behind: %v", statErr)
	}
}

func TestDownloadRawOtherErrorIsNotNotFound(t *testing.T) {
	s3, c := newTestStorage(t)
	s3.status["raw/denied"] = http.StatusForbidden

	err := DownloadRaw(context.Background(), c, "denied", filepath.Join(t.TempDir(), "dst"))
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("DownloadRaw error = %v, want an error other than ErrNotFound", err)
	}
}

func TestRemoveRaw(t *testing.T) {
	s3, c := newTestStorage(t)
	src := filepath.Join(t.TempDir(), "src")
	if err := os.WriteFile(src, []byte("audio bytes"), 0o600); err != nil {
		t.Fatalf("write src: %v", err)
	}
	if err := UploadRaw(context.Background(), c, "audio-1", src); err != nil {
		t.Fatalf("UploadRaw: %v", err)
	}

	RemoveRaw(context.Background(), c, "audio-1")

	if got := s3.object("raw/audio-1"); got != "" {
		t.Errorf("object is still in the bucket: %q", got)
	}
}
