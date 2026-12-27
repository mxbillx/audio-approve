// Package comment — фича таймкод-комментариев: таблица rooms.audio_comments.
// Гости пишут по ссылке комнаты (guest_name), авторизованные — с author_id из
// access-токена; отметить правку выполненной и удалить — владельцу комнаты.
package comment

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Пределы текста: тело — TEXT (режем сами), имя гостя — VARCHAR(100).
const (
	MaxBodyLen      = 2000
	MaxGuestNameLen = 100
)

// Comment — строка rooms.audio_comments.
type Comment struct {
	ID          string
	RoomID      string
	VersionID   *string
	ParentID    *string // nil — корневой комментарий, не nil — ответ 1-го уровня
	AuthorID    *string // кто написал: пользователь сервиса...
	GuestName   *string // ...или гость по ссылке
	TimestampMS int
	Body        string
	IsResolved  bool
	CreatedAt   time.Time
}

// ErrNotFound — комментария нет в этой комнате (или удалять его этому
// пользователю нельзя — чужое от отсутствующего не отличаем).
var ErrNotFound = errors.New("comment not found")

// NormalizeBody обрезает пробелы по краям и проверяет длину. Переводы строк
// разрешены — комментарий бывает в несколько строк; прочие управляющие
// символы — нет.
func NormalizeBody(raw string) (string, error) {
	return normalizeText(raw, MaxBodyLen, true)
}

// NormalizeGuestName — как название: одна строка, 1..MaxGuestNameLen символов.
func NormalizeGuestName(raw string) (string, error) {
	return normalizeText(raw, MaxGuestNameLen, false)
}

func normalizeText(raw string, max int, multiline bool) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" || utf8.RuneCountInString(s) > max {
		return "", fmt.Errorf("must be 1-%d characters long", max)
	}
	for _, r := range s {
		if unicode.IsControl(r) && !(multiline && r == '\n') {
			return "", errors.New("must not contain control characters")
		}
	}
	return s, nil
}

// Response — комментарий в ответах API.
type Response struct {
	ID          string    `json:"id"`
	VersionID   *string   `json:"version_id"`
	ParentID    *string   `json:"parent_id"`
	AuthorID    *string   `json:"author_id"`
	GuestName   *string   `json:"guest_name"`
	TimestampMS int       `json:"timestamp_ms"`
	Body        string    `json:"body"`
	IsResolved  bool      `json:"is_resolved"`
	CreatedAt   time.Time `json:"created_at"`
}

// NewResponse собирает Response из Comment.
func NewResponse(c Comment) Response {
	return Response{
		ID:          c.ID,
		VersionID:   c.VersionID,
		ParentID:    c.ParentID,
		AuthorID:    c.AuthorID,
		GuestName:   c.GuestName,
		TimestampMS: c.TimestampMS,
		Body:        c.Body,
		IsResolved:  c.IsResolved,
		CreatedAt:   c.CreatedAt,
	}
}
