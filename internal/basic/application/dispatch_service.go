package application

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"6/work/exam/internal/basic/domain"
)

// DispatchService 派单调度服务
type DispatchService struct {
	driverService *DriverService
	orderService  *OrderAppService
	driverRepo    domain.DriverRepository
}

// NewDispatchService 创建派单服务
func NewDispatchService(
	driverService *DriverService,
	orderService *OrderAppService,
	driverRepo domain.DriverRepository,
) *DispatchService {
	return &DispatchService{
		driverService: driverService,
		orderService:  orderService,
		driverRepo:    driverRepo,
	}
}

// DispatchRequest 派单请求
type DispatchRequest struct {
	OrderID     int64
	PassengerID int64
	FromLat     float64
	FromLng     float64
	ToLat       float64
	ToLng       float64
}

// DispatchResult 派单结果
type DispatchResult struct {
	Success  bool
	DriverID int64
	OrderID  int64
	Message  string
}

// DriverCandidate 司机候选
type DriverCandidate struct {
	Driver   *domain.Driver
	Distance float64 // 距离（公里）
	Score    float64 // 综合评分
}

// DispatchOrder 派发订单
func (s *DispatchService) DispatchOrder(ctx context.Context, req DispatchRequest) (*DispatchResult, error) {
	// 1. 获取订单信息
	order, err := s.orderService.GetOrder(ctx, req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("get order failed: %w", err)
	}
	if order == nil {
		return &DispatchResult{Success: false, Message: "订单不存在"}, nil
	}

	// 2. 检查订单状态
	if order.Status != domain.OrderStatusPending {
		return &DispatchResult{Success: false, Message: "订单状态不正确"}, nil
	}

	// 3. 查找附近可用司机
	drivers, err := s.findAvailableDrivers(ctx, req.FromLat, req.FromLng, 5.0) // 5公里范围
	if err != nil {
		return nil, fmt.Errorf("find drivers failed: %w", err)
	}

	if len(drivers) == 0 {
		return &DispatchResult{Success: false, Message: "附近暂无可用司机"}, nil
	}

	// 4. 选择最优司机
	selectedDriver := s.selectOptimalDriver(drivers)
	if selectedDriver == nil {
		return &DispatchResult{Success: false, Message: "未找到合适的司机"}, nil
	}

	// 5. 尝试分配订单给司机
	if err := s.assignOrderToDriver(ctx, req.OrderID, selectedDriver.ID); err != nil {
		return &DispatchResult{Success: false, Message: err.Error()}, nil
	}

	return &DispatchResult{
		Success:  true,
		DriverID: selectedDriver.ID,
		OrderID:  req.OrderID,
		Message:  "派单成功",
	}, nil
}

// findAvailableDrivers 查找可用司机
func (s *DispatchService) findAvailableDrivers(ctx context.Context, lat, lng float64, radius float64) ([]*DriverCandidate, error) {
	// 获取在线司机
	drivers, err := s.driverRepo.ListAvailableDrivers(ctx, lat, lng, radius)
	if err != nil {
		return nil, err
	}

	var candidates []*DriverCandidate
	for _, driver := range drivers {
		// 计算距离
		distance := CalculateDistance(lat, lng, driver.Latitude, driver.Longitude)

		// 计算综合评分
		score := s.calculateDriverScore(driver, distance)

		candidates = append(candidates, &DriverCandidate{
			Driver:   driver,
			Distance: distance,
			Score:    score,
		})
	}

	// 按评分排序
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	return candidates, nil
}

// calculateDriverScore 计算司机综合评分
func (s *DispatchService) calculateDriverScore(driver *domain.Driver, distance float64) float64 {
	// 距离权重：越近越好
	distanceScore := math.Max(0, 1-distance/5.0) // 5公里内，距离越近分数越高

	// 评分权重：评分越高越好
	ratingScore := driver.Rating / 5.0

	// 接单量权重：接单量适中最好（避免新手和过劳司机）
	var orderScore float64
	if driver.TotalOrders < 10 {
		orderScore = 0.3 // 新手司机
	} else if driver.TotalOrders < 100 {
		orderScore = 0.8 // 经验司机
	} else {
		orderScore = 1.0 // 资深司机
	}

	// 综合评分 = 距离40% + 评分30% + 接单量30%
	finalScore := distanceScore*0.4 + ratingScore*0.3 + orderScore*0.3

	return finalScore
}

// selectOptimalDriver 选择最优司机
func (s *DispatchService) selectOptimalDriver(candidates []*DriverCandidate) *domain.Driver {
	if len(candidates) == 0 {
		return nil
	}

	// 返回评分最高的司机
	return candidates[0].Driver
}

// assignOrderToDriver 分配订单给司机
func (s *DispatchService) assignOrderToDriver(ctx context.Context, orderID, driverID int64) error {
	// 1. 更新司机状态为忙碌
	if err := s.driverService.AcceptOrder(ctx, driverID); err != nil {
		return fmt.Errorf("driver accept order failed: %w", err)
	}

	// 2. 更新订单状态为已接单
	// TODO: 需要在 OrderAppService 中添加更新订单状态的方法

	return nil
}

// CancelDispatch 取消派单
func (s *DispatchService) CancelDispatch(ctx context.Context, orderID int64) error {
	// 获取订单
	order, err := s.orderService.GetOrder(ctx, orderID)
	if err != nil {
		return fmt.Errorf("get order failed: %w", err)
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}

	// 如果订单已分配给司机，需要释放司机
	if order.DriverID > 0 && order.Status == domain.OrderStatusAccepted {
		// 更新司机状态为在线
		if err := s.driverService.CompleteOrder(ctx, order.DriverID); err != nil {
			return fmt.Errorf("release driver failed: %w", err)
		}
	}

	return nil
}

// GetEstimatedArrivalTime 获取预估到达时间
func (s *DispatchService) GetEstimatedArrivalTime(distance float64) time.Duration {
	// 假设平均车速 30km/h
	speed := 30.0 // km/h
	hours := distance / speed
	return time.Duration(hours * float64(time.Hour))
}

// GetEstimatedPrice 获取预估价格
func (s *DispatchService) GetEstimatedPrice(distance float64, duration time.Duration) int64 {
	// 计价规则：起步价 + 里程费 + 时长费
	basePrice := 1000                              // 起步价 10元（单位：分）
	distancePrice := int64(distance * 200)         // 每公里 2元
	durationPrice := int64(duration.Minutes() * 5) // 每分钟 0.05元

	total := int64(basePrice) + distancePrice + durationPrice
	if total < int64(basePrice) {
		total = int64(basePrice)
	}

	return total
}
