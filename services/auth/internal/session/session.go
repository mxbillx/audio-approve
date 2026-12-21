package session

import (
	"context"
	"fmt"
	"net/http"

	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
	refreshtoken "github.com/mxbillx/audio-approve/pkg/token/refresh_token"
	"github.com/mxbillx/audio-approve/pkg/uuid"
	"github.com/mxbillx/audio-approve/services/auth/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/auth/internal/user"
)

// Service выпускает и разбирает сессии. Им пользуются и другие фичи:
// login заводит сессию после проверки кода.
type Service struct {
	repo *Repository
	// secret — общий HMAC-ключ access и refresh JWT (JWT_TOKEN).
	secret string
}

func NewService(repo *Repository, secret string) *Service {
	return &Service{repo: repo, secret: secret}
}

// Parse проверяет подпись и срок действия refresh-токена. Действующую ли
// сессию он представляет, решает Repository.Take — по jti в Redis.
func (s *Service) Parse(refreshToken string) (*refreshtoken.Claims, error) {
	return refreshtoken.Parse(refreshToken, s.secret)
}

// Issue создаёт новую сессию и отвечает клиенту: refresh-токен уходит в
// HttpOnly-cookie, access-токен — телом {"access_token":"..."}. Пока сессия
// не сохранена в Redis, клиенту не пишется ничего.
func (s *Service) Issue(ctx context.Context, w http.ResponseWriter, u user.User) error {
	// jti — случайный v4: по нему нельзя вычислить момент выпуска сессии.
	jti := uuid.NewV4()
	refresh, err := refreshtoken.Generate(s.secret, u.ID, jti)
	if err != nil {
		return fmt.Errorf("sign refresh token: %w", err)
	}
	access, err := accesstoken.Generate(s.secret, u.ID, u.Role)
	if err != nil {
		return fmt.Errorf("sign access token: %w", err)
	}
	if err := s.repo.Save(ctx, jti, u.ID); err != nil {
		return err
	}

	http.SetCookie(w, refreshCookie(refresh))
	httputil.JSON(w, http.StatusOK, accessTokenBody{AccessToken: access})
	return nil
}

// accessTokenBody — тело ответа verify-code и refresh.
type accessTokenBody struct {
	AccessToken string `json:"access_token"`
}

// cookieName — HttpOnly-cookie с refresh-токеном.
const cookieName = "refresh_token"

// cookiePath — Path refresh-cookie: префикс группы из main (/api) плюс /auth,
// адреса refresh и logout (маршруты фичи session). Cookie уходит только на
// маршруты под /api/auth — это сервис auth; на rooms она не отправляется.
const cookiePath = "/api/auth"

// refreshCookie — cookie на срок жизни refresh-токена. Secure — только по HTTPS,
// SameSite=Lax — не уходит с запросами чужих сайтов (защита от CSRF).
func refreshCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     cookiePath,
		MaxAge:   int(refreshtoken.RefreshTTL.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

// clearedCookie — та же cookie с нулевым сроком: браузер удаляет её.
func clearedCookie() *http.Cookie {
	c := refreshCookie("")
	c.MaxAge = -1
	return c
}
