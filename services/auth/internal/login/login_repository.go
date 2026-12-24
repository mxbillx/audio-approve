// Package login — фича входа по одноразовому коду: POST /api/auth/send-code и
// POST /api/auth/verify-code. Коды и кулдаун отправки живут в Redis — данные
// временные, перезаписываются с каждым письмом и уходят сами по TTL.
package login

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Пространства ключей Redis: otp:code:<email> и otp:cooldown:<email>.
const (
	codeKeyPrefix     = "otp:code:"
	cooldownKeyPrefix = "otp:cooldown:"

	// CodeTTL — сколько действует код.
	CodeTTL = 5 * time.Minute
	// CooldownTTL — пауза между письмами на один адрес.
	CooldownTTL = 60 * time.Second
	// maxAttempts — сколько раз можно ошибиться, прежде чем код сгорает.
	maxAttempts = 5
)

// ConsumeResult — итог проверки кода.
type ConsumeResult int

const (
	// ConsumeOK — код верен, запись удалена (код одноразовый).
	ConsumeOK ConsumeResult = 1
	// ConsumeWrong — код неверен, попытки остались.
	ConsumeWrong ConsumeResult = 0
	// ConsumeExhausted — код неверен и попытки кончились: запись удалена,
	// этим ответом коду и сообщается, что он больше недействителен.
	ConsumeExhausted ConsumeResult = 2
)

// consumeScript атомарно проверяет код и списывает попытку. Возвращает
// ConsumeOK, ConsumeWrong или ConsumeExhausted.
//
// Один скрипт вместо GET + SET исключает гонку: при штурме кода параллельными
// запросами каждый увидел бы attempts = 0 и лимит в 5 попыток не работал бы.
// KEEPTTL сохраняет исходный срок записи при перезаписи счётчика.
var consumeScript = redis.NewScript(`
local raw = redis.call('GET', KEYS[1])
if not raw then
	return 0
end
local code = cjson.decode(raw)
if code.code_hash == ARGV[1] then
	redis.call('DEL', KEYS[1])
	return 1
end
code.attempts = code.attempts + 1
if code.attempts >= tonumber(ARGV[2]) then
	redis.call('DEL', KEYS[1])
	return 2
end
redis.call('SET', KEYS[1], cjson.encode(code), 'KEEPTTL')
return 0
`)

// codeRecord — значение otp:code:<email>.
type codeRecord struct {
	CodeHash string `json:"code_hash"`
	Attempts int    `json:"attempts"`
}

// Repository — одноразовые коды входа и кулдаун отправки в Redis.
type Repository struct {
	rdb *redis.Client
	// pepper — секрет, которым хешируются коды: по дампу Redis действующий
	// код не узнать, 6 цифр из голого sha256 подбираются мгновенно.
	pepper string
}

// NewRepository создаёт репозиторий; pepper — ключ HMAC для хеша кодов.
func NewRepository(rdb *redis.Client, pepper string) *Repository {
	return &Repository{rdb: rdb, pepper: pepper}
}

// StartCooldown отмечает отправку письма. false — кулдаун ещё идёт,
// письмо отправлять нельзя.
func (r *Repository) StartCooldown(ctx context.Context, email string) (bool, error) {
	ok, err := r.rdb.SetNX(ctx, cooldownKeyPrefix+email, 1, CooldownTTL).Result()
	if err != nil {
		return false, fmt.Errorf("redis setnx cooldown %s: %w", email, err)
	}
	return ok, nil
}

// PeekCooldown смотрит, идёт ли ещё пауза между письмами, не создавая её:
// сколько секунд осталось, 0 — паузы нет. Проверка стоит до списания
// лимитов, чтобы отвергнутый ею повторный клик не сжигал окно
// «писем за окно» — кулдаун не отправка.
func (r *Repository) PeekCooldown(ctx context.Context, email string) (time.Duration, error) {
	ttl, err := r.rdb.TTL(ctx, cooldownKeyPrefix+email).Result()
	if err != nil {
		return 0, fmt.Errorf("redis ttl cooldown %s: %w", email, err)
	}
	if ttl <= 0 { // ключа нет (-2) или без срока (-1)
		return 0, nil
	}
	return ttl, nil
}

// SaveCode сохраняет хеш нового кода с обнулённым счётчиком попыток:
// новое письмо делает предыдущий код недействительным.
func (r *Repository) SaveCode(ctx context.Context, email, code string) error {
	rec, err := json.Marshal(codeRecord{CodeHash: r.hash(code)})
	if err != nil {
		return fmt.Errorf("encode code record: %w", err)
	}
	if err := r.rdb.Set(ctx, codeKeyPrefix+email, rec, CodeTTL).Err(); err != nil {
		return fmt.Errorf("redis set code %s: %w", email, err)
	}
	return nil
}

// ConsumeCode атомарно проверяет код и списывает попытку: ConsumeOK — код
// верен и удалён; ConsumeWrong — неверен, попытки остались (или кода не было);
// ConsumeExhausted — неверен, попытки исчерпаны, код аннулирован.
func (r *Repository) ConsumeCode(ctx context.Context, email, code string) (ConsumeResult, error) {
	n, err := consumeScript.Run(ctx, r.rdb, []string{codeKeyPrefix + email}, r.hash(code), maxAttempts).Int()
	if err != nil {
		return ConsumeWrong, fmt.Errorf("redis consume code %s: %w", email, err)
	}
	return ConsumeResult(n), nil
}

// Reset удаляет код и кулдаун — когда письмо не смогло уйти и клиенту
// нужно разрешить повторить сразу.
func (r *Repository) Reset(ctx context.Context, email string) error {
	if err := r.rdb.Del(ctx, codeKeyPrefix+email, cooldownKeyPrefix+email).Err(); err != nil {
		return fmt.Errorf("redis reset code %s: %w", email, err)
	}
	return nil
}

// hash возвращает HMAC-SHA256 от кода с секретом сервиса.
func (r *Repository) hash(code string) string {
	mac := hmac.New(sha256.New, []byte(r.pepper))
	mac.Write([]byte(code))
	return hex.EncodeToString(mac.Sum(nil))
}
