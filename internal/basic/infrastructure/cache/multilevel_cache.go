package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// L1Cache 本地进程缓存（LRU）
type L1Cache struct {
	cache *SimpleLRU
	mu    sync.RWMutex
}

// L2Cache Redis 缓存接口
type L2Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, keys ...string) (int64, error)
}

// L3Cache DB 缓存接口
type L3Cache interface {
	GetOrder(ctx context.Context, orderID int64) (interface{}, error)
}

// MultiLevelCache 多层缓存管理
type MultiLevelCache struct {
	l1 *L1Cache
	l2 L2Cache
	l3 L3Cache

	// BloomFilter for cache penetration protection
	bloomFilter map[int64]bool
	filterMu    sync.RWMutex
}

// NewL1Cache 创建 L1 本地缓存
func NewL1Cache(capacity int) *L1Cache {
	return &L1Cache{
		cache: NewSimpleLRU(capacity),
	}
}

// Get L1 缓存读取
func (c *L1Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cache.Get(key)
}

// Set L1 缓存写入
func (c *L1Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache.Add(key, value)
}

// Delete L1 缓存删除
func (c *L1Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache.Remove(key)
}

// Clear L1 缓存清空
func (c *L1Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache.Purge()
}

// NewMultiLevelCache 创建多层缓存
func NewMultiLevelCache(l1 *L1Cache, l2 L2Cache, l3 L3Cache) *MultiLevelCache {
	return &MultiLevelCache{
		l1:          l1,
		l2:          l2,
		l3:          l3,
		bloomFilter: make(map[int64]bool),
	}
}

// GetOrder 多层缓存获取订单
func (mlc *MultiLevelCache) GetOrder(ctx context.Context, orderID int64) (interface{}, error) {
	key := fmt.Sprintf("order:%d", orderID)

	// L1 缓存检查
	if val, ok := mlc.l1.Get(key); ok {
		return val, nil
	}

	// L2 缓存检查
	jsonStr, err := mlc.l2.Get(ctx, key)
	if err == nil && jsonStr != "" {
		mlc.l1.Set(key, jsonStr) // 回写 L1
		return jsonStr, nil
	}

	// BloomFilter 检查，防止穿透
	mlc.filterMu.RLock()
	exists := mlc.bloomFilter[orderID]
	mlc.filterMu.RUnlock()

	if !exists {
		return nil, nil // 订单不存在
	}

	// L3 数据库查询
	data, err := mlc.l3.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if data != nil {
		// 回写 L1 和 L2
		jsonBytes, _ := json.Marshal(data)
		mlc.l1.Set(key, string(jsonBytes))
		_ = mlc.l2.Set(ctx, key, string(jsonBytes), 24*time.Hour) // 24 小时过期
	}

	return data, nil
}

// SetOrder 多层缓存写入订单
func (mlc *MultiLevelCache) SetOrder(ctx context.Context, orderID int64, data interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("order:%d", orderID)
	jsonBytes, _ := json.Marshal(data)
	jsonStr := string(jsonBytes)

	// 写 L1
	mlc.l1.Set(key, jsonStr)

	// 写 L2
	if err := mlc.l2.Set(ctx, key, jsonStr, ttl); err != nil {
		return err
	}

	// 更新 BloomFilter
	mlc.filterMu.Lock()
	mlc.bloomFilter[orderID] = true
	mlc.filterMu.Unlock()

	return nil
}

// DeleteOrder 多层缓存删除订单
func (mlc *MultiLevelCache) DeleteOrder(ctx context.Context, orderID int64) error {
	key := fmt.Sprintf("order:%d", orderID)

	// 删除 L1
	mlc.l1.Delete(key)

	// 删除 L2
	_ = mlc.l2.Delete(ctx, key)

	// 从 BloomFilter 删除
	mlc.filterMu.Lock()
	delete(mlc.bloomFilter, orderID)
	mlc.filterMu.Unlock()

	return nil
}

// GetCurrentTrip 多层缓存获取当前行程
func (mlc *MultiLevelCache) GetCurrentTrip(ctx context.Context, passengerID int64) (interface{}, error) {
	key := fmt.Sprintf("trip:%d", passengerID)

	// L1 缓存检查
	if val, ok := mlc.l1.Get(key); ok {
		return val, nil
	}

	// L2 缓存检查
	jsonStr, err := mlc.l2.Get(ctx, key)
	if err == nil && jsonStr != "" {
		mlc.l1.Set(key, jsonStr)
		return jsonStr, nil
	}

	return nil, nil // 缓存未命中，需要查询 DB
}

// SetCurrentTrip 多层缓存写入当前行程
func (mlc *MultiLevelCache) SetCurrentTrip(ctx context.Context, passengerID int64, data interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("trip:%d", passengerID)
	jsonBytes, _ := json.Marshal(data)
	jsonStr := string(jsonBytes)

	// 写 L1
	mlc.l1.Set(key, jsonStr)

	// 写 L2
	return mlc.l2.Set(ctx, key, jsonStr, ttl)
}

// DeleteCurrentTrip 多层缓存删除当前行程
func (mlc *MultiLevelCache) DeleteCurrentTrip(ctx context.Context, passengerID int64) error {
	key := fmt.Sprintf("trip:%d", passengerID)

	// 删除 L1
	mlc.l1.Delete(key)

	// 删除 L2
	return mlc.l2.Delete(ctx, key)
}

// CacheStats 缓存统计信息
type CacheStats struct {
	L1Size     int     // L1 缓存大小
	L2Keys     int64   // L2 缓存键数
	HitRate    float64 // 整体命中率
	FilterSize int     // BloomFilter 大小
}

// GetStats 获取缓存统计
func (mlc *MultiLevelCache) GetStats(ctx context.Context) CacheStats {
	mlc.filterMu.RLock()
	filterSize := len(mlc.bloomFilter)
	mlc.filterMu.RUnlock()

	return CacheStats{
		L1Size:     mlc.l1.cache.Len(),
		FilterSize: filterSize,
	}
}

// WarmUp 缓存预热（启动时调用）
func (mlc *MultiLevelCache) WarmUp(ctx context.Context, orderIDs []int64) error {
	for _, orderID := range orderIDs {
		// 标记订单存在
		mlc.filterMu.Lock()
		mlc.bloomFilter[orderID] = true
		mlc.filterMu.Unlock()
	}
	return nil
}
