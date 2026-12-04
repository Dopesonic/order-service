package porder

import (
	"context"
	"errors"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"

	"github.com/Dopesonic/order-service/internal/app/entity"
	"github.com/Dopesonic/order-service/internal/app/repository"
	rcpostgres "github.com/Dopesonic/order-service/internal/app/repository/conn/postgres"
)

type repoPg struct {
	conn *rcpostgres.Client
}

func NewRepo(client *rcpostgres.Client) repository.Order {
	return &repoPg{conn: client}
}

func (r *repoPg) InsideTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.conn.InsideTx(ctx, fn)
}

func (r *repoPg) Create(ctx context.Context, order entity.Order) error {
	return r.conn.GetDB(ctx).WithContext(ctx).Create(&order).Error
}

func (r *repoPg) GetByGUID(ctx context.Context, guid uuid.UUID) (entity.Order, error) {
	var order entity.Order

	err := r.conn.GetDB(ctx).
		WithContext(ctx).
		Preload("Items").
		Where("guid = ?", guid).
		First(&order).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Order{}, entity.ErrNotFound
	}

	if err != nil {
		return entity.Order{}, err
	}

	return order, nil
}

func (r *repoPg) Update(ctx context.Context, order entity.Order) error {
	result := r.conn.GetDB(ctx).
		WithContext(ctx).
		Model(&entity.Order{}).
		Where("guid = ?", order.GUID).
		Updates(map[string]any{
			"status":     order.Status,
			"updated_at": order.UpdatedAt,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return entity.ErrNotFound
	}

	return nil
}

func (r *repoPg) UpdateDeliveryPrice(ctx context.Context, guid uuid.UUID, deliveryPrice int64) (bool, error) {
	result := r.conn.GetDB(ctx).
		WithContext(ctx).
		Model(&entity.Order{}).
		Where("guid = ? AND status = ?", guid, "pending").
		Updates(map[string]any{
			"delivery_price": deliveryPrice,
			"status":         entity.OrderStatusDeliveryCalculated,
		})
	if result.Error != nil {
		return false, result.Error
	}

	applied := result.RowsAffected > 0
	return applied, nil
}

func (r *repoPg) Delete(ctx context.Context, guid uuid.UUID) error {
	result := r.conn.GetDB(ctx).
		WithContext(ctx).
		Where("guid = ?", guid).
		Delete(&entity.Order{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return entity.ErrNotFound
	}

	return nil
}

func (r *repoPg) List(ctx context.Context, status *string, userGUID *uuid.UUID) ([]entity.Order, error) {
	query := r.conn.GetDB(ctx).WithContext(ctx)

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if userGUID != nil {
		query = query.Where("user_guid = ?", *userGUID)
	}

	orders := make([]entity.Order, 0)

	if err := query.Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}
