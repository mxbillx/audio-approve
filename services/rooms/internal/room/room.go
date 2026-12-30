// Package room — фича комнат и их версий аудио: таблицы rooms.rooms и
// rooms.audio_versions. Эндпоинты владельца (комнаты, загрузка, слоты) и
// публичные stream/download. Репозитории и проверку доступа здесь же
// используют другие фичи: share открывает комнату по ссылке, comment
// вешает комментарии на версию.
package room

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/mxbillx/audio-approve/services/rooms/internal/subscription"
)

// AccessMode — кто может открыть комнату по ссылке.
type AccessMode string

const (
	ModePublic   AccessMode = "public"   // любой, у кого есть ссылка
	ModePassword AccessMode = "password" // ссылка + пароль (гостевой токен из unlock)
	ModePrivate  AccessMode = "private"  // только владелец
)

// ValidAccessMode сообщает, что режим доступа нам известен.
func ValidAccessMode(mode AccessMode) bool {
	return mode == ModePublic || mode == ModePassword || mode == ModePrivate
}

// Theme — оформление комнаты: палитра, в которой комната открывается по ссылке.
type Theme string

const (
	ThemeLight    Theme = "light"
	ThemeWarm     Theme = "warm"
	ThemeSilver   Theme = "silver"
	ThemeOlive    Theme = "olive"
	ThemeDark     Theme = "dark"
	ThemeMidnight Theme = "midnight"
	ThemeNoir     Theme = "noir"
	ThemeCrimson  Theme = "crimson"
)

// DefaultTheme — оформление новой комнаты, если в запросе его нет.
const DefaultTheme = ThemeLight

// ValidTheme сообщает, что оформление нам известно.
func ValidTheme(theme Theme) bool {
	switch theme {
	case ThemeLight, ThemeWarm, ThemeSilver, ThemeOlive, ThemeDark, ThemeMidnight, ThemeNoir, ThemeCrimson:
		return true
	}
	return false
}

// AccessStatus — доступна ли комната (версия) владельцу.
type AccessStatus string

const (
	StatusActive AccessStatus = "active"
	StatusFrozen AccessStatus = "frozen" // не влезла в лимиты тарифа
)

var (
	// ErrNotFound — комнаты (версии) нет, она удалена или принадлежит другому владельцу.
	ErrNotFound = errors.New("room not found")
	// ErrNotFoundVersion — то же для версии аудио.
	ErrNotFoundVersion = errors.New("audio version not found")
	// ErrFrozen — заморожено: не влезло в лимиты тарифа после ухода на Free.
	ErrFrozen = errors.New("room is frozen")
	// ErrLimitReached — исчерпан лимит активных комнат тарифа.
	ErrLimitReached = errors.New("room limit reached")
)

// MaxTitleLen — предел названия комнаты (VARCHAR(255)).
const MaxTitleLen = 255

// Room — строка rooms.rooms.
type Room struct {
	ID           string
	OwnerID      string
	Title        string
	ShareSlug    string
	PlanTier     subscription.Tier
	AccessMode   AccessMode
	PasswordHash string // bcrypt; наружу не отдаётся
	AccessStatus AccessStatus
	Theme        Theme
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NormalizeTitle обрезает пробелы по краям; название обязательно и не длиннее MaxTitleLen.
func NormalizeTitle(raw string) (string, error) {
	return NormalizeName(raw, MaxTitleLen)
}

// NormalizeName — общее правило для названий (комната, версия, гость): без
// пробелов по краям, непустое, не длиннее max символов и без управляющих
// символов — название попадает и в заголовок скачивания файла.
func NormalizeName(raw string, max int) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" || utf8.RuneCountInString(s) > max {
		return "", fmt.Errorf("must be 1-%d characters long", max)
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return "", errors.New("must not contain control characters")
		}
	}
	return s, nil
}

// Пределы пароля комнаты. Верхний — 72 байта: bcrypt смотрит только на них,
// более длинный пароль молча обрезался бы.
const (
	MinPasswordLen = 4
	MaxPasswordLen = 72
)

// ValidPassword сообщает, что пароль подходит под пределы (длина — в байтах).
func ValidPassword(password string) bool {
	n := len(password)
	return n >= MinPasswordLen && n <= MaxPasswordLen
}

// HashPassword хеширует пароль комнаты (bcrypt с солью).
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// CheckPassword сообщает, что пароль подходит к хешу комнаты.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// newSlug — идентификатор публичной ссылки на комнату: 16 байт из crypto/rand
// в base64url (22 символа). Ссылку нельзя подобрать — она открывает комнату.
func newSlug() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate share slug: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Response — комната в ответах API: без пароля.
type Response struct {
	ID           string            `json:"id"`
	Title        string            `json:"title"`
	ShareSlug    string            `json:"share_slug"`
	PlanTier     subscription.Tier `json:"plan_tier"`
	AccessMode   AccessMode        `json:"access_mode"`
	AccessStatus AccessStatus      `json:"access_status"`
	Theme        Theme             `json:"theme"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// NewResponse собирает Response из Room.
func NewResponse(rm Room) Response {
	return Response{
		ID:           rm.ID,
		Title:        rm.Title,
		ShareSlug:    rm.ShareSlug,
		PlanTier:     rm.PlanTier,
		AccessMode:   rm.AccessMode,
		AccessStatus: rm.AccessStatus,
		Theme:        rm.Theme,
		CreatedAt:    rm.CreatedAt,
		UpdatedAt:    rm.UpdatedAt,
	}
}
