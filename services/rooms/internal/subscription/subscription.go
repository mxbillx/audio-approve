// Package subscription — фича подписки и лимитов: таблица
// rooms.user_subscriptions, эндпоинт GET /api/v1/subscriptions/me и обработка
// события о смене тарифа (заморозка и разморозка комнат и версий). Репозиторий
// здесь же используют room (лимиты при создании комнат и загрузке аудио).
package subscription

import "time"

// Subscription — строка rooms.user_subscriptions: тариф пользователя и его
// лимиты на текущий момент.
type Subscription struct {
	UserID             string
	PlanTier           Tier
	MaxRooms           int
	MaxVersions        int
	MaxStorageBytes    int64
	MaxFileSizeBytes   int64
	MaxAudioDurationMS int
	TotalUploadsUsed   int
	SubUpdatedAt       time.Time // момент тарифа по часам подписочного сервиса
	UpdatedAt          time.Time
}
