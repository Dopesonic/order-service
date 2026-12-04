package eprocessor

import (
	"context"
	"sync"

	"github.com/rs/zerolog/log"

	"github.com/Dopesonic/order-service/internal/app/entity"
	ehandler "github.com/Dopesonic/order-service/internal/app/handler/event"
	"github.com/Dopesonic/order-service/internal/app/processor"
	"github.com/Dopesonic/order-service/internal/pkg/broker"
)

type orderDeliveryProc struct {
	h   ehandler.OrderDelivery
	bus broker.Bus[entity.EventOrderDeliveryCalculated]
}

func NewOrderDeliveryEventsCatcher(
	h ehandler.OrderDelivery,
	bus broker.Bus[entity.EventOrderDeliveryCalculated],
) processor.Processor {
	return &orderDeliveryProc{h: h, bus: bus}
}

func (p *orderDeliveryProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	topic := p.bus.QueueName()
	if err := p.bus.Subscribe(ctx, wg, p.h.CallbackOrderDeliveryCalculated); err != nil {
		log.Fatal().Err(err).Str("topic", topic).Msg("failed to subscribe to order.delivery.calculated")
	}

	log.Info().Str("topic", topic).Msg("subscription requested")
}
