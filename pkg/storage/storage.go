// Package storage — общий S3-клиент монорепо: подключение к
// S3-совместимому хранилищу (локально SeaweedFS, в проде Object Storage
// Cloud.ru), ожидание бакета, его создание и CORS для локальной разработки.
// Что именно заливать (HLS-нарезка, аватарки, ...) — решает каждый сервис
// в своём internal, используя Client как низкоуровневый транспорт.
package storage

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/cors"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/mxbillx/audio-approve/pkg/config"
)

// Client — клиент S3-совместимого хранилища. Один экземпляр на сервис,
// безопасен для конкурентного использования. Поля экспортированы: сервисы
// вызывают minio напрямую (PutObject/RemoveObject/...) со своим бакетом.
type Client struct {
	MC     *minio.Client
	Bucket string
	// Presign — клиент теми же ключами, но с адресом, доступным браузеру
	// (S3_PUBLIC_ENDPOINT). Им подписываются только URL: подпись привязана
	// к хосту, ссылка на seaweedfs:8333 из браузера недействительна.
	Presign *minio.Client
}

// New создаёт клиента, ждёт доступности S3 и существования бакета, при
// cfg.AutoCreateBucket создаёт его.
func New(ctx context.Context, cfg config.S3Config) (*Client, error) {
	if cfg.Endpoint == "" || cfg.AccessKey == "" || cfg.SecretKey == "" || cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 config is incomplete: endpoint, access key, secret key and bucket are required")
	}

	mc, err := newClient(cfg, cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("create s3 client: %w", err)
	}

	exists, err := waitBucket(ctx, mc, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket %q: %w", cfg.Bucket, err)
	}
	if !exists {
		if !cfg.AutoCreateBucket {
			return nil, fmt.Errorf("bucket %q does not exist", cfg.Bucket)
		}
		if err := mc.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create bucket %q: %w", cfg.Bucket, err)
		}
	}

	// Автосоздание бакета включено только в локальной разработке — по нему
	// и узнаём, что перед нами SeaweedFS, который нужно подготовить для браузера.
	if cfg.AutoCreateBucket {
		ensureDevCors(ctx, mc, cfg.Bucket)
	}

	// Без публичного адреса presigned URL подписывает тот же клиент.
	presign := mc
	if cfg.PublicEndpoint != "" {
		if presign, err = newClient(cfg, cfg.PublicEndpoint); err != nil {
			return nil, fmt.Errorf("create s3 presign client: %w", err)
		}
	}
	return &Client{MC: mc, Bucket: cfg.Bucket, Presign: presign}, nil
}

// devCors — CORS локального бакета: фронт кладёт файлы в S3 напрямую из
// браузера по presigned URL (localhost:3000 → 127.0.0.1:8333), а cross-origin
// запрос браузер не шлёт без этих заголовков. В проде CORS бакета
// настраивается в панели Object Storage, из кода его не трогаем.
var devCors = cors.NewConfig([]cors.Rule{{
	AllowedOrigin: []string{"http://localhost:3000", "http://127.0.0.1:3000"},
	AllowedMethod: []string{"GET", "PUT", "POST", "HEAD"},
	AllowedHeader: []string{"*"},
	ExposeHeader:  []string{"ETag"},
	MaxAgeSeconds: 3600,
}})

// ensureDevCors применяет CORS к бакету локального SeaweedFS. Настройка
// необязательная: не помешает сервису стартовать, если хранилище её не
// поддерживает (NotImplemented) или отказало, — без CORS падают только
// загрузки из браузера, о чём и предупреждаем в лог.
func ensureDevCors(ctx context.Context, mc *minio.Client, bucket string) {
	err := mc.SetBucketCors(ctx, bucket, devCors)
	if err == nil {
		return
	}
	// Строка ошибки minio — только Message; код и статус (NotImplemented, 501)
	// говорят, хранилище не умеет CORS или отказало в правах.
	reason := err.Error()
	if e := minio.ToErrorResponse(err); e.Code != "" {
		reason = fmt.Sprintf("%s (HTTP %d): %s", e.Code, e.StatusCode, e.Message)
	}
	log.Printf("storage: set cors on bucket %q: %s (browser uploads will be blocked by CORS)", bucket, reason)
}

// newClient собирает minio-клиента для адреса хранилища endpoint.
func newClient(cfg config.S3Config, endpoint string) (*minio.Client, error) {
	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Region: cfg.Region,
		Secure: cfg.UseSSL,
		// 30 секунд на каждый HTTP-запрос к S3: не ждём мёртвый сокет
		// до таймаутов уровня сервиса.
		Transport: &timeoutTransport{inner: http.DefaultTransport, timeout: requestTimeout},
	})
}

// waitBucket ждёт доступности S3 и существования бакета: локально
// SeaweedFS может стартовать позже сервиса (depends_on без healthcheck).
func waitBucket(ctx context.Context, mc *minio.Client, bucket string) (bool, error) {
	const attempts = 15
	for i := 0; ; i++ {
		exists, err := mc.BucketExists(ctx, bucket)
		if err == nil {
			return exists, nil
		}
		if i >= attempts-1 {
			return false, err
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
