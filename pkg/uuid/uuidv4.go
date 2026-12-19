package uuid

import guuid "github.com/google/uuid"

// NewV4 — UUIDv4: 122 случайных бита, время создания по нему не определить.
// Поэтому для jti токенов — только v4: v7 выдал бы момент выпуска токена.
func NewV4() string {
	return guuid.NewString()
}
