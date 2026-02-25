package server

import (
	"context"

	"6/work/exam/api/rpc"
	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"
)

// WalletRPCServer 钱包gRPC服务
type WalletRPCServer struct {
	rpc.UnimplementedWalletServiceServer
	walletApp *application.WalletAppService
}

// NewWalletRPCServer 创建钱包gRPC服务
func NewWalletRPCServer(walletApp *application.WalletAppService) *WalletRPCServer {
	return &WalletRPCServer{
		walletApp: walletApp,
	}
}

// CreateWallet 创建钱包
func (s *WalletRPCServer) CreateWallet(ctx context.Context, req *rpc.CreateWalletRequest) (*rpc.CreateWalletResponse, error) {
	createReq := &application.CreateWalletRequest{
		UserID:   req.UserId,
		UserType: walletTypeToDomain(req.UserType),
		Password: req.Password,
	}

	wallet, err := s.walletApp.CreateWallet(ctx, createReq)
	if err != nil {
		return &rpc.CreateWalletResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.CreateWalletResponse{
		Success: true,
		Message: "钱包创建成功",
		Wallet:  walletToPB(wallet),
	}, nil
}

// GetWallet 获取钱包信息
func (s *WalletRPCServer) GetWallet(ctx context.Context, req *rpc.GetWalletRequest) (*rpc.GetWalletResponse, error) {
	wallet, err := s.walletApp.GetWallet(ctx, req.UserId, walletTypeToDomain(req.UserType))
	if err != nil {
		return &rpc.GetWalletResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.GetWalletResponse{
		Success: true,
		Message: "获取成功",
		Wallet:  walletToPB(wallet),
	}, nil
}

// Recharge 充值
func (s *WalletRPCServer) Recharge(ctx context.Context, req *rpc.RechargeRequest) (*rpc.RechargeResponse, error) {
	rechargeReq := &application.RechargeRequest{
		WalletID:    req.WalletId,
		UserID:      req.UserId,
		Amount:      req.Amount,
		PaymentNo:   req.PaymentNo,
		Description: req.Description,
		ClientIP:    req.ClientIp,
	}

	trans, err := s.walletApp.Recharge(ctx, rechargeReq)
	if err != nil {
		return &rpc.RechargeResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.RechargeResponse{
		Success:     true,
		Message:     "充值成功",
		Transaction: transactionToPB(trans),
	}, nil
}

// Pay 支付
func (s *WalletRPCServer) Pay(ctx context.Context, req *rpc.PayRequest) (*rpc.PayResponse, error) {
	payReq := &application.PaymentRequest{
		WalletID:    req.WalletId,
		UserID:      req.UserId,
		Amount:      req.Amount,
		OrderNo:     req.OrderNo,
		Password:    req.Password,
		Description: req.Description,
		ClientIP:    req.ClientIp,
	}

	trans, err := s.walletApp.Pay(ctx, payReq)
	if err != nil {
		return &rpc.PayResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.PayResponse{
		Success:     true,
		Message:     "支付成功",
		Transaction: transactionToPB(trans),
	}, nil
}

// Refund 退款
func (s *WalletRPCServer) Refund(ctx context.Context, req *rpc.RefundRequest) (*rpc.RefundResponse, error) {
	refundReq := &application.WalletRefundRequest{
		WalletID:    req.WalletId,
		UserID:      req.UserId,
		Amount:      req.Amount,
		OrderNo:     req.OrderNo,
		PaymentNo:   req.PaymentNo,
		Description: req.Description,
	}

	trans, err := s.walletApp.Refund(ctx, refundReq)
	if err != nil {
		return &rpc.RefundResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.RefundResponse{
		Success:     true,
		Message:     "退款成功",
		Transaction: transactionToPB(trans),
	}, nil
}

// ApplyWithdrawal 申请提现
func (s *WalletRPCServer) ApplyWithdrawal(ctx context.Context, req *rpc.ApplyWithdrawalRequest) (*rpc.ApplyWithdrawalResponse, error) {
	withdrawReq := &application.WithdrawRequest{
		WalletID:    req.WalletId,
		UserID:      req.UserId,
		Amount:      req.Amount,
		Password:    req.Password,
		BankName:    req.BankName,
		BankCardNo:  req.BankCardNo,
		AccountName: req.AccountName,
		ClientIP:    req.ClientIp,
	}

	withdrawal, err := s.walletApp.ApplyWithdrawal(ctx, withdrawReq)
	if err != nil {
		return &rpc.ApplyWithdrawalResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.ApplyWithdrawalResponse{
		Success:    true,
		Message:    "提现申请已提交",
		Withdrawal: withdrawalToPB(withdrawal),
	}, nil
}

// GetTransactions 获取交易记录
func (s *WalletRPCServer) GetTransactions(ctx context.Context, req *rpc.GetTransactionsRequest) (*rpc.GetTransactionsResponse, error) {
	transactions, total, err := s.walletApp.GetTransactions(ctx, req.UserId, walletTypeToDomain(req.UserType), int(req.Page), int(req.Size))
	if err != nil {
		return &rpc.GetTransactionsResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	pbTransactions := make([]*rpc.Transaction, len(transactions))
	for i, trans := range transactions {
		pbTransactions[i] = transactionToPB(trans)
	}

	return &rpc.GetTransactionsResponse{
		Success:      true,
		Message:      "获取成功",
		Transactions: pbTransactions,
		Total:        total,
	}, nil
}

// GetWithdrawals 获取提现记录
func (s *WalletRPCServer) GetWithdrawals(ctx context.Context, req *rpc.GetWithdrawalsRequest) (*rpc.GetWithdrawalsResponse, error) {
	withdrawals, total, err := s.walletApp.GetWithdrawals(ctx, req.WalletId, int(req.Page), int(req.Size))
	if err != nil {
		return &rpc.GetWithdrawalsResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	pbWithdrawals := make([]*rpc.Withdrawal, len(withdrawals))
	for i, w := range withdrawals {
		pbWithdrawals[i] = withdrawalToPB(w)
	}

	return &rpc.GetWithdrawalsResponse{
		Success:     true,
		Message:     "获取成功",
		Withdrawals: pbWithdrawals,
		Total:       total,
	}, nil
}

// SetPassword 设置支付密码
func (s *WalletRPCServer) SetPassword(ctx context.Context, req *rpc.SetPasswordRequest) (*rpc.SetPasswordResponse, error) {
	err := s.walletApp.SetPassword(ctx, req.WalletId, req.Password)
	if err != nil {
		return &rpc.SetPasswordResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.SetPasswordResponse{
		Success: true,
		Message: "支付密码设置成功",
	}, nil
}

// VerifyPassword 验证支付密码
func (s *WalletRPCServer) VerifyPassword(ctx context.Context, req *rpc.VerifyPasswordRequest) (*rpc.VerifyPasswordResponse, error) {
	valid := s.walletApp.VerifyPassword(ctx, req.WalletId, req.Password)

	return &rpc.VerifyPasswordResponse{
		Success: true,
		Message: "验证完成",
		Valid:   valid,
	}, nil
}

// FreezeWallet 冻结钱包
func (s *WalletRPCServer) FreezeWallet(ctx context.Context, req *rpc.FreezeWalletRequest) (*rpc.FreezeWalletResponse, error) {
	err := s.walletApp.FreezeWallet(ctx, req.WalletId)
	if err != nil {
		return &rpc.FreezeWalletResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.FreezeWalletResponse{
		Success: true,
		Message: "钱包已冻结",
	}, nil
}

// UnfreezeWallet 解冻钱包
func (s *WalletRPCServer) UnfreezeWallet(ctx context.Context, req *rpc.UnfreezeWalletRequest) (*rpc.UnfreezeWalletResponse, error) {
	err := s.walletApp.UnfreezeWallet(ctx, req.WalletId)
	if err != nil {
		return &rpc.UnfreezeWalletResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &rpc.UnfreezeWalletResponse{
		Success: true,
		Message: "钱包已解冻",
	}, nil
}

// 辅助方法

func walletTypeToDomain(t rpc.WalletType) domain.WalletType {
	switch t {
	case rpc.WalletType_WALLET_TYPE_PASSENGER:
		return domain.WalletTypePassenger
	case rpc.WalletType_WALLET_TYPE_DRIVER:
		return domain.WalletTypeDriver
	case rpc.WalletType_WALLET_TYPE_PLATFORM:
		return domain.WalletTypePlatform
	default:
		return domain.WalletTypePassenger
	}
}

func walletToPB(wallet *application.WalletDTO) *rpc.Wallet {
	if wallet == nil {
		return nil
	}

	var lastTransAt int64
	if wallet.LastTransAt != nil {
		lastTransAt = wallet.LastTransAt.Unix()
	}

	var userType rpc.WalletType
	switch wallet.UserType {
	case "passenger":
		userType = rpc.WalletType_WALLET_TYPE_PASSENGER
	case "driver":
		userType = rpc.WalletType_WALLET_TYPE_DRIVER
	case "platform":
		userType = rpc.WalletType_WALLET_TYPE_PLATFORM
	}

	return &rpc.Wallet{
		Id:            wallet.ID,
		UserId:        wallet.UserID,
		UserType:      userType,
		Balance:       wallet.Balance,
		FrozenAmount:  wallet.FrozenAmount,
		TotalRecharge: wallet.TotalRecharge,
		TotalWithdraw: wallet.TotalWithdraw,
		TotalIncome:   wallet.TotalIncome,
		TotalExpense:  wallet.TotalExpense,
		Status:        wallet.Status,
		LastTransAt:   lastTransAt,
		CreatedAt:     wallet.CreatedAt.Unix(),
	}
}

func transactionToPB(trans *application.TransactionDTO) *rpc.Transaction {
	if trans == nil {
		return nil
	}

	var transType rpc.TransactionType
	switch trans.Type {
	case "recharge":
		transType = rpc.TransactionType_TRANSACTION_TYPE_RECHARGE
	case "payment":
		transType = rpc.TransactionType_TRANSACTION_TYPE_PAYMENT
	case "refund":
		transType = rpc.TransactionType_TRANSACTION_TYPE_REFUND
	case "withdrawal":
		transType = rpc.TransactionType_TRANSACTION_TYPE_WITHDRAWAL
	case "income":
		transType = rpc.TransactionType_TRANSACTION_TYPE_INCOME
	case "bonus":
		transType = rpc.TransactionType_TRANSACTION_TYPE_BONUS
	case "penalty":
		transType = rpc.TransactionType_TRANSACTION_TYPE_PENALTY
	case "adjustment":
		transType = rpc.TransactionType_TRANSACTION_TYPE_ADJUSTMENT
	}

	var status rpc.TransactionStatus
	switch trans.Status {
	case "pending":
		status = rpc.TransactionStatus_TRANSACTION_STATUS_PENDING
	case "success":
		status = rpc.TransactionStatus_TRANSACTION_STATUS_SUCCESS
	case "failed":
		status = rpc.TransactionStatus_TRANSACTION_STATUS_FAILED
	case "cancelled":
		status = rpc.TransactionStatus_TRANSACTION_STATUS_CANCELLED
	}

	return &rpc.Transaction{
		Id:            trans.ID,
		Type:          transType,
		Amount:        trans.Amount,
		BalanceBefore: trans.BalanceBefore,
		BalanceAfter:  trans.BalanceAfter,
		Status:        status,
		OrderNo:       trans.OrderNo,
		Description:   trans.Description,
		TransAt:       trans.TransAt.Unix(),
	}
}

func withdrawalToPB(w *application.WithdrawalDTO) *rpc.Withdrawal {
	if w == nil {
		return nil
	}

	var completedAt int64
	if w.CompletedAt != nil {
		completedAt = w.CompletedAt.Unix()
	}

	return &rpc.Withdrawal{
		Id:           w.ID,
		Amount:       w.Amount,
		Fee:          w.Fee,
		ActualAmount: w.ActualAmount,
		Status:       w.Status,
		BankName:     w.BankName,
		BankCardNo:   w.BankCardNo,
		AppliedAt:    w.AppliedAt.Unix(),
		CompletedAt:  completedAt,
	}
}
