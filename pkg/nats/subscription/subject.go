// Package subscription — контракт NATS-домена подписки: событие о смене
// тарифа пользователя. Публикует subscription service, читает rooms
// (приводит комнаты и версии к лимитам тарифа).
package subscription

// Сабжект и стрим событий подписки.
const (
	// EventsSubject — subject событий подписки.
	EventsSubject = "events.subscription"
	// EventsStream — JetStream-стрим событий.
	EventsStream = "SUBSCRIPTION_EVENTS"
)
