package main

// Интеграционный тест всего сервиса поверх настоящих Postgres и Redis:
// маршруты, мидлварь, SQL, Lua-скрипт и cookie работают вместе.
//
// Запускается только с TEST_POSTGRES_DSN и TEST_REDIS_ADDR — против одноразовых
// контейнеров. Свою БД тест создаёт и удаляет сам, база из DSN остаётся как
// была; в Redis остаются только ключи с TTL.
//
//	docker run -d --rm -p 127.0.0.1:55432:5432 -e POSTGRES_PASSWORD=postgres postgres:17-alpine
//	docker run -d --rm -p 127.0.0.1:56379:6379 redis:7-alpine
//	TEST_POSTGRES_DSN='postgres://postgres:postgres@127.0.0.1:55432/postgres?sslmode=disable' \
//	TEST_REDIS_ADDR=127.0.0.1:56379 go test ./services/auth/cmd/auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mxbillx/audio-approve/pkg/config"
	"github.com/mxbillx/audio-approve/pkg/mail"
	authconfig "github.com/mxbillx/audio-approve/services/auth/internal/core/config"
)

const (
	testJWTSecret = "e2e-test-jwt-secret"

	// cooldownPrefix — ключ кулдауна отправки кода (internal/login).
	cooldownPrefix = "otp:cooldown:"

	// sendCodeIPKey — IP-окно «5 писем за 15 минут» для адреса клиента:
	// тесты шлют коды десятками, окно снимают вручную.
	sendCodeIPKey = "rl:send-code:ip:127.0.0.1"
)

var codeRe = regexp.MustCompile(`\b(\d{6})\b`)

// mailCatcher подменяет почтовый сервис: складывает письма, чтобы достать из них код.
type mailCatcher struct {
	mu   sync.Mutex
	sent []mail.Message
	fail error // если задана, Send возвращает её
}

func (m *mailCatcher) Send(_ context.Context, msg mail.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return m.fail
	}
	m.sent = append(m.sent, msg)
	return nil
}

func (m *mailCatcher) setFail(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fail = err
}

func (m *mailCatcher) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sent)
}

// lastCode достаёт код из последнего отправленного письма.
func (m *mailCatcher) lastCode(t *testing.T) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		t.Fatal("no mail was sent")
	}
	text := m.sent[len(m.sent)-1].Text
	code := codeRe.FindStringSubmatch(text)
	if code == nil {
		t.Fatalf("no 6-digit code in mail %q", text)
	}
	return code[1]
}

// lastTo возвращает адресата последнего письма (пусто, если писем не было).
func (m *mailCatcher) lastTo() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		return ""
	}
	return m.sent[len(m.sent)-1].To
}

// client ходит в сервис как браузер: несёт access-токен в заголовке и
// refresh-токен в cookie, которую обновляет по Set-Cookie.
type client struct {
	t      *testing.T
	base   string
	token  string // access-токен (Authorization: Bearer)
	cookie string // refresh-токен (refresh_token)
	// cookiePath — Path присланного Set-Cookie: как браузер, клиент шлёт cookie
	// только на пути под ним. Пустой — шлёт везде.
	cookiePath string
}

