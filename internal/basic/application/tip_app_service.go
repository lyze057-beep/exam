package application

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"6/work/exam/internal/basic/domain"
)

// TipAppService 打赏应用服务
type TipAppService struct {
	tipRepo        domain.TipRepository
	presetRepo     domain.TipPresetRepository
	orderRepo      domain.OrderRepository
	walletRepo     domain.WalletRepository
	paymentRepo    PaymentRepository
	eventPublisher EventPublisher
}

// NewTipAppService 创建打赏应用服务
func NewTipAppService(
	tipRepo domain.TipRepository,
	presetRepo domain.TipPresetRepository,
	orderRepo domain.OrderRepository,
	walletRepo domain.WalletRepository,
	paymentRepo PaymentRepository,
	eventPublisher EventPublisher,
) *TipAppService {
	return &TipAppService{
		tipRepo:        tipRepo,
		presetRepo:     presetRepo,
		orderRepo:      orderRepo,
		walletRepo:     walletRepo,
		paymentRepo:    paymentRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateTipRequest 创建打赏请求
type CreateTipRequest struct {
	OrderID       int64  `json:"order_id"`
	PassengerID   int64  `json:"passenger_id"`
	Amount        int64  `json:"amount"`         // 金额（分）
	Message       string `json:"message"`        // 留言
	IsAnonymous   bool   `json:"is_anonymous"`   // 是否匿名
	PaymentMethod string `json:"payment_method"` // 支付方式: wallet, alipay, wechat
}

// TipDTO 打赏DTO
type TipDTO struct {
	ID            int64      `json:"id"`
	TipNo         string     `json:"tip_no"`
	OrderID       int64      `json:"order_id"`
	OrderNo       string     `json:"order_no"`
	PassengerID   int64      `json:"passenger_id"`
	DriverID      int64      `json:"driver_id"`
	DriverName    string     `json:"driver_name,omitempty"`
	Amount        int64      `json:"amount"`
	AmountYuan    float64    `json:"amount_yuan"`
	Message       string     `json:"message"`
	IsAnonymous   bool       `json:"is_anonymous"`
	Status        string     `json:"status"`
	PaymentMethod string     `json:"payment_method"`
	PaidAt        *time.Time `json:"paid_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

// TipPresetDTO 打赏预设DTO
type TipPresetDTO struct {
	CityCode  string  `json:"city_code"`
	Amounts   []int64 `json:"amounts"` // 预设金额列表（分）
	MinAmount int64   `json:"min_amount"`
	MaxAmount int64   `json:"max_amount"`
}

// CreateTip 创建打赏
func (s *TipAppService) CreateTip(ctx context.Context, req *CreateTipRequest) (*TipDTO, error) {
	// 检查订单是否存在且已完成
	order, err := s.orderRepo.GetByID(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, fmt.Errorf("订单不存在")
	}
	if order.Status != domain.OrderStatusCompleted {
		return nil, domain.ErrTipOrderNotCompleted
	}
	if order.PassengerID != req.PassengerID {
		return nil, fmt.Errorf("无权打赏该订单")
	}

	// 验证金额
	preset, err := s.presetRepo.GetDefault(ctx)
	if err != nil {
		// 使用默认配置
		preset = &domain.TipPreset{
			MinAmount: 100,  // 最小1元
			MaxAmount: 5000, // 最大50元
		}
	}

	if req.Amount < preset.MinAmount || req.Amount > preset.MaxAmount {
		return nil, fmt.Errorf("打赏金额必须在 %.2f-%.2f 元之间",
			float64(preset.MinAmount)/100, float64(preset.MaxAmount)/100)
	}

	// 生成打赏编号
	tipNo := generateTipNo()

	tip := &domain.Tip{
		TipNo:         tipNo,
		OrderID:       req.OrderID,
		OrderNo:       order.OrderNo,
		PassengerID:   req.PassengerID,
		DriverID:      order.DriverID,
		Amount:        req.Amount,
		Message:       req.Message,
		IsAnonymous:   req.IsAnonymous,
		Status:        domain.TipStatusPending,
		PaymentMethod: req.PaymentMethod,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.tipRepo.Save(ctx, tip); err != nil {
		return nil, err
	}

	return s.toTipDTO(tip), nil
}

// PayTip 支付打赏
func (s *TipAppService) PayTip(ctx context.Context, tipID int64, passengerID int64) (*TipDTO, error) {
	tip, err := s.tipRepo.GetByID(ctx, tipID)
	if err != nil {
		return nil, err
	}
	if tip == nil {
		return nil, domain.ErrTipNotFound
	}
	if tip.PassengerID != passengerID {
		return nil, fmt.Errorf("无权支付该打赏")
	}
	if !tip.CanPay() {
		return nil, domain.ErrTipAlreadyPaid
	}

	// 根据支付方式处理
	switch tip.PaymentMethod {
	case "wallet":
		// 使用钱包支付
		if err := s.payWithWallet(ctx, tip); err != nil {
			return nil, err
		}
	default:
		// 使用第三方支付
		return nil, fmt.Errorf("暂不支持该支付方式: %s", tip.PaymentMethod)
	}

	// 更新打赏状态
	paymentNo := fmt.Sprintf("TIP%s%d", time.Now().Format("20060102"), tip.ID)
	if err := tip.MarkAsPaid(paymentNo); err != nil {
		return nil, err
	}

	if err := s.tipRepo.Update(ctx, tip); err != nil {
		return nil, err
	}

	// 给司机钱包增加收入
	if err := s.addTipToDriverWallet(ctx, tip); err != nil {
		// 记录日志，但不影响主流程
		fmt.Printf("添加打赏到司机钱包失败: %v\n", err)
	}

	// 发布打赏事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishTipPaid(ctx, tip)
	}

	return s.toTipDTO(tip), nil
}

// payWithWallet 使用钱包支付打赏
func (s *TipAppService) payWithWallet(ctx context.Context, tip *domain.Tip) error {
	wallet, err := s.walletRepo.GetByUserID(ctx, tip.PassengerID, "passenger")
	if err != nil {
		return err
	}
	if wallet == nil {
		return fmt.Errorf("钱包不存在")
	}
	if wallet.Balance < tip.Amount {
		return fmt.Errorf("钱包余额不足")
	}

	// 创建支付记录
	now := time.Now()
	payment := &domain.Payment{
		OrderID:       tip.OrderID,
		PassengerID:   tip.PassengerID,
		Amount:        tip.Amount,
		Status:        domain.PaymentStatusPaid,
		PaymentMethod: domain.PaymentMethodBalance,
		PaidAt:        &now,
	}

	if err := s.paymentRepo.Save(ctx, payment); err != nil {
		return err
	}

	return nil
}

// addTipToDriverWallet 添加打赏到司机钱包
func (s *TipAppService) addTipToDriverWallet(ctx context.Context, tip *domain.Tip) error {
	wallet, err := s.walletRepo.GetByUserID(ctx, tip.DriverID, "driver")
	if err != nil {
		return err
	}
	if wallet == nil {
		return fmt.Errorf("司机钱包不存在")
	}

	// 添加收入记录
	wallet.TotalIncome += tip.Amount
	wallet.Balance += tip.Amount
	wallet.UpdatedAt = time.Now()

	return s.walletRepo.Update(ctx, wallet)
}

// GetTip 获取打赏详情
func (s *TipAppService) GetTip(ctx context.Context, tipID int64) (*TipDTO, error) {
	tip, err := s.tipRepo.GetByID(ctx, tipID)
	if err != nil {
		return nil, err
	}
	return s.toTipDTO(tip), nil
}

// GetTipByNo 通过编号获取打赏
func (s *TipAppService) GetTipByNo(ctx context.Context, tipNo string) (*TipDTO, error) {
	tip, err := s.tipRepo.GetByTipNo(ctx, tipNo)
	if err != nil {
		return nil, err
	}
	return s.toTipDTO(tip), nil
}

// GetOrderTips 获取订单的打赏列表
func (s *TipAppService) GetOrderTips(ctx context.Context, orderID int64) ([]*TipDTO, error) {
	tips, err := s.tipRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	dtos := make([]*TipDTO, len(tips))
	for i, tip := range tips {
		dtos[i] = s.toTipDTO(tip)
	}
	return dtos, nil
}

// GetPassengerTips 获取乘客的打赏记录
func (s *TipAppService) GetPassengerTips(ctx context.Context, passengerID int64, page, size int) ([]*TipDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	tips, err := s.tipRepo.GetByPassengerID(ctx, passengerID, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*TipDTO, len(tips))
	for i, tip := range tips {
		dtos[i] = s.toTipDTO(tip)
	}

	return dtos, int64(len(dtos)), nil
}

// GetDriverTips 获取司机收到的打赏记录
func (s *TipAppService) GetDriverTips(ctx context.Context, driverID int64, page, size int) ([]*TipDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	tips, err := s.tipRepo.GetByDriverID(ctx, driverID, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*TipDTO, len(tips))
	for i, tip := range tips {
		dtos[i] = s.toTipDTO(tip)
	}

	return dtos, int64(len(dtos)), nil
}

// GetDriverTipStats 获取司机打赏统计
func (s *TipAppService) GetDriverTipStats(ctx context.Context, driverID int64) (*domain.TipStats, error) {
	return s.tipRepo.GetDriverTipStats(ctx, driverID, "", "")
}

// GetTipPresets 获取打赏预设金额
func (s *TipAppService) GetTipPresets(ctx context.Context, cityCode string) (*TipPresetDTO, error) {
	var preset *domain.TipPreset
	var err error

	if cityCode != "" {
		preset, err = s.presetRepo.GetByCityCode(ctx, cityCode)
	}
	if err != nil || preset == nil {
		preset, err = s.presetRepo.GetDefault(ctx)
	}
	if err != nil || preset == nil {
		// 返回默认配置
		return &TipPresetDTO{
			CityCode:  cityCode,
			Amounts:   []int64{200, 500, 1000, 2000}, // 2, 5, 10, 20元
			MinAmount: 100,
			MaxAmount: 5000,
		}, nil
	}

	// 解析金额列表
	amountStrs := strings.Split(preset.Amounts, ",")
	amounts := make([]int64, 0, len(amountStrs))
	for _, str := range amountStrs {
		if amt, err := strconv.ParseInt(strings.TrimSpace(str), 10, 64); err == nil {
			amounts = append(amounts, amt)
		}
	}

	return &TipPresetDTO{
		CityCode:  preset.CityCode,
		Amounts:   amounts,
		MinAmount: preset.MinAmount,
		MaxAmount: preset.MaxAmount,
	}, nil
}

// CancelTip 取消打赏
func (s *TipAppService) CancelTip(ctx context.Context, tipID int64, passengerID int64) error {
	tip, err := s.tipRepo.GetByID(ctx, tipID)
	if err != nil {
		return err
	}
	if tip == nil {
		return domain.ErrTipNotFound
	}
	if tip.PassengerID != passengerID {
		return fmt.Errorf("无权取消该打赏")
	}
	if tip.Status != domain.TipStatusPending {
		return fmt.Errorf("只能取消待支付的打赏")
	}

	tip.Status = domain.TipStatusCancelled
	tip.UpdatedAt = time.Now()
	return s.tipRepo.Update(ctx, tip)
}

// generateTipNo 生成打赏编号
func generateTipNo() string {
	return fmt.Sprintf("TIP%s%d", time.Now().Format("20060102"), time.Now().UnixNano()%1000000)
}

// toTipDTO 转换为DTO
func (s *TipAppService) toTipDTO(tip *domain.Tip) *TipDTO {
	if tip == nil {
		return nil
	}

	return &TipDTO{
		ID:            tip.ID,
		TipNo:         tip.TipNo,
		OrderID:       tip.OrderID,
		OrderNo:       tip.OrderNo,
		PassengerID:   tip.PassengerID,
		DriverID:      tip.DriverID,
		Amount:        tip.Amount,
		AmountYuan:    tip.GetAmountYuan(),
		Message:       tip.Message,
		IsAnonymous:   tip.IsAnonymous,
		Status:        string(tip.Status),
		PaymentMethod: tip.PaymentMethod,
		PaidAt:        tip.PaidAt,
		CreatedAt:     tip.CreatedAt,
	}
}
