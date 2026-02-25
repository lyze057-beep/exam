package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// MySQLPricingRepository MySQL定价规则仓储
type MySQLPricingRepository struct {
	db *gorm.DB
}

// NewMySQLPricingRepository 创建MySQL定价规则仓储
func NewMySQLPricingRepository(db *gorm.DB) application.PricingRepository {
	return &MySQLPricingRepository{db: db}
}

// GetPricingRule 获取适用的定价规则
func (r *MySQLPricingRepository) GetPricingRule(ctx context.Context, cityCode, vehicleType string, t time.Time) (*domain.PricingRule, error) {
	var rule domain.PricingRule
	err := r.db.WithContext(ctx).
		Where("city_code = ? AND vehicle_type = ? AND is_active = ?", cityCode, vehicleType, true).
		First(&rule).Error
	if err != nil {
		return nil, fmt.Errorf("pricing rule not found: %w", err)
	}
	return &rule, nil
}

// GetAllPricingRules 获取所有定价规则
func (r *MySQLPricingRepository) GetAllPricingRules(ctx context.Context, cityCode, vehicleType string) ([]*domain.PricingRule, error) {
	var rules []*domain.PricingRule
	query := r.db.WithContext(ctx).Where("is_active = ?", true)
	if cityCode != "" {
		query = query.Where("city_code = ?", cityCode)
	}
	if vehicleType != "" {
		query = query.Where("vehicle_type = ?", vehicleType)
	}
	err := query.Find(&rules).Error
	if err != nil {
		return nil, err
	}
	return rules, nil
}

// SavePricingRule 保存定价规则
func (r *MySQLPricingRepository) SavePricingRule(ctx context.Context, rule *domain.PricingRule) error {
	return r.db.WithContext(ctx).Save(rule).Error
}

// MySQLCouponRepository MySQL优惠券仓储
type MySQLCouponRepository struct {
	db          *gorm.DB
	redisClient *redis.Client
}

// NewMySQLCouponRepository 创建MySQL优惠券仓储
func NewMySQLCouponRepository(db *gorm.DB, redisClient *redis.Client) application.CouponRepository {
	return &MySQLCouponRepository{
		db:          db,
		redisClient: redisClient,
	}
}

