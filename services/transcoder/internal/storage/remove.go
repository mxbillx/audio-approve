package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/minio/minio-go/v7"

	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
)

// RemoveFiles удаляет из S3 файлы версий: оригиналы — по ключу, нарезку —
// целиком под префиксом. Удаление идемпотентно: отсутствующий объект не ошибка,
// поэтому задачу можно безопасно повторить. Ошибки собираются по всем файлам —
// один неисправимый ключ не должен мешать удалить остальные.
func RemoveFiles(ctx context.Context, c *pkgstorage.Client, files []audio.File) error {
	var errs []error
	for _, f := range files {
		if f.S3OriginalKey != "" {
			if err := c.MC.RemoveObject(ctx, c.Bucket, f.S3OriginalKey, minio.RemoveObjectOptions{}); err != nil {
				errs = append(errs, fmt.Errorf("remove %s: %w", f.S3OriginalKey, err))
			}
		}
		errs = append(errs, removePrefix(ctx, c, f.S3StreamPrefix)...)
	}
	return errors.Join(errs...)
}

// removePrefix удаляет всё, что лежит под prefix. Пустой prefix — нечего.
func removePrefix(ctx context.Context, c *pkgstorage.Client, prefix string) []error {
	if prefix == "" {
		return nil
	}

	var errs []error
	objects := c.MC.ListObjects(ctx, c.Bucket, minio.ListObjectsOptions{
		Prefix:    prefix + "/",
		Recursive: true,
	})
	for obj := range objects {
		if obj.Err != nil {
			errs = append(errs, fmt.Errorf("list %s: %w", prefix, obj.Err))
			continue
		}
		if err := c.MC.RemoveObject(ctx, c.Bucket, obj.Key, minio.RemoveObjectOptions{}); err != nil {
			errs = append(errs, fmt.Errorf("remove %s: %w", obj.Key, err))
		}
	}
	return errs
}
