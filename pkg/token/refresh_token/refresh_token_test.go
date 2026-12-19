package refreshtoken

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mxbillx/audio-approve/pkg/uuid"
)

const (
	testSecret = "test-refresh-secret"
	testUserID = "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2c"
)

func sign(t *testing.T, claims jwt.Claims, method jwt.SigningMethod, secret string) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

func TestGenerateAndParse(t *testing.T) {
	first, err := Generate(testSecret, testUserID, uuid.NewV4())
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	second, err := Generate(testSecret, testUserID, uuid.NewV4())
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if first == second {
		t.Errorf("two Generate() calls returned the same token: jti must be unique")
	}

	claims, err := Parse(first, testSecret)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	if claims.Subject != testUserID || claims.ID == "" {
		t.Errorf("claims = sub %q jti %q, want sub %q and non-empty jti", claims.Subject, claims.ID, testUserID)
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl < RefreshTTL-time.Minute || ttl > RefreshTTL {
		t.Errorf("remaining ttl = %v, want ~%v", ttl, RefreshTTL)
	}
}

func TestParseRejects(t *testing.T) {
	future := func() *jwt.NumericDate { return jwt.NewNumericDate(time.Now().Add(time.Hour)) }

	valid, err := Generate(testSecret, testUserID, uuid.NewV4())
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	otherKey, err := Generate("another-secret", testUserID, uuid.NewV4())
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{"не JWT", "not-a-jwt"},
		{"подписан другим ключом", otherKey},
		{"просрочен", sign(t, Claims{RegisteredClaims: jwt.RegisteredClaims{
			ID: uuid.NewV4(), Subject: testUserID, ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}}, jwt.SigningMethodHS256, testSecret)},
		{"без jti — access-токен как refresh", sign(t, Claims{RegisteredClaims: jwt.RegisteredClaims{
			Subject: testUserID, ExpiresAt: future()}}, jwt.SigningMethodHS256, testSecret)},
		{"jti не UUID", sign(t, Claims{RegisteredClaims: jwt.RegisteredClaims{
			ID: "1", Subject: testUserID, ExpiresAt: future()}}, jwt.SigningMethodHS256, testSecret)},
		{"sub не UUID", sign(t, Claims{RegisteredClaims: jwt.RegisteredClaims{
			ID: uuid.NewV4(), Subject: "user", ExpiresAt: future()}}, jwt.SigningMethodHS256, testSecret)},
		{"другой алгоритм подписи", sign(t, Claims{RegisteredClaims: jwt.RegisteredClaims{
			ID: uuid.NewV4(), Subject: testUserID, ExpiresAt: future()}}, jwt.SigningMethodHS512, testSecret)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(tt.token, testSecret); err == nil {
				t.Errorf("Parse() error = nil, want error")
			}
		})
	}

	t.Run("пустой ключ", func(t *testing.T) {
		if _, err := Parse(valid, ""); err == nil {
			t.Errorf("Parse(token, empty secret) error = nil, want error")
		}
	})
}
