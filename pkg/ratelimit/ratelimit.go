// Package ratelimit — ограничение частоты запросов по счётчикам в Redis
// (фиксированное окно): так публичные эндпоинты защищают от спама и перебора.
// Что и как ограничивать, решает сервис — здесь только механизм.
package ratelimit

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// opTimeout — потолок ожидания ответа Redis: проверка лимита не должна
// держать запрос дольше, чем сам запрос.
const opTimeout = 3 * time.Second

// allowScript атомарно увеличивает счётчик и при первой попытке заводит окно.
// Возвращает {allowed, сколько миллисекунд до конца окна}. Один скрипт вместо
// INCR + EXPIRE исключает гонку: параллельные запросы не проскачут лимит,
// а счётчик не останется без срока.
var allowScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
	redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
if n > tonumber(ARGV[2]) then
	return {0, redis.call('PTTL', KEYS[1])}
end
return {1, 0}
`)

// Limiter — счётчики поверх Redis-клиента сервиса. Безопасен для
// конкурентного использования.
type Limiter struct {
	rdb        *redis.Client
	trustProxy bool
}

// New создаёт лимитер. trustProxy — сервис стоит за доверенным
// реверс-прокси: адрес клиента тогда берётся из его заголовков (см. ClientIP).
func New(rdb *redis.Client, trustProxy bool) *Limiter {
	return &Limiter{rdb: rdb, trustProxy: trustProxy}
}

// Allow списывает одну попытку по ключу key и сообщает, укладывается ли она
// в limit за window. Когда лимит исчерпан, retryAfter говорит, сколько ждать
// до конца окна. Ошибка — сбой Redis: лимит не сработал, и пропускать ли
// запрос, решает вызывающий.
func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, retryAfter time.Duration, err error) {
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()

	res, err := allowScript.Run(ctx, l.rdb, []string{key}, window.Milliseconds(), limit).Int64Slice()
	if err != nil {
		return false, 0, fmt.Errorf("redis allow %s: %w", key, err)
	}
	if len(res) != 2 || (res[0] != 0 && res[0] != 1) {
		return false, 0, fmt.Errorf("redis allow %s: unexpected reply %v", key, res)
	}
	if res[0] == 0 {
		return false, time.Duration(res[1]) * time.Millisecond, nil
	}
	return true, 0, nil
}

// ClientIP — адрес клиента, под которым он попадает в лимиты: RemoteAddr, а
// за доверенным прокси — адрес из X-Real-IP или последний в X-Forwarded-For.
// Последний, потому что его дописал сам прокси: подделанные клиентом записи
// стоят в начале списка.
func (l *Limiter) ClientIP(r *http.Request) string {
	if l.trustProxy {
		if ip := parseIP(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}
		forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
		parts := strings.Split(forwarded, ",")
		if ip := parseIP(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := parseIP(host); ip != "" {
		return ip
	}
	return host
}

// parseIP возвращает адрес в канонической записи (без зоны, без
// IPv4-префикса IPv6 — один клиент не должен получать два счётчика) или "".
func parseIP(s string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil {
		return ""
	}
	return addr.WithZone("").Unmap().String()
}
