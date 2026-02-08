package domain

import "context"

// OrderRepository defines persistence operations for orders.
type OrderRepository interface {
	Create(ctx context.Context, o *Order) error
	GetByID(ctx context.Context, id int64) (*Order, error)
	GetByOrderNo(ctx context.Context, orderNo string) (*Order, error)
	Update(ctx context.Context, o *Order) error
	ListByPassenger(ctx context.Context, passengerID int64) ([]*Order, error)
}
