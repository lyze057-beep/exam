package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// BillAppService 账单应用服务
type BillAppService struct {
	billRepo       domain.BillRepository
	orderRepo      domain.OrderRepository
	pricingService *PricingService
	eventPublisher EventPublisher
}

// NewBillAppService 创建账单应用服务
func NewBillAppService(
	billRepo domain.BillRepository,
	orderRepo domain.OrderRepository,
	pricingService *PricingService,
	eventPublisher EventPublisher,
) *BillAppService {
	return &BillAppService{
		billRepo:       billRepo,
		orderRepo:      orderRepo,
		pricingService: pricingService,
		eventPublisher: eventPublisher,
	}
}

// CreateBillRequest 创建账单请求
type CreateBillRequest struct {
	OrderID          int64   `json:"order_id"`
	BaseFare         int64   `json:"base_fare"`
	DistanceFare     int64   `json:"distance_fare"`
	DurationFare     int64   `json:"duration_fare"`
	LongDistanceFare int64   `json:"long_distance_fare"`
	NightFare        int64   `json:"night_fare"`
	DynamicPricing   int64   `json:"dynamic_pricing"`
	TollFee          int64   `json:"toll_fee"`
	ParkingFee       int64   `json:"parking_fee"`
	OtherFee         int64   `json:"other_fee"`
	CouponDiscount   int64   `json:"coupon_discount"`
	ActualDistance   float64 `json:"actual_distance"`
	ActualDuration   int     `json:"actual_duration"`
}

// BillDTO 账单DTO
type BillDTO struct {
	ID                   int64              `json:"id"`
	BillNo               string             `json:"bill_no"`
	OrderID              int64              `json:"order_id"`
	OrderNo              string             `json:"order_no"`
	FareBreakdown        map[string]float64 `json:"fare_breakdown"`
	TotalAmount          float64            `json:"total_amount"`
	ActualDistance       float64            `json:"actual_distance"`
	ActualDuration       int                `json:"actual_duration"`
	PassengerConfirmed   bool               `json:"passenger_confirmed"`
	PassengerConfirmedAt *time.Time         `json:"passenger_confirmed_at"`
	PassengerComment     string             `json:"passenger_comment"`
	PassengerDisputed    bool               `json:"passenger_disputed"`
	DisputeReason        string             `json:"dispute_reason"`
	DisputeStatus        string             `json:"dispute_status"`
	DriverConfirmed      bool               `json:"driver_confirmed"`
	DriverConfirmedAt    *time.Time         `json:"driver_confirmed_at"`
	DriverComment        string             `json:"driver_comment"`
	PlatformAdjusted     bool               `json:"platform_adjusted"`
	AdjustedAmount       float64            `json:"adjusted_amount"`
	AdjustmentReason     string             `json:"adjustment_reason"`
	Refunded             bool               `json:"refunded"`
	RefundAmount         float64            `json:"refund_amount"`
	RefundReason         string             `json:"refund_reason"`
	RefundedAt           *time.Time         `json:"refunded_at"`
	RefundNo             string             `json:"refund_no"`
	Status               string             `json:"status"`
	CreatedAt            time.Time          `json:"created_at"`
}

// ConfirmBillRequest 确认账单请求
type ConfirmBillRequest struct {
	BillID   int64  `json:"bill_id"`
	UserID   int64  `json:"user_id"`
	UserType string `json:"user_type"` // passenger 或 driver
	Comment  string `json:"comment"`
}

// DisputeBillRequest 异议账单请求
type DisputeBillRequest struct {
	BillID int64  `json:"bill_id"`
	UserID int64  `json:"user_id"`
	Reason string `json:"reason"`
}

// RefundBillRequest 退款账单请求
type RefundBillRequest struct {
	BillID     int64  `json:"bill_id"`
	UserID     int64  `json:"user_id"`
	Amount     int64  `json:"amount"`      // 退款金额（分）
	Reason     string `json:"reason"`      // 退款原因
	RefundType string `json:"refund_type"` // 退款类型: full, partial
}

