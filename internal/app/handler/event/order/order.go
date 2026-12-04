package eorder

import (
	"context"
	"fmt"

	"github.com/gofrs/uuid"
	"github.com/rs/zerolog/log"

	"github.com/Dopesonic/order-service/internal/app/entity"
	ehandler "github.com/Dopesonic/order-service/internal/app/handler/event"
	"github.com/Dopesonic/order-service/internal/app/service"
	"github.com/Dopesonic/order-service/internal/pkg/broker"
)

type handlerDelivery struct {
	delivery service.OrderDelivery
}

func NewHandler(delivery service.OrderDelivery) ehandler.OrderDelivery {
	return &handlerDelivery{delivery: delivery}
}

func (h *handlerDelivery) CallbackOrderDeliveryCalculated(
	ctx context.Context,
	ev *entity.EventOrderDeliveryCalculated,
	_ []broker.Header,
) error {
	log.Info().
		Ctx(ctx).
		EmbedObject(ev).
		Msg("Получено событие order.delivery.calculated")

	guid, err := uuid.FromString(ev.OrderGUID)
	if err != nil {
		return broker.NotCriticalError(fmt.Errorf("guid is not correct: %w", err))
	}

	applied, err := h.delivery.UpdateDeliveryPrice(ctx, guid, ev.DeliveryPrice)
	if err != nil {
		return err
	}
	if !applied {
		log.Warn().
			Ctx(ctx).
			EmbedObject(ev).
			Msg("skip delivery update: order in status pending not found")

		return nil
	}

	log.Info().
		Ctx(ctx).
		EmbedObject(ev).
		Str("status", entity.OrderStatusDeliveryCalculated).
		Msg("delivery price updated")

	return nil
}
