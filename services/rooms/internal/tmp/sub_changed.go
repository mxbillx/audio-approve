// Package tmp — временные ручки для проверок. Они делают всерьёз то, что
// в бою делает другой сервис, которого ещё нет. До выкладки прода папка
// удаляется.
package tmp

import (
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/mxbillx/audio-approve/pkg/nats"
	natssub "github.com/mxbillx/audio-approve/pkg/nats/subscription"
	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/services/rooms/internal/core/httputil"
)

// Handler — POST /api/v1/tmp/subscription-changed: публикует в NATS настоящее
// событие subscription.changed — то же, что вышлет будущий subscription service.
// Тариф применяет сам rooms, прочитав событие, поэтому ответ 202: событие
// принято, результат видно в GET /api/v1/subscriptions/me пользователя.
type Handler struct {
	pub *nats.Publisher
}

func NewHandler(pub *nats.Publisher) *Handler {
	return &Handler{pub: pub}
}

// Register добавляет маршруты в группу API. Только роль admin: событие меняет
// тариф любого пользователя.
func (h *Handler) Register(api *router.Group) {
	api.AdminOnly("POST", "/tmp/subscription-changed", h.subscriptionChanged)
}

// changedRequest — тело запроса: кому и какой тариф.
type changedRequest struct {
	UserID   string       `json:"user_id"`
	PlanTier natssub.Tier `json:"plan_tier"`
}

// subscriptionChanged публикует событие о смене тарифа и ждёт ack NATS.
func (h *Handler) subscriptionChanged(w http.ResponseWriter, r *http.Request) {
	var req changedRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	// Те же проверки, что и у читателя события (subscription.OnSubscriptionEvent).
	if _, err := uuid.Parse(req.UserID); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid_user_id")
		return
	}
	if req.PlanTier != natssub.TierFree && req.PlanTier != natssub.TierPro {
		httputil.Error(w, http.StatusBadRequest, "invalid_plan_tier")
		return
	}

	// Момент смены — сейчас: rooms применяет только событие новее последнего
	// применённого тарифа пользователя.
	e := natssub.Changed{
		Event:     natssub.EventChanged,
		UserID:    req.UserID,
		PlanTier:  req.PlanTier,
		UpdatedAt: time.Now().UTC(),
	}
	if err := h.pub.PublishTo(r.Context(), natssub.EventsSubject, e); err != nil {
		log.Printf("tmp: publish subscription event for %s: %v", e.UserID, err)
		httputil.Error(w, http.StatusServiceUnavailable, "nats_unavailable")
		return
	}
	httputil.JSON(w, http.StatusAccepted, e)
}
