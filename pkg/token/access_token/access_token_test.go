package accesstoken

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "test-access-secret"
	testUserID = "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2c"
)

// sign подписывает claims заданным методом и ключом — для токенов,
// которые Generate выпустить не может (просроченные, с чужой ролью и т.п.).
func sign(t *testing.T, claims jwt.Claims, method jwt.SigningMethod, secret string) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

func TestGenerateAndParse(t *testing.T) {
	for _, role := range []Role{RoleUser, RoleAdmin} {
		t.Run(string(role), func(t *testing.T) {
			token, err := Generate(testSecret, testUserID, role)
			if err != nil {
				t.Fatalf("Generate() error: %v", err)
			}
			claims, err := Parse(token, testSecret)
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}
			if claims.Subject != testUserID || claims.Role != role {
				t.Errorf("claims = sub %q role %q, want sub %q role %q", claims.Subject, claims.Role, testUserID, role)
			}
			if claims.ID == "" {
				t.Errorf("jti is empty: every issued token must be unique")
			}
			ttl := time.Until(claims.ExpiresAt.Time)
			if ttl < AccessTTL-time.Minute || ttl > AccessTTL {
				t.Errorf("remaining ttl = %v, want ~%v", ttl, AccessTTL)
			}
		})
	}
}

// Токены, выданные в одну секунду для одного пользователя, не должны
// совпадать: при одинаковых claims подпись была бы побайтово той же.
func TestGenerateIsUnique(t *testing.T) {
	first, err := Generate(testSecret, testUserID, RoleUser)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	second, err := Generate(testSecret, testUserID, RoleUser)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if first == second {
		t.Errorf("two Generate() calls returned the same token")
	}
}

func TestParseRejects(t *testing.T) {
	past := func() *jwt.NumericDate { return jwt.NewNumericDate(time.Now().Add(-time.Minute)) }

	tests := []struct {
		name  string
		token string
	}{
		{"не JWT", "not-a-jwt"},
		{"подписан другим ключом", mustGenerate(t, "another-secret", testUserID, RoleUser)},
		{"просрочен", sign(t, Claims{Role: RoleUser, RegisteredClaims: jwt.RegisteredClaims{
			Subject: testUserID, ExpiresAt: past()}}, jwt.SigningMethodHS256, testSecret)},
		{"без срока действия", sign(t, Claims{Role: RoleUser, RegisteredClaims: jwt.RegisteredClaims{
			Subject: testUserID}}, jwt.SigningMethodHS256, testSecret)},
		{"без роли — refresh-токен как access", sign(t, Claims{RegisteredClaims: jwt.RegisteredClaims{
			Subject: testUserID, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}, jwt.SigningMethodHS256, testSecret)},
		{"неизвестная роль", sign(t, Claims{Role: "root", RegisteredClaims: jwt.RegisteredClaims{
			Subject: testUserID, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}, jwt.SigningMethodHS256, testSecret)},
		{"sub не UUID", sign(t, Claims{Role: RoleUser, RegisteredClaims: jwt.RegisteredClaims{
			Subject: "admin", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}, jwt.SigningMethodHS256, testSecret)},
		{"другой алгоритм подписи", sign(t, Claims{Role: RoleAdmin, RegisteredClaims: jwt.RegisteredClaims{
			Subject: testUserID, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}, jwt.SigningMethodHS512, testSecret)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(tt.token, testSecret); err == nil {
				t.Errorf("Parse() error = nil, want error")
			}
		})
	}

	t.Run("пустой ключ", func(t *testing.T) {
		token, err := Generate("", testUserID, RoleUser)
		if err != nil {
			t.Fatalf("Generate() error: %v", err)
		}
		if _, err := Parse(token, ""); err == nil {
			t.Errorf("Parse(token, empty secret) error = nil, want error")
		}
	})
}

func mustGenerate(t *testing.T, secret, userID string, role Role) string {
	t.Helper()
	token, err := Generate(secret, userID, role)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	return token
}
