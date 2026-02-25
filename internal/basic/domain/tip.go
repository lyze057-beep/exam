package domain

import (
	"context"
	"errors"
	"time"
)

// Tip 打赏记录
type Tip struct {
	ID          int64  `json:"id" gorm:"primaryKey"`
	TipNo       string `json:"tip_no" gorm:"uniqueIndex"` // 打赏编号
	OrderID     int64  `json:"order_id" gorm:"index"`     // 关联订单ID
	OrderNo     string `json:"order_no" gorm:"index"`
	PassengerID int64  `json:"passenger_id" gorm:"index"` // 乘客ID
	DriverID    int64  `json:"driver_id" gorm:"index"`    // 司机ID

	Amount     int64   `json:"amount"`               // 打赏金额（分）
	AmountYuan float64 `json:"amount_yuan" gorm:"-"` // 打赏金额（元）
	Currency   string  `json:"currency"`             // 货币类型

	Message     string `json:"message"`      // 打赏留言
	IsAnonymous bool   `json:"is_anonymous"` // 是否匿名

	Status        TipStatus  `json:"status"`         // 状态
	PaymentMethod string     `json:"payment_method"` // 支付方式
	PaymentNo     string     `json:"payment_no"`     // 支付流水号
	PaidAt        *time.Time `json:"paid_at"`        // 支付时间

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 表名
func (Tip) TableName() string {
	return "tips"
}

// TipStatus 打赏状态
type TipStatus string

const (
	TipStatusPending   TipStatus = "pending"   // 待支付
	TipStatusPaid      TipStatus = "paid"      // 已支付
	TipStatusFailed    TipStatus = "failed"    // 支付失败
	TipStatusCancelled TipStatus = "cancelled" // 已取消
	TipStatusRefunded  TipStatus = "refunded"  // 已退款
)

// TipPreset 打赏预设金额
type TipPreset struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	CityCode  string    `json:"city_code" gorm:"index"` // 城市代码
	Amounts   string    `json:"amounts"`                // 预设金额，逗号分隔（分）
	MinAmount int64     `json:"min_amount"`             // 最小金额
	MaxAmount int64     `json:"max_amount"`             // 最大金额
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 表名
func (TipPreset) TableName() string {
	return "tip_presets"
}

// TipRepository 打赏仓储接口
type TipRepository interface {
	Save(ctx context.Context, tip *Tip) error
	Update(ctx context.Context, tip *Tip) error
	GetByID(ctx context.Context, id int64) (*Tip, error)
	GetByTipNo(ctx context.Context, tipNo string) (*Tip, error)
	GetByOrderID(ctx context.Context, orderID int64) ([]*Tip, error)
	GetByPassengerID(ctx context.Context, passengerID int64, offset, limit int) ([]*Tip, error)
	GetByDriverID(ctx context.Context, driverID int64, offset, limit int) ([]*Tip, error)

	// 统计
	GetDriverTipStats(ctx context.Context, driverID int64, startDate, endDate string) (*TipStats, error)
	GetTotalTipAmount(ctx context.Context, driverID int64) (int64, error)
}

// TipStats 打赏统计
type TipStats struct {
	DriverID    int64   `json:"driver_id"`
	TotalTips   int64   `json:"total_tips"`   // 总打赏次数
	TotalAmount int64   `json:"total_amount"` // 总打赏金额
	AvgAmount   float64 `json:"avg_amount"`   // 平均打赏金额
	MaxAmount   int64   `json:"max_amount"`   // 最大打赏金额
	TodayTips   int64   `json:"today_tips"`   // 今日打赏次数
	TodayAmount int64   `json:"today_amount"` // 今日打赏金额
}

// TipPresetRepository 打赏预设仓储接口
type TipPresetRepository interface {
	Save(ctx context.Context, preset *TipPreset) error
	GetByCityCode(ctx context.Context, cityCode string) (*TipPreset, error)
	GetDefault(ctx context.Context) (*TipPreset, error)
}

// 错误定义
var (
	ErrTipNotFound          = errors.New("tip not found")
	ErrTipAlreadyExists     = errors.New("tip already exists")
	ErrInvalidTipAmount     = errors.New("invalid tip amount")
	ErrTipNotPaid           = errors.New("tip not paid")
	ErrTipAlreadyPaid       = errors.New("tip already paid")
	ErrTipOrderNotCompleted = errors.New("order not completed")
)

// CanPay 检查是否可以支付
func (t *Tip) CanPay() bool {
	return t.Status == TipStatusPending
}

// MarkAsPaid 标记为已支付
func (t *Tip) MarkAsPaid(paymentNo string) error {
	if !t.CanPay() {
		return ErrTipAlreadyPaid
	}
	t.Status = TipStatusPaid
	t.PaymentNo = paymentNo
	now := time.Now()
	t.PaidAt = &now
	return nil
}

// MarkAsFailed 标记为支付失败
func (t *Tip) MarkAsFailed() error {
	if t.Status != TipStatusPending {
		return ErrTipAlreadyPaid
	}
	t.Status = TipStatusFailed
	return nil
}

// MarkAsRefunded 标记为已退款
func (t *Tip) MarkAsRefunded() error {
	if t.Status != TipStatusPaid {
		return ErrTipNotPaid
	}
	t.Status = TipStatusRefunded
	return nil
}

// GetAmountYuan 获取金额（元）
func (t *Tip) GetAmountYuan() float64 {
	return float64(t.Amount) / 100
}

// ValidateAmount 验证金额是否合法
func (t *Tip) ValidateAmount(minAmount, maxAmount int64) error {
	if t.Amount <= 0 {
		return ErrInvalidTipAmount
	}
	if minAmount > 0 && t.Amount < minAmount {
		return ErrInvalidTipAmount
	}
	if maxAmount > 0 && t.Amount > maxAmount {
		return ErrInvalidTipAmount
	}
	return nil
}
