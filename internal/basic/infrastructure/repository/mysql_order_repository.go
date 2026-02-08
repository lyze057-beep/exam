package repository

import (
	"context"

	"6/work/exam/internal/basic/domain"
	fwdb "6/work/exam/internal/framwork/db"
)

type MySQLOrderRepository struct{}

func NewMySQLOrderRepository() *MySQLOrderRepository {
	return &MySQLOrderRepository{}
}

func (r *MySQLOrderRepository) Create(ctx context.Context, o *domain.Order) error {
	return fwdb.DB.WithContext(ctx).Create(o).Error
}

func (r *MySQLOrderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	var o domain.Order
	if err := fwdb.DB.WithContext(ctx).First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *MySQLOrderRepository) GetByOrderNo(ctx context.Context, orderNo string) (*domain.Order, error) {
	var o domain.Order
	if err := fwdb.DB.WithContext(ctx).Where("order_no = ?", orderNo).First(&o).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *MySQLOrderRepository) Update(ctx context.Context, o *domain.Order) error {
	return fwdb.DB.WithContext(ctx).Save(o).Error
}

func (r *MySQLOrderRepository) ListByPassenger(ctx context.Context, passengerID int64) ([]*domain.Order, error) {
	var list []*domain.Order
	if err := fwdb.DB.WithContext(ctx).Where("passenger_id = ?", passengerID).Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
