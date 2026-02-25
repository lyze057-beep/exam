package cache

import (
	"container/list"
	"sync"
)

// SimpleLRU 简单的 LRU 缓存实现
type SimpleLRU struct {
	capacity int
	cache    map[string]*list.Element
	ll       *list.List
	mu       sync.RWMutex
}

type entry struct {
	key   string
	value interface{}
}

// NewSimpleLRU 创建一个新的 LRU 缓存
func NewSimpleLRU(capacity int) *SimpleLRU {
	return &SimpleLRU{
		capacity: capacity,
		cache:    make(map[string]*list.Element),
		ll:       list.New(),
	}
}

// Get 获取缓存值
func (c *SimpleLRU) Get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.cache[key]; ok {
		c.ll.MoveToFront(elem)
		return elem.Value.(*entry).value, true
	}
	return nil, false
}

// Add 添加缓存值
func (c *SimpleLRU) Add(key string, value interface{}) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.cache[key]; ok {
		c.ll.MoveToFront(elem)
		elem.Value.(*entry).value = value
		return false
	}

	elem := c.ll.PushFront(&entry{key, value})
	c.cache[key] = elem

	if c.ll.Len() > c.capacity {
		c.removeOldest()
	}
	return true
}

// removeOldest 移除最旧的缓存项
func (c *SimpleLRU) removeOldest() {
	elem := c.ll.Back()
	if elem != nil {
		c.removeElement(elem)
	}
}

// removeElement 移除指定的缓存项
func (c *SimpleLRU) removeElement(elem *list.Element) {
	c.ll.Remove(elem)
	kv := elem.Value.(*entry)
	delete(c.cache, kv.key)
}

// Len 返回缓存项数量
func (c *SimpleLRU) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ll.Len()
}

// Remove 移除指定键的缓存项
func (c *SimpleLRU) Remove(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.cache[key]; ok {
		c.removeElement(elem)
		return true
	}
	return false
}

// Purge 清空所有缓存项
func (c *SimpleLRU) Purge() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, elem := range c.cache {
		c.ll.Remove(elem)
	}
	c.cache = make(map[string]*list.Element)
	c.ll.Init()
}
