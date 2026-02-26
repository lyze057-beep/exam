package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"

	"github.com/google/uuid"
)

// EventPublisherService 事件发布服务
type EventPublisherService struct {
	eventBus   domain.EventBus
	eventStore domain.EventStore
}

// NewEventPublisherService 创建事件发布服务
func NewEventPublisherService(eventBus domain.EventBus, eventStore domain.EventStore) *EventPublisherService {
	return &EventPublisherService{
		eventBus:   eventBus,
		eventStore: eventStore,
	}
}

// PublishOrderCreated 发布订单创建事件
func (s *EventPublisherService) PublishOrderCreated(ctx context.Context, order *domain.Order) error {
	event := &domain.OrderCreatedEvent{
		BaseEvent: domain.NewBaseEvent(
			"order_created",
			fmt.Sprintf("%d", order.ID),
			"order",
			1,
		),
		OrderNo:       order.OrderNo,
		PassengerID:   order.PassengerID,
		FromAddress:   order.From,
		ToAddress:     order.To,
		FromLat:       0, // 需要扩展Order结构体
		FromLon:       0,
		ToLat:         0,
		ToLon:         0,
		EstimatedFare: float64(order.FareCents) / 100,
	}

	// 先保存到事件存储
	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return fmt.Errorf("failed to save event: %w", err)
		}
	}

	// 发布到事件总线
	if s.eventBus != nil {
		if err := s.eventBus.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish event: %w", err)
		}
	}

	return nil
}

