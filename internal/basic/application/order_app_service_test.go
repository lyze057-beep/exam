package application

import (
	"context"
	"fmt"
	"testing"
	"time"

	"6/work/exam/internal/basic/domain"
)

// in-memory repo for tests
type memRepo struct {
	store map[int64]*domain.Order
	next  int64
}

func newMemRepo() *memRepo { return &memRepo{store: map[int64]*domain.Order{}, next: 1} }
func (r *memRepo) Create(ctx context.Context, o *domain.Order) error {
	o.ID = r.next
	r.next++
	r.store[o.ID] = o
	return nil
}
func (r *memRepo) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	if o, ok := r.store[id]; ok {
		return o, nil
	}
	return nil, nil
}
func (r *memRepo) GetByOrderNo(ctx context.Context, orderNo string) (*domain.Order, error) {
	return nil, nil
}
func (r *memRepo) Update(ctx context.Context, o *domain.Order) error { r.store[o.ID] = o; return nil }
func (r *memRepo) ListByPassenger(ctx context.Context, passengerID int64) ([]*domain.Order, error) {
	var res []*domain.Order
	for _, o := range r.store {
		if o.PassengerID == passengerID {
			res = append(res, o)
		}
	}
	return res, nil
}

// in-memory cache
type memCache struct {
	orders map[int64]*domain.Order
	idemp  map[string]string
}

func newMemCache() *memCache {
	return &memCache{orders: map[int64]*domain.Order{}, idemp: map[string]string{}}
}
func (c *memCache) GetOrder(ctx context.Context, id int64) (*domain.Order, error) {
	if o, ok := c.orders[id]; ok {
		return o, nil
	}
	return nil, nil
}
func (c *memCache) SetOrder(ctx context.Context, o *domain.Order) error {
	c.orders[o.ID] = o
	return nil
}
func (c *memCache) ReserveIdempotency(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if _, ok := c.idemp[key]; ok {
		return false, nil
	}
	c.idemp[key] = "reserved"
	return true, nil
}
func (c *memCache) GetIdempotency(ctx context.Context, key string) (int64, error) {
	if v, ok := c.idemp[key]; ok {
		if v == "reserved" {
			return 0, nil
		}
		var id int64
		_, err := fmt.Sscanf(v, "%d", &id)
		if err != nil {
			return 0, err
		}
		return id, nil
	}
	return 0, nil
}
func (c *memCache) SetIdempotency(ctx context.Context, key string, orderID int64, ttl time.Duration) error {
	s := fmt.Sprintf("%d", orderID)
	c.idemp[key] = s
	fmt.Printf("[memCache] SetIdempotency %s -> %s\n", key, s)
	return nil
}

func TestCreateOrder_Idempotent(t *testing.T) {
	repo := newMemRepo()
	cache := newMemCache()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o1, err := svc.CreateOrder(ctx, "req-123", 11, "A", "B")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if o1.ID == 0 {
		t.Fatalf("invalid id")
	}

	// duplicate request should return existing order
	o2, err := svc.CreateOrder(ctx, "req-123", 11, "A", "B")
	if err != nil {
		t.Fatalf("duplicate should not error but return existing: %v", err)
	}
	if o2.ID != o1.ID {
		t.Fatalf("expected same order id, got %d vs %d", o2.ID, o1.ID)
	}
}

func TestCancelOrder_Permission(t *testing.T) {
	repo := newMemRepo()
	cache := newMemCache()
	svc := NewOrderAppService(repo, cache)
	ctx := context.Background()
	o, _ := svc.CreateOrder(ctx, "req-xx", 22, "from", "to")
	// attempt cancel by other passenger
	if err := svc.CancelOrder(ctx, o.ID, 33); err == nil {
		t.Fatalf("expected permission denied")
	}
	// cancel by owner
	if err := svc.CancelOrder(ctx, o.ID, 22); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
}
