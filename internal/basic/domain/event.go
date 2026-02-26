package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Event 领域事件接口
type Event interface {
	GetEventID() string
	GetEventType() string
	GetAggregateID() string
	GetAggregateType() string
	GetTimestamp() time.Time
	GetVersion() int
}

// BaseEvent 基础事件结构
type BaseEvent struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	AggregateID   string    `json:"aggregate_id"`
	AggregateType string    `json:"aggregate_type"`
	Timestamp     time.Time `json:"timestamp"`
	Version       int       `json:"version"`
}

// GetEventID 获取事件ID
func (e *BaseEvent) GetEventID() string {
	return e.EventID
}

// GetEventType 获取事件类型
func (e *BaseEvent) GetEventType() string {
	return e.EventType
}

// GetAggregateID 获取聚合根ID
func (e *BaseEvent) GetAggregateID() string {
	return e.AggregateID
}

// GetAggregateType 获取聚合根类型
func (e *BaseEvent) GetAggregateType() string {
	return e.AggregateType
}

// GetTimestamp 获取时间戳
func (e *BaseEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

// GetVersion 获取版本
func (e *BaseEvent) GetVersion() int {
	return e.Version
}

// NewBaseEvent 创建基础事件
func NewBaseEvent(eventType, aggregateID, aggregateType string, version int) BaseEvent {
	return BaseEvent{
		EventID:       uuid.New().String(),
		EventType:     eventType,
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		Timestamp:     time.Now(),
		Version:       version,
	}
}

// OrderCreatedEvent 订单创建事件
type OrderCreatedEvent struct {
	BaseEvent
	OrderNo       string  `json:"order_no"`
	PassengerID   int64   `json:"passenger_id"`
	DriverID      int64   `json:"driver_id,omitempty"`
	FromAddress   string  `json:"from_address"`
	ToAddress     string  `json:"to_address"`
	FromLat       float64 `json:"from_lat"`
	FromLon       float64 `json:"from_lon"`
	ToLat         float64 `json:"to_lat"`
	ToLon         float64 `json:"to_lon"`
	EstimatedFare float64 `json:"estimated_fare"`
}

// OrderAssignedEvent 订单分配事件
type OrderAssignedEvent struct {
	BaseEvent
	OrderNo    string `json:"order_no"`
	DriverID   int64  `json:"driver_id"`
	DriverName string `json:"driver_name"`
}

// OrderStatusChangedEvent 订单状态变更事件
type OrderStatusChangedEvent struct {
	BaseEvent
	OrderNo   string `json:"order_no"`
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
	Reason    string `json:"reason,omitempty"`
}

// OrderCancelledEvent 订单取消事件
type OrderCancelledEvent struct {
	BaseEvent
	OrderNo  string `json:"order_no"`
	Reason   string `json:"reason"`
	ByUserID int64  `json:"by_user_id"`
}

// OrderCompletedEvent 订单完成事件
type OrderCompletedEvent struct {
	BaseEvent
	OrderNo         string  `json:"order_no"`
	ActualFare      float64 `json:"actual_fare"`
	Distance        float64 `json:"distance"`
	Duration        int     `json:"duration"`
	DriverRating    int     `json:"driver_rating,omitempty"`
	PassengerRating int     `json:"passenger_rating,omitempty"`
}

// DriverLocationUpdatedEvent 司机位置更新事件
type DriverLocationUpdatedEvent struct {
	BaseEvent
	DriverID  int64   `json:"driver_id"`
	OrderID   int64   `json:"order_id,omitempty"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// PaymentCompletedEvent 支付完成事件
type PaymentCompletedEvent struct {
	BaseEvent
	OrderNo       string  `json:"order_no"`
	PaymentNo     string  `json:"payment_no"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
}

// WalletRechargedEvent 钱包充值事件
type WalletRechargedEvent struct {
	BaseEvent
	UserID  int64   `json:"user_id"`
	Amount  float64 `json:"amount"`
	Balance float64 `json:"balance"`
}

// WalletPaymentCompletedEvent 钱包支付完成事件
type WalletPaymentCompletedEvent struct {
	BaseEvent
	OrderNo string  `json:"order_no"`
	Amount  float64 `json:"amount"`
	Balance float64 `json:"balance"`
}

// WalletRefundedEvent 钱包退款事件
type WalletRefundedEvent struct {
	BaseEvent
	OrderNo string  `json:"order_no"`
	Amount  float64 `json:"amount"`
	Balance float64 `json:"balance"`
}

// DriverIncomeReceivedEvent 司机收入到账事件
type DriverIncomeReceivedEvent struct {
	BaseEvent
	DriverID int64   `json:"driver_id"`
	OrderNo  string  `json:"order_no"`
	Amount   float64 `json:"amount"`
	Balance  float64 `json:"balance"`
}

// OrderRatedEvent 订单评价事件
type OrderRatedEvent struct {
	BaseEvent
	OrderNo  string `json:"order_no"`
	UserType string `json:"user_type"`
	Rating   int    `json:"rating"`
}

// ComplaintCreatedEvent 投诉创建事件
type ComplaintCreatedEvent struct {
	BaseEvent
	OrderNo string `json:"order_no"`
	UserID  int64  `json:"user_id"`
	Reason  string `json:"reason"`
}

// SupportTicketCreatedEvent 客服工单创建事件
type SupportTicketCreatedEvent struct {
	BaseEvent
	TicketNo string `json:"ticket_no"`
	UserID   int64  `json:"user_id"`
	Type     string `json:"type"`
}

// SupportTicketResolvedEvent 客服工单解决事件
type SupportTicketResolvedEvent struct {
	BaseEvent
	TicketNo string `json:"ticket_no"`
	UserID   int64  `json:"user_id"`
}

// TipPaidEvent 打赏支付事件
type TipPaidEvent struct {
	BaseEvent
	TipNo       string  `json:"tip_no"`
	OrderID     int64   `json:"order_id"`
	OrderNo     string  `json:"order_no"`
	PassengerID int64   `json:"passenger_id"`
	DriverID    int64   `json:"driver_id"`
	Amount      float64 `json:"amount"`
	Message     string  `json:"message"`
}

// BillCreatedEvent 账单创建事件
type BillCreatedEvent struct {
	BaseEvent
	BillNo      string  `json:"bill_no"`
	OrderID     int64   `json:"order_id"`
	OrderNo     string  `json:"order_no"`
	TotalAmount float64 `json:"total_amount"`
}

// BillConfirmedEvent 账单确认事件
type BillConfirmedEvent struct {
	BaseEvent
	BillNo        string  `json:"bill_no"`
	OrderID       int64   `json:"order_id"`
	UserType      string  `json:"user_type"`
	TotalAmount   float64 `json:"total_amount"`
	BothConfirmed bool    `json:"both_confirmed"`
}

// BillDisputedEvent 账单异议事件
type BillDisputedEvent struct {
	BaseEvent
	BillNo        string  `json:"bill_no"`
	OrderID       int64   `json:"order_id"`
	DisputeReason string  `json:"dispute_reason"`
	TotalAmount   float64 `json:"total_amount"`
}

// BillAdjustedEvent 账单调整事件
type BillAdjustedEvent struct {
	BaseEvent
	BillNo           string  `json:"bill_no"`
	OrderID          int64   `json:"order_id"`
	OriginalAmount   float64 `json:"original_amount"`
	AdjustedAmount   float64 `json:"adjusted_amount"`
	AdjustmentReason string  `json:"adjustment_reason"`
}

// BillFinalizedEvent 账单完结事件
type BillFinalizedEvent struct {
	BaseEvent
	BillNo      string  `json:"bill_no"`
	OrderID     int64   `json:"order_id"`
	OrderNo     string  `json:"order_no"`
	TotalAmount float64 `json:"total_amount"`
}

// BillRefundedEvent 账单退款事件
type BillRefundedEvent struct {
	BaseEvent
	BillNo       string  `json:"bill_no"`
	OrderID      int64   `json:"order_id"`
	OrderNo      string  `json:"order_no"`
	RefundNo     string  `json:"refund_no"`
	RefundAmount float64 `json:"refund_amount"`
	RefundReason string  `json:"refund_reason"`
}

// TaskCreatedEvent 任务创建事件
type TaskCreatedEvent struct {
	BaseEvent
	TaskNo   string     `json:"task_no"`
	TaskType string     `json:"task_type"`
	OrderID  int64      `json:"order_id"`
	UserID   int64      `json:"user_id"`
	UserType string     `json:"user_type"`
	Title    string     `json:"title"`
	Deadline *time.Time `json:"deadline"`
}

// TaskCompletedEvent 任务完成事件
type TaskCompletedEvent struct {
	BaseEvent
	TaskNo      string `json:"task_no"`
	TaskType    string `json:"task_type"`
	OrderID     int64  `json:"order_id"`
	UserID      int64  `json:"user_id"`
	CompletedBy int64  `json:"completed_by"`
	Result      string `json:"result"`
}

// TaskExpiredEvent 任务过期事件
type TaskExpiredEvent struct {
	BaseEvent
	TaskNo   string `json:"task_no"`
	TaskType string `json:"task_type"`
	OrderID  int64  `json:"order_id"`
	UserID   int64  `json:"user_id"`
}

// EventStore 事件存储接口
type EventStore interface {
	SaveEvent(ctx context.Context, event Event) error
	SaveEvents(ctx context.Context, events []Event) error
	GetEvents(ctx context.Context, aggregateID string) ([]Event, error)
	GetEventsByType(ctx context.Context, eventType string, limit int) ([]Event, error)
}

// EventHandler 事件处理器接口
type EventHandler interface {
	Handle(ctx context.Context, event Event) error
	GetEventTypes() []string
}

// EventBus 事件总线接口
type EventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(handler EventHandler) error
	Unsubscribe(handler EventHandler) error
}