// GetCouponByID 根据ID获取优惠券
func (r *MySQLCouponRepository) GetCouponByID(ctx context.Context, id int64) (*domain.Coupon, error) {
	var coupon domain.Coupon
	err := r.db.WithContext(ctx).First(&coupon, id).Error
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

// GetCouponByCode 根据代码获取优惠券
func (r *MySQLCouponRepository) GetCouponByCode(ctx context.Context, code string) (*domain.Coupon, error) {
	var coupon domain.Coupon
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&coupon).Error
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

// SaveCoupon 保存优惠券
func (r *MySQLCouponRepository) SaveCoupon(ctx context.Context, coupon *domain.Coupon) error {
	return r.db.WithContext(ctx).Save(coupon).Error
}

// GetUserCoupons 获取用户的优惠券
func (r *MySQLCouponRepository) GetUserCoupons(ctx context.Context, userID int64, status string) ([]*domain.UserCoupon, error) {
	var userCoupons []*domain.UserCoupon
	query := r.db.WithContext(ctx).Where("user_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err := query.Find(&userCoupons).Error
	if err != nil {
		return nil, err
	}

	// 加载优惠券详情
	for _, uc := range userCoupons {
		coupon, err := r.GetCouponByID(ctx, uc.CouponID)
		if err == nil {
			uc.Coupon = coupon
		}
	}

	return userCoupons, nil
}

// GetUserCouponByID 根据ID获取用户优惠券
func (r *MySQLCouponRepository) GetUserCouponByID(ctx context.Context, userCouponID int64) (*domain.UserCoupon, error) {
	var userCoupon domain.UserCoupon
	err := r.db.WithContext(ctx).First(&userCoupon, userCouponID).Error
	if err != nil {
		return nil, err
	}

	// 加载优惠券详情
	coupon, err := r.GetCouponByID(ctx, userCoupon.CouponID)
	if err == nil {
		userCoupon.Coupon = coupon
	}

	return &userCoupon, nil
}

// CreateUserCoupon 创建用户优惠券
func (r *MySQLCouponRepository) CreateUserCoupon(ctx context.Context, userCoupon *domain.UserCoupon) error {
	return r.db.WithContext(ctx).Create(userCoupon).Error
}

// UpdateUserCouponStatus 更新用户优惠券状态
func (r *MySQLCouponRepository) UpdateUserCouponStatus(ctx context.Context, userCouponID int64, status string, orderID int64) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if orderID > 0 {
		updates["order_id"] = orderID
		updates["used_at"] = time.Now()
	}
	return r.db.WithContext(ctx).Model(&domain.UserCoupon{}).Where("id = ?", userCouponID).Updates(updates).Error
}

// GetAvailableCoupons 获取用户可用的优惠券
func (r *MySQLCouponRepository) GetAvailableCoupons(ctx context.Context, userID int64, orderAmount float64, cityCode, vehicleType string) ([]*domain.UserCoupon, error) {
	var userCoupons []*domain.UserCoupon
	now := time.Now()

	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ? AND expire_at > ?", userID, "unused", now).
		Find(&userCoupons).Error
	if err != nil {
		return nil, err
	}

	// 过滤并加载优惠券详情
	var availableCoupons []*domain.UserCoupon
	for _, uc := range userCoupons {
		coupon, err := r.GetCouponByID(ctx, uc.CouponID)
		if err != nil {
			continue
		}
		uc.Coupon = coupon

		if coupon.CanApply(orderAmount, cityCode, vehicleType) {
			availableCoupons = append(availableCoupons, uc)
		}
	}

	return availableCoupons, nil
}

// RedisDynamicPricingRepository Redis动态定价仓储
type RedisDynamicPricingRepository struct {
	redisClient *redis.Client
}

// NewRedisDynamicPricingRepository 创建Redis动态定价仓储
func NewRedisDynamicPricingRepository(redisClient *redis.Client) application.DynamicPricingRepository {
	return &RedisDynamicPricingRepository{redisClient: redisClient}
}

// dynamicPricingKey 生成动态定价的Redis key
func (r *RedisDynamicPricingRepository) dynamicPricingKey(cityCode, vehicleType string) string {
	return fmt.Sprintf("pricing:dynamic:%s:%s", cityCode, vehicleType)
}

// GetDynamicPricing 获取动态定价
func (r *RedisDynamicPricingRepository) GetDynamicPricing(ctx context.Context, cityCode, vehicleType string) (*domain.DynamicPricing, error) {
	key := r.dynamicPricingKey(cityCode, vehicleType)
	data, err := r.redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		// 返回默认值
		return &domain.DynamicPricing{
			CityCode:      cityCode,
			VehicleType:   vehicleType,
			DemandLevel:   1.0,
			SupplyLevel:   1.0,
			Multiplier:    1.0,
			LastUpdatedAt: time.Now(),
		}, nil
	}
	if err != nil {
		return nil, err
	}

	var dp domain.DynamicPricing
	if err := json.Unmarshal([]byte(data), &dp); err != nil {
		return nil, err
	}

	return &dp, nil
}

// UpdateDynamicPricing 更新动态定价
func (r *RedisDynamicPricingRepository) UpdateDynamicPricing(ctx context.Context, dp *domain.DynamicPricing) error {
	key := r.dynamicPricingKey(dp.CityCode, dp.VehicleType)
	dp.LastUpdatedAt = time.Now()

	data, err := json.Marshal(dp)
	if err != nil {
		return err
	}

	return r.redisClient.Set(ctx, key, data, 5*time.Minute).Err()
}

// UpdateSupplyDemand 更新供需水平
func (r *RedisDynamicPricingRepository) UpdateSupplyDemand(ctx context.Context, cityCode, vehicleType string, demand, supply float64) error {
	dp, err := r.GetDynamicPricing(ctx, cityCode, vehicleType)
	if err != nil {
		return err
	}

	dp.DemandLevel = demand
	dp.SupplyLevel = supply
	dp.Multiplier = dp.CalculateMultiplier()

	return r.UpdateDynamicPricing(ctx, dp)
}
