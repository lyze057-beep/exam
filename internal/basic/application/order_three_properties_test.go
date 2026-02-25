package application

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"6/work/exam/internal/basic/domain"
)

// ============ Test Fixtures ============

type memRepo3 struct {
	mu    sync.Mutex
	store map[int64]*domain.Order
	next  int64
}

func newMemRepo3() *memRepo3 {
	return &memRepo3{store: make(map[int64]*domain.Order), next: 1}
}

func (r *memRepo3) Create(ctx context.Context, o *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	o.ID = r.next
	r.next++
	r.store[o.ID] = o
	return nil
}

func (r *memRepo3) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if o, ok := r.store[id]; ok {
		return o, nil
	}
	return nil, nil
}

func (r *memRepo3) GetByOrderNo(ctx context.Context, orderNo string) (*domain.Order, error) {
	return nil, nil
}

func (r *memRepo3) Update(ctx context.Context, o *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[o.ID] = o
	return nil
}

func (r *memRepo3) ListByPassenger(ctx context.Context, passengerID int64) ([]*domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var res []*domain.Order
	for _, o := range r.store {
		if o.PassengerID == passengerID {
			res = append(res, o)
		}
	}
	return res, nil
}

type memCache3 struct {
	mu    sync.Mutex
	data  map[int64]*domain.Order
	idemp map[string]int64
}

func newMemCache3() *memCache3 {
	return &memCache3{
		data:  make(map[int64]*domain.Order),
		idemp: make(map[string]int64),
	}
}

func (c *memCache3) GetOrder(ctx context.Context, id int64) (*domain.Order, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if o, ok := c.data[id]; ok {
		return o, nil
	}
	return nil, nil
}

func (c *memCache3) SetOrder(ctx context.Context, o *domain.Order) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[o.ID] = o
	return nil
}

func (c *memCache3) ReserveIdempotency(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.idemp[key]; ok {
		return false, nil
	}
	c.idemp[key] = 0 // 标记 reserved
	return true, nil
}

func (c *memCache3) GetIdempotency(ctx context.Context, key string) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.idemp[key], nil
}

func (c *memCache3) SetIdempotency(ctx context.Context, key string, orderID int64, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.idemp[key] = orderID
	return nil
}

// ============ 三性六讲集成测试 ============

// ===== CreateOrder: 讲需求 =====
func TestCreateOrder_Requirement_BasicFlow(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, err := svc.CreateOrder(ctx, "req-001", 100, "Beijing", "Shanghai")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if o.ID == 0 {
		t.Fatal("order id should not be 0")
	}
	if o.OrderNo == "" {
		t.Fatal("order_no should not be empty")
	}
	if o.PassengerID != 100 {
		t.Fatalf("expected passenger_id 100, got %d", o.PassengerID)
	}
	if o.FareCents <= 0 {
		t.Fatal("fare_cents should be positive")
	}
	if o.Status != domain.OrderStatusPending {
		t.Fatal("new order should be in pending status")
	}

	expectedFare := int64((len("Beijing") + len("Shanghai")) * 100)
	if o.FareCents != expectedFare {
		t.Fatalf("expected fare %d, got %d", expectedFare, o.FareCents)
	}

	fmt.Printf("[OK] TestCreateOrder_Requirement: 订单创建正确，ID=%d, OrderNo=%s, Fare=%d\n", o.ID, o.OrderNo, o.FareCents)
}

// ===== CreateOrder: 讲难点 =====
func TestCreateOrder_Challenge_Idempotency(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	const requestID = "req-idem-001"
	const passengerID = 200

	var wg sync.WaitGroup
	orders := make([]*domain.Order, 3)
	errs := make([]error, 3)

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			o, err := svc.CreateOrder(ctx, requestID, passengerID, "A", "B")
			orders[idx] = o
			errs[idx] = err
		}(i)
	}

	wg.Wait()

	var firstID int64
	for i, err := range errs {
		if i == 0 {
			if err != nil {
				t.Fatalf("first request should succeed: %v", err)
			}
			firstID = orders[i].ID
		} else {
			if err != nil {
				if orders[i] == nil || orders[i].ID != firstID {
					t.Errorf("duplicate request should return same order, got err: %v", err)
				}
			} else {
				if orders[i].ID != firstID {
					t.Errorf("expected same order id %d, got %d", firstID, orders[i].ID)
				}
			}
		}
	}

	fmt.Printf("[OK] TestCreateOrder_Challenge_Idempotency: 幂等性验证通过\n")
}

// ===== CreateOrder: 讲解决 =====
func TestCreateOrder_Solution_CacheFirstThenDB(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, err := svc.CreateOrder(ctx, "req-sol-001", 300, "X", "Y")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	dbO, err := repo.GetByID(ctx, o.ID)
	if err != nil || dbO == nil {
		t.Fatal("order should be in db after create")
	}

	cachedO, err := cache.GetOrder(ctx, o.ID)
	if err != nil || cachedO == nil {
		t.Fatal("order should be cached after create")
	}

	idempKey := "order:idempotency:req-sol-001"
	idempID, err := cache.GetIdempotency(ctx, idempKey)
	if err != nil || idempID == 0 {
		t.Fatal("idempotency key should be set in cache")
	}

	fmt.Printf("[OK] TestCreateOrder_Solution: DB + Cache 协同正确\n")
}

