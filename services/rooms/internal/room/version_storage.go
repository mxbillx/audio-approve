package room

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"

	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
	transcodetoken "github.com/mxbillx/audio-approve/pkg/token/transcode_token"
)

// Файлы версий в S3: оригинал в хранилище кладёт сам клиент по presigned
// PUT URL, забирает файлы по presigned GET URL. Ссылки подписывает клиент с
// адресом хранилища, доступным браузеру (Client.Presign).

const (
	// presignGetTTL — срок жизни подписанной ссылки на файл в S3 (редирект
	// сегмента, скачивание): хватает на прослушивание трека с перемотками,
	// но украденная ссылка не живёт вечно.
	presignGetTTL = time.Hour
)

// errObjectMissing — объекта нет в S3: клиент не загрузил файл по ссылке.
var errObjectMissing = errors.New("object not found in s3")

// presignPutURL подписывает PUT оригинала. Ссылка живёт ровно столько же,
// сколько выданный с ней transcode-токен: позже подтверждать загрузку бессмысленно.
func presignPutURL(ctx context.Context, c *pkgstorage.Client, key string) (string, error) {
	u, err := c.Presign.PresignedPutObject(ctx, c.Bucket, key, transcodetoken.TTL)
	if err != nil {
		return "", fmt.Errorf("presign put %s: %w", key, err)
	}
	return u.String(), nil
}

// presignGetURL подписывает GET объекта. downloadName непусто — браузер
// сохранит файл под этим именем вместо открытия.
func presignGetURL(ctx context.Context, c *pkgstorage.Client, key, downloadName string) (string, error) {
	reqParams := url.Values{}
	if downloadName != "" {
		reqParams.Set("response-content-disposition", mime.FormatMediaType("attachment", map[string]string{"filename": downloadName}))
	}
	u, err := c.Presign.PresignedGetObject(ctx, c.Bucket, key, presignGetTTL, reqParams)
	if err != nil {
		return "", fmt.Errorf("presign get %s: %w", key, err)
	}
	return u.String(), nil
}

// objectSize возвращает фактический размер объекта в S3. Клиент заявляет
// размер при выдаче ссылки, но верить можно только хранилищу: от размера
// зависят и лимит файла, и занятое место.
func objectSize(ctx context.Context, c *pkgstorage.Client, key string) (int64, error) {
	info, err := c.MC.StatObject(ctx, c.Bucket, key, minio.StatObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == minio.NoSuchKey {
			return 0, errObjectMissing
		}
		return 0, fmt.Errorf("s3 stat %s: %w", key, err)
	}
	return info.Size, nil
}

// fileExt достаёт из имени файла расширение с точкой в нижнем регистре
// (".wav") — оно попадает в ключ оригинала. Файл без расширения не принимаем:
// исходник должен скачиваться и читаться в привычном виде.
func fileExt(fileName string) (string, bool) {
	ext := strings.ToLower(path.Ext(strings.TrimSpace(fileName)))
	if len(ext) < 2 || len(ext) > 9 {
		return "", false
	}
	for _, c := range ext[1:] {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return "", false
		}
	}
	return ext, true
}

// downloadName — под каким именем браузер сохранит оригинал: имя версии
// с расширением исходного файла.
func downloadName(v Version) string {
	return v.DisplayName + path.Ext(v.S3OriginalKey)
}

// streamManifest читает плейлист версии из S3 как есть. Адреса файлов нарезки
// в нём относительные, и плейлист отдаётся по stream/<имя плейлиста> — плеер
// разрешает их на stream/{file} (см. VersionHandler.streamFile).
func streamManifest(ctx context.Context, c *pkgstorage.Client, v Version) ([]byte, error) {
	obj, err := c.MC.GetObject(ctx, c.Bucket, *v.S3StreamKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("s3 get %s: %w", *v.S3StreamKey, err)
	}
	defer obj.Close()
	manifest, err := io.ReadAll(obj)
	if err != nil {
		return nil, fmt.Errorf("s3 get %s: %w", *v.S3StreamKey, err)
	}
	return manifest, nil
}

// fileName — имя файла нарезки в плейлисте: буквы, цифры, точка, дефис и
// подчёркивание, без разделителей и не начинающееся с точки. Такое имя не
// может вывести за пределы папки версии, где лежит плейлист.
var fileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
