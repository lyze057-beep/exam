package domain

import (
	"time"
)

// PricingRule 定价规则
type PricingRule struct {
	ID            int64     `json:"id"`
	CityCode      string    `json:"city_code"`       // 城市代码
	VehicleType   string    `json:"vehicle_type"`    // 车型：economy, comfort, luxury
	BaseFare      float64   `json:"base_fare"`       // 起步价
	PerKmRate     float64   `json:"per_km_rate"`     // 每公里价格
	PerMinuteRate float64   `json:"per_minute_rate"` // 每分钟价格
	MinFare       float64   `json:"min_fare"`        // 最低消费
	MaxFare       float64   `json:"max_fare"`        // 最高限价
	NightSurcharge float64  `json:"night_surcharge"` // 夜间加价比例
	PeakSurcharge  float64  `json:"peak_surcharge"`  // 高峰加价比例
	StartHour     int       `json:"start_hour"`      // 规则生效开始时间（小时）
	EndHour       int       `json:"end_hour"`        // 规则生效结束时间（小时）
	IsActive      bool      `json:"is_active"`       // 是否启用
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// IsApplicable 检查规则是否适用于当前时间
func (r *PricingRule) IsApplicable(t time.Time) bool {
	if !r.IsActive {
		return false
	}
	hour := t.Hour()
	if r.StartHour <= r.EndHour {
		return hour >= r.StartHour && hour < r.EndHour
	}
	// 跨午夜的情况
	return hour >= r.StartHour || hour < r.EndHour
}

// IsNightTime 检查是否是夜间时段
func (r *PricingRule) IsNightTime(t time.Time) bool {
	hour := t.Hour()
	return hour >= 23 || hour < 6
}

// IsPeakTime 检查是否是高峰时段
func (r *PricingRule) IsPeakTime(t time.Time) bool {
	hour := t.Hour()
	// 早高峰：7-9点，晚高峰：17-20点
	return (hour >= 7 && hour < 9) || (hour >= 17 && hour < 20)
}

// PriceEstimate 价格预估
type PriceEstimate struct {
	BaseFare       float64 `json:"base_fare"`        // 起步价
	DistanceFare   float64 `json:"distance_fare"`    // 里程费
	TimeFare       float64 `json:"time_fare"`        // 时长费
	NightSurcharge float64 `json:"night_surcharge"`  // 夜间附加费
	PeakSurcharge  float64 `json:"peak_surcharge"`   // 高峰附加费
	DynamicPrice   float64 `json:"dynamic_price"`    // 动态调价
	Subtotal       float64 `json:"subtotal"`         // 小计
	Discount       float64 `json:"discount"`         // 优惠金额
	TotalFare      float64 `json:"total_fare"`       // 总计
	Currency       string  `json:"currency"`         // 货币单位
}

// PriceBreakdown 价格明细
type PriceBreakdown struct {
	Items []PriceItem `json:"items"`
}

// PriceItem 价格项
type PriceItem struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
	Type   string  `json:"type"` // positive: 正项, negative: 负项(优惠)
}

// Coupon 优惠券
type Coupon struct {
	ID             int64     `json:"id"`
	Code           string    `json:"code"`             // 优惠券码
	Name           string    `json:"name"`             // 优惠券名称
	Type           string    `json:"type"`             // 类型：discount(折扣), fixed(固定金额)
	Value          float64   `json:"value"`            // 优惠值（折扣率或固定金额）
	MinOrderAmount float64   `json:"min_order_amount"` // 最低订单金额
	MaxDiscount    float64   `json:"max_discount"`     // 最大优惠金额
	UserID         int64     `json:"user_id"`          // 用户ID（0表示通用）
	TotalQuantity  int       `json:"total_quantity"`   // 总发放数量
	UsedQuantity   int       `json:"used_quantity"`    // 已使用数量
	StartTime      time.Time `json:"start_time"`       // 开始时间
	EndTime        time.Time `json:"end_time"`         // 结束时间
	Status         string    `json:"status"`           // 状态：active, expired, disabled
	ApplicableCities   []string `json:"applicable_cities"`    // 适用城市
	ApplicableVehicleTypes []string `json:"applicable_vehicle_types"` // 适用车型
	CreatedAt      time.Time `json:"created_at"`
}

