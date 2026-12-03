package repository

import (
	"context"

	"github.com/gofrs/uuid"

	"github.com/Dopesonic/order-service/internal/app/entity"
)

type (
	Transactional interface {
		InsideTx(ctx context.Context, fn func(ctx context.Context) error) error
	}

	Order interface {
		Transactional

		Create(ctx context.Context, order entity.Order) error
		GetByGUID(ctx context.Context, guid uuid.UUID) (entity.Order, error)
		Update(ctx context.Context, order entity.Order) error
		UpdateDeliveryPrice(ctx context.Context, guid uuid.UUID, deliveryPrice int64) (applied bool, err error)
		Delete(ctx context.Context, guid uuid.UUID) error
		List(ctx context.Context, status *string, userGUID *uuid.UUID) ([]entity.Order, error)
	}
)