// CreateBill 创建账单
func (s *BillAppService) CreateBill(ctx context.Context, req *CreateBillRequest) (*BillDTO, error) {
	// 检查订单是否存在
	order, err := s.orderRepo.GetByID(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, fmt.Errorf("订单不存在")
	}

	// 检查是否已存在账单
	existingBill, err := s.billRepo.GetByOrderID(ctx, req.OrderID)
	if err == nil && existingBill != nil {
		return nil, domain.ErrBillAlreadyExists
	}

	// 计算总金额
	totalAmount := req.BaseFare + req.DistanceFare + req.DurationFare +
		req.LongDistanceFare + req.NightFare + req.DynamicPricing +
		req.TollFee + req.ParkingFee + req.OtherFee - req.CouponDiscount

	if totalAmount < 0 {
		totalAmount = 0
	}

	// 生成账单编号
	billNo := generateBillNo()

	bill := &domain.Bill{
		BillNo:           billNo,
		OrderID:          req.OrderID,
		OrderNo:          order.OrderNo,
		BaseFare:         req.BaseFare,
		DistanceFare:     req.DistanceFare,
		DurationFare:     req.DurationFare,
		LongDistanceFare: req.LongDistanceFare,
		NightFare:        req.NightFare,
		DynamicPricing:   req.DynamicPricing,
		TollFee:          req.TollFee,
		ParkingFee:       req.ParkingFee,
		OtherFee:         req.OtherFee,
		CouponDiscount:   req.CouponDiscount,
		TotalAmount:      totalAmount,
		ActualDistance:   req.ActualDistance,
		ActualDuration:   req.ActualDuration,
		Status:           string(domain.BillStatusPending),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.billRepo.Save(ctx, bill); err != nil {
		return nil, err
	}

	// 发布账单创建事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishBillCreated(ctx, bill)
	}

	return s.toBillDTO(bill), nil
}

// GetBill 获取账单详情
func (s *BillAppService) GetBill(ctx context.Context, billID int64) (*BillDTO, error) {
	bill, err := s.billRepo.GetByID(ctx, billID)
	if err != nil {
		return nil, err
	}
	return s.toBillDTO(bill), nil
}

// GetBillByOrder 通过订单获取账单
func (s *BillAppService) GetBillByOrder(ctx context.Context, orderID int64) (*BillDTO, error) {
	bill, err := s.billRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return s.toBillDTO(bill), nil
}

// ConfirmBill 确认账单
func (s *BillAppService) ConfirmBill(ctx context.Context, req *ConfirmBillRequest) (*BillDTO, error) {
	bill, err := s.billRepo.GetByID(ctx, req.BillID)
	if err != nil {
		return nil, err
	}
	if bill == nil {
		return nil, domain.ErrBillNotFound
	}

	// 验证权限
	order, err := s.orderRepo.GetByID(ctx, bill.OrderID)
	if err != nil {
		return nil, err
	}

	switch req.UserType {
	case "passenger":
		if order.PassengerID != req.UserID {
			return nil, fmt.Errorf("无权确认该账单")
		}
		if err := bill.ConfirmByPassenger(req.Comment); err != nil {
			return nil, err
		}
	case "driver":
		if order.DriverID != req.UserID {
			return nil, fmt.Errorf("无权确认该账单")
		}
		if err := bill.ConfirmByDriver(req.Comment); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("无效的用户类型")
	}

	if err := s.billRepo.Update(ctx, bill); err != nil {
		return nil, err
	}

	// 发布账单确认事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishBillConfirmed(ctx, bill, req.UserType)
	}

	// 如果双方都确认了，自动完结
	if bill.Status == string(domain.BillStatusBothConfirmed) {
		if err := bill.Finalize(); err == nil {
			s.billRepo.Update(ctx, bill)
			if s.eventPublisher != nil {
				_ = s.eventPublisher.PublishBillFinalized(ctx, bill)
			}
		}
	}

	return s.toBillDTO(bill), nil
}

// DisputeBill 提出账单异议
func (s *BillAppService) DisputeBill(ctx context.Context, req *DisputeBillRequest) (*BillDTO, error) {
	bill, err := s.billRepo.GetByID(ctx, req.BillID)
	if err != nil {
		return nil, err
	}
	if bill == nil {
		return nil, domain.ErrBillNotFound
	}

	// 验证权限（只有乘客可以提出异议）
	order, err := s.orderRepo.GetByID(ctx, bill.OrderID)
	if err != nil {
		return nil, err
	}
	if order.PassengerID != req.UserID {
		return nil, fmt.Errorf("无权对该账单提出异议")
	}

	if err := bill.Dispute(req.Reason); err != nil {
		return nil, err
	}

	if err := s.billRepo.Update(ctx, bill); err != nil {
		return nil, err
	}

	// 发布账单异议事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishBillDisputed(ctx, bill)
	}

	return s.toBillDTO(bill), nil
}

// AdjustBill 平台调整账单
func (s *BillAppService) AdjustBill(ctx context.Context, billID int64, amount int64, reason string) (*BillDTO, error) {
	bill, err := s.billRepo.GetByID(ctx, billID)
	if err != nil {
		return nil, err
	}
	if bill == nil {
		return nil, domain.ErrBillNotFound
	}

	if err := bill.Adjust(amount, reason); err != nil {
		return nil, err
	}

	if err := s.billRepo.Update(ctx, bill); err != nil {
		return nil, err
	}

	// 发布账单调整事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishBillAdjusted(ctx, bill)
	}

	return s.toBillDTO(bill), nil
}

