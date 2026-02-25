package application

import (
	"context"
	"fmt"
	"time"

	"6/work/exam/internal/basic/domain"
)

// StatisticsService 数据统计服务
type StatisticsService struct {
	orderRepo   domain.OrderRepository
	userRepo    domain.UserRepository
	driverRepo  domain.DriverRepository
	walletRepo  domain.WalletRepository
	paymentRepo PaymentRepository
}

// NewStatisticsService 创建数据统计服务
func NewStatisticsService(
	orderRepo domain.OrderRepository,
	userRepo domain.UserRepository,
	driverRepo domain.DriverRepository,
	walletRepo domain.WalletRepository,
	paymentRepo PaymentRepository,
) *StatisticsService {
	return &StatisticsService{
		orderRepo:   orderRepo,
		userRepo:    userRepo,
		driverRepo:  driverRepo,
		walletRepo:  walletRepo,
		paymentRepo: paymentRepo,
	}
}

// DashboardStats 仪表盘统计
type DashboardStats struct {
	TodayOrders      int64   `json:"today_orders"`      // 今日订单数
	TodayRevenue     float64 `json:"today_revenue"`     // 今日营收
	ActiveDrivers    int64   `json:"active_drivers"`    // 在线司机数
	ActivePassengers int64   `json:"active_passengers"` // 活跃乘客数
	PendingOrders    int64   `json:"pending_orders"`    // 待处理订单
	CompletionRate   float64 `json:"completion_rate"`   // 完成率
	AvgOrderAmount   float64 `json:"avg_order_amount"`  // 平均订单金额
	TotalUsers       int64   `json:"total_users"`       // 总用户数
	TotalDrivers     int64   `json:"total_drivers"`     // 总司机数
	TotalOrders      int64   `json:"total_orders"`      // 总订单数
	TotalRevenue     float64 `json:"total_revenue"`     // 总营收
}

// OrderStats 订单统计
type OrderStats struct {
	Date            string  `json:"date"`
	TotalOrders     int64   `json:"total_orders"`
	CompletedOrders int64   `json:"completed_orders"`
	CancelledOrders int64   `json:"cancelled_orders"`
	PendingOrders   int64   `json:"pending_orders"`
	Revenue         float64 `json:"revenue"`
	AvgFare         float64 `json:"avg_fare"`
	CompletionRate  float64 `json:"completion_rate"`
}

// DriverStats 司机统计
type DriverStats struct {
	Date            string  `json:"date"`
	ActiveDrivers   int64   `json:"active_drivers"`
	NewDrivers      int64   `json:"new_drivers"`
	OnlineHours     float64 `json:"online_hours"`
	TotalOrders     int64   `json:"total_orders"`
	CompletedOrders int64   `json:"completed_orders"`
	TotalIncome     float64 `json:"total_income"`
	AvgRating       float64 `json:"avg_rating"`
}

// PassengerStats 乘客统计
type PassengerStats struct {
	Date             string  `json:"date"`
	ActiveUsers      int64   `json:"active_users"`
	NewUsers         int64   `json:"new_users"`
	TotalOrders      int64   `json:"total_orders"`
	TotalSpending    float64 `json:"total_spending"`
	AvgOrdersPerUser float64 `json:"avg_orders_per_user"`
}

// RevenueStats 营收统计
type RevenueStats struct {
	Date         string  `json:"date"`
	OrderRevenue float64 `json:"order_revenue"` // 订单收入
	PlatformFee  float64 `json:"platform_fee"`  // 平台服务费
	DriverIncome float64 `json:"driver_income"` // 司机收入
	RefundAmount float64 `json:"refund_amount"` // 退款金额
	NetRevenue   float64 `json:"net_revenue"`   // 净收入
}

// GetDashboardStats 获取仪表盘统计数据
func (s *StatisticsService) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	today := time.Now().Format("2006-01-02")

	// 今日订单统计
	todayOrders, todayRevenue, err := s.getTodayOrderStats(ctx, today)
	if err != nil {
		return nil, err
	}

	// 在线司机数
	activeDrivers, err := s.driverRepo.CountOnlineDrivers(ctx)
	if err != nil {
		activeDrivers = 0
	}

	// 活跃乘客数
	activePassengers, err := s.userRepo.CountActiveUsers(ctx, today)
	if err != nil {
		activePassengers = 0
	}

	// 待处理订单
	pendingOrders, err := s.orderRepo.CountByStatus(ctx, "pending")
	if err != nil {
		pendingOrders = 0
	}

	// 总用户数
	totalUsers, err := s.userRepo.CountTotalUsers(ctx)
	if err != nil {
		totalUsers = 0
	}

	// 总司机数
	totalDrivers, err := s.driverRepo.CountTotalDrivers(ctx)
	if err != nil {
		totalDrivers = 0
	}

	// 总订单数
	totalOrders, err := s.orderRepo.CountTotalOrders(ctx)
	if err != nil {
		totalOrders = 0
	}

	// 总营收
	totalRevenue, err := s.getTotalRevenue(ctx)
	if err != nil {
		totalRevenue = 0
	}

	// 计算完成率
	var completionRate float64
	if todayOrders > 0 {
		completed, _ := s.orderRepo.CountCompletedByDate(ctx, today)
		completionRate = float64(completed) / float64(todayOrders) * 100
	}

	// 平均订单金额
	var avgOrderAmount float64
	if todayOrders > 0 {
		avgOrderAmount = todayRevenue / float64(todayOrders)
	}

	return &DashboardStats{
		TodayOrders:      todayOrders,
		TodayRevenue:     todayRevenue,
		ActiveDrivers:    activeDrivers,
		ActivePassengers: activePassengers,
		PendingOrders:    pendingOrders,
		CompletionRate:   completionRate,
		AvgOrderAmount:   avgOrderAmount,
		TotalUsers:       totalUsers,
		TotalDrivers:     totalDrivers,
		TotalOrders:      totalOrders,
		TotalRevenue:     totalRevenue,
	}, nil
}

