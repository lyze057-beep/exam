package domain

import (
	"context"
	"time"
)

// PaymentStatus 支付状态
type PaymentStatus string

const (
	PaymentStatusPending         PaymentStatus = "pending"          // 待支付
	PaymentStatusProcessing      PaymentStatus = "processing"       // 支付中
	PaymentStatusPaid            PaymentStatus = "paid"             // 已支付
	PaymentStatusFailed          PaymentStatus = "failed"           // 支付失败
	PaymentStatusCancelled       PaymentStatus = "cancelled"        // 已取消
	PaymentStatusClosed          PaymentStatus = "closed"           // 已关闭
	PaymentStatusRefunding       PaymentStatus = "refunding"        // 退款中
	PaymentStatusRefunded        PaymentStatus = "refunded"         // 已退款
	PaymentStatusPartialRefunded PaymentStatus = "partial_refunded" // 部分退款
)

// PaymentMethod 支付方式
type PaymentMethod string

const (
	PaymentMethodWechat  PaymentMethod = "wechat"  // 微信支付
	PaymentMethodAlipay  PaymentMethod = "alipay"  // 支付宝
	PaymentMethodCard    PaymentMethod = "card"    // 银行卡
	PaymentMethodBalance PaymentMethod = "balance" // 余额支付
	PaymentMethodCash    PaymentMethod = "cash"    // 现金支付
)

// Payment 支付实体
type Payment struct {
	ID            int64         `json:"id" gorm:"primaryKey"`
	OrderID       int64         `json:"order_id" gorm:"index"`
	OrderNo       string        `json:"order_no"`
	PassengerID   int64         `json:"passenger_id"`
	Amount        int64         `json:"amount"`         // 金额（分）
	Currency      string        `json:"currency"`       // 货币
	PaymentMethod PaymentMethod `json:"payment_method"` // 支付方式
	PaymentNo     string        `json:"payment_no"`     // 支付单号
	ThirdPartyNo  string        `json:"third_party_no"` // 第三方单号
	Status        PaymentStatus `json:"status"`         // 支付状态
	PaidAt        *time.Time    `json:"paid_at"`        // 支付时间
	ExpireAt      *time.Time    `json:"expire_at"`      // 过期时间
	FailureReason string        `json:"failure_reason"` // 失败原因
	RefundNo      string        `json:"refund_no"`      // 退款单号
	RefundAmount  int64         `json:"refund_amount"`  // 退款金额
	RefundedAt    *time.Time    `json:"refunded_at"`    // 退款时间
	RefundReason  string        `json:"refund_reason"`  // 退款原因
	NotifyURL     string        `json:"notify_url"`     // 回调URL
	ReturnURL     string        `json:"return_url"`     // 返回URL
	ClientIP      string        `json:"client_ip"`      // 客户端IP
	DeviceInfo    string        `json:"device_info"`    // 设备信息
	Subject       string        `json:"subject"`        // 订单标题
	Body          string        `json:"body"`           // 订单描述
	Attach        string        `json:"attach"`         // 附加数据
	TimePaid      int64         `json:"time_paid"`      // 支付完成时间戳
	TimeExpire    int64         `json:"time_expire"`    // 订单过期时间戳
	MetaData      string        `json:"meta_data"`      // 元数据（JSON）
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// TableName 表名
func (Payment) TableName() string {
	return "payments"
}

// IsPaid 检查是否已支付
func (p *Payment) IsPaid() bool {
	return p.Status == PaymentStatusPaid
}

// CanRefund 检查是否可以退款
func (p *Payment) CanRefund() bool {
	return p.Status == PaymentStatusPaid && p.RefundAmount < p.Amount
}

// MarkAsPaid 标记为已支付
func (p *Payment) MarkAsPaid(thirdPartyNo string) {
	now := time.Now()
	p.Status = PaymentStatusPaid
	p.ThirdPartyNo = thirdPartyNo
	p.PaidAt = &now
	p.TimePaid = now.Unix()
	p.UpdatedAt = now
}

// MarkAsFailed 标记为支付失败
func (p *Payment) MarkAsFailed(reason string) {
	p.Status = PaymentStatusFailed
	p.FailureReason = reason
	p.UpdatedAt = time.Now()
}

// MarkAsRefunding 标记为退款中
func (p *Payment) MarkAsRefunding(refundNo string, amount int64, reason string) {
	p.Status = PaymentStatusRefunding
	p.RefundNo = refundNo
	p.RefundAmount = amount
	p.RefundReason = reason
	p.UpdatedAt = time.Now()
}

// MarkAsRefunded 标记为已退款
func (p *Payment) MarkAsRefunded() {
	now := time.Now()
	if p.RefundAmount >= p.Amount {
		p.Status = PaymentStatusRefunded
	} else {
		p.Status = PaymentStatusPartialRefunded
	}
	p.RefundedAt = &now
	p.UpdatedAt = now
}

// GetRemainingAmount 获取剩余可退金额
func (p *Payment) GetRemainingAmount() int64 {
	return p.Amount - p.RefundAmount
}

// Refund 退款记录
type Refund struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	PaymentID    int64      `json:"payment_id" gorm:"index"`
	OrderID      int64      `json:"order_id"`
	RefundNo     string     `json:"refund_no"`      // 退款单号
	ThirdPartyNo string     `json:"third_party_no"` // 第三方退款单号
	Amount       int64      `json:"amount"`         // 退款金额
	Reason       string     `json:"reason"`         // 退款原因
	Status       string     `json:"status"`         // 退款状态
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	CompletedAt  *time.Time `json:"completed_at"` // 完成时间
}

