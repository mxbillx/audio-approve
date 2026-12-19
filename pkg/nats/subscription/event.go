package subscription

import "time"

// EventChanged — имя события "тариф пользователя изменился" (поле "event").
const EventChanged = "subscription.changed"

// Tier — тариф пользователя; те же значения, что в plan_tier таблиц.
type Tier string

const (
	TierFree Tier = "free"
	TierPro  Tier = "pro"
)

// Changed — payload события о смене тарифа.
type Changed struct {
	Event    string `json:"event"`
	UserID   string `json:"user_id"`
	PlanTier Tier   `json:"plan_tier"`
	// UpdatedAt — момент изменения по часам подписочного сервиса: читатель
	// сверяет его с последним применённым, событие старше не откатывает тариф.
	UpdatedAt time.Time `json:"updated_at"`
}
