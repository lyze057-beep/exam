package domain

import "context"

// DriverRepository 司机仓储接口
type DriverRepository interface {
	// Create 创建司机
	Create(ctx context.Context, driver *Driver) error

	// GetByID 根据ID获取司机
	GetByID(ctx context.Context, id int64) (*Driver, error)

	// GetByUserID 根据用户ID获取司机
	GetByUserID(ctx context.Context, userID int64) (*Driver, error)

	// GetByPhone 根据手机号获取司机
	GetByPhone(ctx context.Context, phone string) (*Driver, error)

	// Update 更新司机信息
	Update(ctx context.Context, driver *Driver) error

	// UpdateStatus 更新司机状态
	UpdateStatus(ctx context.Context, driverID int64, status DriverStatus) error

	// UpdateLocation 更新司机位置
	UpdateLocation(ctx context.Context, driverID int64, lat, lng float64) error

	// ListAvailableDrivers 获取可用司机列表
	ListAvailableDrivers(ctx context.Context, lat, lng float64, radius float64) ([]*Driver, error)

	// ListNearbyDrivers 获取附近司机
	ListNearbyDrivers(ctx context.Context, lat, lng float64, radius float64, limit int) ([]*Driver, error)

	// UpdateRating 更新司机评分
	UpdateRating(ctx context.Context, driverID int64, rating float64) error

	// 统计相关方法
	CountTotalDrivers(ctx context.Context) (int64, error)
	CountOnlineDrivers(ctx context.Context) (int64, error)
	GetTopDrivers(ctx context.Context, limit int) ([]*DriverPerformance, error)
}

// DriverPerformance 司机业绩
type DriverPerformance struct {
	DriverID        int64   `json:"driver_id"`
	DriverName      string  `json:"driver_name"`
	Phone           string  `json:"phone"`
	TotalOrders     int64   `json:"total_orders"`
	CompletedOrders int64   `json:"completed_orders"`
	TotalIncome     float64 `json:"total_income"`
	AvgRating       float64 `json:"avg_rating"`
	OnlineHours     float64 `json:"online_hours"`
}
