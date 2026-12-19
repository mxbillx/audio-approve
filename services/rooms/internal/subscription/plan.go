package subscription

import natssub "github.com/mxbillx/audio-approve/pkg/nats/subscription"

// Tier — тариф пользователя: тот же тип и те же значения, что в событии
// о смене тарифа (pkg/nats/subscription).
type Tier = natssub.Tier

const (
	TierFree = natssub.TierFree
	TierPro  = natssub.TierPro
)

// Plan — тариф и его лимиты: единый источник для дефолтов таблицы
// rooms.user_subscriptions (миграция) и для пересчёта заморозки. Константы,
// а не окружение: тарифы меняются реже, чем выходят деплои, и значения
// должны совпадать со схемой и с SQL-скриптами пересчёта.
type Plan struct {
	Tier Tier
	// MaxRooms — активные комнаты; -1 — без лимита.
	MaxRooms int
	// MaxVersions — слотов (A, B, C...) в одной комнате.
	MaxVersions int
	// MaxStorageBytes — на все аудио пользователя.
	MaxStorageBytes int64
	// MaxFileSizeBytes — на один файл.
	MaxFileSizeBytes int64
	// MaxAudioDurationMS — на один файл.
	MaxAudioDurationMS int
}

// Тарифы.
var (
	Free = Plan{
		Tier:               TierFree,
		MaxRooms:           1,
		MaxVersions:        2,
		MaxStorageBytes:    104857600, // 100 МБ
		MaxFileSizeBytes:   52428800,  // 50 МБ
		MaxAudioDurationMS: 300000,    // 5 минут
	}
	Pro = Plan{
		Tier:               TierPro,
		MaxRooms:           50,
		MaxVersions:        12,
		MaxStorageBytes:    53687091200, // 50 ГБ
		MaxFileSizeBytes:   524288000,   // 500 МБ
		MaxAudioDurationMS: 1800000,     // 30 минут
	}
)

// MaxUploads — предел total_uploads_used, действующий на Free. Счётчик растёт
// на любом тарифе (лимит проверяет только Free) и не уменьшается при удалении.
const MaxUploads = 6

// PlanByTier возвращает тариф по значению plan_tier; false — тариф неизвестен.
func PlanByTier(tier Tier) (Plan, bool) {
	switch tier {
	case TierFree:
		return Free, true
	case TierPro:
		return Pro, true
	}
	return Plan{}, false
}
