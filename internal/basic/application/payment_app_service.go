package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// PaymentAppService 支付应用服务
type PaymentAppService struct {
	paymentRepo        PaymentRepository
	refundRepo         RefundRepository
	walletRepo         WalletRepository
	walletTxRepo       WalletTransactionRepository
	reconciliationRepo ReconciliationRepository
	gateway            PaymentGateway
	eventPublisher     *EventPublisherService
}

// PaymentRepository 支付仓储接口
type PaymentRepository interface {
	Save(ctx context.Context, payment *domain.Payment) error
	Update(ctx context.Context, payment *domain.Payment) error
	GetByID(ctx context.Context, id int64) (*domain.Payment, error)
	GetByOrderID(ctx context.Context, orderID int64) (*domain.Payment, error)
	GetByPaymentNo(ctx context.Context, paymentNo string) (*domain.Payment, error)
	GetByThirdPartyNo(ctx context.Context, thirdPartyNo string) (*domain.Payment, error)
	ListByStatus(ctx context.Context, status domain.PaymentStatus, limit int) ([]*domain.Payment, error)
	GetPaymentsByDate(ctx context.Context, date string, channel string) ([]*domain.Payment, error)

	// 统计相关方法
	GetRefundAmountByDate(ctx context.Context, date string) (float64, error)
}

// RefundRepository 退款仓储接口
type RefundRepository interface {
	Save(ctx context.Context, refund *domain.Refund) error
	Update(ctx context.Context, refund *domain.Refund) error
	GetByID(ctx context.Context, id int64) (*domain.Refund, error)
	GetByRefundNo(ctx context.Context, refundNo string) (*domain.Refund, error)
	GetByPaymentID(ctx context.Context, paymentID int64) ([]*domain.Refund, error)
}

// WalletRepository 钱包仓储接口
type WalletRepository interface {
	Save(ctx context.Context, wallet *domain.Wallet) error
	Update(ctx context.Context, wallet *domain.Wallet) error
	GetByUserID(ctx context.Context, userID int64) (*domain.Wallet, error)
	GetByID(ctx context.Context, id int64) (*domain.Wallet, error)
}

// WalletTransactionRepository 钱包交易仓储接口
type WalletTransactionRepository interface {
	Save(ctx context.Context, tx *domain.WalletTransaction) error
	GetByWalletID(ctx context.Context, walletID int64, limit int) ([]*domain.WalletTransaction, error)
}

// ReconciliationRepository 对账仓储接口
type ReconciliationRepository interface {
	Save(ctx context.Context, rec *domain.Reconciliation) error
	Update(ctx context.Context, rec *domain.Reconciliation) error
	GetByID(ctx context.Context, id int64) (*domain.Reconciliation, error)
	GetByDateAndChannel(ctx context.Context, date, channel string) (*domain.Reconciliation, error)
	SaveDetail(ctx context.Context, detail *domain.ReconciliationDetail) error
	GetDetailsByReconciliationID(ctx context.Context, reconciliationID int64, offset, limit int) ([]*domain.ReconciliationDetail, error)
	CountDetailsByReconciliationID(ctx context.Context, reconciliationID int64) (int64, error)
}

// PaymentGateway 支付网关接口
type PaymentGateway interface {
	CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*CreatePaymentResponse, error)
	QueryPayment(ctx context.Context, paymentNo string) (*PaymentQueryResult, error)
	ClosePayment(ctx context.Context, paymentNo string) error
	Refund(ctx context.Context, req *RefundRequest) (*RefundResponse, error)
	QueryRefund(ctx context.Context, refundNo string) (*RefundQueryResult, error)
	DownloadBill(ctx context.Context, date string) (*BillDownloadResult, error)
}

// CreatePaymentRequest 创建支付请求
type CreatePaymentRequest struct {
	OrderID       int64
	Amount        int64
	Currency      string
	PaymentMethod domain.PaymentMethod
	Subject       string
	Body          string
	ClientIP      string
	NotifyURL     string
	ReturnURL     string
	ExpireMinutes int
}

// CreatePaymentResponse 创建支付响应
type CreatePaymentResponse struct {
	PaymentNo    string
	ThirdPartyNo string
	PayURL       string
	PayData      map[string]string
	ExpireAt     time.Time
}

// PaymentQueryResult 支付查询结果
type PaymentQueryResult struct {
	Status        domain.PaymentStatus
	ThirdPartyNo  string
	PaidAt        *time.Time
	Amount        int64
	FailureReason string
}

