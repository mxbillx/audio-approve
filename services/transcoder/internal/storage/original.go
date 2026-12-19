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
var ErrNotFound = errors.New("source object not found in s3")

// DownloadOriginal скачивает исходник по ключу из задачи в dst. Если объекта
// нет, ошибка удовлетворяет errors.Is(err, ErrNotFound); недокачанный файл
// не остаётся.
func DownloadOriginal(ctx context.Context, c *pkgstorage.Client, key, dst string) error {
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

// RemoveOriginal удаляет исходник из S3 (best-effort) — файл не прошёл
// проверку и больше никому не нужен.
func RemoveOriginal(ctx context.Context, c *pkgstorage.Client, key string) {
	cleanup(ctx, c, []string{key})
}
