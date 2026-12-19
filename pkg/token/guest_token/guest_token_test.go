package guesttoken

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	guuid "github.com/google/uuid"

	"github.com/mxbillx/audio-approve/pkg/uuid"
)

const (
	testSecret = "test-guest-secret"
	testRoomID = "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2c"
	testTag    = "a1b2c3d4"
)

func TestGenerateAndParse(t *testing.T) {
	token, err := Generate(testSecret, testRoomID, testTag)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	claims, err := Parse(token, testSecret)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	if claims.RoomID != testRoomID || claims.AccessTag != testTag {
		t.Errorf("claims = room %q tag %q, want room %q tag %q", claims.RoomID, claims.AccessTag, testRoomID, testTag)
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl < TTL-time.Minute || ttl > TTL {
		t.Errorf("remaining ttl = %v, want ~%v", ttl, TTL)
	}
}

func TestParseRejects(t *testing.T) {
	valid, err := Generate(testSecret, testRoomID, testTag)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	otherKey, err := Generate("another-secret", testRoomID, testTag)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	expired, err := Parse(valid, testSecret)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expired).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	// Тот же ключ и алгоритм, но это не гостевой токен: room_id нет.
	foreign, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewV4(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	for _, tt := range []struct{ name, token string }{
		{"не JWT", "not-a-jwt"},
		{"подписан другим ключом", otherKey},
		{"просрочен", expiredToken},
		{"без room_id — чужой JWT тем же ключом", foreign},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(tt.token, testSecret); err == nil {
				t.Errorf("Parse() error = nil, want error")
			}
		})
	}

	if _, err := Parse(valid, ""); err == nil {
		t.Errorf("Parse(token, empty secret) error = nil, want error")
	}
	if _, err := Generate("", testRoomID, testTag); err == nil {
		t.Errorf("Generate(empty secret) error = nil, want error")
	}
	if _, err := guuid.Parse(testRoomID); err != nil {
		t.Fatalf("test room id %q is not a uuid", testRoomID)
	}
}