// call отправляет запрос и возвращает статус, тело и заголовки ответа.
func (c *client) call(method, path, body string) (int, string, http.Header) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.cookie != "" && strings.HasPrefix(path, c.cookiePath) {
		req.Header.Set("Cookie", "refresh_token="+c.cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	for _, ck := range resp.Cookies() {
		if ck.Name != "refresh_token" {
			continue
		}
		c.cookie, c.cookiePath = ck.Value, ck.Path // затёртая cookie приходит с пустым значением
	}
	return resp.StatusCode, strings.TrimSpace(string(raw)), resp.Header
}

// want — call с проверкой статуса; тело и заголовки — вызывающему.
func (c *client) want(method, path, body string, status int) (string, http.Header) {
	c.t.Helper()
	got, raw, header := c.call(method, path, body)
	if got != status {
		c.t.Fatalf("%s %s: status = %d, want %d (body %q)", method, path, got, status, raw)
	}
	return raw, header
}

// decode разбирает JSON-тело ответа.
func decode(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
	return m
}

func TestEndToEnd(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	redisAddr := os.Getenv("TEST_REDIS_ADDR")
	if dsn == "" || redisAddr == "" {
		t.Skip("TEST_POSTGRES_DSN and TEST_REDIS_ADDR are required")
	}
	ctx := context.Background()

	pool := newTestDatabase(t, ctx, dsn)
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr, Password: os.Getenv("TEST_REDIS_PASSWORD")})
	t.Cleanup(func() { _ = rdb.Close() })
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping redis: %v", err)
	}

	// Лимиты входа считают по адресу и на весь сервис: сбрасываем, чтобы прогоны
	// на одном Redis не мешали друг другу (все запросы теста идут с 127.0.0.1).
	rdb.Del(ctx, "rl:send-code:ip:127.0.0.1", "rl:verify-code:ip:127.0.0.1", "rl:send-code:global")

	mailCatcher := &mailCatcher{}
	srv := httptest.NewServer(newHandler(
		authconfig.Config{Common: config.Common{JWTToken: testJWTSecret}},
		pool, rdb, mailCatcher,
	))
	t.Cleanup(srv.Close)

	// Регистр в адресе — намеренный: в БД и в письме он должен лежать в нижнем.
	email := "E2E-" + uuid.NewString()[:8] + "@Example.com"
	canonical := strings.ToLower(email)
	codeKey := "otp:code:" + canonical

	c := &client{t: t, base: srv.URL}    // пользователь, который войдёт
	anon := &client{t: t, base: srv.URL} // без токенов

	body := func(v any) string {
		raw, _ := json.Marshal(v)
		return string(raw)
	}
	verify := func(code string) string {
		return body(map[string]string{"email": email, "code": code})
	}
	// sendCode запрашивает код и достаёт его из письма. Кулдаун и IP-окно
	// «5 писем за 15 минут» снимает сам — ждать тесту незачем, сам кулдаун
	// проверен ниже.
	sendCode := func(t *testing.T) string {
		t.Helper()
		rdb.Del(ctx, cooldownPrefix+canonical, sendCodeIPKey)
		c.want("POST", "/api/auth/send-code", body(map[string]string{"email": email}), http.StatusOK)
		return mailCatcher.lastCode(t)
	}

	var (
		code      string
		userID    string
		oldCookie string
	)

	t.Run("send-code отклоняет невалидный email", func(t *testing.T) {
		raw, _ := c.want("POST", "/api/auth/send-code", `{"email":"not-an-email"}`, http.StatusBadRequest)
		if raw != `{"error":"invalid_email"}` {
			t.Errorf("body = %s, want invalid_email", raw)
		}
		if n := mailCatcher.count(); n != 0 {
			t.Errorf("sent %d mails, want 0", n)
		}
	})

	t.Run("send-code отправляет письмо с кодом", func(t *testing.T) {
		raw, _ := c.want("POST", "/api/auth/send-code", body(map[string]string{"email": email}), http.StatusOK)
		resp := decode(t, raw)
		if resp["expires_in"] != float64(300) || resp["resend_after"] != float64(60) {
			t.Errorf("body = %s, want expires_in 300 and resend_after 60", raw)
		}
		mailCatcher.lastCode(t)
		if got := mailCatcher.lastTo(); got != canonical {
			t.Errorf("mail sent to %q, want %q", got, canonical)
		}
		ttl, err := rdb.TTL(ctx, codeKey).Result()
		if err != nil || ttl <= 0 || ttl > 5*time.Minute {
			t.Errorf("code ttl = %v (%v), want (0, 5m]", ttl, err)
		}
	})

	t.Run("повторная отправка упирается в кулдаун", func(t *testing.T) {
		status, raw, header := c.call("POST", "/api/auth/send-code", body(map[string]string{"email": email}))
		if status != http.StatusTooManyRequests || raw != `{"error":"cooldown"}` {
			t.Errorf("status = %d body = %s, want 429 cooldown", status, raw)
		}
		if got := header.Get("Retry-After"); got != "60" {
			t.Errorf("Retry-After = %q, want 60", got)
		}
		if n := mailCatcher.count(); n != 1 {
			t.Errorf("sent %d mails, want 1: cooldown must not send", n)
		}
	})

	t.Run("код сгорает после пяти неверных попыток", func(t *testing.T) {
		code = sendCode(t)
		ttl0, err := rdb.TTL(ctx, codeKey).Result()
		if err != nil {
			t.Fatalf("ttl: %v", err)
		}
		time.Sleep(1100 * time.Millisecond)

		wrong := "000000"
		if code == wrong {
			wrong = "111111"
		}
		for i := 1; i <= 5; i++ {
			// Пятая неверная попытка сама аннулирует код и получает отдельный ответ.
			want := `{"error":"invalid_code"}`
			if i == 5 {
				want = `{"error":"code_exhausted"}`
			}
			raw, _ := c.want("POST", "/api/auth/verify-code", verify(wrong), http.StatusBadRequest)
			if raw != want {
				t.Errorf("attempt %d: body = %s, want %s", i, raw, want)
			}
			if i == 1 {
				// Неверная попытка списывает счётчик, но не продлевает срок кода.
				ttl, err := rdb.TTL(ctx, codeKey).Result()
				if err != nil || ttl <= 0 || ttl > ttl0-time.Second {
					t.Errorf("ttl after a wrong attempt = %v (%v), want in (0, %v)", ttl, err, ttl0-time.Second)
				}
			}
		}
		// Запись удалена: попытки исчерпаны, даже верный код уже не помогает
		// (после аннулирования это неотличимо от неверного — так и задумано).
		raw, _ := c.want("POST", "/api/auth/verify-code", verify(code), http.StatusBadRequest)
		if raw != `{"error":"invalid_code"}` {
			t.Errorf("exhausted code: body = %s, want invalid_code", raw)
		}
		if n := rdb.Exists(ctx, codeKey).Val(); n != 0 {
			t.Errorf("code key still exists after exhausting attempts")
		}
	})

	t.Run("письмо не ушло — кулдаун снимается", func(t *testing.T) {
		rdb.Del(ctx, cooldownPrefix+canonical) // кулдаун от прошлой успешной отправки
		mailCatcher.setFail(errors.New("mail down"))
		raw, _ := c.want("POST", "/api/auth/send-code", body(map[string]string{"email": email}), http.StatusServiceUnavailable)
		if raw != `{"error":"service_unavailable"}` {
			t.Errorf("body = %s, want service_unavailable", raw)
		}
		mailCatcher.setFail(nil)

		for _, key := range []string{cooldownPrefix + canonical, codeKey} {
			if n := rdb.Exists(ctx, key).Val(); n != 0 {
				t.Errorf("key %s is left behind after a failed send", key)
			}
		}
		// Сразу после сбоя запрос проходит без ожидания кулдауна.
		c.want("POST", "/api/auth/send-code", body(map[string]string{"email": email}), http.StatusOK)
		code = mailCatcher.lastCode(t)
	})

	t.Run("verify-code создаёт пользователя и сессию", func(t *testing.T) {
		raw, header := c.want("POST", "/api/auth/verify-code", verify(code), http.StatusOK)
		access, _ := decode(t, raw)["access_token"].(string)
		if access == "" {
			t.Fatalf("body = %s, want access_token", raw)
		}
		c.token = access

		cookies := (&http.Response{Header: header}).Cookies()
		if len(cookies) != 1 {
			t.Fatalf("got %d Set-Cookie headers, want 1", len(cookies))
		}
		ck := cookies[0]
		if ck.Name != "refresh_token" || !ck.HttpOnly || !ck.Secure || ck.SameSite != http.SameSiteLaxMode ||
			ck.Path != "/api/auth" || ck.MaxAge != 30*24*3600 {
			t.Errorf("cookie = %+v, want HttpOnly Secure SameSite=Lax Path=/api/auth MaxAge=30d", ck)
		}
		if c.cookie == "" {
			t.Fatal("refresh cookie is empty")
		}

		var (
			role      string
			blocked   bool
			lastLogin *time.Time
		)
		err := pool.QueryRow(ctx, `SELECT role, is_blocked, last_login_at FROM auth.users WHERE email = $1`, canonical).
			Scan(&role, &blocked, &lastLogin)
		if err != nil {
			t.Fatalf("select user: %v", err)
		}
		if role != "user" || blocked || lastLogin == nil {
			t.Errorf("user = role %q blocked %v last_login %v, want user / false / set", role, blocked, lastLogin)
		}
	})

	t.Run("код одноразовый", func(t *testing.T) {
		raw, _ := c.want("POST", "/api/auth/verify-code", verify(code), http.StatusBadRequest)
		if raw != `{"error":"invalid_code"}` {
			t.Errorf("body = %s, want invalid_code", raw)
		}
	})

	t.Run("me возвращает пользователя", func(t *testing.T) {
		raw, _ := c.want("GET", "/api/auth/me", "", http.StatusOK)
		me := decode(t, raw)
		userID, _ = me["id"].(string)
		if _, err := uuid.Parse(userID); err != nil {
			t.Errorf("id = %q, want uuid", userID)
		}
		if me["email"] != canonical || me["role"] != "user" {
			t.Errorf("body = %s, want email %q and role user", raw, canonical)
		}
	})

	t.Run("без access-токена защищённое закрыто, публичное открыто", func(t *testing.T) {
		for _, tc := range []struct{ method, path string }{
			{"GET", "/api/auth/me"}, {"POST", "/api/auth/logout"}, {"POST", "/api/auth/admin/block-user"},
			// Маршрут группы без токена неотличим от отсутствующего.
			{"GET", "/api/nothing"},
		} {
			anon.want(tc.method, tc.path, "", http.StatusUnauthorized)
		}
		anon.want("GET", "/healthz", "", http.StatusOK)
		anon.want("POST", "/api/auth/refresh", "", http.StatusUnauthorized)
		// Вне группы API — обычный 404.
		anon.want("GET", "/nothing", "", http.StatusNotFound)
	})

	t.Run("refresh-токен не проходит как access", func(t *testing.T) {
		(&client{t: t, base: srv.URL, token: c.cookie}).want("GET", "/api/auth/me", "", http.StatusUnauthorized)
	})

	t.Run("refresh выдаёт новую пару токенов", func(t *testing.T) {
		oldCookie = c.cookie
		raw, _ := c.want("POST", "/api/auth/refresh", "", http.StatusOK)
		access, _ := decode(t, raw)["access_token"].(string)
		if access == "" || access == c.token {
			t.Errorf("access_token = %q, want a new token", access)
		}
		if c.cookie == "" || c.cookie == oldCookie {
			t.Errorf("refresh cookie = %q, want a new token", c.cookie)
		}
		c.token = access
		c.want("GET", "/api/auth/me", "", http.StatusOK)
	})

	t.Run("старый refresh-токен повторно не принимается", func(t *testing.T) {
		replay := &client{t: t, base: srv.URL, cookie: oldCookie}
		raw, _ := replay.want("POST", "/api/auth/refresh", "", http.StatusUnauthorized)
		if raw != `{"error":"unauthorized"}` {
			t.Errorf("body = %s, want unauthorized", raw)
		}
	})

	t.Run("user не проходит на админский маршрут", func(t *testing.T) {
		raw, _ := c.want("POST", "/api/auth/admin/block-user", body(map[string]string{"user_id": userID}), http.StatusForbidden)
		if raw != `{"error":"forbidden"}` {
			t.Errorf("body = %s, want forbidden", raw)
		}
	})

	t.Run("роль берётся из БД при refresh", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `UPDATE auth.users SET role = 'admin' WHERE email = $1`, canonical); err != nil {
			t.Fatalf("promote: %v", err)
		}
		raw, _ := c.want("POST", "/api/auth/refresh", "", http.StatusOK)
		c.token, _ = decode(t, raw)["access_token"].(string)

		// Админа пускает за мидлварь: отказ уже в валидации тела.
		raw, _ = c.want("POST", "/api/auth/admin/block-user", `{}`, http.StatusBadRequest)
		if raw != `{"error":"user_id_or_email_required"}` {
			t.Errorf("body = %s, want user_id_or_email_required", raw)
		}
	})

	t.Run("админ блокирует пользователя", func(t *testing.T) {
		raw, _ := c.want("POST", "/api/auth/admin/block-user", `{"user_id":"not-a-uuid"}`, http.StatusBadRequest)
		if raw != `{"error":"invalid_user_id"}` {
			t.Errorf("body = %s, want invalid_user_id", raw)
		}
		raw, _ = c.want("POST", "/api/auth/admin/block-user", body(map[string]string{"user_id": uuid.NewString()}), http.StatusNotFound)
		if raw != `{"error":"user_not_found"}` {
			t.Errorf("body = %s, want user_not_found", raw)
		}

		raw, _ = c.want("POST", "/api/auth/admin/block-user", body(map[string]string{"email": email}), http.StatusOK)
		got := decode(t, raw)
		if got["id"] != userID || got["email"] != canonical || got["is_blocked"] != true {
			t.Errorf("body = %s, want blocked user %s", raw, userID)
		}
	})

	t.Run("заблокированный пользователь не проходит auth", func(t *testing.T) {
		for _, tc := range []struct{ method, path string }{{"GET", "/api/auth/me"}, {"POST", "/api/auth/refresh"}} {
			raw, _ := c.want(tc.method, tc.path, "", http.StatusForbidden)
			if raw != `{"error":"user_blocked"}` {
				t.Errorf("%s: body = %s, want user_blocked", tc.path, raw)
			}
		}
		if c.cookie == "" {
			t.Errorf("a 403 must not spend the session token")
		}
		raw, _ := c.want("POST", "/api/auth/verify-code", verify(sendCode(t)), http.StatusForbidden)
		if raw != `{"error":"user_blocked"}` {
			t.Errorf("verify-code: body = %s, want user_blocked", raw)
		}
	})

	t.Run("logout отзывает сессию", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `UPDATE auth.users SET is_blocked = false WHERE email = $1`, canonical); err != nil {
			t.Fatalf("unblock: %v", err)
		}
		// Сессия пережила 403: токен не был израсходован.
		raw, _ := c.want("POST", "/api/auth/refresh", "", http.StatusOK)
		c.token, _ = decode(t, raw)["access_token"].(string)
		oldCookie = c.cookie

		_, header := c.want("POST", "/api/auth/logout", "", http.StatusNoContent)
		cleared := false
		for _, ck := range (&http.Response{Header: header}).Cookies() {
			cleared = cleared || (ck.Name == "refresh_token" && ck.Value == "" && ck.MaxAge <= 0)
		}
		if !cleared || c.cookie != "" {
			t.Errorf("refresh cookie is not cleared (header %v)", header.Values("Set-Cookie"))
		}

		(&client{t: t, base: srv.URL, cookie: oldCookie}).want("POST", "/api/auth/refresh", "", http.StatusUnauthorized)
	})

	t.Run("лимиты входа отсекают заливку", func(t *testing.T) {
		flood := &client{t: t, base: srv.URL}

		// verify-code: 30 проверок в минуту с одного адреса, дальше — 429 с
		// Retry-After. Счётчик обнуляем: проверки выше уже списаны с того же адреса.
		rdb.Del(ctx, "rl:verify-code:ip:127.0.0.1")
		wrong := func(email string) string {
			return body(map[string]string{"email": email, "code": "000000"})
		}
		for i := 0; i < 30; i++ {
			flood.want("POST", "/api/auth/verify-code", wrong("nobody-"+uuid.NewString()+"@example.com"), http.StatusBadRequest)
		}
		status, raw, header := flood.call("POST", "/api/auth/verify-code", wrong("nobody@example.com"))
		if status != http.StatusTooManyRequests || raw != `{"error":"too_many_requests"}` || header.Get("Retry-After") == "" {
			t.Errorf("31st verify-code: status = %d body = %s Retry-After = %q, want 429 too_many_requests", status, raw, header.Get("Retry-After"))
		}
		rdb.Del(ctx, "rl:verify-code:ip:127.0.0.1")

		// send-code: 5 писем за 15 минут на адрес — кулдаун снимаем вручную.
		// Шестой запрос упирается в окно и ждёт не дольше 15 минут.
		spam := "spam-" + uuid.NewString()[:8] + "@example.com"
		for i := 0; i < 5; i++ {
			rdb.Del(ctx, cooldownPrefix+spam, sendCodeIPKey)
			flood.want("POST", "/api/auth/send-code", body(map[string]string{"email": spam}), http.StatusOK)
		}
		rdb.Del(ctx, cooldownPrefix+spam, sendCodeIPKey)
		raw, _ = flood.want("POST", "/api/auth/send-code", body(map[string]string{"email": spam}), http.StatusTooManyRequests)
		if raw != `{"error":"too_many_requests"}` {
			t.Errorf("6th send-code: body = %s, want too_many_requests", raw)
		}

		// Суточный потолок сервиса исчерпан — отказ даже для нового адреса:
		// спамер с многих IP не сожжёт квоту почтового провайдера.
		// IP-окно чистим: проверяется именно глобальный лимит.
		rdb.Set(ctx, "rl:send-code:global", 100, time.Hour)
		rdb.Del(ctx, sendCodeIPKey)
		raw, _ = flood.want("POST", "/api/auth/send-code", body(map[string]string{"email": "fresh-" + uuid.NewString() + "@example.com"}), http.StatusTooManyRequests)
		if raw != `{"error":"too_many_requests"}` {
			t.Errorf("send-code over the global limit: body = %s, want too_many_requests", raw)
		}
		rdb.Del(ctx, "rl:send-code:global", sendCodeIPKey)
	})

	t.Run("слишком большое тело отклоняется", func(t *testing.T) {
		raw, _ := anon.want("POST", "/api/auth/send-code", strings.Repeat("x", 2048), http.StatusBadRequest)
		if raw != `{"error":"invalid_json"}` {
			t.Errorf("body = %s, want invalid_json", raw)
		}
	})
}

// newTestDatabase создаёт пустую БД с применёнными миграциями и регистрирует
// её удаление по завершении теста.
func newTestDatabase(t *testing.T, ctx context.Context, dsn string) *pgxpool.Pool {
	t.Helper()

	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect %s: %v", dsn, err)
	}
	name := "auth_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quoted); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = admin.Exec(ctx, "DROP DATABASE "+quoted+" WITH (FORCE)")
		admin.Close()
	})

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatalf("connect to %s: %v", name, err)
	}
	t.Cleanup(pool.Close)

	applyMigrations(t, ctx, pool)
	return pool
}

// applyMigrations применяет файлы migrations/*.up.sql по порядку версий —
// то же, что делает migrator в docker-compose.
func applyMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "migrations", "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find migrations: %v (found %d)", err, len(files))
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire connection: %v", err)
	}
	defer conn.Release()

	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		// Простой протокол: команды файла уходят одним запросом, как у migrator.
		if _, err := conn.Conn().PgConn().Exec(ctx, string(sql)).ReadAll(); err != nil {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
}