// GetOrderTrend 获取订单趋势
func (s *StatisticsService) GetOrderTrend(ctx context.Context, days int) ([]*OrderStats, error) {
	if days <= 0 {
		days = 7
	}
	if days > 30 {
		days = 30
	}

	stats := make([]*OrderStats, 0, days)
	now := time.Now()

	for i := days - 1; i >= 0; i-- {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		stat, err := s.getOrderStatsByDate(ctx, date)
		if err != nil {
			continue
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// GetRevenueTrend 获取营收趋势
func (s *StatisticsService) GetRevenueTrend(ctx context.Context, days int) ([]*RevenueStats, error) {
	if days <= 0 {
		days = 7
	}
	if days > 30 {
		days = 30
	}

	stats := make([]*RevenueStats, 0, days)
	now := time.Now()

	for i := days - 1; i >= 0; i-- {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		stat, err := s.getRevenueStatsByDate(ctx, date)
		if err != nil {
			continue
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// GetDriverPerformance 获取司机业绩排行
func (s *StatisticsService) GetDriverPerformance(ctx context.Context, limit int) ([]*domain.DriverPerformance, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.driverRepo.GetTopDrivers(ctx, limit)
}

// GetHotRoutes 获取热门路线
func (s *StatisticsService) GetHotRoutes(ctx context.Context, limit int) ([]*domain.HotRoute, error) {
	if limit <= 0 {
		limit = 10
	}

	return s.orderRepo.GetHotRoutes(ctx, limit)
}

// GetPeakHours 获取高峰时段统计
func (s *StatisticsService) GetPeakHours(ctx context.Context, date string) ([]*domain.PeakHourStats, error) {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	return s.orderRepo.GetPeakHours(ctx, date)
}

// 辅助方法

func (s *StatisticsService) getTodayOrderStats(ctx context.Context, date string) (int64, float64, error) {
	return s.orderRepo.GetOrderStatsByDate(ctx, date)
}

func (s *StatisticsService) getOrderStatsByDate(ctx context.Context, date string) (*OrderStats, error) {
	totalOrders, revenue, err := s.orderRepo.GetOrderStatsByDate(ctx, date)
	if err != nil {
		return nil, err
	}

	completedOrders, _ := s.orderRepo.CountCompletedByDate(ctx, date)
	cancelledOrders, _ := s.orderRepo.CountCancelledByDate(ctx, date)

	var completionRate float64
	if totalOrders > 0 {
		completionRate = float64(completedOrders) / float64(totalOrders) * 100
	}

	var avgFare float64
	if totalOrders > 0 {
		avgFare = revenue / float64(totalOrders)
	}

	return &OrderStats{
		Date:            date,
		TotalOrders:     totalOrders,
		CompletedOrders: completedOrders,
		CancelledOrders: cancelledOrders,
		PendingOrders:   totalOrders - completedOrders - cancelledOrders,
		Revenue:         revenue,
		AvgFare:         avgFare,
		CompletionRate:  completionRate,
	}, nil
}

func (s *StatisticsService) getRevenueStatsByDate(ctx context.Context, date string) (*RevenueStats, error) {
	_, orderRevenue, err := s.orderRepo.GetOrderStatsByDate(ctx, date)
	if err != nil {
		return nil, err
	}

	// 计算平台服务费和司机收入（假设平台抽成20%）
	platformFee := orderRevenue * 0.2
	driverIncome := orderRevenue * 0.8

	// 获取退款金额
	refundAmount, _ := s.paymentRepo.GetRefundAmountByDate(ctx, date)

	return &RevenueStats{
		Date:         date,
		OrderRevenue: orderRevenue,
		PlatformFee:  platformFee,
		DriverIncome: driverIncome,
		RefundAmount: refundAmount,
		NetRevenue:   orderRevenue - platformFee - refundAmount,
	}, nil
}

func (s *StatisticsService) getTotalRevenue(ctx context.Context) (float64, error) {
	return s.orderRepo.GetTotalRevenue(ctx)
}

// ExportReport 导出报表
func (s *StatisticsService) ExportReport(ctx context.Context, reportType string, startDate, endDate string) (string, error) {
	// 生成报表文件路径
	filename := fmt.Sprintf("report_%s_%s_%s.csv", reportType, startDate, endDate)

	// 根据报表类型生成不同内容
	switch reportType {
	case "order":
		return s.exportOrderReport(ctx, startDate, endDate, filename)
	case "revenue":
		return s.exportRevenueReport(ctx, startDate, endDate, filename)
	case "driver":
		return s.exportDriverReport(ctx, startDate, endDate, filename)
	default:
		return "", fmt.Errorf("未知的报表类型: %s", reportType)
	}
}

func (s *StatisticsService) exportOrderReport(ctx context.Context, startDate, endDate, filename string) (string, error) {
	// 实现订单报表导出逻辑
	return filename, nil
}

func (s *StatisticsService) exportRevenueReport(ctx context.Context, startDate, endDate, filename string) (string, error) {
	// 实现营收报表导出逻辑
	return filename, nil
}

func (s *StatisticsService) exportDriverReport(ctx context.Context, startDate, endDate, filename string) (string, error) {
	// 实现司机报表导出逻辑
	return filename, nil
}
