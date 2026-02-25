package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// OrderCache defines cache operations used by application layer.
type OrderCache interface {
	GetOrder(ctx context.Context, id int64) (*domain.Order, error)
	SetOrder(ctx context.Context, o *domain.Order) error
	ReserveIdempotency(ctx context.Context, key string, ttl time.Duration) (bool, error)
	// GetIdempotency returns stored order id for the idempotency key, 0 if not set
	GetIdempotency(ctx context.Context, key string) (int64, error)
	// SetIdempotency associates the idempotency key with an order id
	SetIdempotency(ctx context.Context, key string, orderID int64, ttl time.Duration) error
}

// OrderAppService contains business logic for orders.
type OrderAppService struct {
	repo  domain.OrderRepository
	cache OrderCache
}

func NewOrderAppService(r domain.OrderRepository, c OrderCache) *OrderAppService {
	return &OrderAppService{repo: r, cache: c}
}

// CreateOrder creates a new realtime taxi order.
func (s *OrderAppService) CreateOrder(ctx context.Context, requestID string, passengerID int64, from, to string) (*domain.Order, error) {
	if passengerID == 0 || from == "" || to == "" {
		return nil, errors.New("invalid params")
	}

	// 幂等性：基于 requestID 保证唯一
	idempKey := ""
	if requestID != "" {
		idempKey = "order:idempotency:" + requestID
		ok, err := s.cache.ReserveIdempotency(ctx, idempKey, 2*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("idempotency reserve failed: %w", err)
		}
		if !ok {
			// duplicate: try to fetch existing order id
			if oid, err2 := s.cache.GetIdempotency(ctx, idempKey); err2 == nil && oid != 0 {
				if existing, err3 := s.repo.GetByID(ctx, oid); err3 == nil && existing != nil {
					return existing, nil
				}
			}
			return nil, errors.New("duplicate request")
		}
	}

	// 简单费用计算：按字符串长度模拟距离
	fare := int64(len(from)+len(to)) * 100 // 100 分每长度单位

	now := time.Now()
	o := &domain.Order{
		OrderNo:     fmt.Sprintf("ORD%v%04d", now.Unix(), passengerID%10000),
		PassengerID: passengerID,
		From:        from,
		To:          to,
		FareCents:   fare,
		Status:      domain.OrderStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, o); err != nil {
		return nil, err
	}
	// 缓存写入
	_ = s.cache.SetOrder(ctx, o)
	if idempKey != "" {
		_ = s.cache.SetIdempotency(ctx, idempKey, o.ID, 24*time.Hour)
	}
	return o, nil
}

// CancelOrder cancels an order if allowed.
func (s *OrderAppService) CancelOrder(ctx context.Context, orderID, passengerID int64) error {
	o, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if o == nil {
		return errors.New("order not found")
	}
	if o.PassengerID != passengerID {
		return errors.New("permission denied")
	}
	// 只有特定状态可取消
	if !(o.Status == domain.OrderStatusPending || o.Status == domain.OrderStatusAccepted) {
		return errors.New("cannot cancel in current status")
	}
	o.Status = domain.OrderStatusCancelled
	o.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, o); err != nil {
		return err
	}
	_ = s.cache.SetOrder(ctx, o)
	return nil
}

func (s *OrderAppService) GetOrder(ctx context.Context, orderID int64) (*domain.Order, error) {
	// first try cache
	if o, err := s.cache.GetOrder(ctx, orderID); err == nil && o != nil {
		return o, nil
	}
	return s.repo.GetByID(ctx, orderID)
}

// GetCurrentTrip returns current active order for passenger
func (s *OrderAppService) GetCurrentTrip(ctx context.Context, passengerID int64) (*domain.Order, error) {
	// naive implementation: list and find non-terminal order
	list, err := s.repo.ListByPassenger(ctx, passengerID)
	if err != nil {
		return nil, err
	}
	for _, o := range list {
		if o.Status == domain.OrderStatusPending || o.Status == domain.OrderStatusAccepted || o.Status == domain.OrderStatusArriving || o.Status == domain.OrderStatusOnTrip {
			return o, nil
		}
	}
	return nil, nil
}

// AcceptOrder 司机接单
func (s *OrderAppService) AcceptOrder(ctx context.Context, orderID, driverID int64) error {
	o, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if o == nil {
		return errors.New("order not found")
	}
	if o.Status != domain.OrderStatusPending {
		return errors.New("order is not pending")
	}

	o.DriverID = driverID
	o.Status = domain.OrderStatusAccepted
	o.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, o); err != nil {
		return err
	}
	_ = s.cache.SetOrder(ctx, o)
	return nil
}

// ArrivePickup 司机到达接驾地点
func (s *OrderAppService) ArrivePickup(ctx context.Context, orderID, driverID int64) error {
	o, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if o == nil {
		return errors.New("order not found")
	}
	if o.DriverID != driverID {
		return errors.New("permission denied")
	}
	if o.Status != domain.OrderStatusAccepted {
		return errors.New("order is not accepted")
	}

	o.Status = domain.OrderStatusArriving
	o.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, o); err != nil {
		return err
	}
	_ = s.cache.SetOrder(ctx, o)
	return nil
}

// StartTrip 开始行程
func (s *OrderAppService) StartTrip(ctx context.Context, orderID, driverID int64) error {
	o, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if o == nil {
		return errors.New("order not found")
	}
	if o.DriverID != driverID {
		return errors.New("permission denied")
	}
	if o.Status != domain.OrderStatusArriving {
		return errors.New("driver has not arrived")
	}

	o.Status = domain.OrderStatusOnTrip
	o.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, o); err != nil {
		return err
	}
	_ = s.cache.SetOrder(ctx, o)
	return nil
}

// CompleteOrder 完成订单
func (s *OrderAppService) CompleteOrder(ctx context.Context, orderID, driverID int64) error {
	o, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if o == nil {
		return errors.New("order not found")
	}
	if o.DriverID != driverID {
		return errors.New("permission denied")
	}
	if o.Status != domain.OrderStatusOnTrip {
		return errors.New("trip has not started")
	}

	o.Status = domain.OrderStatusCompleted
	o.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, o); err != nil {
		return err
	}
	_ = s.cache.SetOrder(ctx, o)
	return nil
}

// UpdateOrderStatus 更新订单状态（通用方法）
func (s *OrderAppService) UpdateOrderStatus(ctx context.Context, orderID int64, status domain.OrderStatus) error {
	o, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	if o == nil {
		return errors.New("order not found")
	}

	o.Status = status
	o.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, o); err != nil {
		return err
	}
	_ = s.cache.SetOrder(ctx, o)
	return nil
}
