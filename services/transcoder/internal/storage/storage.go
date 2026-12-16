// Package storage выгружает результаты нарезки (audio_cutter.CutResult)
// в S3: transcoder-специфичная часть работы с хранилищем. Общий клиент,
// подключение и бакет — в pkg/storage; другие сервисы (например, загрузка
// аватарок) сделают свой аплоад поверх того же клиента.
package storage

// UploadResult — итог выгрузки одного аудио.
type UploadResult struct {
	// Prefix — префикс всех объектов аудио ("audios/<uuid>"),
	// удобен для удаления всего аудио разом.
	Prefix string
	// ManifestKey — ключ плейлиста ("audios/<uuid>/index.m3u8").
	ManifestKey string
	// UploadedFiles — количество залитых объектов.
	UploadedFiles int
	// TotalBytes — подтверждённый размер всех файлов в S3.
	TotalBytes int64
}