// PublishOrderAssigned 发布订单分配事件
func (s *EventPublisherService) PublishOrderAssigned(ctx context.Context, orderID int64, orderNo string, driverID int64, driverName string) error {
	event := &domain.OrderAssignedEvent{
		BaseEvent: domain.NewBaseEvent(
			"order_assigned",
			fmt.Sprintf("%d", orderID),
			"order",
			1,
		),
		OrderNo:    orderNo,
		DriverID:   driverID,
		DriverName: driverName,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishBillCreated 发布账单创建事件
func (s *EventPublisherService) PublishBillCreated(ctx context.Context, bill *domain.Bill) error {
	event := &domain.BillCreatedEvent{
		BaseEvent: domain.NewBaseEvent(
			"bill_created",
			fmt.Sprintf("%d", bill.ID),
			"bill",
			1,
		),
		BillNo:      bill.BillNo,
		OrderID:     bill.OrderID,
		OrderNo:     bill.OrderNo,
		TotalAmount: bill.GetTotalAmountYuan(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishBillConfirmed 发布账单确认事件
func (s *EventPublisherService) PublishBillConfirmed(ctx context.Context, bill *domain.Bill, userType string) error {
	event := &domain.BillConfirmedEvent{
		BaseEvent: domain.NewBaseEvent(
			"bill_confirmed",
			fmt.Sprintf("%d", bill.ID),
			"bill",
			1,
		),
		BillNo:        bill.BillNo,
		OrderID:       bill.OrderID,
		UserType:      userType,
		TotalAmount:   bill.GetTotalAmountYuan(),
		BothConfirmed: bill.Status == string(domain.BillStatusBothConfirmed),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishBillDisputed 发布账单异议事件
func (s *EventPublisherService) PublishBillDisputed(ctx context.Context, bill *domain.Bill) error {
	event := &domain.BillDisputedEvent{
		BaseEvent: domain.NewBaseEvent(
			"bill_disputed",
			fmt.Sprintf("%d", bill.ID),
			"bill",
			1,
		),
		BillNo:        bill.BillNo,
		OrderID:       bill.OrderID,
		DisputeReason: bill.DisputeReason,
		TotalAmount:   bill.GetTotalAmountYuan(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishBillAdjusted 发布账单调整事件
func (s *EventPublisherService) PublishBillAdjusted(ctx context.Context, bill *domain.Bill) error {
	event := &domain.BillAdjustedEvent{
		BaseEvent: domain.NewBaseEvent(
			"bill_adjusted",
			fmt.Sprintf("%d", bill.ID),
			"bill",
			1,
		),
		BillNo:           bill.BillNo,
		OrderID:          bill.OrderID,
		OriginalAmount:   bill.GetTotalAmountYuan(),
		AdjustedAmount:   float64(bill.AdjustedAmount) / 100,
		AdjustmentReason: bill.AdjustmentReason,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishBillFinalized 发布账单完结事件
func (s *EventPublisherService) PublishBillFinalized(ctx context.Context, bill *domain.Bill) error {
	event := &domain.BillFinalizedEvent{
		BaseEvent: domain.NewBaseEvent(
			"bill_finalized",
			fmt.Sprintf("%d", bill.ID),
			"bill",
			1,
		),
		BillNo:      bill.BillNo,
		OrderID:     bill.OrderID,
		OrderNo:     bill.OrderNo,
		TotalAmount: bill.GetTotalAmountYuan(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishBillRefunded 发布账单退款事件
func (s *EventPublisherService) PublishBillRefunded(ctx context.Context, bill *domain.Bill) error {
	event := &domain.BillRefundedEvent{
		BaseEvent: domain.NewBaseEvent(
			"bill_refunded",
			fmt.Sprintf("%d", bill.ID),
			"bill",
			1,
		),
		BillNo:      bill.BillNo,
		OrderID:     bill.OrderID,
		OrderNo:     bill.OrderNo,
		RefundNo:    bill.RefundNo,
		RefundAmount: float64(bill.RefundAmount) / 100,
		RefundReason: bill.RefundReason,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishTaskCreated 发布任务创建事件
func (s *EventPublisherService) PublishTaskCreated(ctx context.Context, task *domain.Task) error {
	event := &domain.TaskCreatedEvent{
		BaseEvent: domain.NewBaseEvent(
			"task_created",
			fmt.Sprintf("%d", task.ID),
			"task",
			1,
		),
		TaskNo:   task.TaskNo,
		TaskType: string(task.Type),
		OrderID:  task.OrderID,
		UserID:   task.UserID,
		UserType: task.UserType,
		Title:    task.Title,
		Deadline: task.Deadline,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishTaskCompleted 发布任务完成事件
func (s *EventPublisherService) PublishTaskCompleted(ctx context.Context, task *domain.Task) error {
	event := &domain.TaskCompletedEvent{
		BaseEvent: domain.NewBaseEvent(
			"task_completed",
			fmt.Sprintf("%d", task.ID),
			"task",
			1,
		),
		TaskNo:      task.TaskNo,
		TaskType:    string(task.Type),
		OrderID:     task.OrderID,
		UserID:      task.UserID,
		CompletedBy: task.CompletedBy,
		Result:      task.Result,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishTaskExpired 发布任务过期事件
func (s *EventPublisherService) PublishTaskExpired(ctx context.Context, task *domain.Task) error {
	event := &domain.TaskExpiredEvent{
		BaseEvent: domain.NewBaseEvent(
			"task_expired",
			fmt.Sprintf("%d", task.ID),
			"task",
			1,
		),
		TaskNo:   task.TaskNo,
		TaskType: string(task.Type),
		OrderID:  task.OrderID,
		UserID:   task.UserID,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishOrderRated 发布订单评价事件
func (s *EventPublisherService) PublishOrderRated(ctx context.Context, orderID int64, orderNo, userType string, rating int) error {
	event := &domain.OrderRatedEvent{
		BaseEvent: domain.NewBaseEvent(
			"order_rated",
			fmt.Sprintf("%d", orderID),
			"rating",
			1,
		),
		OrderNo:  orderNo,
		UserType: userType,
		Rating:   rating,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishComplaintCreated 发布投诉创建事件
func (s *EventPublisherService) PublishComplaintCreated(ctx context.Context, orderID int64, orderNo string, userID int64, reason string) error {
	event := &domain.ComplaintCreatedEvent{
		BaseEvent: domain.NewBaseEvent(
			"complaint_created",
			fmt.Sprintf("%d", orderID),
			"complaint",
			1,
		),
		OrderNo: orderNo,
		UserID:  userID,
		Reason:  reason,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishOrderStatusChanged 发布订单状态变更事件
func (s *EventPublisherService) PublishOrderStatusChanged(ctx context.Context, orderID int64, orderNo, oldStatus, newStatus, reason string) error {
	event := &domain.OrderStatusChangedEvent{
		BaseEvent: domain.NewBaseEvent(
			"order_status_changed",
			fmt.Sprintf("%d", orderID),
			"order",
			1,
		),
		OrderNo:   orderNo,
		OldStatus: oldStatus,
		NewStatus: newStatus,
		Reason:    reason,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishOrderCancelled 发布订单取消事件
func (s *EventPublisherService) PublishOrderCancelled(ctx context.Context, orderID int64, orderNo, reason string, byUserID int64) error {
	event := &domain.OrderCancelledEvent{
		BaseEvent: domain.NewBaseEvent(
			"order_cancelled",
			fmt.Sprintf("%d", orderID),
			"order",
			1,
		),
		OrderNo:  orderNo,
		Reason:   reason,
		ByUserID: byUserID,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishOrderCompleted 发布订单完成事件
func (s *EventPublisherService) PublishOrderCompleted(ctx context.Context, order *domain.Order, actualFare float64) error {
	event := &domain.OrderCompletedEvent{
		BaseEvent: domain.NewBaseEvent(
			"order_completed",
			fmt.Sprintf("%d", order.ID),
			"order",
			1,
		),
		OrderNo:    order.OrderNo,
		ActualFare: actualFare,
		Distance:   0, // 需要扩展Order结构体
		Duration:   0,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishDriverLocationUpdated 发布司机位置更新事件
func (s *EventPublisherService) PublishDriverLocationUpdated(ctx context.Context, driverID int64, orderID int64, lat, lon float64) error {
	event := &domain.DriverLocationUpdatedEvent{
		BaseEvent: domain.NewBaseEvent(
			"driver_location_updated",
			fmt.Sprintf("%d", driverID),
			"driver",
			1,
		),
		DriverID:  driverID,
		OrderID:   orderID,
		Latitude:  lat,
		Longitude: lon,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishPaymentCompleted 发布支付完成事件
func (s *EventPublisherService) PublishPaymentCompleted(ctx context.Context, orderNo, paymentNo string, amount float64, paymentMethod string) error {
	event := &domain.PaymentCompletedEvent{
		BaseEvent: domain.NewBaseEvent(
			"payment_completed",
			orderNo,
			"payment",
			1,
		),
		OrderNo:       orderNo,
		PaymentNo:     paymentNo,
		Amount:        amount,
		PaymentMethod: paymentMethod,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// GetOrderEvents 获取订单的所有事件
func (s *EventPublisherService) GetOrderEvents(ctx context.Context, orderID int64) ([]domain.Event, error) {
	if s.eventStore == nil {
		return nil, fmt.Errorf("event store not available")
	}
	return s.eventStore.GetEvents(ctx, fmt.Sprintf("%d", orderID))
}

// ReplayEvents 重放事件（用于事件溯源）
func (s *EventPublisherService) ReplayEvents(ctx context.Context, aggregateID string, handler domain.EventHandler) error {
	if s.eventStore == nil {
		return fmt.Errorf("event store not available")
	}

	events, err := s.eventStore.GetEvents(ctx, aggregateID)
	if err != nil {
		return err
	}

	for _, event := range events {
		if err := handler.Handle(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

// PublishWalletRecharged 发布钱包充值事件
func (s *EventPublisherService) PublishWalletRecharged(ctx context.Context, userID int64, amount float64, balance int64) error {
	event := &domain.WalletRechargedEvent{
		BaseEvent: domain.NewBaseEvent(
			"wallet_recharged",
			fmt.Sprintf("%d", userID),
			"wallet",
			1,
		),
		UserID:  userID,
		Amount:  amount,
		Balance: float64(balance) / 100,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishWalletPaymentCompleted 发布钱包支付完成事件
func (s *EventPublisherService) PublishWalletPaymentCompleted(ctx context.Context, orderNo string, amount float64, balance int64) error {
	event := &domain.WalletPaymentCompletedEvent{
		BaseEvent: domain.NewBaseEvent(
			"wallet_payment_completed",
			orderNo,
			"wallet",
			1,
		),
		OrderNo: orderNo,
		Amount:  amount,
		Balance: float64(balance) / 100,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishWalletRefunded 发布钱包退款事件
func (s *EventPublisherService) PublishWalletRefunded(ctx context.Context, orderNo string, amount float64, balance int64) error {
	event := &domain.WalletRefundedEvent{
		BaseEvent: domain.NewBaseEvent(
			"wallet_refunded",
			orderNo,
			"wallet",
			1,
		),
		OrderNo: orderNo,
		Amount:  amount,
		Balance: float64(balance) / 100,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishDriverIncomeReceived 发布司机收入到账事件
func (s *EventPublisherService) PublishDriverIncomeReceived(ctx context.Context, driverID int64, orderNo string, amount float64, balance int64) error {
	event := &domain.DriverIncomeReceivedEvent{
		BaseEvent: domain.NewBaseEvent(
			"driver_income_received",
			fmt.Sprintf("%d", driverID),
			"wallet",
			1,
		),
		DriverID: driverID,
		OrderNo:  orderNo,
		Amount:   amount,
		Balance:  float64(balance) / 100,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishSupportTicketCreated 发布工单创建事件
func (s *EventPublisherService) PublishSupportTicketCreated(ctx context.Context, ticketID int64, ticketNo string, userID int64, ticketType string) error {
	event := &domain.SupportTicketCreatedEvent{
		BaseEvent: domain.NewBaseEvent(
			"support_ticket_created",
			fmt.Sprintf("%d", ticketID),
			"support",
			1,
		),
		TicketNo: ticketNo,
		UserID:   userID,
		Type:     ticketType,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishSupportTicketResolved 发布工单解决事件
func (s *EventPublisherService) PublishSupportTicketResolved(ctx context.Context, ticketID int64, ticketNo string, userID int64) error {
	event := &domain.SupportTicketResolvedEvent{
		BaseEvent: domain.NewBaseEvent(
			"support_ticket_resolved",
			fmt.Sprintf("%d", ticketID),
			"support",
			1,
		),
		TicketNo: ticketNo,
		UserID:   userID,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishTipPaid 发布打赏支付事件
func (s *EventPublisherService) PublishTipPaid(ctx context.Context, tip *domain.Tip) error {
	event := &domain.TipPaidEvent{
		BaseEvent: domain.NewBaseEvent(
			"tip_paid",
			fmt.Sprintf("%d", tip.ID),
			"tip",
			1,
		),
		TipNo:       tip.TipNo,
		OrderID:     tip.OrderID,
		OrderNo:     tip.OrderNo,
		PassengerID: tip.PassengerID,
		DriverID:    tip.DriverID,
		Amount:      tip.GetAmountYuan(),
		Message:     tip.Message,
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishDriverComplaintCreated 发布司机举报创建事件
func (s *EventPublisherService) PublishDriverComplaintCreated(ctx context.Context, complaintID int64, complaintNo string, orderID int64, passengerID int64, driverID int64, refundAmount int64) error {
	event := &domain.BaseEvent{
		EventID:       uuid.New().String(),
		EventType:     "driver_complaint_created",
		AggregateID:   fmt.Sprintf("%d", complaintID),
		AggregateType: "driver_complaint",
		Version:       1,
		Timestamp:     time.Now(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishDriverComplaintApproved 发布司机举报批准事件
func (s *EventPublisherService) PublishDriverComplaintApproved(ctx context.Context, complaintID int64, complaintNo string, approvedAmount int64) error {
	event := &domain.BaseEvent{
		EventID:       uuid.New().String(),
		EventType:     "driver_complaint_approved",
		AggregateID:   fmt.Sprintf("%d", complaintID),
		AggregateType: "driver_complaint",
		Version:       1,
		Timestamp:     time.Now(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishDriverComplaintRejected 发布司机举报拒绝事件
func (s *EventPublisherService) PublishDriverComplaintRejected(ctx context.Context, complaintID int64, complaintNo string) error {
	event := &domain.BaseEvent{
		EventID:       uuid.New().String(),
		EventType:     "driver_complaint_rejected",
		AggregateID:   fmt.Sprintf("%d", complaintID),
		AggregateType: "driver_complaint",
		Version:       1,
		Timestamp:     time.Now(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishDriverComplaintRefunded 发布司机举报退款事件
func (s *EventPublisherService) PublishDriverComplaintRefunded(ctx context.Context, complaintID int64, complaintNo string, refundedAmount int64) error {
	event := &domain.BaseEvent{
		EventID:       uuid.New().String(),
		EventType:     "driver_complaint_refunded",
		AggregateID:   fmt.Sprintf("%d", complaintID),
		AggregateType: "driver_complaint",
		Version:       1,
		Timestamp:     time.Now(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}

// PublishDriverComplaintCancelled 发布司机举报取消事件
func (s *EventPublisherService) PublishDriverComplaintCancelled(ctx context.Context, complaintID int64, complaintNo string) error {
	event := &domain.BaseEvent{
		EventID:       uuid.New().String(),
		EventType:     "driver_complaint_cancelled",
		AggregateID:   fmt.Sprintf("%d", complaintID),
		AggregateType: "driver_complaint",
		Version:       1,
		Timestamp:     time.Now(),
	}

	if s.eventStore != nil {
		if err := s.eventStore.SaveEvent(ctx, event); err != nil {
			return err
		}
	}

	if s.eventBus != nil {
		return s.eventBus.Publish(ctx, event)
	}

	return nil
}
