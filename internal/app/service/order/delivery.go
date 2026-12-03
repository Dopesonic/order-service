package sorder

import (
	"context"

	"github.com/gofrs/uuid"

	"github.com/Dopesonic/order-service/internal/app/repository"
	"github.com/Dopesonic/order-service/internal/app/service"
)

type srvDelivery struct {
	repoOrder repository.Order
}

func NewDeliveryService(repoOrder repository.Order) service.OrderDelivery {
	return &srvDelivery{repoOrder: repoOrder}
}

func (s *srvDelivery) UpdateDeliveryPrice(ctx context.Context, guid uuid.UUID, deliveryPrice int64) (bool, error) {
	applied, err := s.repoOrder.UpdateDeliveryPrice(ctx, guid, deliveryPrice)
	if err != nil {
		return false, err
	}
	return applied, nil
}
