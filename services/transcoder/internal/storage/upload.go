package storage

import (
	"context"
	"fmt"
	"os"
	"path"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"golang.org/x/sync/errgroup"

	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_cutter"
)

const (
	// Сегменты и init неизменяемы — кэшируем агрессивно.
	mediaCacheControl = "public, max-age=31536000, immutable"
	// Плейлист может перезаписываться — короткий кэш.
	manifestCacheControl = "public, max-age=60"

	uploadConcurrency = 8
	cleanupTimeout    = 10 * time.Second
)

// UploadHLS выгружает все файлы нарезки под prefix и возвращает
// результат. Сначала параллельно заливаются медиа-сегменты, затем —
// манифест: пока не залиты все чанки, плейлист в бакете появляться
// не должен. При ошибке уже залитые объекты удаляются (best-effort).
func UploadHLS(ctx context.Context, c *pkgstorage.Client, prefix string, cut *audio_cutter.CutResult) (UploadResult, error) {
	if cut == nil || len(cut.Files) == 0 {
		return UploadResult{}, fmt.Errorf("cut result is empty")
	}
	if prefix == "" {
		return UploadResult{}, fmt.Errorf("prefix is empty")
	}

	var manifest *audio_cutter.OutputFile
	var media []audio_cutter.OutputFile
	for _, f := range cut.Files {
		if f.IsManifest {
			manifest = &f
		} else {
			media = append(media, f)
		}
	}
	if manifest == nil {
		return UploadResult{}, fmt.Errorf("manifest %q is missing in cut result", cut.ManifestName)
	}

	res := UploadResult{Prefix: prefix, TotalBytes: 0}
	uploaded := make([]string, 0, len(cut.Files))

	if err := uploadMedia(ctx, c, prefix, media, &uploaded); err != nil {
		cleanup(ctx, c, uploaded)
		return UploadResult{}, err
	}

	mKey := objectKey(prefix, manifest.Name)
	if err := put(ctx, c, mKey, manifest, manifestCacheControl); err != nil {
		cleanup(ctx, c, append(uploaded, mKey))
		return UploadResult{}, fmt.Errorf("upload manifest: %w", err)
	}
	uploaded = append(uploaded, mKey)

	res.ManifestKey = mKey
	res.UploadedFiles = len(uploaded)
	res.TotalBytes = cut.TotalBytes
	return res, nil
}

// uploadMedia параллельно заливает медиа-файлы с ограничением
// конкурентности. uploaded пополняется ключами успешно залитых
// объектов — они удаляются при ошибке.
func uploadMedia(ctx context.Context, c *pkgstorage.Client, prefix string, media []audio_cutter.OutputFile, uploaded *[]string) error {
	var mu sync.Mutex
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(uploadConcurrency)

	for i := range media {
		f := media[i] // копия: замыкание берёт её адрес
		g.Go(func() error {
			key := objectKey(prefix, f.Name)
			if err := put(ctx, c, key, &f, mediaCacheControl); err != nil {
				return fmt.Errorf("upload %s: %w", f.Name, err)
			}
			mu.Lock()
			*uploaded = append(*uploaded, key)
			mu.Unlock()
			return nil
		})
	}
	return g.Wait()
}

// put заливает один файл с заданным CacheControl.
func put(ctx context.Context, c *pkgstorage.Client, key string, f *audio_cutter.OutputFile, cacheControl string) error {
	file, err := os.Open(f.FullPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", f.FullPath, err)
	}
	defer file.Close()

	_, err = c.MC.PutObject(ctx, c.Bucket, key, file, f.SizeBytes,
		minio.PutObjectOptions{
			ContentType:  f.ContentType,
			CacheControl: cacheControl,
		})
	if err != nil {
		return fmt.Errorf("s3 put %s: %w", key, err)
	}
	return nil
}

// cleanup удаляет перечисленные объекты (best-effort, с коротким
// отдельным таймаутом). Отменённый родительский контекст игнорируется:
// очистка нужна именно после ошибки/отмены.
func cleanup(ctx context.Context, c *pkgstorage.Client, keys []string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()

	for _, key := range keys {
		// best-effort: неудача не блокирует повторную загрузку
		_ = c.MC.RemoveObject(ctx, c.Bucket, key, minio.RemoveObjectOptions{})
	}
}

// objectKey собирает ключ объекта из префикса и имени файла.
func objectKey(prefix, name string) string {
	return path.Join(prefix, name)
}
