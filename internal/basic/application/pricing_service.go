package application

import (
	"context"
	"fmt"
	"math"
	"time"

	"6/work/exam/internal/basic/domain"
)

// PricingService 价格计算服务
type PricingService struct {
	pricingRepo        PricingRepository
	couponRepo         CouponRepository
	dynamicPricingRepo DynamicPricingRepository
}

// PricingRepository 定价规则仓储接口
type PricingRepository interface {
	GetPricingRule(ctx context.Context, cityCode, vehicleType string, t time.Time) (*domain.PricingRule, error)
	GetAllPricingRules(ctx context.Context, cityCode, vehicleType string) ([]*domain.PricingRule, error)
	SavePricingRule(ctx context.Context, rule *domain.PricingRule) error
}

// CouponRepository 优惠券仓储接口
type CouponRepository interface {
	GetCouponByID(ctx context.Context, id int64) (*domain.Coupon, error)
	GetCouponByCode(ctx context.Context, code string) (*domain.Coupon, error)
	SaveCoupon(ctx context.Context, coupon *domain.Coupon) error
	GetUserCoupons(ctx context.Context, userID int64, status string) ([]*domain.UserCoupon, error)
	GetUserCouponByID(ctx context.Context, userCouponID int64) (*domain.UserCoupon, error)
	CreateUserCoupon(ctx context.Context, userCoupon *domain.UserCoupon) error
	UpdateUserCouponStatus(ctx context.Context, userCouponID int64, status string, orderID int64) error
	GetAvailableCoupons(ctx context.Context, userID int64, orderAmount float64, cityCode, vehicleType string) ([]*domain.UserCoupon, error)
}

// DynamicPricingRepository 动态定价仓储接口
type DynamicPricingRepository interface {
	GetDynamicPricing(ctx context.Context, cityCode, vehicleType string) (*domain.DynamicPricing, error)
	UpdateDynamicPricing(ctx context.Context, dp *domain.DynamicPricing) error
	UpdateSupplyDemand(ctx context.Context, cityCode, vehicleType string, demand, supply float64) error
}

// NewPricingService 创建价格计算服务
func NewPricingService(pricingRepo PricingRepository, couponRepo CouponRepository, dynamicPricingRepo DynamicPricingRepository) *PricingService {
	return &PricingService{
		pricingRepo:        pricingRepo,
		couponRepo:         couponRepo,
		dynamicPricingRepo: dynamicPricingRepo,
	}
}

// EstimatePrice 预估价格
func (s *PricingService) EstimatePrice(ctx context.Context, factors *domain.PricingFactors) (*domain.PriceEstimate, error) {
	// 获取定价规则
	rule, err := s.pricingRepo.GetPricingRule(ctx, factors.CityCode, factors.VehicleType, factors.OrderTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get pricing rule: %w", err)
	}

	// 获取动态定价
	dynamicPricing, err := s.dynamicPricingRepo.GetDynamicPricing(ctx, factors.CityCode, factors.VehicleType)
	if err != nil {
		// 如果获取失败，使用默认动态定价
		dynamicPricing = &domain.DynamicPricing{
			CityCode:    factors.CityCode,
			VehicleType: factors.VehicleType,
			Multiplier:  1.0,
		}
	}

	// 更新动态定价的供需水平
	dynamicPricing.DemandLevel = factors.DemandLevel
	dynamicPricing.SupplyLevel = factors.SupplyLevel
	dynamicPricing.Multiplier = dynamicPricing.CalculateMultiplier()

	return s.calculatePrice(factors, rule, dynamicPricing.Multiplier), nil
}

// CalculateFinalPrice 计算最终价格（包含优惠券）
func (s *PricingService) CalculateFinalPrice(ctx context.Context, factors *domain.PricingFactors, userCouponID int64) (*domain.PriceEstimate, error) {
	// 预估基础价格
	estimate, err := s.EstimatePrice(ctx, factors)
	if err != nil {
		return nil, err
	}

	// 如果有优惠券，计算优惠
	if userCouponID > 0 {
		userCoupon, err := s.couponRepo.GetUserCouponByID(ctx, userCouponID)
		if err != nil {
			return nil, fmt.Errorf("failed to get user coupon: %w", err)
		}

		if !userCoupon.IsUsable() {
			return nil, fmt.Errorf("coupon is not usable")
		}

		if !userCoupon.Coupon.CanApply(estimate.Subtotal, factors.CityCode, factors.VehicleType) {
			return nil, fmt.Errorf("coupon cannot be applied to this order")
		}

		discount := userCoupon.Coupon.CalculateDiscount(estimate.Subtotal)
		estimate.Discount = discount
		estimate.TotalFare = estimate.Subtotal - discount
	}

	return estimate, nil
}