// EventEnvelope 事件信封（用于序列化）
type EventEnvelope struct {
	EventID       string          `json:"event_id"`
	EventType     string          `json:"event_type"`
	AggregateID   string          `json:"aggregate_id"`
	AggregateType string          `json:"aggregate_type"`
	Timestamp     time.Time       `json:"timestamp"`
	Version       int             `json:"version"`
	Payload       json.RawMessage `json:"payload"`
}

// WrapEvent 包装事件为信封
func WrapEvent(event Event) (*EventEnvelope, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}

	return &EventEnvelope{
		EventID:       event.GetEventID(),
		EventType:     event.GetEventType(),
		AggregateID:   event.GetAggregateID(),
		AggregateType: event.GetAggregateType(),
		Timestamp:     event.GetTimestamp(),
		Version:       event.GetVersion(),
		Payload:       payload,
	}, nil
}

// EventDispatcher 事件分发器
type EventDispatcher struct {
	handlers map[string][]EventHandler
}

// NewEventDispatcher 创建事件分发器
func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{
		handlers: make(map[string][]EventHandler),
	}
}

// Register 注册事件处理器
func (d *EventDispatcher) Register(eventType string, handler EventHandler) {
	d.handlers[eventType] = append(d.handlers[eventType], handler)
}

// Dispatch 分发事件
func (d *EventDispatcher) Dispatch(ctx context.Context, event Event) error {
	handlers := d.handlers[event.GetEventType()]
	for _, handler := range handlers {
		if err := handler.Handle(ctx, event); err != nil {
			// 记录错误但继续处理其他handler
			continue
		}
	}
	return nil
}