// IsValid 检查优惠券是否有效
func (c *Coupon) IsValid() bool {
	now := time.Now()
	return c.Status == "active" &&
		now.After(c.StartTime) &&
		now.Before(c.EndTime) &&
		c.UsedQuantity < c.TotalQuantity
}

// CanApply 检查优惠券是否可以应用于订单
func (c *Coupon) CanApply(orderAmount float64, cityCode, vehicleType string) bool {
	if !c.IsValid() {
		return false
	}
	if orderAmount < c.MinOrderAmount {
		return false
	}
	if len(c.ApplicableCities) > 0 && !containsString(c.ApplicableCities, cityCode) {
		return false
	}
	if len(c.ApplicableVehicleTypes) > 0 && !containsString(c.ApplicableVehicleTypes, vehicleType) {
		return false
	}
	return true
}

// CalculateDiscount 计算优惠金额
func (c *Coupon) CalculateDiscount(orderAmount float64) float64 {
	var discount float64
	if c.Type == "discount" {
		// 折扣券
		discount = orderAmount * (1 - c.Value)
	} else if c.Type == "fixed" {
		// 固定金额券
		discount = c.Value
	}

	// 限制最大优惠金额
	if c.MaxDiscount > 0 && discount > c.MaxDiscount {
		discount = c.MaxDiscount
	}

	// 优惠金额不能超过订单金额
	if discount > orderAmount {
		discount = orderAmount
	}

	return discount
}

// UserCoupon 用户优惠券
type UserCoupon struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	CouponID   int64     `json:"coupon_id"`
	Coupon     *Coupon   `json:"coupon,omitempty"`
	Status     string    `json:"status"`     // unused, used, expired
	OrderID    int64     `json:"order_id"`   // 使用的订单ID
	UsedAt     time.Time `json:"used_at"`    // 使用时间
	CreatedAt  time.Time `json:"created_at"`
	ExpireAt   time.Time `json:"expire_at"`  // 过期时间
}

// IsUsable 检查用户优惠券是否可用
func (uc *UserCoupon) IsUsable() bool {
	return uc.Status == "unused" && time.Now().Before(uc.ExpireAt)
}

// DynamicPricing 动态定价
type DynamicPricing struct {
	CityCode      string    `json:"city_code"`
	VehicleType   string    `json:"vehicle_type"`
	DemandLevel   float64   `json:"demand_level"`   // 需求水平 (0-2)
	SupplyLevel   float64   `json:"supply_level"`   // 供给水平 (0-2)
	Multiplier    float64   `json:"multiplier"`     // 价格倍数
	LastUpdatedAt time.Time `json:"last_updated_at"`
}

// CalculateMultiplier 计算动态调价倍数
func (dp *DynamicPricing) CalculateMultiplier() float64 {
	// 基于供需关系计算价格倍数
	// 需求高、供给低 -> 涨价
	// 需求低、供给高 -> 降价

	if dp.SupplyLevel == 0 {
		return 2.0 // 无供给时最高涨价
	}

	ratio := dp.DemandLevel / dp.SupplyLevel

	switch {
	case ratio >= 2.0:
		return 2.0 // 最高2倍
	case ratio >= 1.5:
		return 1.5
	case ratio >= 1.2:
		return 1.2
	case ratio <= 0.5:
		return 0.8 // 最低0.8折
	case ratio <= 0.8:
		return 0.9
	default:
		return 1.0
	}
}

// PricingFactors 定价因素
type PricingFactors struct {
	Distance      float64   `json:"distance"`       // 距离（公里）
	Duration      int       `json:"duration"`       // 预计时长（分钟）
	CityCode      string    `json:"city_code"`      // 城市代码
	VehicleType   string    `json:"vehicle_type"`   // 车型
	OrderTime     time.Time `json:"order_time"`     // 下单时间
	DemandLevel   float64   `json:"demand_level"`   // 需求水平
	SupplyLevel   float64   `json:"supply_level"`   // 供给水平
}

// containsString 检查字符串是否在切片中
func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
