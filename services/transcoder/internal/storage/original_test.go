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

	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
)

// fakeS3 — ровно тот кусок S3, который нужен transcoder-у: put/get/remove
// одного объекта и листинг по префиксу. Для minio-клиента ведёт себя как
// настоящее хранилище.
type fakeS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
	// status отвечает для ключа заданным HTTP-статусом — для проверки,
	// что чужие ошибки S3 не прикидываются «файла нет».
	status map[string]int
}

// ServeHTTP — S3 API в path-style: /<bucket>/<key> — операции с объектом,
// /<bucket>/ с list-type=2 — листинг по префиксу.
func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")

	if r.Method == http.MethodGet && key == "" && r.URL.Query().Get("list-type") == "2" {
		_, _ = w.Write([]byte(f.list(r.URL.Query().Get("prefix"))))
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if code, ok := f.status[key]; ok {
		w.WriteHeader(code)
		return
	}
	switch {
	case r.Method == http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		f.objects[key] = body
		w.Header().Set("ETag", `"etag"`)
	case r.Method == http.MethodHead, r.Method == http.MethodGet:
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
	case r.Method == http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// list отвечает на ListObjectsV2 по префиксу (ключи теста не содержат
// символов, которых нельзя оставлять в XML как есть).
func (f *fakeS3) list(prefix string) string {
	f.mu.Lock()
	defer f.mu.Unlock()

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><ListBucketResult><Name>b</Name><Prefix>`)
	b.WriteString(prefix)
	b.WriteString(`</Prefix><MaxKeys>1000</MaxKeys><IsTruncated>false</IsTruncated>`)
	for k, body := range f.objects {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		b.WriteString(`<Contents><Key>`)
		b.WriteString(k)
		b.WriteString(`</Key><Size>`)
		b.WriteString(strconv.Itoa(len(body)))
		b.WriteString(`</Size><ETag>"e"</ETag><LastModified>2026-01-01T00:00:00.000Z</LastModified></Contents>`)
	}
	b.WriteString(`</ListBucketResult>`)
	return b.String()
}

func (f *fakeS3) object(key string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return string(f.objects[key])
}

func (f *fakeS3) keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	keys := make([]string, 0, len(f.objects))
	for k := range f.objects {
		keys = append(keys, k)
	}
	return keys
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
	return s3, &pkgstorage.Client{MC: mc, Bucket: "bucket-audioapprove"}
}

// putObject кладёт объект в fakeS3 напрямую — так в хранилище оказывается
// файл, который загрузил клиент по presigned URL.
func putObject(t *testing.T, s3 *fakeS3, key, content string) {
	t.Helper()
	s3.mu.Lock()
	defer s3.mu.Unlock()
	s3.objects[key] = []byte(content)
}

func TestDownloadOriginal(t *testing.T) {
	s3, c := newTestStorage(t)
	const content = "audio bytes"
	putObject(t, s3, "audio-original/audio-1.wav", content)

	dst := filepath.Join(t.TempDir(), "dst")
	if err := DownloadOriginal(context.Background(), c, "audio-original/audio-1.wav", dst); err != nil {
		t.Fatalf("DownloadOriginal: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != content {
		t.Errorf("downloaded file = %q, %v; want %q", got, err, content)
	}
}

func TestDownloadOriginalNotFound(t *testing.T) {
	_, c := newTestStorage(t)
	dst := filepath.Join(t.TempDir(), "dst")

	err := DownloadOriginal(context.Background(), c, "audio-original/missing.wav", dst)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("DownloadOriginal error = %v, want ErrNotFound", err)
	}
	if _, statErr := os.Stat(dst); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("partial file left behind: %v", statErr)
	}
}

func TestDownloadOriginalOtherErrorIsNotNotFound(t *testing.T) {
	s3, c := newTestStorage(t)
	s3.status["audio-original/denied.wav"] = http.StatusForbidden

	err := DownloadOriginal(context.Background(), c, "audio-original/denied.wav", filepath.Join(t.TempDir(), "dst"))
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("DownloadOriginal error = %v, want an error other than ErrNotFound", err)
	}
}

func TestRemoveOriginal(t *testing.T) {
	s3, c := newTestStorage(t)
	putObject(t, s3, "audio-original/audio-1.wav", "audio bytes")

	RemoveOriginal(context.Background(), c, "audio-original/audio-1.wav")

	if got := s3.object("audio-original/audio-1.wav"); got != "" {
		t.Errorf("object is still in the bucket: %q", got)
	}
}

// Задача на удаление убирает и оригиналы, и всю нарезку под префиксом;
// отсутствующие файлы — не ошибка, задачу можно повторить.
func TestRemoveFiles(t *testing.T) {
	s3, c := newTestStorage(t)
	for _, key := range []string{
		"audio-original/a-1.wav",
		"audio-stream/a-1/index.m3u8",
		"audio-stream/a-1/init.mp4",
		"audio-stream/a-1/seg_000.m4s",
		"audio-original/a-2.wav", // соседняя версия — её не трогаем
	} {
		putObject(t, s3, key, "x")
	}

	files := []audio.File{
		{S3OriginalKey: "audio-original/a-1.wav", S3StreamPrefix: "audio-stream/a-1"},
		// Файлы этой версии уже удалены — повтор задачи.
		{S3OriginalKey: "audio-original/gone.wav", S3StreamPrefix: "audio-stream/gone"},
	}
	if err := RemoveFiles(context.Background(), c, files); err != nil {
		t.Fatalf("RemoveFiles: %v", err)
	}

	if got := s3.keys(); len(got) != 1 || got[0] != "audio-original/a-2.wav" {
		t.Errorf("objects left = %v, want only audio-original/a-2.wav", got)
	}
}

// Отказ S3 по одному ключу попадает в ошибку, но не мешает удалить остальные.
func TestRemoveFilesCollectsErrors(t *testing.T) {
	s3, c := newTestStorage(t)
	putObject(t, s3, "audio-original/denied.wav", "x")
	putObject(t, s3, "audio-original/ok.wav", "x")
	s3.status["audio-original/denied.wav"] = http.StatusForbidden

	files := []audio.File{
		{S3OriginalKey: "audio-original/denied.wav"},
		{S3OriginalKey: "audio-original/ok.wav"},
	}
	err := RemoveFiles(context.Background(), c, files)
	if err == nil || !strings.Contains(err.Error(), "audio-original/denied.wav") {
		t.Fatalf("RemoveFiles error = %v, want an error naming the denied key", err)
	}
	if got := s3.object("audio-original/ok.wav"); got != "" {
		t.Errorf("audio-original/ok.wav is still in the bucket: removal of the other key must not be skipped")
	}
}