// calculatePrice 计算价格
func (s *PricingService) calculatePrice(factors *domain.PricingFactors, rule *domain.PricingRule, dynamicMultiplier float64) *domain.PriceEstimate {
	estimate := &domain.PriceEstimate{
		BaseFare:     rule.BaseFare,
		Currency:     "CNY",
		DistanceFare: factors.Distance * rule.PerKmRate,
		TimeFare:     float64(factors.Duration) * rule.PerMinuteRate,
	}

	// 夜间附加费
	if rule.IsNightTime(factors.OrderTime) {
		estimate.NightSurcharge = (estimate.BaseFare + estimate.DistanceFare + estimate.TimeFare) * rule.NightSurcharge
	}

	// 高峰附加费
	if rule.IsPeakTime(factors.OrderTime) {
		estimate.PeakSurcharge = (estimate.BaseFare + estimate.DistanceFare + estimate.TimeFare) * rule.PeakSurcharge
	}

	// 小计
	estimate.Subtotal = estimate.BaseFare + estimate.DistanceFare + estimate.TimeFare +
		estimate.NightSurcharge + estimate.PeakSurcharge

	// 动态调价
	estimate.DynamicPrice = estimate.Subtotal * (dynamicMultiplier - 1)
	estimate.Subtotal += estimate.DynamicPrice

	// 应用最低和最高限价
	if estimate.Subtotal < rule.MinFare {
		estimate.Subtotal = rule.MinFare
	}
	if rule.MaxFare > 0 && estimate.Subtotal > rule.MaxFare {
		estimate.Subtotal = rule.MaxFare
	}

	// 总计（暂时无优惠）
	estimate.TotalFare = estimate.Subtotal

	// 四舍五入到小数点后2位
	estimate.BaseFare = round(estimate.BaseFare, 2)
	estimate.DistanceFare = round(estimate.DistanceFare, 2)
	estimate.TimeFare = round(estimate.TimeFare, 2)
	estimate.NightSurcharge = round(estimate.NightSurcharge, 2)
	estimate.PeakSurcharge = round(estimate.PeakSurcharge, 2)
	estimate.DynamicPrice = round(estimate.DynamicPrice, 2)
	estimate.Subtotal = round(estimate.Subtotal, 2)
	estimate.TotalFare = round(estimate.TotalFare, 2)

	return estimate
}

// GetPriceBreakdown 获取价格明细
func (s *PricingService) GetPriceBreakdown(estimate *domain.PriceEstimate) *domain.PriceBreakdown {
	breakdown := &domain.PriceBreakdown{
		Items: []domain.PriceItem{
			{Name: "起步价", Amount: estimate.BaseFare, Type: "positive"},
			{Name: "里程费", Amount: estimate.DistanceFare, Type: "positive"},
			{Name: "时长费", Amount: estimate.TimeFare, Type: "positive"},
		},
	}

	if estimate.NightSurcharge > 0 {
		breakdown.Items = append(breakdown.Items, domain.PriceItem{
			Name:   "夜间服务费",
			Amount: estimate.NightSurcharge,
			Type:   "positive",
		})
	}

	if estimate.PeakSurcharge > 0 {
		breakdown.Items = append(breakdown.Items, domain.PriceItem{
			Name:   "高峰时段费",
			Amount: estimate.PeakSurcharge,
			Type:   "positive",
		})
	}

	if estimate.DynamicPrice > 0 {
		breakdown.Items = append(breakdown.Items, domain.PriceItem{
			Name:   "动态调价",
			Amount: estimate.DynamicPrice,
			Type:   "positive",
		})
	}

	if estimate.Discount > 0 {
		breakdown.Items = append(breakdown.Items, domain.PriceItem{
			Name:   "优惠券抵扣",
			Amount: -estimate.Discount,
			Type:   "negative",
		})
	}

	return breakdown
}

// GetAvailableCoupons 获取用户可用的优惠券
func (s *PricingService) GetAvailableCoupons(ctx context.Context, userID int64, orderAmount float64, cityCode, vehicleType string) ([]*domain.UserCoupon, error) {
	return s.couponRepo.GetAvailableCoupons(ctx, userID, orderAmount, cityCode, vehicleType)
}

// ApplyCoupon 应用优惠券
func (s *PricingService) ApplyCoupon(ctx context.Context, userCouponID int64, orderID int64) error {
	return s.couponRepo.UpdateUserCouponStatus(ctx, userCouponID, "used", orderID)
}

// RefundCoupon 退还优惠券
func (s *PricingService) RefundCoupon(ctx context.Context, userCouponID int64) error {
	return s.couponRepo.UpdateUserCouponStatus(ctx, userCouponID, "unused", 0)
}

// UpdateSupplyDemand 更新供需水平
func (s *PricingService) UpdateSupplyDemand(ctx context.Context, cityCode, vehicleType string, demand, supply float64) error {
	return s.dynamicPricingRepo.UpdateSupplyDemand(ctx, cityCode, vehicleType, demand, supply)
}

// GetCurrentMultiplier 获取当前动态调价倍数
func (s *PricingService) GetCurrentMultiplier(ctx context.Context, cityCode, vehicleType string) (float64, error) {
	dp, err := s.dynamicPricingRepo.GetDynamicPricing(ctx, cityCode, vehicleType)
	if err != nil {
		return 1.0, err
	}
	return dp.Multiplier, nil
}

// CreateCoupon 创建优惠券
func (s *PricingService) CreateCoupon(ctx context.Context, coupon *domain.Coupon) error {
	coupon.CreatedAt = time.Now()
	coupon.Status = "active"
	coupon.UsedQuantity = 0
	return s.couponRepo.SaveCoupon(ctx, coupon)
}

// IssueCouponToUser 发放优惠券给用户
func (s *PricingService) IssueCouponToUser(ctx context.Context, couponID, userID int64, expireDays int) error {
	coupon, err := s.couponRepo.GetCouponByID(ctx, couponID)
	if err != nil {
		return err
	}

	if !coupon.IsValid() {
		return fmt.Errorf("coupon is not valid")
	}

	userCoupon := &domain.UserCoupon{
		UserID:    userID,
		CouponID:  couponID,
		Coupon:    coupon,
		Status:    "unused",
		CreatedAt: time.Now(),
		ExpireAt:  time.Now().AddDate(0, 0, expireDays),
	}

	return s.couponRepo.CreateUserCoupon(ctx, userCoupon)
}

// round 四舍五入
func round(val float64, precision int) float64 {
	p := math.Pow(10, float64(precision))
	return math.Round(val*p) / p
}
