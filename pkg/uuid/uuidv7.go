// Package uuid — единая точка создания id. V7 — time-упорядоченные id
// сущностей (user, слоты аудио в S3), V4 — случайные id для токенов (jti).
package uuid

import guuid "github.com/google/uuid"

// NewV7 — UUIDv7: старшие биты — метка времени, id монотонно растут и
// не фрагментируют индексы Postgres (в PG 18 есть нативный uuidv7()).
func NewV7() string {
	return guuid.Must(guuid.NewV7()).String()
}
