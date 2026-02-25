package application

import (
	"6/work/exam/internal/basic/domain"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// WalletAppService 钱包应用服务
type WalletAppService struct {
	walletRepo     domain.WalletRepository
	eventPublisher EventPublisher
}

// NewWalletAppService 创建钱包应用服务
func NewWalletAppService(walletRepo domain.WalletRepository, eventPublisher EventPublisher) *WalletAppService {
	return &WalletAppService{
		walletRepo:     walletRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateWalletRequest 创建钱包请求
type CreateWalletRequest struct {
	UserID   int64             `json:"user_id"`
	UserType domain.WalletType `json:"user_type"`
	Password string            `json:"password"` // 初始支付密码
}

// RechargeRequest 充值请求
type RechargeRequest struct {
	WalletID    int64  `json:"wallet_id"`
	UserID      int64  `json:"user_id"`
	Amount      int64  `json:"amount"`     // 充值金额（分）
	PaymentNo   string `json:"payment_no"` // 关联支付单号
	Description string `json:"description"`
	ClientIP    string `json:"client_ip"`
}

// PaymentRequest 支付请求
type PaymentRequest struct {
	WalletID    int64  `json:"wallet_id"`
	UserID      int64  `json:"user_id"`
	Amount      int64  `json:"amount"`   // 支付金额（分）
	OrderNo     string `json:"order_no"` // 关联订单号
	Password    string `json:"password"` // 支付密码
	Description string `json:"description"`
	ClientIP    string `json:"client_ip"`
}

// WithdrawRequest 提现请求
type WithdrawRequest struct {
	WalletID    int64  `json:"wallet_id"`
	UserID      int64  `json:"user_id"`
	Amount      int64  `json:"amount"`       // 提现金额（分）
	Password    string `json:"password"`     // 支付密码
	BankName    string `json:"bank_name"`    // 银行名称
	BankCardNo  string `json:"bank_card_no"` // 银行卡号
	AccountName string `json:"account_name"` // 开户名
	ClientIP    string `json:"client_ip"`
}

// WalletRefundRequest 钱包退款请求
type WalletRefundRequest struct {
	WalletID    int64  `json:"wallet_id"`
	UserID      int64  `json:"user_id"`
	Amount      int64  `json:"amount"`     // 退款金额（分）
	OrderNo     string `json:"order_no"`   // 关联订单号
	PaymentNo   string `json:"payment_no"` // 关联支付单号
	Description string `json:"description"`
}

// IncomeRequest 收入请求（司机收入）
type IncomeRequest struct {
	WalletID    int64  `json:"wallet_id"`
	UserID      int64  `json:"user_id"`
	Amount      int64  `json:"amount"`   // 收入金额（分）
	OrderNo     string `json:"order_no"` // 关联订单号
	Description string `json:"description"`
}

// WalletDTO 钱包DTO
type WalletDTO struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	UserType      string     `json:"user_type"`
	Balance       float64    `json:"balance"`        // 元
	FrozenAmount  float64    `json:"frozen_amount"`  // 元
	TotalRecharge float64    `json:"total_recharge"` // 元
	TotalWithdraw float64    `json:"total_withdraw"` // 元
	TotalIncome   float64    `json:"total_income"`   // 元
	TotalExpense  float64    `json:"total_expense"`  // 元
	Status        string     `json:"status"`
	LastTransAt   *time.Time `json:"last_trans_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

// TransactionDTO 交易记录DTO
type TransactionDTO struct {
	ID            int64     `json:"id"`
	Type          string    `json:"type"`
	Amount        float64   `json:"amount"`         // 元
	BalanceBefore float64   `json:"balance_before"` // 元
	BalanceAfter  float64   `json:"balance_after"`  // 元
	Status        string    `json:"status"`
	OrderNo       string    `json:"order_no"`
	Description   string    `json:"description"`
	TransAt       time.Time `json:"trans_at"`
}

// WithdrawalDTO 提现记录DTO
type WithdrawalDTO struct {
	ID           int64      `json:"id"`
	Amount       float64    `json:"amount"`        // 元
	Fee          float64    `json:"fee"`           // 元
	ActualAmount float64    `json:"actual_amount"` // 元
	Status       string     `json:"status"`
	BankName     string     `json:"bank_name"`
	BankCardNo   string     `json:"bank_card_no"`
	AppliedAt    time.Time  `json:"applied_at"`
	CompletedAt  *time.Time `json:"completed_at"`
}

// CreateWallet 创建钱包
func (s *WalletAppService) CreateWallet(ctx context.Context, req *CreateWalletRequest) (*WalletDTO, error) {
	// 检查是否已存在
	existing, err := s.walletRepo.GetByUserID(ctx, req.UserID, req.UserType)
	if err == nil && existing != nil {
		return nil, domain.ErrWalletAlreadyExists
	}

	// 创建钱包
	wallet := &domain.Wallet{
		UserID:        req.UserID,
		UserType:      string(req.UserType),
		Balance:       0,
		Frozen:        0,
		TotalRecharge: 0,
		TotalWithdraw: 0,
		TotalIncome:   0,
		TotalExpense:  0,
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// 如果有初始密码，设置支付密码
	if req.Password != "" {
		wallet.PasswordHash = walletHashPassword(req.Password)
	}

	if err := s.walletRepo.Save(ctx, wallet); err != nil {
		return nil, err
	}

	return s.toWalletDTO(wallet), nil
}

// GetWallet 获取钱包信息
func (s *WalletAppService) GetWallet(ctx context.Context, userID int64, userType domain.WalletType) (*WalletDTO, error) {
	wallet, err := s.walletRepo.GetByUserID(ctx, userID, userType)
	if err != nil {
		return nil, err
	}
	return s.toWalletDTO(wallet), nil
}

// GetWalletByID 根据ID获取钱包
func (s *WalletAppService) GetWalletByID(ctx context.Context, walletID int64) (*WalletDTO, error) {
	wallet, err := s.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	return s.toWalletDTO(wallet), nil
}

// Recharge 充值
func (s *WalletAppService) Recharge(ctx context.Context, req *RechargeRequest) (*TransactionDTO, error) {
	wallet, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, err
	}

	if !wallet.IsActive() {
		return nil, domain.ErrWalletFrozen
	}

	// 创建交易记录
	trans := &domain.WalletTransaction{
		WalletID:      wallet.ID,
		UserID:        req.UserID,
		Type:          string(domain.TransactionTypeRecharge),
		Amount:        req.Amount,
		BalanceBefore: wallet.Balance,
		BalanceAfter:  wallet.Balance + req.Amount,
		Status:        string(domain.TransactionStatusPending),
		PaymentNo:     req.PaymentNo,
		Description:   req.Description,
		ClientIP:      req.ClientIP,
		TransAt:       time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.walletRepo.SaveTransaction(ctx, trans); err != nil {
		return nil, err
	}

	// 更新钱包余额
	if err := wallet.Recharge(req.Amount); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	// 更新累计充值
	wallet.TotalRecharge += req.Amount

	if err := s.walletRepo.Update(ctx, wallet); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	// 标记交易成功
	trans.Status = string(domain.TransactionStatusSuccess)
	now := time.Now()
	trans.CompletedAt = &now
	trans.UpdatedAt = now
	if err := s.walletRepo.UpdateTransaction(ctx, trans); err != nil {
		return nil, err
	}

	// 发布充值成功事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishWalletRecharged(ctx, req.UserID, float64(req.Amount)/100, trans.BalanceAfter)
	}

	return s.toTransactionDTO(trans), nil
}

// Pay 钱包支付
func (s *WalletAppService) Pay(ctx context.Context, req *PaymentRequest) (*TransactionDTO, error) {
	wallet, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, err
	}

	// 验证支付密码
	if wallet.PasswordHash != "" {
		if !walletVerifyPassword(req.Password, wallet.PasswordHash) {
			return nil, domain.ErrInvalidPassword
		}
	}

	if !wallet.IsActive() {
		return nil, domain.ErrWalletFrozen
	}

	// 创建交易记录
	trans := &domain.WalletTransaction{
		WalletID:      wallet.ID,
		UserID:        req.UserID,
		Type:          string(domain.TransactionTypePayment),
		Amount:        -req.Amount, // 支付为负
		BalanceBefore: wallet.Balance,
		BalanceAfter:  wallet.Balance - req.Amount,
		Status:        string(domain.TransactionStatusPending),
		OrderNo:       req.OrderNo,
		Description:   req.Description,
		ClientIP:      req.ClientIP,
		TransAt:       time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.walletRepo.SaveTransaction(ctx, trans); err != nil {
		return nil, err
	}

	// 扣款
	if err := wallet.Debit(req.Amount); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	// 更新累计支出
	wallet.TotalExpense += req.Amount

	if err := s.walletRepo.Update(ctx, wallet); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	// 标记交易成功
	// 发布支付成功事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishWalletPaymentCompleted(ctx, req.OrderNo, float64(req.Amount)/100, wallet.Balance)
	}

	return s.toTransactionDTO(trans), nil
}

// Refund 退款到钱包
func (s *WalletAppService) Refund(ctx context.Context, req *WalletRefundRequest) (*TransactionDTO, error) {
	wallet, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, err
	}

	if !wallet.IsActive() {
		return nil, domain.ErrWalletFrozen
	}

	// 创建交易记录
	trans := &domain.WalletTransaction{
		WalletID:      wallet.ID,
		UserID:        req.UserID,
		Type:          string(domain.TransactionTypeRefund),
		Amount:        req.Amount,
		BalanceBefore: wallet.Balance,
		BalanceAfter:  wallet.Balance + req.Amount,
		Status:        string(domain.TransactionStatusPending),
		OrderNo:       req.OrderNo,
		PaymentNo:     req.PaymentNo,
		Description:   req.Description,
		TransAt:       time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.walletRepo.SaveTransaction(ctx, trans); err != nil {
		return nil, err
	}

	// 入账
	if err := wallet.Credit(req.Amount); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	if err := s.walletRepo.Update(ctx, wallet); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	// 标记交易成功
	trans.Status = string(domain.TransactionStatusSuccess)
	now := time.Now()
	trans.CompletedAt = &now
	trans.UpdatedAt = now
	if err := s.walletRepo.UpdateTransaction(ctx, trans); err != nil {
		return nil, err
	}

	// 发布退款成功事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishWalletRefunded(ctx, req.OrderNo, float64(req.Amount)/100, wallet.Balance)
	}

	return s.toTransactionDTO(trans), nil
}

// AddIncome 添加收入（司机收入）
func (s *WalletAppService) AddIncome(ctx context.Context, req *IncomeRequest) (*TransactionDTO, error) {
	wallet, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, err
	}

	if !wallet.IsActive() {
		return nil, domain.ErrWalletFrozen
	}

	// 创建交易记录
	trans := &domain.WalletTransaction{
		WalletID:      wallet.ID,
		UserID:        req.UserID,
		Type:          string(domain.TransactionTypeIncome),
		Amount:        req.Amount,
		BalanceBefore: wallet.Balance,
		BalanceAfter:  wallet.Balance + req.Amount,
		Status:        string(domain.TransactionStatusPending),
		OrderNo:       req.OrderNo,
		Description:   req.Description,
		TransAt:       time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.walletRepo.SaveTransaction(ctx, trans); err != nil {
		return nil, err
	}

	// 入账
	if err := wallet.Credit(req.Amount); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	// 更新累计收入
	wallet.TotalIncome += req.Amount

	if err := s.walletRepo.Update(ctx, wallet); err != nil {
		trans.Status = string(domain.TransactionStatusFailed)
		trans.FailReason = err.Error()
		s.walletRepo.UpdateTransaction(ctx, trans)
		return nil, err
	}

	// 标记交易成功
	trans.Status = string(domain.TransactionStatusSuccess)
	now := time.Now()
	trans.CompletedAt = &now
	trans.UpdatedAt = now
	if err := s.walletRepo.UpdateTransaction(ctx, trans); err != nil {
		return nil, err
	}

	// 发布收入到账事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishDriverIncomeReceived(ctx, req.UserID, req.OrderNo, float64(req.Amount)/100, wallet.Balance)
	}

	return s.toTransactionDTO(trans), nil
}

// ApplyWithdrawal 申请提现
func (s *WalletAppService) ApplyWithdrawal(ctx context.Context, req *WithdrawRequest) (*WithdrawalDTO, error) {
	wallet, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, err
	}

	// 验证支付密码
	if wallet.PasswordHash != "" {
		if !walletVerifyPassword(req.Password, wallet.PasswordHash) {
			return nil, domain.ErrInvalidPassword
		}
	}

	if !wallet.IsActive() {
		return nil, domain.ErrWalletFrozen
	}

	// 计算手续费（示例：每笔2元）
	fee := int64(200) // 2元
	if req.Amount <= fee {
		return nil, fmt.Errorf("withdrawal amount must be greater than fee")
	}

	actualAmount := req.Amount - fee

	// 冻结提现金额
	if err := wallet.FreezeAmount(req.Amount); err != nil {
		return nil, err
	}

	if err := s.walletRepo.Update(ctx, wallet); err != nil {
		// 回滚冻结
		_ = wallet.UnfreezeAmount(req.Amount)
		return nil, err
	}

	// 创建提现申请
	withdrawal := &domain.WithdrawalRequest{
		WalletID:     wallet.ID,
		UserID:       req.UserID,
		UserType:     string(wallet.UserType),
		Amount:       req.Amount,
		Fee:          fee,
		ActualAmount: actualAmount,
		Status:       "pending",
		BankName:     req.BankName,
		BankCardNo:   maskBankCard(req.BankCardNo),
		AccountName:  req.AccountName,
		AppliedAt:    time.Now(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.walletRepo.SaveWithdrawal(ctx, withdrawal); err != nil {
		// 回滚冻结
		_ = wallet.UnfreezeAmount(req.Amount)
		return nil, err
	}

	return s.toWithdrawalDTO(withdrawal), nil
}

// GetTransactions 获取交易记录
func (s *WalletAppService) GetTransactions(ctx context.Context, userID int64, userType domain.WalletType, page, size int) ([]*TransactionDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	transactions, err := s.walletRepo.GetTransactionsByUserID(ctx, userID, userType, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*TransactionDTO, len(transactions))
	for i, trans := range transactions {
		dtos[i] = s.toTransactionDTO(trans)
	}

	return dtos, int64(len(dtos)), nil
}

// GetWithdrawals 获取提现记录
func (s *WalletAppService) GetWithdrawals(ctx context.Context, walletID int64, page, size int) ([]*WithdrawalDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	withdrawals, err := s.walletRepo.GetWithdrawalsByWalletID(ctx, walletID, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*WithdrawalDTO, len(withdrawals))
	for i, w := range withdrawals {
		dtos[i] = s.toWithdrawalDTO(w)
	}

	return dtos, int64(len(dtos)), nil
}

// SetPassword 设置支付密码
func (s *WalletAppService) SetPassword(ctx context.Context, walletID int64, password string) error {
	wallet, err := s.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		return err
	}

	wallet.PasswordHash = walletHashPassword(password)
	wallet.UpdatedAt = time.Now()

	return s.walletRepo.Update(ctx, wallet)
}

// VerifyPassword 验证支付密码
func (s *WalletAppService) VerifyPassword(ctx context.Context, walletID int64, password string) bool {
	wallet, err := s.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		return false
	}

	return walletVerifyPassword(password, wallet.PasswordHash)
}

// FreezeWallet 冻结钱包
func (s *WalletAppService) FreezeWallet(ctx context.Context, walletID int64) error {
	wallet, err := s.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		return err
	}

	wallet.Status = "frozen"
	wallet.UpdatedAt = time.Now()

	return s.walletRepo.Update(ctx, wallet)
}

// UnfreezeWallet 解冻钱包
func (s *WalletAppService) UnfreezeWallet(ctx context.Context, walletID int64) error {
	wallet, err := s.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		return err
	}

	wallet.Status = "active"
	wallet.UpdatedAt = time.Now()

	return s.walletRepo.Update(ctx, wallet)
}

// 辅助方法

func (s *WalletAppService) toWalletDTO(wallet *domain.Wallet) *WalletDTO {
	return &WalletDTO{
		ID:            wallet.ID,
		UserID:        wallet.UserID,
		UserType:      wallet.UserType,
		Balance:       float64(wallet.Balance) / 100,
		FrozenAmount:  float64(wallet.Frozen) / 100,
		TotalRecharge: float64(wallet.TotalRecharge) / 100,
		TotalWithdraw: float64(wallet.TotalWithdraw) / 100,
		TotalIncome:   float64(wallet.TotalIncome) / 100,
		TotalExpense:  float64(wallet.TotalExpense) / 100,
		Status:        wallet.Status,
		LastTransAt:   wallet.LastTransAt,
		CreatedAt:     wallet.CreatedAt,
	}
}

func (s *WalletAppService) toTransactionDTO(trans *domain.WalletTransaction) *TransactionDTO {
	return &TransactionDTO{
		ID:            trans.ID,
		Type:          string(trans.Type),
		Amount:        float64(trans.Amount) / 100,
		BalanceBefore: float64(trans.BalanceBefore) / 100,
		BalanceAfter:  float64(trans.BalanceAfter) / 100,
		Status:        string(trans.Status),
		OrderNo:       trans.OrderNo,
		Description:   trans.Description,
		TransAt:       trans.TransAt,
	}
}

func (s *WalletAppService) toWithdrawalDTO(w *domain.WithdrawalRequest) *WithdrawalDTO {
	return &WithdrawalDTO{
		ID:           w.ID,
		Amount:       float64(w.Amount) / 100,
		Fee:          float64(w.Fee) / 100,
		ActualAmount: float64(w.ActualAmount) / 100,
		Status:       w.Status,
		BankName:     w.BankName,
		BankCardNo:   w.BankCardNo,
		AppliedAt:    w.AppliedAt,
		CompletedAt:  w.CompletedAt,
	}
}

func walletHashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func walletVerifyPassword(password, hash string) bool {
	return walletHashPassword(password) == hash
}

func maskBankCard(cardNo string) string {
	if len(cardNo) <= 8 {
		return cardNo
	}
	return cardNo[:4] + "****" + cardNo[len(cardNo)-4:]
}
