package domain

import (
	"context"
	"errors"
	"time"
)

// Bill 账单
type Bill struct {
	ID      int64  `json:"id" gorm:"primaryKey"`
	BillNo  string `json:"bill_no" gorm:"uniqueIndex"`  // 账单编号
	OrderID int64  `json:"order_id" gorm:"uniqueIndex"` // 关联订单ID
	OrderNo string `json:"order_no" gorm:"index"`

	// 费用明细
	BaseFare         int64 `json:"base_fare"`          // 起步价
	DistanceFare     int64 `json:"distance_fare"`      // 里程费
	DurationFare     int64 `json:"duration_fare"`      // 时长费
	LongDistanceFare int64 `json:"long_distance_fare"` // 远途费
	NightFare        int64 `json:"night_fare"`         // 夜间费
	DynamicPricing   int64 `json:"dynamic_pricing"`    // 动态调价
	TollFee          int64 `json:"toll_fee"`           // 路桥费
	ParkingFee       int64 `json:"parking_fee"`        // 停车费
	OtherFee         int64 `json:"other_fee"`          // 其他费用
	CouponDiscount   int64 `json:"coupon_discount"`    // 优惠券抵扣
	TotalAmount      int64 `json:"total_amount"`       // 总计金额

	// 实际行程数据
	ActualDistance float64 `json:"actual_distance"` // 实际里程(公里)
	ActualDuration int     `json:"actual_duration"` // 实际时长(分钟)

	// 乘客确认
	PassengerConfirmed   bool       `json:"passenger_confirmed"`    // 乘客是否确认
	PassengerConfirmedAt *time.Time `json:"passenger_confirmed_at"` // 乘客确认时间
	PassengerComment     string     `json:"passenger_comment"`      // 乘客备注
	PassengerDisputed    bool       `json:"passenger_disputed"`     // 乘客是否有异议
	DisputeReason        string     `json:"dispute_reason"`         // 异议原因
	DisputeStatus        string     `json:"dispute_status"`         // 异议处理状态

	// 司机确认
	DriverConfirmed   bool       `json:"driver_confirmed"`    // 司机是否确认
	DriverConfirmedAt *time.Time `json:"driver_confirmed_at"` // 司机确认时间
	DriverComment     string     `json:"driver_comment"`      // 司机备注

	// 平台处理
	PlatformAdjusted bool       `json:"platform_adjusted"` // 平台是否调整
	AdjustedAmount   int64      `json:"adjusted_amount"`   // 调整后金额
	AdjustmentReason string     `json:"adjustment_reason"` // 调整原因
	AdjustedAt       *time.Time `json:"adjusted_at"`       // 调整时间

	Refunded     bool       `json:"refunded"`      // 是否已退款
	RefundAmount int64      `json:"refund_amount"` // 退款金额
	RefundReason string     `json:"refund_reason"` // 退款原因
	RefundedAt   *time.Time `json:"refunded_at"`   // 退款时间
	RefundNo     string     `json:"refund_no"`     // 退款单号

	Status    string    `json:"status"` // 账单状态
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 表名
func (Bill) TableName() string {
	return "bills"
}

// BillStatus 账单状态
type BillStatus string

const (
	BillStatusPending            BillStatus = "pending"             // 待确认
	BillStatusPassengerConfirmed BillStatus = "passenger_confirmed" // 乘客已确认
	BillStatusDriverConfirmed    BillStatus = "driver_confirmed"    // 司机已确认
	BillStatusBothConfirmed      BillStatus = "both_confirmed"      // 双方已确认
	BillStatusDisputed           BillStatus = "disputed"            // 有异议
	BillStatusAdjusted           BillStatus = "adjusted"            // 已调整
	BillStatusFinalized          BillStatus = "finalized"           // 已完结
)

// BillRepository 账单仓储接口
type BillRepository interface {
	Save(ctx context.Context, bill *Bill) error
	Update(ctx context.Context, bill *Bill) error
	GetByID(ctx context.Context, id int64) (*Bill, error)
	GetByBillNo(ctx context.Context, billNo string) (*Bill, error)
	GetByOrderID(ctx context.Context, orderID int64) (*Bill, error)

	// 查询
	ListByPassenger(ctx context.Context, passengerID int64, status string, offset, limit int) ([]*Bill, error)
	ListByDriver(ctx context.Context, driverID int64, status string, offset, limit int) ([]*Bill, error)
	ListDisputed(ctx context.Context, offset, limit int) ([]*Bill, error)

	// 统计
	CountByStatus(ctx context.Context, status string) (int64, error)
	CountDisputedByDriver(ctx context.Context, driverID int64) (int64, error)
}

// 错误定义
var (
	ErrBillNotFound         = errors.New("bill not found")
	ErrBillAlreadyExists    = errors.New("bill already exists")
	ErrBillAlreadyConfirmed = errors.New("bill already confirmed")
	ErrInvalidDisputeReason = errors.New("invalid dispute reason")
	ErrBillNotDisputed      = errors.New("bill not disputed")
)

// CanConfirm 检查是否可以确认
func (b *Bill) CanConfirm() bool {
	return b.Status == string(BillStatusPending) ||
		b.Status == string(BillStatusPassengerConfirmed) ||
		b.Status == string(BillStatusDriverConfirmed)
}

// ConfirmByPassenger 乘客确认账单
func (b *Bill) ConfirmByPassenger(comment string) error {
	if !b.CanConfirm() {
		return ErrBillAlreadyConfirmed
	}

	b.PassengerConfirmed = true
	now := time.Now()
	b.PassengerConfirmedAt = &now
	b.PassengerComment = comment

	if b.DriverConfirmed {
		b.Status = string(BillStatusBothConfirmed)
	} else {
		b.Status = string(BillStatusPassengerConfirmed)
	}
	b.UpdatedAt = now
	return nil
}

// ConfirmByDriver 司机确认账单
func (b *Bill) ConfirmByDriver(comment string) error {
	if !b.CanConfirm() {
		return ErrBillAlreadyConfirmed
	}

	b.DriverConfirmed = true
	now := time.Now()
	b.DriverConfirmedAt = &now
	b.DriverComment = comment

	if b.PassengerConfirmed {
		b.Status = string(BillStatusBothConfirmed)
	} else {
		b.Status = string(BillStatusDriverConfirmed)
	}
	b.UpdatedAt = now
	return nil
}

// Dispute 提出异议
func (b *Bill) Dispute(reason string) error {
	if reason == "" {
		return ErrInvalidDisputeReason
	}
	if b.Status == string(BillStatusFinalized) {
		return ErrBillAlreadyConfirmed
	}

	b.PassengerDisputed = true
	b.DisputeReason = reason
	b.DisputeStatus = "pending"
	b.Status = string(BillStatusDisputed)
	b.UpdatedAt = time.Now()
	return nil
}

// Adjust 平台调整账单
func (b *Bill) Adjust(amount int64, reason string) error {
	if amount < 0 {
		return errors.New("invalid adjustment amount")
	}

	b.PlatformAdjusted = true
	b.AdjustedAmount = amount
	b.AdjustmentReason = reason
	now := time.Now()
	b.AdjustedAt = &now
	b.Status = string(BillStatusAdjusted)
	b.TotalAmount = amount
	b.UpdatedAt = now
	return nil
}

// Finalize 完结账单
func (b *Bill) Finalize() error {
	if b.Status != string(BillStatusBothConfirmed) &&
		b.Status != string(BillStatusAdjusted) {
		return errors.New("cannot finalize bill in current status")
	}

	b.Status = string(BillStatusFinalized)
	b.UpdatedAt = time.Now()
	return nil
}

// GetTotalAmountYuan 获取总金额（元）
func (b *Bill) GetTotalAmountYuan() float64 {
	return float64(b.TotalAmount) / 100
}

// GetFareBreakdown 获取费用明细
func (b *Bill) GetFareBreakdown() map[string]float64 {
	return map[string]float64{
		"base_fare":          float64(b.BaseFare) / 100,
		"distance_fare":      float64(b.DistanceFare) / 100,
		"duration_fare":      float64(b.DurationFare) / 100,
		"long_distance_fare": float64(b.LongDistanceFare) / 100,
		"night_fare":         float64(b.NightFare) / 100,
		"dynamic_pricing":    float64(b.DynamicPricing) / 100,
		"toll_fee":           float64(b.TollFee) / 100,
		"parking_fee":        float64(b.ParkingFee) / 100,
		"other_fee":          float64(b.OtherFee) / 100,
		"coupon_discount":    float64(b.CouponDiscount) / 100,
		"total_amount":       float64(b.TotalAmount) / 100,
	}
}

// CanRefund 检查是否可以退款
func (b *Bill) CanRefund() bool {
	if b.Refunded {
		return false
	}
	if b.Status == string(BillStatusPending) {
		return false
	}
	if b.Status == string(BillStatusFinalized) && !b.Refunded {
		return true
	}
	return b.Status == string(BillStatusBothConfirmed) ||
		b.Status == string(BillStatusAdjusted)
}

// Refund 执行退款
func (b *Bill) Refund(refundNo string, amount int64, reason string) error {
	if !b.CanRefund() {
		return errors.New("bill cannot be refunded in current status")
	}

	if amount <= 0 {
		return errors.New("invalid refund amount")
	}

	if amount > b.TotalAmount {
		return errors.New("refund amount exceeds total amount")
	}

	now := time.Now()
	b.Refunded = true
	b.RefundAmount = amount
	b.RefundReason = reason
	b.RefundNo = refundNo
	b.RefundedAt = &now
	b.UpdatedAt = now

	return nil
}
