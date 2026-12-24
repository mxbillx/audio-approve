package storage

import (
	"bytes"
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
	"github.com/mxbillx/audio-approve/services/transcoder/internal/waveform_generator"
)

const (
	// Сегменты, init и файлы волны неизменяемы — кэшируем агрессивно.
	mediaCacheControl = "public, max-age=31536000, immutable"
	// Плейлист может перезаписываться — короткий кэш.
	manifestCacheControl = "public, max-age=60"
	// binaryContentType — MIME-тип файлов волны: плоские байты без заголовка.
	binaryContentType = "application/octet-stream"

	uploadConcurrency = 8
	cleanupTimeout    = 10 * time.Second
)

// Upload выгружает под prefix всё, что получилось из трека: волну
// (l0.bin, l1.bin, l2.bin) и нарезку. Сначала волна, затем параллельно
// медиа-сегменты, в конце — манифест: пока не залиты все чанки, плейлист
// в бакете появляться не должен. При ошибке уже залитые объекты удаляются
// (best-effort): волна с нарезкой уходят в хранилище целиком или никак.
func Upload(ctx context.Context, c *pkgstorage.Client, prefix string, cut *audio_cutter.CutResult, wave *waveform_generator.Waveform) (UploadResult, error) {
	if cut == nil || len(cut.Files) == 0 {
		return UploadResult{}, fmt.Errorf("cut result is empty")
	}
	if wave == nil {
		return UploadResult{}, fmt.Errorf("waveform is missing")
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

	res := UploadResult{Prefix: prefix}
	uploaded := make([]string, 0, len(cut.Files)+3)

	waveBytes, err := putWaveform(ctx, c, prefix, wave, &uploaded)
	if err != nil {
		cleanup(ctx, c, uploaded)
		return UploadResult{}, err
	}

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
	res.TotalBytes = cut.TotalBytes + int64(waveBytes)
	return res, nil
}

// putWaveform заливает три уровня волны — <prefix>/l0.bin, l1.bin, l2.bin —
// и пополняет uploaded их ключами до попытки заливки (см. uploadMedia).
// Волна маленькая (до мегабайта на 30 минут трека) и лежит в памяти:
// заливается по очереди. Возвращает число байт.
func putWaveform(ctx context.Context, c *pkgstorage.Client, prefix string, wave *waveform_generator.Waveform, uploaded *[]string) (int, error) {
	total := 0
	for _, level := range []struct {
		name string
		data []byte
	}{
		{"l0.bin", wave.L0},
		{"l1.bin", wave.L1},
		{"l2.bin", wave.L2},
	} {
		key := objectKey(prefix, level.name)
		*uploaded = append(*uploaded, key)
		if err := putBytes(ctx, c, key, level.data); err != nil {
			return total, err
		}
		total += len(level.data)
	}
	return total, nil
}

// uploadMedia параллельно заливает медиа-файлы с ограничением
// конкурентности. uploaded пополняется ключами объектов до попытки заливки
// — они удаляются при ошибке. Раньше ключ попадал туда только после успеха,
// и объект терялся: S3 мог уже принять файл, когда соседняя заливка падала
// и отменяла общий контекст группы, — клиент получал ошибку, а файл в бакете
// оставался. Отсутствующий объект удалению не мешает.
func uploadMedia(ctx context.Context, c *pkgstorage.Client, prefix string, media []audio_cutter.OutputFile, uploaded *[]string) error {
	var mu sync.Mutex
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(uploadConcurrency)

	for i := range media {
		f := media[i] // копия: замыкание берёт её адрес
		g.Go(func() error {
			key := objectKey(prefix, f.Name)
			mu.Lock()
			*uploaded = append(*uploaded, key)
			mu.Unlock()
			if err := put(ctx, c, key, &f, mediaCacheControl); err != nil {
				return fmt.Errorf("upload %s: %w", f.Name, err)
			}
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

// putBytes заливает массив байт одним объектом с кэшем медиа-файлов.
func putBytes(ctx context.Context, c *pkgstorage.Client, key string, data []byte) error {
	_, err := c.MC.PutObject(ctx, c.Bucket, key, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{
			ContentType:  binaryContentType,
			CacheControl: mediaCacheControl,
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