// RefundRequest 退款请求
type RefundRequest struct {
	PaymentNo string
	RefundNo  string
	Amount    int64
	Reason    string
}

// RefundResponse 退款响应
type RefundResponse struct {
	RefundNo     string
	ThirdPartyNo string
	Status       string
}

// RefundQueryResult 退款查询结果
type RefundQueryResult struct {
	Status       string
	ThirdPartyNo string
	CompletedAt  *time.Time
	Amount       int64
}

// BillDownloadResult 账单下载结果
type BillDownloadResult struct {
	FileURL     string
	FileContent []byte
}

// NewPaymentAppService 创建支付应用服务
func NewPaymentAppService(
	paymentRepo PaymentRepository,
	refundRepo RefundRepository,
	walletRepo WalletRepository,
	walletTxRepo WalletTransactionRepository,
	reconciliationRepo ReconciliationRepository,
	gateway PaymentGateway,
	eventPublisher *EventPublisherService,
) *PaymentAppService {
	return &PaymentAppService{
		paymentRepo:        paymentRepo,
		refundRepo:         refundRepo,
		walletRepo:         walletRepo,
		walletTxRepo:       walletTxRepo,
		reconciliationRepo: reconciliationRepo,
		gateway:            gateway,
		eventPublisher:     eventPublisher,
	}
}

// CreatePayment 创建支付
func (s *PaymentAppService) CreatePayment(ctx context.Context, orderID int64, orderNo string, passengerID int64, amount int64, method domain.PaymentMethod, subject, body, clientIP string) (*domain.Payment, error) {
	// 检查是否已存在支付记录
	existing, err := s.paymentRepo.GetByOrderID(ctx, orderID)
	if err == nil && existing != nil {
		if existing.Status == domain.PaymentStatusPaid {
			return nil, fmt.Errorf("order already paid")
		}
		if existing.Status == domain.PaymentStatusPending {
			// 返回现有的支付记录
			return existing, nil
		}
	}

	// 生成支付单号
	paymentNo := generatePaymentNo()

	// 创建支付记录
	payment := &domain.Payment{
		OrderID:       orderID,
		OrderNo:       orderNo,
		PassengerID:   passengerID,
		Amount:        amount,
		Currency:      "CNY",
		PaymentMethod: method,
		PaymentNo:     paymentNo,
		Status:        domain.PaymentStatusPending,
		Subject:       subject,
		Body:          body,
		ClientIP:      clientIP,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.paymentRepo.Save(ctx, payment); err != nil {
		return nil, err
	}

	// 调用支付网关创建支付
	req := &CreatePaymentRequest{
		OrderID:       orderID,
		Amount:        amount,
		Currency:      "CNY",
		PaymentMethod: method,
		Subject:       subject,
		Body:          body,
		ClientIP:      clientIP,
		ExpireMinutes: 30,
	}

	resp, err := s.gateway.CreatePayment(ctx, req)
	if err != nil {
		payment.MarkAsFailed(err.Error())
		s.paymentRepo.Update(ctx, payment)
		return nil, err
	}

	payment.ThirdPartyNo = resp.ThirdPartyNo
	payment.ExpireAt = &resp.ExpireAt
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, err
	}

	return payment, nil
}

// ProcessPaymentCallback 处理支付回调
func (s *PaymentAppService) ProcessPaymentCallback(ctx context.Context, paymentNo, thirdPartyNo string, success bool) error {
	payment, err := s.paymentRepo.GetByPaymentNo(ctx, paymentNo)
	if err != nil {
		return err
	}

	if payment.Status != domain.PaymentStatusPending && payment.Status != domain.PaymentStatusProcessing {
		return fmt.Errorf("payment status is not pending: %s", payment.Status)
	}

	if success {
		payment.MarkAsPaid(thirdPartyNo)
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return err
		}

		// 发布支付完成事件
		if s.eventPublisher != nil {
			_ = s.eventPublisher.PublishPaymentCompleted(ctx, payment.OrderNo, payment.PaymentNo, float64(payment.Amount)/100, string(payment.PaymentMethod))
		}
	} else {
		payment.MarkAsFailed("payment failed")
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return err
		}
	}

	return nil
}

