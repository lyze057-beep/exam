package domain

import (
	"context"
	"errors"
	"time"
)

// WalletType 钱包类型
type WalletType string

const (
	WalletTypePassenger WalletType = "passenger" // 乘客钱包
	WalletTypeDriver    WalletType = "driver"    // 司机钱包
	WalletTypePlatform  WalletType = "platform"  // 平台钱包
)

// TransactionType 交易类型
type TransactionType string

const (
	TransactionTypeRecharge   TransactionType = "recharge"   // 充值
	TransactionTypePayment    TransactionType = "payment"    // 支付
	TransactionTypeRefund     TransactionType = "refund"     // 退款
	TransactionTypeWithdrawal TransactionType = "withdrawal" // 提现
	TransactionTypeIncome     TransactionType = "income"     // 收入
	TransactionTypeBonus      TransactionType = "bonus"      // 奖励
	TransactionTypePenalty    TransactionType = "penalty"    // 罚款
	TransactionTypeAdjustment TransactionType = "adjustment" // 调整
)

// TransactionStatus 交易状态
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"   // 待处理
	TransactionStatusSuccess   TransactionStatus = "success"   // 成功
	TransactionStatusFailed    TransactionStatus = "failed"    // 失败
	TransactionStatusCancelled TransactionStatus = "cancelled" // 已取消
)

// WithdrawalRequest 提现申请（扩展payment.go中的定义）
type WithdrawalRequest struct {
	ID           int64      `json:"id" gorm:"primaryKey"`
	WalletID     int64      `json:"wallet_id" gorm:"index"` // 钱包ID
	UserID       int64      `json:"user_id" gorm:"index"`   // 用户ID
	UserType     string     `json:"user_type"`              // 用户类型
	Amount       int64      `json:"amount"`                 // 提现金额（分）
	Fee          int64      `json:"fee"`                    // 手续费（分）
	ActualAmount int64      `json:"actual_amount"`          // 实际到账金额（分）
	Status       string     `json:"status"`                 // 状态: pending, processing, success, failed
	BankName     string     `json:"bank_name"`              // 银行名称
	BankCardNo   string     `json:"bank_card_no"`           // 银行卡号（脱敏）
	AccountName  string     `json:"account_name"`           // 开户名
	ThirdPartyNo string     `json:"third_party_no"`         // 第三方单号
	FailReason   string     `json:"fail_reason"`            // 失败原因
	AppliedAt    time.Time  `json:"applied_at"`             // 申请时间
	ProcessedAt  *time.Time `json:"processed_at"`           // 处理时间
	CompletedAt  *time.Time `json:"completed_at"`           // 完成时间
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// TableName 表名
func (WithdrawalRequest) TableName() string {
	return "withdrawal_requests"
}

// WalletRepository 钱包仓储接口
type WalletRepository interface {
	// 钱包操作
	GetByID(ctx context.Context, id int64) (*Wallet, error)
	GetByUserID(ctx context.Context, userID int64, userType WalletType) (*Wallet, error)
	Save(ctx context.Context, wallet *Wallet) error
	Update(ctx context.Context, wallet *Wallet) error
	UpdateBalance(ctx context.Context, walletID int64, delta int64) error

	// 交易记录操作
	GetTransactionByID(ctx context.Context, id int64) (*WalletTransaction, error)
	GetTransactionsByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*WalletTransaction, error)
	GetTransactionsByUserID(ctx context.Context, userID int64, userType WalletType, offset, limit int) ([]*WalletTransaction, error)
	SaveTransaction(ctx context.Context, trans *WalletTransaction) error
	UpdateTransaction(ctx context.Context, trans *WalletTransaction) error

	// 提现操作
	GetWithdrawalByID(ctx context.Context, id int64) (*WithdrawalRequest, error)
	GetWithdrawalsByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*WithdrawalRequest, error)
	SaveWithdrawal(ctx context.Context, withdrawal *WithdrawalRequest) error
	UpdateWithdrawal(ctx context.Context, withdrawal *WithdrawalRequest) error
}

// 错误定义
var (
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrWalletFrozen        = errors.New("wallet is frozen")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrWithdrawalNotFound  = errors.New("withdrawal not found")
	ErrInvalidPassword     = errors.New("invalid password")
	ErrWalletAlreadyExists = errors.New("wallet already exists")
)

// IsActive 检查钱包是否可用
func (w *Wallet) IsActive() bool {
	return w.Status == "active"
}

// CanWithdraw 检查是否可以提现
func (w *Wallet) CanWithdraw(amount int64) bool {
	if !w.IsActive() {
		return false
	}
	return w.Balance >= amount && amount > 0
}

// CanPay 检查是否可以支付
func (w *Wallet) CanPay(amount int64) bool {
	if !w.IsActive() {
		return false
	}
	return w.Balance >= amount && amount > 0
}

// FreezeAmount 冻结金额
func (w *Wallet) FreezeAmount(amount int64) error {
	if w.Balance < amount {
		return ErrInsufficientBalance
	}
	w.Balance -= amount
	w.Frozen += amount
	w.UpdatedAt = time.Now()
	return nil
}

// UnfreezeAmount 解冻金额
func (w *Wallet) UnfreezeAmount(amount int64) error {
	if w.Frozen < amount {
		return ErrInsufficientBalance
	}
	w.Frozen -= amount
	w.Balance += amount
	w.UpdatedAt = time.Now()
	return nil
}

// Debit 扣款
func (w *Wallet) Debit(amount int64) error {
	if !w.IsActive() {
		return ErrWalletFrozen
	}
	if w.Balance < amount {
		return ErrInsufficientBalance
	}
	if amount <= 0 {
		return ErrInvalidAmount
	}
	w.Balance -= amount
	w.UpdatedAt = time.Now()
	return nil
}

// Credit 入账
func (w *Wallet) Credit(amount int64) error {
	if !w.IsActive() {
		return ErrWalletFrozen
	}
	if amount <= 0 {
		return ErrInvalidAmount
	}
	w.Balance += amount
	w.UpdatedAt = time.Now()
	return nil
}

// Recharge 充值
func (w *Wallet) Recharge(amount int64) error {
	if !w.IsActive() {
		return ErrWalletFrozen
	}
	if amount <= 0 {
		return ErrInvalidAmount
	}
	w.Balance += amount
	w.UpdatedAt = time.Now()
	return nil
}

// Withdraw 提现
func (w *Wallet) Withdraw(amount int64) error {
	if !w.IsActive() {
		return ErrWalletFrozen
	}
	if w.Balance < amount {
		return ErrInsufficientBalance
	}
	if amount <= 0 {
		return ErrInvalidAmount
	}
	w.Balance -= amount
	w.UpdatedAt = time.Now()
	return nil
}
