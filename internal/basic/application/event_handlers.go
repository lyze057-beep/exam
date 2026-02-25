package application

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"6/work/exam/internal/basic/domain"
)

// OrderEventHandler 订单事件处理器
type OrderEventHandler struct {
	notificationService *NotificationAppService
	orderService        *OrderAppService
}

// NewOrderEventHandler 创建订单事件处理器
func NewOrderEventHandler(notificationService *NotificationAppService, orderService *OrderAppService) *OrderEventHandler {
	return &OrderEventHandler{
		notificationService: notificationService,
		orderService:        orderService,
	}
}

// Handle 处理事件
func (h *OrderEventHandler) Handle(ctx context.Context, event domain.Event) error {
	switch e := event.(type) {
	case *domain.OrderCreatedEvent:
		return h.handleOrderCreated(ctx, e)
	case *domain.OrderAssignedEvent:
		return h.handleOrderAssigned(ctx, e)
	case *domain.OrderStatusChangedEvent:
		return h.handleOrderStatusChanged(ctx, e)
	case *domain.OrderCancelledEvent:
		return h.handleOrderCancelled(ctx, e)
	case *domain.OrderCompletedEvent:
		return h.handleOrderCompleted(ctx, e)
	default:
		return fmt.Errorf("unknown event type: %T", event)
	}
}

// GetEventTypes 获取支持的事件类型
func (h *OrderEventHandler) GetEventTypes() []string {
	return []string{
		"order_created",
		"order_assigned",
		"order_status_changed",
		"order_cancelled",
		"order_completed",
	}
}

// handleOrderCreated 处理订单创建事件
func (h *OrderEventHandler) handleOrderCreated(ctx context.Context, event *domain.OrderCreatedEvent) error {
	log.Printf("[Event] Order created: %s", event.OrderNo)

	// 发送通知给乘客
	if h.notificationService != nil {
		_ = h.notificationService.SendPush(ctx, event.PassengerID,
			"订单已创建",
			fmt.Sprintf("您的订单 %s 已创建成功，正在为您寻找司机", event.OrderNo),
			map[string]string{
				"order_no": event.OrderNo,
				"type":     "order_created",
			})
	}

	return nil
}

// handleOrderAssigned 处理订单分配事件
func (h *OrderEventHandler) handleOrderAssigned(ctx context.Context, event *domain.OrderAssignedEvent) error {
	log.Printf("[Event] Order assigned: %s to driver %d", event.OrderNo, event.DriverID)

	// 发送通知给司机
	if h.notificationService != nil {
		_ = h.notificationService.SendPush(ctx, event.DriverID,
			"新订单",
			fmt.Sprintf("您有一个新订单 %s", event.OrderNo),
			map[string]string{
				"order_no": event.OrderNo,
				"type":     "order_assigned",
			})
	}

	return nil
}

// handleOrderStatusChanged 处理订单状态变更事件
func (h *OrderEventHandler) handleOrderStatusChanged(ctx context.Context, event *domain.OrderStatusChangedEvent) error {
	log.Printf("[Event] Order status changed: %s from %s to %s",
		event.OrderNo, event.OldStatus, event.NewStatus)

	// 根据新状态发送不同通知
	if h.notificationService != nil {
		var title, content string
		switch event.NewStatus {
		case "driver_arrived":
			title = "司机已到达"
			content = "司机已到达上车地点，请尽快上车"
		case "in_progress":
			title = "行程开始"
			content = "行程已开始，祝您一路平安"
		case "completed":
			title = "行程结束"
			content = fmt.Sprintf("行程已结束，订单 %s 已完成", event.OrderNo)
		default:
			return nil
		}

		// 这里需要获取订单的乘客ID，简化处理
		_ = title
		_ = content
		// _ = h.notificationService.SendPush(ctx, passengerID, title, content, nil)
	}

	return nil
}

// handleOrderCancelled 处理订单取消事件
func (h *OrderEventHandler) handleOrderCancelled(ctx context.Context, event *domain.OrderCancelledEvent) error {
	log.Printf("[Event] Order cancelled: %s, reason: %s", event.OrderNo, event.Reason)

	// 发送取消通知
	if h.notificationService != nil {
		_ = h.notificationService.SendPush(ctx, event.ByUserID,
			"订单已取消",
			fmt.Sprintf("订单 %s 已取消，原因：%s", event.OrderNo, event.Reason),
			map[string]string{
				"order_no": event.OrderNo,
				"type":     "order_cancelled",
			})
	}

	return nil
}

// handleOrderCompleted 处理订单完成事件
func (h *OrderEventHandler) handleOrderCompleted(ctx context.Context, event *domain.OrderCompletedEvent) error {
	log.Printf("[Event] Order completed: %s, fare: %.2f", event.OrderNo, event.ActualFare)

	// 这里可以触发支付、积分计算等操作
	return nil
}

// LoggingEventHandler 日志事件处理器
type LoggingEventHandler struct{}

// NewLoggingEventHandler 创建日志事件处理器
func NewLoggingEventHandler() *LoggingEventHandler {
	return &LoggingEventHandler{}
}

// Handle 处理事件
func (h *LoggingEventHandler) Handle(ctx context.Context, event domain.Event) error {
	data, _ := json.Marshal(event)
	log.Printf("[EventLog] Type: %s, ID: %s, Data: %s",
		event.GetEventType(), event.GetEventID(), string(data))
	return nil
}

// GetEventTypes 获取支持的事件类型
func (h *LoggingEventHandler) GetEventTypes() []string {
	return []string{
		"order_created",
		"order_assigned",
		"order_status_changed",
		"order_cancelled",
		"order_completed",
		"driver_location_updated",
		"payment_completed",
	}
}

// AnalyticsEventHandler 分析事件处理器
type AnalyticsEventHandler struct {
	// 可以注入分析服务
}

// NewAnalyticsEventHandler 创建分析事件处理器
func NewAnalyticsEventHandler() *AnalyticsEventHandler {
	return &AnalyticsEventHandler{}
}

// Handle 处理事件
func (h *AnalyticsEventHandler) Handle(ctx context.Context, event domain.Event) error {
	// 将事件发送到分析系统（如Kafka、Elasticsearch等）
	// 这里简化处理，只打印日志
	log.Printf("[Analytics] Event: %s, Aggregate: %s:%s",
		event.GetEventType(), event.GetAggregateType(), event.GetAggregateID())
	return nil
}

// GetEventTypes 获取支持的事件类型
func (h *AnalyticsEventHandler) GetEventTypes() []string {
	return []string{
		"order_created",
		"order_completed",
		"order_cancelled",
	}
}

// EventSourcingHandler 事件溯源处理器
type EventSourcingHandler struct {
	eventStore domain.EventStore
}

// NewEventSourcingHandler 创建事件溯源处理器
func NewEventSourcingHandler(eventStore domain.EventStore) *EventSourcingHandler {
	return &EventSourcingHandler{eventStore: eventStore}
}

// Handle 处理事件
func (h *EventSourcingHandler) Handle(ctx context.Context, event domain.Event) error {
	// 将事件保存到事件存储
	return h.eventStore.SaveEvent(ctx, event)
}

// GetEventTypes 获取支持的事件类型
func (h *EventSourcingHandler) GetEventTypes() []string {
	return []string{
		"order_created",
		"order_assigned",
		"order_status_changed",
		"order_cancelled",
		"order_completed",
		"driver_location_updated",
		"payment_completed",
	}
}
