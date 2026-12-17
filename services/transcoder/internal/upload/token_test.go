package upload

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	uploadtoken "github.com/mxbillx/audio-approve/pkg/token/upload_token"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_security"
)

type fakeTokenBanner struct {
	consumed map[string]time.Duration
	err      error
}

func (f *fakeTokenBanner) Consume(_ context.Context, tokenID string, ttl time.Duration) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	if f.consumed == nil {
		f.consumed = map[string]time.Duration{}
	}
	if _, exists := f.consumed[tokenID]; exists {
		return false, nil
	}
	f.consumed[tokenID] = ttl
	return true, nil
}

func TestTokenBanTTL(t *testing.T) {
	t.Run("использует оставшееся время до exp", func(t *testing.T) {
		if got := tokenBanTTL(&uploadtoken.UploadClaims{}); got != uploadtoken.DefaultTTL {
			t.Errorf("tokenBanTTL(nil exp) = %v, want %v", got, uploadtoken.DefaultTTL)
		}

		exp := time.Now().Add(5 * time.Minute)
		claims := &uploadtoken.UploadClaims{}
		claims.ExpiresAt = jwt.NewNumericDate(exp)
		got := tokenBanTTL(claims)
		if got <= 4*time.Minute || got > 5*time.Minute {
			t.Errorf("tokenBanTTL(future exp) = %v, want ~5m", got)
		}
	})

	t.Run("при истёкшем exp возвращает DefaultTTL а не 0", func(t *testing.T) {
		claims := &uploadtoken.UploadClaims{}
		claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Second))
		if got := tokenBanTTL(claims); got != uploadtoken.DefaultTTL {
			t.Errorf("tokenBanTTL(past exp) = %v, want %v", got, uploadtoken.DefaultTTL)
		}
	})
}

func TestGenerateUploadTokenUsesDefaultTTL(t *testing.T) {
	tok, err := uploadtoken.GenerateUploadToken("secret", 1024, 10, 0)
	if err != nil {
		t.Fatalf("GenerateUploadToken: %v", err)
	}
	claims, err := uploadtoken.ParseUploadToken(tok, "secret")
	if err != nil {
		t.Fatalf("ParseUploadToken: %v", err)
	}
	remaining := time.Until(claims.ExpiresAt.Time)
	if remaining < 14*time.Minute || remaining > uploadtoken.DefaultTTL+time.Second {
		t.Errorf("remaining ttl = %v, want ~%v", remaining, uploadtoken.DefaultTTL)
	}
}

func TestHandlerBurnsTokenEvenWhenValidationFails(t *testing.T) {
	const secret = "test-upload-secret"

	tok, err := uploadtoken.GenerateUploadToken(secret, 1024*1024, 60, uploadtoken.DefaultTTL)
	if err != nil {
		t.Fatalf("GenerateUploadToken: %v", err)
	}
	expectedClaims, err := uploadtoken.ParseUploadToken(tok, secret)
	if err != nil {
		t.Fatalf("ParseUploadToken: %v", err)
	}

	banner := &fakeTokenBanner{}
	h := &Handler{
		uploadToken: secret,
		tokens:      banner,
		validator:   audio_security.NewValidator(),
	}

	// 1. Первый запрос с битым форматом файла — загрузка падает (400 bad_format),
	// но токен уже должен быть сожжён в Redis.
	req1 := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(strings.Repeat("x", 1024)))
	req1.Header.Set("X-Upload-Token", tok)
	rec1 := httptest.NewRecorder()
	h.handle(rec1, req1)

	if rec1.Code != http.StatusBadRequest {
		t.Fatalf("1st request status = %d, want %d", rec1.Code, http.StatusBadRequest)
	}
	ttl, burned := banner.consumed[expectedClaims.ID]
	if !burned {
		t.Fatalf("token %s was not burned on failed upload", expectedClaims.ID)
	}
	if ttl <= 0 || ttl > uploadtoken.DefaultTTL {
		t.Errorf("burned ttl = %v, want (0, %v]", ttl, uploadtoken.DefaultTTL)
	}

	// 2. Повторный запрос с тем же токеном сразу отклоняется как 401 до валидации файла.
	req2 := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(strings.Repeat("x", 1024)))
	req2.Header.Set("X-Upload-Token", tok)
	rec2 := httptest.NewRecorder()
	h.handle(rec2, req2)

	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("2nd request status = %d, want %d", rec2.Code, http.StatusUnauthorized)
	}
}

func TestHandlerDoesNotBurnInvalidToken(t *testing.T) {
	banner := &fakeTokenBanner{}
	h := &Handler{
		uploadToken: "secret",
		tokens:      banner,
		validator:   audio_security.NewValidator(),
	}

	req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader("body"))
	req.Header.Set("X-Upload-Token", "not-a-valid-jwt")
	rec := httptest.NewRecorder()
	h.handle(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if len(banner.consumed) != 0 {
		t.Errorf("invalid token should not write to redis, got %v", banner.consumed)
	}
}
