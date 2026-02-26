package application

import (
	"6/work/exam/internal/basic/domain"
	"context"
)

// EventPublisher 事件发布接口
type EventPublisher interface {
	// 订单相关事件
	PublishOrderCreated(ctx context.Context, order *domain.Order) error
	PublishOrderAssigned(ctx context.Context, orderID int64, orderNo string, driverID int64, driverName string) error
	PublishOrderStatusChanged(ctx context.Context, orderID int64, orderNo, oldStatus, newStatus, reason string) error
	PublishOrderCancelled(ctx context.Context, orderID int64, orderNo, reason string, byUserID int64) error
	PublishOrderCompleted(ctx context.Context, order *domain.Order, actualFare float64) error

	// 司机位置更新事件
	PublishDriverLocationUpdated(ctx context.Context, driverID int64, orderID int64, lat, lon float64) error

	// 支付相关事件
	PublishPaymentCompleted(ctx context.Context, orderNo, paymentNo string, amount float64, paymentMethod string) error

	// 钱包相关事件
	PublishWalletRecharged(ctx context.Context, userID int64, amount float64, balance int64) error
	PublishWalletPaymentCompleted(ctx context.Context, orderNo string, amount float64, balance int64) error
	PublishWalletRefunded(ctx context.Context, orderNo string, amount float64, balance int64) error
	PublishDriverIncomeReceived(ctx context.Context, driverID int64, orderNo string, amount float64, balance int64) error

	// 评价相关事件
	PublishOrderRated(ctx context.Context, orderID int64, orderNo, userType string, rating int) error
	PublishComplaintCreated(ctx context.Context, orderID int64, orderNo string, userID int64, reason string) error

	// 客服工单相关事件
	PublishSupportTicketCreated(ctx context.Context, ticketID int64, ticketNo string, userID int64, ticketType string) error
	PublishSupportTicketResolved(ctx context.Context, ticketID int64, ticketNo string, userID int64) error

	// 打赏相关事件
	PublishTipPaid(ctx context.Context, tip *domain.Tip) error

	// 账单相关事件
	PublishBillCreated(ctx context.Context, bill *domain.Bill) error
	PublishBillConfirmed(ctx context.Context, bill *domain.Bill, userType string) error
	PublishBillDisputed(ctx context.Context, bill *domain.Bill) error
	PublishBillAdjusted(ctx context.Context, bill *domain.Bill) error
	PublishBillFinalized(ctx context.Context, bill *domain.Bill) error
	PublishBillRefunded(ctx context.Context, bill *domain.Bill) error

	// 任务工单相关事件
	PublishTaskCreated(ctx context.Context, task *domain.Task) error
	PublishTaskCompleted(ctx context.Context, task *domain.Task) error
	PublishTaskExpired(ctx context.Context, task *domain.Task) error

	// 司机举报相关事件
	PublishDriverComplaintCreated(ctx context.Context, complaintID int64, complaintNo string, orderID int64, passengerID int64, driverID int64, refundAmount int64) error
	PublishDriverComplaintApproved(ctx context.Context, complaintID int64, complaintNo string, approvedAmount int64) error
	PublishDriverComplaintRejected(ctx context.Context, complaintID int64, complaintNo string) error
	PublishDriverComplaintRefunded(ctx context.Context, complaintID int64, complaintNo string, refundedAmount int64) error
	PublishDriverComplaintCancelled(ctx context.Context, complaintID int64, complaintNo string) error
}
