// Package storage — работа transcoder с хранилищем: исходники загрузок
// (original.go), выгрузка нарезки и волны (upload.go) и удаление файлов версий
// (remove.go). Общий клиент, подключение и бакет — в pkg/storage; другие
// сервисы (например, rooms с presigned URL) работают поверх того же клиента.
package storage

// UploadResult — итог выгрузки одного аудио.
type UploadResult struct {
	// Prefix — префикс всех объектов аудио (например "audio-stream/<uuid>"),
	// удобен для удаления всего аудио разом.
	Prefix string
	// ManifestKey — ключ плейлиста ("<prefix>/index.m3u8").
	ManifestKey string
	// UploadedFiles — количество залитых объектов.
	UploadedFiles int
	// TotalBytes — подтверждённый размер всех файлов в S3.
	TotalBytes int64
}
