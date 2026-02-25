package event

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"6/work/exam/internal/basic/domain"

	"github.com/redis/go-redis/v9"
)

// RedisEventBus Redis事件总线
type RedisEventBus struct {
	redisClient *redis.Client
	handlers    map[string][]domain.EventHandler
	mu          sync.RWMutex
	stopCh      chan struct{}
}

// NewRedisEventBus 创建Redis事件总线
func NewRedisEventBus(redisClient *redis.Client) domain.EventBus {
	return &RedisEventBus{
		redisClient: redisClient,
		handlers:    make(map[string][]domain.EventHandler),
		stopCh:      make(chan struct{}),
	}
}

// Publish 发布事件
func (b *RedisEventBus) Publish(ctx context.Context, event domain.Event) error {
	envelope, err := domain.WrapEvent(event)
	if err != nil {
		return fmt.Errorf("failed to wrap event: %w", err)
	}

	data, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// 使用Redis Stream发布事件
	streamKey := fmt.Sprintf("events:%s", event.GetEventType())
	return b.redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: streamKey,
		Values: map[string]interface{}{
			"data": string(data),
		},
	}).Err()
}

// Subscribe 订阅事件
func (b *RedisEventBus) Subscribe(handler domain.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, eventType := range handler.GetEventTypes() {
		b.handlers[eventType] = append(b.handlers[eventType], handler)
	}

	return nil
}

// Unsubscribe 取消订阅
func (b *RedisEventBus) Unsubscribe(handler domain.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, eventType := range handler.GetEventTypes() {
		handlers := b.handlers[eventType]
		for i, h := range handlers {
			if h == handler {
				b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
				break
			}
		}
	}

	return nil
}

// Start 启动事件消费
func (b *RedisEventBus) Start(ctx context.Context) {
	// 为每种事件类型启动消费者
	for eventType := range b.handlers {
		go b.consumeEvents(ctx, eventType)
	}
}

// Stop 停止事件消费
func (b *RedisEventBus) Stop() {
	close(b.stopCh)
}

// consumeEvents 消费事件
func (b *RedisEventBus) consumeEvents(ctx context.Context, eventType string) {
	streamKey := fmt.Sprintf("events:%s", eventType)
	groupName := "event_consumers"
	consumerName := fmt.Sprintf("consumer_%s", eventType)

	// 创建消费者组
	_ = b.redisClient.XGroupCreateMkStream(ctx, streamKey, groupName, "$").Err()

	for {
		select {
		case <-ctx.Done():
			return
		case <-b.stopCh:
			return
		default:
			// 读取事件
			streams, err := b.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    groupName,
				Consumer: consumerName,
				Streams:  []string{streamKey, ">"},
				Count:    10,
				Block:    0,
			}).Result()

			if err != nil {
				continue
			}

			for _, stream := range streams {
				for _, message := range stream.Messages {
					b.processMessage(ctx, eventType, message)
				}
			}
		}
	}
}

// processMessage 处理消息
func (b *RedisEventBus) processMessage(ctx context.Context, eventType string, message redis.XMessage) {
	data, ok := message.Values["data"].(string)
	if !ok {
		return
	}

	var envelope domain.EventEnvelope
	if err := json.Unmarshal([]byte(data), &envelope); err != nil {
		return
	}

	// 反序列化为具体事件
	event, err := b.deserializeEvent(&envelope)
	if err != nil {
		return
	}

	// 分发事件给处理器
	b.mu.RLock()
	handlers := b.handlers[eventType]
	b.mu.RUnlock()

	for _, handler := range handlers {
		_ = handler.Handle(ctx, event)
	}

	// 确认消息
	streamKey := fmt.Sprintf("events:%s", eventType)
	_ = b.redisClient.XAck(ctx, streamKey, "event_consumers", message.ID).Err()
}

// deserializeEvent 反序列化事件
func (b *RedisEventBus) deserializeEvent(envelope *domain.EventEnvelope) (domain.Event, error) {
	switch envelope.EventType {
	case "order_created":
		var event domain.OrderCreatedEvent
		if err := json.Unmarshal(envelope.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_assigned":
		var event domain.OrderAssignedEvent
		if err := json.Unmarshal(envelope.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_status_changed":
		var event domain.OrderStatusChangedEvent
		if err := json.Unmarshal(envelope.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_cancelled":
		var event domain.OrderCancelledEvent
		if err := json.Unmarshal(envelope.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	case "order_completed":
		var event domain.OrderCompletedEvent
		if err := json.Unmarshal(envelope.Payload, &event); err != nil {
			return nil, err
		}
		return &event, nil
	default:
		return nil, fmt.Errorf("unknown event type: %s", envelope.EventType)
	}
}

// InMemoryEventBus 内存事件总线（用于测试）
type InMemoryEventBus struct {
	handlers map[string][]domain.EventHandler
	mu       sync.RWMutex
}

// NewInMemoryEventBus 创建内存事件总线
func NewInMemoryEventBus() domain.EventBus {
	return &InMemoryEventBus{
		handlers: make(map[string][]domain.EventHandler),
	}
}

// Publish 发布事件
func (b *InMemoryEventBus) Publish(ctx context.Context, event domain.Event) error {
	b.mu.RLock()
	handlers := b.handlers[event.GetEventType()]
	b.mu.RUnlock()

	for _, handler := range handlers {
		go handler.Handle(ctx, event)
	}

	return nil
}

// Subscribe 订阅事件
func (b *InMemoryEventBus) Subscribe(handler domain.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, eventType := range handler.GetEventTypes() {
		b.handlers[eventType] = append(b.handlers[eventType], handler)
	}

	return nil
}

// Unsubscribe 取消订阅
func (b *InMemoryEventBus) Unsubscribe(handler domain.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, eventType := range handler.GetEventTypes() {
		handlers := b.handlers[eventType]
		for i, h := range handlers {
			if h == handler {
				b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
				break
			}
		}
	}

	return nil
}
