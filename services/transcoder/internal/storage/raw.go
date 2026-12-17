package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/minio/minio-go/v7"

	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
)

// ErrNotFound — исходника нет в S3. Причина окончательная: повторять задачу
// бессмысленно, файл придётся загрузить заново.
var ErrNotFound = errors.New("raw audio not found in s3")

// rawPrefix — префикс исходников загрузок в бакете; результаты нарезки
// лежат рядом, под audios/.
const rawPrefix = "raw"

func rawKey(audioID string) string {
	return rawPrefix + "/" + audioID
}

// UploadRaw заливает проверенный исходник в S3. С этого момента задача
// переживает любой рестарт: воркер берёт файл из хранилища, а не из /tmp.
func UploadRaw(ctx context.Context, c *pkgstorage.Client, audioID, path string) error {
	key := rawKey(audioID)
	if _, err := c.MC.FPutObject(ctx, c.Bucket, key, path, minio.PutObjectOptions{}); err != nil {
		return fmt.Errorf("s3 put %s: %w", key, err)
	}
	return nil
}

// DownloadRaw скачивает исходник в dst. Если объекта нет, ошибка
// удовлетворяет errors.Is(err, ErrNotFound); недокачанный файл не остаётся.
func DownloadRaw(ctx context.Context, c *pkgstorage.Client, audioID, dst string) error {
	key := rawKey(audioID)
	err := c.MC.FGetObject(ctx, c.Bucket, key, dst, minio.GetObjectOptions{})
	switch {
	case err == nil:
		return nil
	case minio.ToErrorResponse(err).Code == minio.NoSuchKey:
		return fmt.Errorf("%w: %s", ErrNotFound, key)
	default:
		return fmt.Errorf("s3 get %s: %w", key, err)
	}
}

// RemoveRaw удаляет исходник из S3 (best-effort) — для задачи, которая
// не попала в очередь.
func RemoveRaw(ctx context.Context, c *pkgstorage.Client, audioID string) {
	cleanup(ctx, c, []string{rawKey(audioID)})
}
