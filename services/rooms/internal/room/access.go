package room

import (
	"crypto/sha256"
	"fmt"
	"net/http"

	"github.com/mxbillx/audio-approve/pkg/middleware"
	guesttoken "github.com/mxbillx/audio-approve/pkg/token/guest_token"
	"github.com/mxbillx/audio-approve/services/rooms/internal/core/httputil"
)

// GuestTokenTTL — время жизни гостевого токена: столько гость не переспрашивает
// пароль после unlock.
const GuestTokenTTL = guesttoken.TTL

// Access решает, может ли запрос смотреть комнату. Им пользуются все
// публичные эндпоинты комнаты: share (карточка, unlock), version
// (stream/download) и comment.
type Access struct {
	// secret — HMAC-ключ гостевых токенов (JWT_TOKEN); тем же ключом подписаны
	// access-токены, их разбирает middleware.
	secret string
}

// NewAccess создаёт проверку доступа поверх общего ключа JWT_TOKEN.
func NewAccess(secret string) *Access {
	return &Access{secret: secret}
}

// IsOwner сообщает, что запрос пришёл с валидным access-токеном владельца
// комнаты.
func (a *Access) IsOwner(r *http.Request, rm Room) bool {
	claims, ok := middleware.UserFrom(r.Context())
	return ok && claims.Subject == rm.OwnerID
}

// CanView сообщает, что запрос имеет право смотреть комнату: владелец —
// всегда; гость — если комната публичная или у него гостевой токен именно
// этой комнаты, выданный при актуальном пароле (POST unlock). Private гостям
// не открывается вовсе.
func (a *Access) CanView(r *http.Request, rm Room) bool {
	if a.IsOwner(r, rm) {
		return true
	}
	if rm.AccessMode != ModePassword {
		return rm.AccessMode == ModePublic
	}
	raw, ok := middleware.BearerToken(r)
	if !ok {
		return false
	}
	claims, err := guesttoken.Parse(raw, a.secret)
	return err == nil && claims.RoomID == rm.ID && claims.AccessTag == accessTag(rm.PasswordHash)
}

// RequireView как CanView, но при отказе сам отвечает клиенту: гость без
// гостевого токена получает 401 password_required (нужно открыть комнату
// через unlock), все остальные — 403 room_private.
func (a *Access) RequireView(w http.ResponseWriter, r *http.Request, rm Room) bool {
	if a.CanView(r, rm) {
		return true
	}
	if rm.AccessMode == ModePassword {
		httputil.Error(w, http.StatusUnauthorized, "password_required")
	} else {
		httputil.Error(w, http.StatusForbidden, "room_private")
	}
	return false
}

// GuestToken выпускает гостевой токен комнаты — после верного пароля.
func (a *Access) GuestToken(rm Room) (string, error) {
	token, err := guesttoken.Generate(a.secret, rm.ID, accessTag(rm.PasswordHash))
	if err != nil {
		return "", fmt.Errorf("sign guest token for room %s: %w", rm.ID, err)
	}
	return token, nil
}

// accessTag — метка доступа комнаты: отпечаток хеша пароля. Попадает в
// гостевой токен при unlock; когда владелец меняет пароль, метка меняется —
// и все ранее выданные токены перестают действовать.
func accessTag(passwordHash string) string {
	sum := sha256.Sum256([]byte(passwordHash))
	return fmt.Sprintf("%x", sum[:4])
}
