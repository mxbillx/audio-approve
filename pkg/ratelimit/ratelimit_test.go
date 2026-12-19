package ratelimit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func request(remote string, headers map[string]string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = remote
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	return r
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		trustProxy bool
		remote     string
		headers    map[string]string
		want       string
	}{
		{"адрес из соединения", false, "203.0.113.7:51234", nil, "203.0.113.7"},
		{"IPv6 в соединении", false, "[2001:db8::1]:51234", nil, "2001:db8::1"},
		{"заголовки прокси без доверия игнорируются", false, "203.0.113.7:1",
			map[string]string{"X-Real-IP": "1.1.1.1", "X-Forwarded-For": "1.1.1.1"}, "203.0.113.7"},
		{"за прокси — X-Real-IP", true, "10.0.0.1:1", map[string]string{"X-Real-IP": "198.51.100.4"}, "198.51.100.4"},
		{"за прокси — последний в X-Forwarded-For", true, "10.0.0.1:1",
			map[string]string{"X-Forwarded-For": "1.1.1.1, 198.51.100.4"}, "198.51.100.4"},
		{"за прокси — X-Real-IP важнее X-Forwarded-For", true, "10.0.0.1:1",
			map[string]string{"X-Real-IP": "198.51.100.4", "X-Forwarded-For": "1.1.1.1"}, "198.51.100.4"},
		{"за прокси — битый заголовок откатывается к соединению", true, "10.0.0.1:1",
			map[string]string{"X-Real-IP": "not-an-ip"}, "10.0.0.1"},
		{"за прокси без заголовков — адрес соединения", true, "10.0.0.1:1", nil, "10.0.0.1"},
		{"IPv4 в IPv6-записи схлопывается в IPv4", false, "[::ffff:203.0.113.7]:1", nil, "203.0.113.7"},
		{"соединение без порта", false, "203.0.113.7", nil, "203.0.113.7"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(nil, tt.trustProxy)
			if got := l.ClientIP(request(tt.remote, tt.headers)); got != tt.want {
				t.Errorf("ClientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

// На реальном Redis: счётчик держит лимит, окно истекает, ключи разных
// клиентов не смешиваются. Запускается только с TEST_REDIS_ADDR.
//
//	docker run -d --rm -p 127.0.0.1:56379:6379 redis:7-alpine
//	TEST_REDIS_ADDR=127.0.0.1:56379 go test ./pkg/ratelimit
func TestAllowAgainstRedis(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR is required")
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("TEST_REDIS_PASSWORD")})
	t.Cleanup(func() { _ = rdb.Close() })

	ctx := context.Background()
	l := New(rdb, false)
	key := "ratelimit:test:" + t.Name()

	for i := 1; i <= 3; i++ {
		allowed, retryAfter, err := l.Allow(ctx, key, 3, time.Minute)
		if err != nil || !allowed || retryAfter != 0 {
			t.Fatalf("attempt %d: allowed = %v, retryAfter = %v, err = %v; want allowed", i, allowed, retryAfter, err)
		}
	}
	allowed, retryAfter, err := l.Allow(ctx, key, 3, time.Minute)
	if err != nil || allowed || retryAfter <= 0 || retryAfter > time.Minute {
		t.Fatalf("attempt 4: allowed = %v, retryAfter = %v, err = %v; want blocked with retryAfter in (0, 1m]", allowed, retryAfter, err)
	}

	// Другой ключ — свой счётчик.
	if allowed, _, err := l.Allow(ctx, key+":other", 3, time.Minute); err != nil || !allowed {
		t.Fatalf("other key: allowed = %v, err = %v; want allowed", allowed, err)
	}

	// Короткое окно кончается — счётчик начинает заново.
	short := key + ":short"
	if _, _, err := l.Allow(ctx, short, 1, 300*time.Millisecond); err != nil {
		t.Fatalf("short: %v", err)
	}
	if allowed, _, _ := l.Allow(ctx, short, 1, 300*time.Millisecond); allowed {
		t.Fatalf("short: second attempt allowed, want blocked")
	}
	time.Sleep(400 * time.Millisecond)
	if allowed, _, err := l.Allow(ctx, short, 1, 300*time.Millisecond); err != nil || !allowed {
		t.Fatalf("short after window: allowed = %v, err = %v; want allowed", allowed, err)
	}
}
