package ehandler

import (
	"context"

	"github.com/Dopesonic/order-service/internal/app/entity"
	"github.com/Dopesonic/order-service/internal/pkg/broker"
)

type OrderDelivery interface {
	CallbackOrderDeliveryCalculated(
		ctx context.Context,
		ev *entity.EventOrderDeliveryCalculated,
		headers []broker.Header) error
}
