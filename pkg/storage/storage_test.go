package storage

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/mxbillx/audio-approve/pkg/config"
)

// fakeS3 отвечает на HEAD бакета («существует») и на PUT ?cors= заданным
// статусом; запрос.location отдаёт регион, остальное — 404.
type fakeS3 struct {
	corsStatus int

	mu       sync.Mutex
	corsPuts int    // сколько раз пришёл PUT ?cors=
	corsBody string // тело последней CORS-конфигурации
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodPut && r.URL.Query().Has("cors"):
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.corsPuts++
		f.corsBody = string(body)
		f.mu.Unlock()
		if f.corsStatus != http.StatusOK {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(f.corsStatus)
			_, _ = io.WriteString(w, `<Error><Code>NotImplemented</Code><Message>cors is not supported here.</Message></Error>`)
			return
		}
		w.WriteHeader(f.corsStatus)
	case r.Method == http.MethodHead:
		w.WriteHeader(http.StatusOK)
	case r.Method == http.MethodGet && r.URL.Query().Has("location"):
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/">ru-central-1</LocationConstraint>`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeS3) cors() (puts int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.corsPuts, f.corsBody
}

// newS3 поднимает fakeS3 и собирает лог пакета в буфер.
func newS3(t *testing.T, corsStatus int) (*fakeS3, *config.S3Config, *bytes.Buffer) {
	t.Helper()
	f := &fakeS3{corsStatus: corsStatus}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)

	var logs bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(prev) })

	return f, &config.S3Config{
		Endpoint:  srv.Listener.Addr().String(),
		AccessKey: "key",
		SecretKey: "secret",
		Bucket:    "bucket-test",
		Region:    "ru-central-1",
	}, &logs
}

// TestNewDevCors: CORS применяется только при автосоздании бакета (локальная
// разработка) и не мешает сервису стартовать, если хранилище его не поддерживает.
func TestNewDevCors(t *testing.T) {
	t.Run("applies cors when bucket is auto-created", func(t *testing.T) {
		s3, cfg, logs := newS3(t, http.StatusOK)
		cfg.AutoCreateBucket = true

		if _, err := New(context.Background(), *cfg); err != nil {
			t.Fatalf("New: %v", err)
		}
		puts, body := s3.cors()
		if puts != 1 {
			t.Fatalf("PUT ?cors= requests = %d, want 1", puts)
		}
		for _, want := range []string{
			"<AllowedOrigin>http://localhost:3000</AllowedOrigin>",
			"<AllowedOrigin>http://127.0.0.1:3000</AllowedOrigin>",
			"<AllowedMethod>GET</AllowedMethod>", "<AllowedMethod>PUT</AllowedMethod>",
			"<AllowedMethod>POST</AllowedMethod>", "<AllowedMethod>HEAD</AllowedMethod>",
			"<AllowedHeader>*</AllowedHeader>", "<ExposeHeader>ETag</ExposeHeader>",
			"<MaxAgeSeconds>3600</MaxAgeSeconds>",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("cors body lacks %s:\n%s", want, body)
			}
		}
		if logs.Len() > 0 {
			t.Errorf("unexpected log: %s", logs)
		}
	})

	t.Run("starts anyway when storage does not support cors", func(t *testing.T) {
		s3, cfg, logs := newS3(t, http.StatusNotImplemented)
		cfg.AutoCreateBucket = true

		if _, err := New(context.Background(), *cfg); err != nil {
			t.Fatalf("New must not fail on unsupported cors, got: %v", err)
		}
		if puts, _ := s3.cors(); puts != 1 {
			t.Fatalf("PUT ?cors= requests = %d, want 1", puts)
		}
		if !strings.Contains(logs.String(), "NotImplemented") || !strings.Contains(logs.String(), cfg.Bucket) {
			t.Errorf("want a warning with the error and bucket %q, got log: %q", cfg.Bucket, logs)
		}
	})

	t.Run("leaves bucket untouched without auto-create", func(t *testing.T) {
		s3, cfg, logs := newS3(t, http.StatusOK)

		if _, err := New(context.Background(), *cfg); err != nil {
			t.Fatalf("New: %v", err)
		}
		if puts, _ := s3.cors(); puts != 0 {
			t.Fatalf("PUT ?cors= requests = %d, want 0: prod bucket is configured outside the code", puts)
		}
		if logs.Len() > 0 {
			t.Errorf("unexpected log: %s", logs)
		}
	})
}
