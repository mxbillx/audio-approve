// Package user — фича пользователей: таблица auth.users и эндпоинт
// GET /api/v1/auth/me. Репозиторий здесь же используют другие фичи: login создаёт
// пользователя при первом входе, session проверяет его при refresh,
// admin блокирует.
package user

import (
	"errors"
	"net/mail"
	"strings"

	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
)

// User — строка auth.users.
type User struct {
	ID        string
	Email     string
	Role      accesstoken.Role
	IsBlocked bool
}

// ErrNotFound — пользователя с таким id или email нет.
var ErrNotFound = errors.New("user not found")

// MaxEmailLen — предел email (VARCHAR(255) в auth.users).
const MaxEmailLen = 255

// NormalizeEmail приводит адрес к каноническому виду: без пробелов по краям
// и в нижнем регистре. Иначе UNIQUE по email различал бы «Foo@x.ru» и
// «foo@x.ru» как двух пользователей, хотя почта у них одна. Принимает только
// голый адрес — без имени отправителя и списков.
func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > MaxEmailLen {
		return "", errors.New("invalid email")
	}
	return email, nil
}
