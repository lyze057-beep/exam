package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
	fwredis "6/work/exam/internal/framwork/redis"
)

type OrderCache struct{}

func NewOrderCache() *OrderCache { return &OrderCache{} }

func (c *OrderCache) cacheKey(id int64) string { return "order:cache:" + fmtInt64(id) }

func fmtInt64(i int64) string { return fmt.Sprintf("%d", i) }

func (c *OrderCache) GetOrder(ctx context.Context, id int64) (*domain.Order, error) {
	key := c.cacheKey(id)
	bs, err := fwredis.Rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	var o domain.Order
	if err := json.Unmarshal(bs, &o); err != nil {
		return nil, err
	}
	return &o, nil
}

func (c *OrderCache) SetOrder(ctx context.Context, o *domain.Order) error {
	key := c.cacheKey(o.ID)
	bs, err := json.Marshal(o)
	if err != nil {
		return err
	}
	return fwredis.Rdb.Set(ctx, key, bs, 5*time.Minute).Err()
}

// ReserveIdempotency reserves a key for idempotency; returns true if reserved.
func (c *OrderCache) ReserveIdempotency(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return fwredis.Rdb.SetNX(ctx, key, "reserved", ttl).Result()
}

func (c *OrderCache) GetIdempotency(ctx context.Context, key string) (int64, error) {
	s, err := fwredis.Rdb.Get(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	// if value is "reserved" means reserved but not set to order id yet
	if s == "reserved" {
		return 0, nil
	}
	var id int64
	_, err = fmt.Sscanf(s, "%d", &id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (c *OrderCache) SetIdempotency(ctx context.Context, key string, orderID int64, ttl time.Duration) error {
	return fwredis.Rdb.Set(ctx, key, fmtInt64(orderID), ttl).Err()
}
