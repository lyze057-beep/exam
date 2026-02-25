package repository

import (
	"context"

	"6/work/exam/internal/basic/domain"
	fwdb "6/work/exam/internal/framwork/db"
)

type MySQLOrderRepository struct{}

func NewMySQLOrderRepository() *MySQLOrderRepository {
	return &MySQLOrderRepository{}
}

func (r *MySQLOrderRepository) Create(ctx context.Context, o *domain.Order) error {
	return fwdb.DB.WithContext(ctx).Create(o).Error
}

func (r *MySQLOrderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	var o domain.Order
	if err := fwdb.DB.WithContext(ctx).First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *MySQLOrderRepository) GetByOrderNo(ctx context.Context, orderNo string) (*domain.Order, error) {
	var o domain.Order
	if err := fwdb.DB.WithContext(ctx).Where("order_no = ?", orderNo).First(&o).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *MySQLOrderRepository) Update(ctx context.Context, o *domain.Order) error {
	return fwdb.DB.WithContext(ctx).Save(o).Error
}

func (r *MySQLOrderRepository) ListByPassenger(ctx context.Context, passengerID int64) ([]*domain.Order, error) {
	var list []*domain.Order
	if err := fwdb.DB.WithContext(ctx).Where("passenger_id = ?", passengerID).Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// CountByStatus 按状态统计订单数
func (r *MySQLOrderRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	err := fwdb.DB.WithContext(ctx).
		Model(&domain.Order{}).
		Where("status = ?", status).
		Count(&count).Error
	return count, err
}

// CountCompletedByDate 统计某日完成订单数
func (r *MySQLOrderRepository) CountCompletedByDate(ctx context.Context, date string) (int64, error) {
	var count int64
	err := fwdb.DB.WithContext(ctx).
		Model(&domain.Order{}).
		Where("status = ? AND DATE(completed_at) = ?", domain.OrderStatusCompleted, date).
		Count(&count).Error
	return count, err
}

// CountCancelledByDate 统计某日取消订单数
func (r *MySQLOrderRepository) CountCancelledByDate(ctx context.Context, date string) (int64, error) {
	var count int64
	err := fwdb.DB.WithContext(ctx).
		Model(&domain.Order{}).
		Where("status = ? AND DATE(cancelled_at) = ?", domain.OrderStatusCancelled, date).
		Count(&count).Error
	return count, err
}

// CountTotalOrders 统计总订单数
func (r *MySQLOrderRepository) CountTotalOrders(ctx context.Context) (int64, error) {
	var count int64
	err := fwdb.DB.WithContext(ctx).Model(&domain.Order{}).Count(&count).Error
	return count, err
}

// GetOrderStatsByDate 获取某日订单统计
func (r *MySQLOrderRepository) GetOrderStatsByDate(ctx context.Context, date string) (int64, float64, error) {
	var count int64
	var totalAmount float64

	err := fwdb.DB.WithContext(ctx).
		Model(&domain.Order{}).
		Where("DATE(created_at) = ?", date).
		Count(&count).Error
	if err != nil {
		return 0, 0, err
	}

	err = fwdb.DB.WithContext(ctx).
		Model(&domain.Order{}).
		Where("DATE(created_at) = ? AND status = ?", date, domain.OrderStatusCompleted).
		Select("COALESCE(SUM(final_amount), 0)").
		Scan(&totalAmount).Error

	return count, totalAmount, err
}

// GetTotalRevenue 获取总营收
func (r *MySQLOrderRepository) GetTotalRevenue(ctx context.Context) (float64, error) {
	var total float64
	err := fwdb.DB.WithContext(ctx).
		Model(&domain.Order{}).
		Where("status = ?", domain.OrderStatusCompleted).
		Select("COALESCE(SUM(final_amount), 0)").
		Scan(&total).Error
	return total, err
}

// GetHotRoutes 获取热门路线
func (r *MySQLOrderRepository) GetHotRoutes(ctx context.Context, limit int) ([]*domain.HotRoute, error) {
	var routes []*domain.HotRoute
	// 这里简化实现，实际应该根据订单统计
	return routes, nil
}

// GetPeakHours 获取高峰时段统计
func (r *MySQLOrderRepository) GetPeakHours(ctx context.Context, date string) ([]*domain.PeakHourStats, error) {
	var stats []*domain.PeakHourStats
	// 这里简化实现，实际应该根据订单统计
	return stats, nil
}