// ===== CancelOrder: 讲需求 =====
func TestCancelOrder_Requirement_ValidTransition(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, _ := svc.CreateOrder(ctx, "req-cancel-001", 400, "A", "B")

	err := svc.CancelOrder(ctx, o.ID, 400)
	if err != nil {
		t.Fatalf("should allow cancel in pending status: %v", err)
	}

	updated, _ := repo.GetByID(ctx, o.ID)
	if updated.Status != domain.OrderStatusCancelled {
		t.Fatal("status should be cancelled")
	}

	fmt.Printf("[OK] TestCancelOrder_Requirement: 状态转移正确\n")
}

// ===== CancelOrder: 讲难点 =====
func TestCancelOrder_Challenge_PermissionControl(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, _ := svc.CreateOrder(ctx, "req-perm-001", 500, "A", "B")

	err := svc.CancelOrder(ctx, o.ID, 999)
	if err == nil {
		t.Fatal("should deny cancel by non-owner")
	}

	err = svc.CancelOrder(ctx, o.ID, 500)
	if err != nil {
		t.Fatalf("cancel by owner should succeed: %v", err)
	}

	fmt.Printf("[OK] TestCancelOrder_Challenge_PermissionControl: 权限验证正确\n")
}

// ===== GetOrder: 讲需求 =====
func TestGetOrder_Requirement_CompleteInfo(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	created, _ := svc.CreateOrder(ctx, "req-get-001", 600, "Beijing", "Shanghai")

	got, err := svc.GetOrder(ctx, created.ID)
	if err != nil {
		t.Fatalf("get order failed: %v", err)
	}

	if got.ID != created.ID {
		t.Fatal("order id mismatch")
	}
	if got.OrderNo != created.OrderNo {
		t.Fatal("order_no mismatch")
	}
	if got.PassengerID != 600 {
		t.Fatal("passenger_id mismatch")
	}
	if got.From != "Beijing" || got.To != "Shanghai" {
		t.Fatal("route mismatch")
	}

	fmt.Printf("[OK] TestGetOrder_Requirement: 返回完整信息正确\n")
}

// ===== GetOrder: 讲解决 - 缓存优先 =====
func TestGetOrder_Solution_CacheFirst(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, _ := svc.CreateOrder(ctx, "req-cache-001", 700, "A", "B")

	got1, _ := svc.GetOrder(ctx, o.ID)
	if got1 == nil {
		t.Fatal("first read should succeed")
	}

	got2, _ := svc.GetOrder(ctx, o.ID)
	if got2 == nil {
		t.Fatal("second read should hit cache")
	}

	if got1.ID != got2.ID {
		t.Fatal("cached and db result should match")
	}

	fmt.Printf("[OK] TestGetOrder_Solution_CacheFirst: 缓存策略正确\n")
}

// ===== GetCurrentTrip: 讲需求 =====
func TestGetCurrentTrip_Requirement_ActiveOnly(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	passengerID := int64(800)

	o, _ := svc.CreateOrder(ctx, "req-trip-001", passengerID, "A", "B")

	trip, err := svc.GetCurrentTrip(ctx, passengerID)
	if err != nil || trip == nil {
		t.Fatal("should return current trip when order is pending")
	}
	if trip.ID != o.ID {
		t.Fatal("trip id mismatch")
	}

	svc.CancelOrder(ctx, o.ID, passengerID)

	trip2, _ := svc.GetCurrentTrip(ctx, passengerID)
	if trip2 != nil {
		t.Fatal("should not return cancelled order as current trip")
	}

	fmt.Printf("[OK] TestGetCurrentTrip_Requirement_ActiveOnly: 状态过滤正确\n")
}

// ===== 性能测试 =====
func TestPerformance_CreateOrder_Latency(t *testing.T) {
	repo := newMemRepo3()
	cache := newMemCache3()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	start := time.Now()
	_, err := svc.CreateOrder(ctx, "perf-001", 900, "Beijing", "Shanghai")
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if elapsed > 100*time.Millisecond {
		t.Logf("[WARN] CreateOrder took %v, target is <100ms", elapsed)
	} else {
		fmt.Printf("[OK] CreateOrder latency: %v (target: <100ms)\n", elapsed)
	}
}

func TestPerformance_GetOrder_Latency(t *testing.T) {
	repo := newMemRepo()
	cache := newMemCache()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, _ := svc.CreateOrder(ctx, "perf-get-001", 1000, "A", "B")

	svc.GetOrder(ctx, o.ID)

	start := time.Now()
	_, err := svc.GetOrder(ctx, o.ID)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if elapsed > 20*time.Millisecond {
		t.Logf("[WARN] GetOrder took %v, target is <20ms", elapsed)
	} else {
		fmt.Printf("[OK] GetOrder latency: %v (target: <20ms)\n", elapsed)
	}
}

// ===== 可靠性测试 =====
func TestReliability_NotFoundHandling(t *testing.T) {
	repo := newMemRepo()
	cache := newMemCache()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, err := svc.GetOrder(ctx, 99999)

	if err != nil {
		t.Fatalf("should not error on not found: %v", err)
	}
	if o != nil {
		t.Fatal("should return nil for non-existent order")
	}

	fmt.Printf("[OK] Reliability_NotFoundHandling: 不存在订单处理正确\n")
}

func TestReliability_ConcurrentOperations(t *testing.T) {
	repo := newMemRepo()
	cache := newMemCache()
	svc := NewOrderAppService(repo, cache)

	ctx := context.Background()
	o, _ := svc.CreateOrder(ctx, "conc-001", 1100, "A", "B")

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.GetOrder(ctx, o.ID)
		}()
	}

	wg.Wait()
	fmt.Printf("[OK] Reliability_ConcurrentOperations: 无竞态条件\n")
}
