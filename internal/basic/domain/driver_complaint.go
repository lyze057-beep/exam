package domain

import (
	"context"
	"errors"
	"time"
)

// ComplaintStatus 举报状态
type ComplaintStatus string

const (
	ComplaintStatusPending   ComplaintStatus = "pending"   // 待审核
	ComplaintStatusApproved  ComplaintStatus = "approved"  // 已批准
	ComplaintStatusRejected  ComplaintStatus = "rejected"  // 已拒绝
	ComplaintStatusRefunded  ComplaintStatus = "refunded"  // 已退款
	ComplaintStatusCancelled ComplaintStatus = "cancelled" // 已取消
)

func (s ComplaintStatus) String() string {
	switch s {
	case ComplaintStatusPending:
		return "PENDING"
	case ComplaintStatusApproved:
		return "APPROVED"
	case ComplaintStatusRejected:
		return "REJECTED"
	case ComplaintStatusRefunded:
		return "REFUNDED"
	case ComplaintStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// DriverComplaint 司机举报信息
type DriverComplaint struct {
	ID              int64           `json:"id" gorm:"primaryKey"`
	ComplaintNo     string          `json:"complaint_no" gorm:"size:64;uniqueIndex"` // 举报编号
	OrderID         int64           `json:"order_id" gorm:"index"`                   // 订单ID
	OrderNo         string          `json:"order_no"`                                // 订单号
	PassengerID     int64           `json:"passenger_id" gorm:"index"`               // 乘客ID
	DriverID        int64           `json:"driver_id" gorm:"index"`                  // 司机ID
	ComplaintType   string          `json:"complaint_type"`                          // 举报类型: safety, attitude, overcharge, service_quality, etc.
	Reason          string          `json:"reason"`                                  // 举报原因（详细描述）
	Evidence        string          `json:"evidence"`                                // 证据URL，逗号分隔
	RefundAmount    int64           `json:"refund_amount"`                           // 申请退款金额（分）
	ApprovedAmount  int64           `json:"approved_amount"`                         // 批准退款金额（分）
	RefundedAmount  int64           `json:"refunded_amount"`                         // 已退款金额（分）
	Status          ComplaintStatus `json:"status"`                                  // 状态
	Priority        string          `json:"priority"`                                // 优先级: low, normal, high, urgent
	ReviewedBy      int64           `json:"reviewed_by"`                             // 审核人ID
	ReviewedAt      *time.Time      `json:"reviewed_at"`                             // 审核时间
	ReviewReason    string          `json:"review_reason"`                           // 审核意见
	RefundPaymentID int64           `json:"refund_payment_id"`                       // 关联的退款支付ID
	RefundPaymentNo string          `json:"refund_payment_no"`                       // 关联的退款支付单号
	RefundedAt      *time.Time      `json:"refunded_at"`                             // 退款时间
	Remarks         string          `json:"remarks"`                                 // 备注
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// TableName 表名
func (DriverComplaint) TableName() string {
	return "driver_complaints"
}

// DriverComplaintRepository 举报仓储接口
type DriverComplaintRepository interface {
	// 基本操作
	Save(ctx context.Context, complaint *DriverComplaint) error
	Update(ctx context.Context, complaint *DriverComplaint) error
	GetByID(ctx context.Context, id int64) (*DriverComplaint, error)
	GetByComplaintNo(ctx context.Context, complaintNo string) (*DriverComplaint, error)

	// 查询操作
	ListByPassenger(ctx context.Context, passengerID int64, offset, limit int) ([]*DriverComplaint, error)
	ListByDriver(ctx context.Context, driverID int64, offset, limit int) ([]*DriverComplaint, error)
	ListByOrderID(ctx context.Context, orderID int64) ([]*DriverComplaint, error)
	ListByStatus(ctx context.Context, status ComplaintStatus, offset, limit int) ([]*DriverComplaint, error)
	ListPending(ctx context.Context, offset, limit int) ([]*DriverComplaint, error)
	ListByDateRange(ctx context.Context, startDate, endDate time.Time, status ComplaintStatus) ([]*DriverComplaint, error)

	// 统计操作
	CountByStatus(ctx context.Context, status ComplaintStatus) (int64, error)
	CountByDriver(ctx context.Context, driverID int64, status ComplaintStatus) (int64, error)
}

// 错误定义
var (
	ErrComplaintNotFound        = errors.New("driver complaint not found")
	ErrComplaintAlreadyExists   = errors.New("driver complaint already exists for this order")
	ErrInvalidComplaintStatus   = errors.New("invalid complaint status")
	ErrComplaintCannotCancel    = errors.New("complaint cannot be cancelled in current status")
	ErrInsufficientRefundAmount = errors.New("refund amount exceeds order amount")
	ErrComplaintAlreadyReviewed = errors.New("complaint has already been reviewed")
)

// CanReview 检查是否可以审核
func (c *DriverComplaint) CanReview() bool {
	return c.Status == ComplaintStatusPending
}

// CanRefund 检查是否可以退款
func (c *DriverComplaint) CanRefund() bool {
	return c.Status == ComplaintStatusApproved && c.RefundedAmount == 0
}

// CanCancel 检查是否可以取消
func (c *DriverComplaint) CanCancel() bool {
	return c.Status == ComplaintStatusPending || c.Status == ComplaintStatusRejected
}

// Approve 批准举报
func (c *DriverComplaint) Approve(reviewerID int64, approvedAmount int64, reason string) error {
	if !c.CanReview() {
		return ErrComplaintAlreadyReviewed
	}
	if approvedAmount < 0 || approvedAmount > c.RefundAmount {
		return ErrInsufficientRefundAmount
	}

	now := time.Now()
	c.Status = ComplaintStatusApproved
	c.ReviewedBy = reviewerID
	c.ReviewedAt = &now
	c.ApprovedAmount = approvedAmount
	c.ReviewReason = reason
	c.UpdatedAt = now
	return nil
}

// Reject 拒绝举报
func (c *DriverComplaint) Reject(reviewerID int64, reason string) error {
	if !c.CanReview() {
		return ErrComplaintAlreadyReviewed
	}

	now := time.Now()
	c.Status = ComplaintStatusRejected
	c.ReviewedBy = reviewerID
	c.ReviewedAt = &now
	c.ReviewReason = reason
	c.UpdatedAt = now
	return nil
}

// MarkAsRefunded 标记为已退款
func (c *DriverComplaint) MarkAsRefunded(paymentNo string, refundedAmount int64) error {
	if !c.CanRefund() {
		return errors.New("complaint cannot be refunded in current status")
	}

	now := time.Now()
	c.Status = ComplaintStatusRefunded
	c.RefundPaymentNo = paymentNo
	c.RefundedAmount = refundedAmount
	c.RefundedAt = &now
	c.UpdatedAt = now
	return nil
}

// Cancel 取消举报
func (c *DriverComplaint) Cancel(reason string) error {
	if !c.CanCancel() {
		return ErrComplaintCannotCancel
	}

	now := time.Now()
	c.Status = ComplaintStatusCancelled
	c.ReviewReason = reason
	c.UpdatedAt = now
	return nil
}
