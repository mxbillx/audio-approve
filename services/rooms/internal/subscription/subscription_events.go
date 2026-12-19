package subscription

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"

	"github.com/mxbillx/audio-approve/pkg/nats"
	natssub "github.com/mxbillx/audio-approve/pkg/nats/subscription"
)

// OnSubscriptionEvent — обработчик subject events.subscription: событие
// subscription.changed применяет новый тариф пользователю. Ошибка — сбой БД,
// консьюмер вернёт сообщение в очередь; ErrMalformed — событие разобрать нельзя.
func (r *Repository) OnSubscriptionEvent(ctx context.Context, data []byte) error {
	var e natssub.Changed
	if err := json.Unmarshal(data, &e); err != nil {
		return fmt.Errorf("%w: subscription event: %v", nats.ErrMalformed, err)
	}
	if e.Event != natssub.EventChanged {
		log.Printf("subscription: event %q ignored", e.Event)
		return nil
	}
	plan, knownPlan := PlanByTier(e.PlanTier)
	if _, err := uuid.Parse(e.UserID); err != nil || !knownPlan || e.UpdatedAt.IsZero() {
		return fmt.Errorf("%w: subscription event for user %q, plan %q", nats.ErrMalformed, e.UserID, e.PlanTier)
	}

	applied, err := r.Apply(ctx, e.UserID, plan, e.UpdatedAt)
	if err != nil {
		return fmt.Errorf("apply subscription change for %s: %w", e.UserID, err)
	}
	if applied {
		log.Printf("subscription: user %s switched to %s", e.UserID, plan.Tier)
	}
	return nil
}