// FinalizeBill 完结账单
func (s *BillAppService) FinalizeBill(ctx context.Context, billID int64) (*BillDTO, error) {
	bill, err := s.billRepo.GetByID(ctx, billID)
	if err != nil {
		return nil, err
	}
	if bill == nil {
		return nil, domain.ErrBillNotFound
	}

	if err := bill.Finalize(); err != nil {
		return nil, err
	}

	if err := s.billRepo.Update(ctx, bill); err != nil {
		return nil, err
	}

	// 发布账单完结事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishBillFinalized(ctx, bill)
	}

	return s.toBillDTO(bill), nil
}

// RefundBill 退款账单
func (s *BillAppService) RefundBill(ctx context.Context, req *RefundBillRequest) (*BillDTO, error) {
	bill, err := s.billRepo.GetByID(ctx, req.BillID)
	if err != nil {
		return nil, err
	}
	if bill == nil {
		return nil, domain.ErrBillNotFound
	}

	order, err := s.orderRepo.GetByID(ctx, bill.OrderID)
	if err != nil {
		return nil, err
	}

	if order.PassengerID != req.UserID {
		return nil, fmt.Errorf("无权对该账单进行退款")
	}

	if !bill.CanRefund() {
		return nil, fmt.Errorf("该账单当前状态不支持退款")
	}

	refundAmount := req.Amount
	if req.RefundType == "full" {
		refundAmount = bill.TotalAmount
	}

	if refundAmount <= 0 {
		return nil, fmt.Errorf("退款金额必须大于0")
	}

	if refundAmount > bill.TotalAmount {
		return nil, fmt.Errorf("退款金额不能超过账单总金额")
	}

	refundNo := fmt.Sprintf("REF%s%d", time.Now().Format("20060102150405"), time.Now().Nanosecond()/1000)

	if err := bill.Refund(refundNo, refundAmount, req.Reason); err != nil {
		return nil, err
	}

	if err := s.billRepo.Update(ctx, bill); err != nil {
		return nil, err
	}

	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishBillRefunded(ctx, bill)
	}

	return s.toBillDTO(bill), nil
}

// GetPassengerBills 获取乘客的账单列表
func (s *BillAppService) GetPassengerBills(ctx context.Context, passengerID int64, status string, page, size int) ([]*BillDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	bills, err := s.billRepo.ListByPassenger(ctx, passengerID, status, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*BillDTO, len(bills))
	for i, bill := range bills {
		dtos[i] = s.toBillDTO(bill)
	}

	return dtos, int64(len(dtos)), nil
}

// GetDriverBills 获取司机的账单列表
func (s *BillAppService) GetDriverBills(ctx context.Context, driverID int64, status string, page, size int) ([]*BillDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	bills, err := s.billRepo.ListByDriver(ctx, driverID, status, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*BillDTO, len(bills))
	for i, bill := range bills {
		dtos[i] = s.toBillDTO(bill)
	}

	return dtos, int64(len(dtos)), nil
}

// GetDisputedBills 获取有异议的账单列表（平台用）
func (s *BillAppService) GetDisputedBills(ctx context.Context, page, size int) ([]*BillDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	bills, err := s.billRepo.ListDisputed(ctx, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*BillDTO, len(bills))
	for i, bill := range bills {
		dtos[i] = s.toBillDTO(bill)
	}

	return dtos, int64(len(dtos)), nil
}

// generateBillNo 生成账单编号
func generateBillNo() string {
	return fmt.Sprintf("BILL%s%d", time.Now().Format("20060102"), time.Now().UnixNano()%1000000)
}

// toBillDTO 转换为DTO
func (s *BillAppService) toBillDTO(bill *domain.Bill) *BillDTO {
	if bill == nil {
		return nil
	}

	return &BillDTO{
		ID:                   bill.ID,
		BillNo:               bill.BillNo,
		OrderID:              bill.OrderID,
		OrderNo:              bill.OrderNo,
		FareBreakdown:        bill.GetFareBreakdown(),
		TotalAmount:          bill.GetTotalAmountYuan(),
		ActualDistance:       bill.ActualDistance,
		ActualDuration:       bill.ActualDuration,
		PassengerConfirmed:   bill.PassengerConfirmed,
		PassengerConfirmedAt: bill.PassengerConfirmedAt,
		PassengerComment:     bill.PassengerComment,
		PassengerDisputed:    bill.PassengerDisputed,
		DisputeReason:        bill.DisputeReason,
		DisputeStatus:        bill.DisputeStatus,
		DriverConfirmed:      bill.DriverConfirmed,
		DriverConfirmedAt:    bill.DriverConfirmedAt,
		DriverComment:        bill.DriverComment,
		PlatformAdjusted:     bill.PlatformAdjusted,
		AdjustedAmount:       float64(bill.AdjustedAmount) / 100,
		AdjustmentReason:     bill.AdjustmentReason,
		Refunded:             bill.Refunded,
		RefundAmount:         float64(bill.RefundAmount) / 100,
		RefundReason:         bill.RefundReason,
		RefundedAt:           bill.RefundedAt,
		RefundNo:             bill.RefundNo,
		Status:               bill.Status,
		CreatedAt:            bill.CreatedAt,
	}
}