// QueryPaymentStatus 查询支付状态
func (s *PaymentAppService) QueryPaymentStatus(ctx context.Context, paymentNo string) (*domain.Payment, error) {
	payment, err := s.paymentRepo.GetByPaymentNo(ctx, paymentNo)
	if err != nil {
		return nil, err
	}

	// 如果还是待支付状态，查询网关
	if payment.Status == domain.PaymentStatusPending || payment.Status == domain.PaymentStatusProcessing {
		result, err := s.gateway.QueryPayment(ctx, paymentNo)
		if err != nil {
			return nil, err
		}

		if result.Status == domain.PaymentStatusPaid && payment.Status != domain.PaymentStatusPaid {
			payment.MarkAsPaid(result.ThirdPartyNo)
			if err := s.paymentRepo.Update(ctx, payment); err != nil {
				return nil, err
			}
		} else if result.Status == domain.PaymentStatusFailed {
			payment.MarkAsFailed(result.FailureReason)
			if err := s.paymentRepo.Update(ctx, payment); err != nil {
				return nil, err
			}
		}
	}

	return payment, nil
}

// Refund 申请退款
func (s *PaymentAppService) Refund(ctx context.Context, paymentID int64, amount int64, reason string) (*domain.Refund, error) {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	if !payment.CanRefund() {
		return nil, fmt.Errorf("payment cannot be refunded")
	}

	if amount > payment.GetRemainingAmount() {
		return nil, fmt.Errorf("refund amount exceeds remaining amount")
	}

	// 生成退款单号
	refundNo := generateRefundNo()

	// 创建退款记录
	refund := &domain.Refund{
		PaymentID: paymentID,
		OrderID:   payment.OrderID,
		RefundNo:  refundNo,
		Amount:    amount,
		Reason:    reason,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.refundRepo.Save(ctx, refund); err != nil {
		return nil, err
	}

	// 更新支付状态
	payment.MarkAsRefunding(refundNo, amount, reason)
	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, err
	}

	// 调用网关退款
	req := &RefundRequest{
		PaymentNo: payment.PaymentNo,
		RefundNo:  refundNo,
		Amount:    amount,
		Reason:    reason,
	}

	resp, err := s.gateway.Refund(ctx, req)
	if err != nil {
		refund.Status = "failed"
		s.refundRepo.Update(ctx, refund)
		return nil, err
	}

	refund.ThirdPartyNo = resp.ThirdPartyNo
	refund.Status = resp.Status
	if err := s.refundRepo.Update(ctx, refund); err != nil {
		return nil, err
	}

	return refund, nil
}

// ProcessRefundCallback 处理退款回调
func (s *PaymentAppService) ProcessRefundCallback(ctx context.Context, refundNo string, success bool) error {
	refund, err := s.refundRepo.GetByRefundNo(ctx, refundNo)
	if err != nil {
		return err
	}

	if success {
		now := time.Now()
		refund.Status = "success"
		refund.CompletedAt = &now
		refund.UpdatedAt = now
		if err := s.refundRepo.Update(ctx, refund); err != nil {
			return err
		}

		// 更新支付记录
		payment, err := s.paymentRepo.GetByID(ctx, refund.PaymentID)
		if err != nil {
			return err
		}
		payment.MarkAsRefunded()
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return err
		}
	} else {
		refund.Status = "failed"
		refund.UpdatedAt = time.Now()
		if err := s.refundRepo.Update(ctx, refund); err != nil {
			return err
		}
	}

	return nil
}

// ClosePayment 关闭支付
func (s *PaymentAppService) ClosePayment(ctx context.Context, paymentID int64) error {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		return err
	}

	if payment.Status != domain.PaymentStatusPending {
		return fmt.Errorf("only pending payment can be closed")
	}

	// 调用网关关闭支付
	if err := s.gateway.ClosePayment(ctx, payment.PaymentNo); err != nil {
		return err
	}

	payment.Status = domain.PaymentStatusCancelled
	payment.UpdatedAt = time.Now()
	return s.paymentRepo.Update(ctx, payment)
}

// generatePaymentNo 生成支付单号
func generatePaymentNo() string {
	return fmt.Sprintf("PAY%s%d", time.Now().Format("20060102150405"), time.Now().Nanosecond()/1000)
}

// generateRefundNo 生成退款单号
func generateRefundNo() string {
	return fmt.Sprintf("REF%s%d", time.Now().Format("20060102150405"), time.Now().Nanosecond()/1000)
}