// TableName 表名
func (Refund) TableName() string {
	return "refunds"
}

// Reconciliation 对账记录
type Reconciliation struct {
	ID            int64      `json:"id" gorm:"primaryKey"`
	Date          string     `json:"date" gorm:"index"` // 对账日期
	Channel       string     `json:"channel"`           // 支付渠道
	TotalOrders   int64      `json:"total_orders"`      // 总订单数
	TotalAmount   int64      `json:"total_amount"`      // 总金额（分）
	SuccessCount  int64      `json:"success_count"`     // 成功笔数
	SuccessAmount int64      `json:"success_amount"`    // 成功金额
	RefundCount   int64      `json:"refund_count"`      // 退款笔数
	RefundAmount  int64      `json:"refund_amount"`     // 退款金额
	FeeAmount     int64      `json:"fee_amount"`        // 手续费
	NetAmount     int64      `json:"net_amount"`        // 净额
	MatchCount    int64      `json:"match_count"`       // 匹配笔数
	MismatchCount int64      `json:"mismatch_count"`    // 不匹配笔数
	MissingCount  int64      `json:"missing_count"`     // 缺失笔数
	ExtraCount    int64      `json:"extra_count"`       // 多余笔数
	Status        string     `json:"status"`            // 对账状态
	FileURL       string     `json:"file_url"`          // 对账单文件URL
	StartedAt     time.Time  `json:"started_at"`        // 开始对账时间
	CompletedAt   *time.Time `json:"completed_at"`      // 完成对账时间
	ErrorMsg      string     `json:"error_msg"`         // 错误信息
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// TableName 表名
func (Reconciliation) TableName() string {
	return "reconciliations"
}

// ReconciliationDetail 对账明细
type ReconciliationDetail struct {
	ID               int64     `json:"id" gorm:"primaryKey"`
	ReconciliationID int64     `json:"reconciliation_id" gorm:"index"`
	PaymentNo        string    `json:"payment_no"`     // 支付单号
	OrderNo          string    `json:"order_no"`       // 订单号
	ThirdPartyNo     string    `json:"third_party_no"` // 第三方单号
	OrderID          int64     `json:"order_id"`
	PlatformAmount   int64     `json:"platform_amount"` // 平台金额
	ChannelAmount    int64     `json:"channel_amount"`  // 渠道金额
	Difference       int64     `json:"difference"`      // 差异金额
	Amount           int64     `json:"amount"`          // 金额
	Status           string    `json:"status"`          // 状态：matched, mismatch, missing, extra
	PlatformStatus   string    `json:"platform_status"` // 平台状态
	ChannelStatus    string    `json:"channel_status"`  // 渠道状态
	DiffReason       string    `json:"diff_reason"`     // 差异原因
	PlatformData     string    `json:"platform_data"`   // 平台数据（JSON）
	ChannelData      string    `json:"channel_data"`    // 渠道数据（JSON）
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// TableName 表名
func (ReconciliationDetail) TableName() string {
	return "reconciliation_details"
}

// PaymentStatistics 支付统计
type PaymentStatistics struct {
	Date          string `json:"date"`
	Channel       string `json:"channel"`
	TotalCount    int64  `json:"total_count"`    // 总笔数
	TotalAmount   int64  `json:"total_amount"`   // 总金额
	SuccessCount  int64  `json:"success_count"`  // 成功笔数
	SuccessAmount int64  `json:"success_amount"` // 成功金额
	FailedCount   int64  `json:"failed_count"`   // 失败笔数
	FailedAmount  int64  `json:"failed_amount"`  // 失败金额
	RefundCount   int64  `json:"refund_count"`   // 退款笔数
	RefundAmount  int64  `json:"refund_amount"`  // 退款金额
}

// Wallet 用户钱包
type Wallet struct {
	ID            int64      `json:"id" gorm:"primaryKey"`
	UserID        int64      `json:"user_id" gorm:"index"`
	UserType      string     `json:"user_type"`      // 用户类型: passenger, driver, platform
	Balance       int64      `json:"balance"`        // 余额（分）
	Frozen        int64      `json:"frozen"`         // 冻结金额
	TotalRecharge int64      `json:"total_recharge"` // 累计充值
	TotalWithdraw int64      `json:"total_withdraw"` // 累计提现
	TotalIncome   int64      `json:"total_income"`   // 累计收入
	TotalExpense  int64      `json:"total_expense"`  // 累计支出
	PasswordHash  string     `json:"password_hash"`  // 支付密码
	Status        string     `json:"status"`         // 状态: active, frozen, closed
	LastTransAt   *time.Time `json:"last_trans_at"`  // 最后交易时间
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// TableName 表名
func (Wallet) TableName() string {
	return "wallets"
}

// WalletTransaction 钱包交易记录
type WalletTransaction struct {
	ID            int64      `json:"id" gorm:"primaryKey"`
	WalletID      int64      `json:"wallet_id" gorm:"index"`
	UserID        int64      `json:"user_id" gorm:"index"`
	Type          string     `json:"type"`           // 类型：recharge, payment, refund, withdrawal, income
	Amount        int64      `json:"amount"`         // 金额（分）
	BalanceBefore int64      `json:"balance_before"` // 交易前余额
	BalanceAfter  int64      `json:"balance_after"`  // 交易后余额
	Status        string     `json:"status"`         // 状态：pending, success, failed, cancelled
	OrderNo       string     `json:"order_no"`       // 关联订单号
	PaymentNo     string     `json:"payment_no"`     // 关联支付单号
	ReferenceID   string     `json:"reference_id"`   // 关联ID
	Description   string     `json:"description"`    // 交易描述
	Remark        string     `json:"remark"`         // 备注
	FailReason    string     `json:"fail_reason"`    // 失败原因
	ClientIP      string     `json:"client_ip"`      // 客户端IP
	TransAt       time.Time  `json:"trans_at"`       // 交易时间
	CompletedAt   *time.Time `json:"completed_at"`   // 完成时间
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// TableName 表名
func (WalletTransaction) TableName() string {
	return "wallet_transactions"
}

// ReconciliationRepository 对账仓储接口
type ReconciliationRepository interface {
	Save(ctx context.Context, reconciliation *Reconciliation) error
	Update(ctx context.Context, reconciliation *Reconciliation) error
	GetByID(ctx context.Context, id int64) (*Reconciliation, error)
	GetByDateAndChannel(ctx context.Context, date, channel string) (*Reconciliation, error)
	ListByDateRange(ctx context.Context, startDate, endDate string, offset, limit int) ([]*Reconciliation, error)
	ListByChannel(ctx context.Context, channel string, offset, limit int) ([]*Reconciliation, error)

	// 明细相关
	GetDetailsByReconciliationID(ctx context.Context, reconciliationID int64, offset, limit int) ([]*ReconciliationDetail, error)
	CountDetailsByReconciliationID(ctx context.Context, reconciliationID int64) (int64, error)
}
