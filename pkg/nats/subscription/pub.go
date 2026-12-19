// Публикация событий подписки: функция-обёртка над общим nats.Publisher
// и стрим домена. Subscription service подключается через Connect —
// rooms через EnsureEventsStream гарантирует стрим себе для чтения.

package subscription

import (
	"context"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/mxbillx/audio-approve/pkg/nats"
)

// ensureTimeout — потолок на создание стрима при подключении.
const ensureTimeout = 5 * time.Second

// Connect подключается к NATS (subject — EventsSubject) и гарантирует,
// что стрим событий подписки (EventsStream) существует.
func Connect(url, token string) (*nats.Publisher, error) {
	pub, err := nats.Connect(url, token, EventsSubject)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), ensureTimeout)
	defer cancel()
	if err := pub.EnsureStream(ctx, EventsStreamConfig()); err != nil {
		pub.Close()
		return nil, err
	}
	return pub, nil
}

// EventsStreamConfig — конфигурация стрима событий подписки.
func EventsStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:     EventsStream,
		Subjects: []string{EventsSubject},
		Storage:  jetstream.FileStorage,
		// Событие, которое никто не прочёл за сутки, читать уже бессмысленно.
		MaxAge: 24 * time.Hour,
	}
}

// EnsureEventsStream создаёт стрим событий или приводит существующий
// к текущей конфигурации. Нужен читателям событий до первой публикации:
// консьюмер нельзя создать на отсутствующем стриме.
func EnsureEventsStream(ctx context.Context, pub *nats.Publisher) error {
	return pub.EnsureStream(ctx, EventsStreamConfig())
}

// PublishChanged — тариф пользователя userID сменился на planTier в момент
// at (по часам подписочного сервиса).
func PublishChanged(pub *nats.Publisher, userID string, planTier Tier, at time.Time) {
	pub.Publish(Changed{
		Event:     EventChanged,
		UserID:    userID,
		PlanTier:  planTier,
		UpdatedAt: at.UTC(),
	})
}
