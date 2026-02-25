package repository

import (
	"context"
	"math"

	"6/work/exam/internal/basic/domain"
	"6/work/exam/internal/framwork/db"
)

// MySQLDriverRepository MySQL司机仓储实现
type MySQLDriverRepository struct{}

// NewMySQLDriverRepository 创建MySQL司机仓储
func NewMySQLDriverRepository() *MySQLDriverRepository {
	return &MySQLDriverRepository{}
}

// Create 创建司机
func (r *MySQLDriverRepository) Create(ctx context.Context, driver *domain.Driver) error {
	return db.DB.WithContext(ctx).Create(driver).Error
}

// GetByID 根据ID获取司机
func (r *MySQLDriverRepository) GetByID(ctx context.Context, id int64) (*domain.Driver, error) {
	var driver domain.Driver
	result := db.DB.WithContext(ctx).First(&driver, id)
	if result.Error != nil {
		if result.Error.Error() == "record not found" {
			return nil, nil
		}
		return nil, result.Error
	}
	return &driver, nil
}

// GetByUserID 根据用户ID获取司机
func (r *MySQLDriverRepository) GetByUserID(ctx context.Context, userID int64) (*domain.Driver, error) {
	var driver domain.Driver
	result := db.DB.WithContext(ctx).Where("user_id = ?", userID).First(&driver)
	if result.Error != nil {
		if result.Error.Error() == "record not found" {
			return nil, nil
		}
		return nil, result.Error
	}
	return &driver, nil
}

// GetByPhone 根据手机号获取司机
func (r *MySQLDriverRepository) GetByPhone(ctx context.Context, phone string) (*domain.Driver, error) {
	var driver domain.Driver
	result := db.DB.WithContext(ctx).Where("phone = ?", phone).First(&driver)
	if result.Error != nil {
		if result.Error.Error() == "record not found" {
			return nil, nil
		}
		return nil, result.Error
	}
	return &driver, nil
}

// Update 更新司机信息
func (r *MySQLDriverRepository) Update(ctx context.Context, driver *domain.Driver) error {
	return db.DB.WithContext(ctx).Save(driver).Error
}

// UpdateStatus 更新司机状态
func (r *MySQLDriverRepository) UpdateStatus(ctx context.Context, driverID int64, status domain.DriverStatus) error {
	return db.DB.WithContext(ctx).
		Model(&domain.Driver{}).
		Where("id = ?", driverID).
		Update("status", status).Error
}

// UpdateLocation 更新司机位置
func (r *MySQLDriverRepository) UpdateLocation(ctx context.Context, driverID int64, lat, lng float64) error {
	return db.DB.WithContext(ctx).
		Model(&domain.Driver{}).
		Where("id = ?", driverID).
		Updates(map[string]interface{}{
			"latitude":    lat,
			"longitude":   lng,
			"location_at": "NOW()",
		}).Error
}

// ListAvailableDrivers 获取可用司机列表
func (r *MySQLDriverRepository) ListAvailableDrivers(ctx context.Context, lat, lng float64, radius float64) ([]*domain.Driver, error) {
	var drivers []*domain.Driver
	result := db.DB.WithContext(ctx).
		Where("status = ?", domain.DriverStatusOnline).
		Find(&drivers)

	if result.Error != nil {
		return nil, result.Error
	}

	// 过滤距离范围内的司机
	var nearbyDrivers []*domain.Driver
	for _, driver := range drivers {
		distance := calculateDistance(lat, lng, driver.Latitude, driver.Longitude)
		if distance <= radius {
			nearbyDrivers = append(nearbyDrivers, driver)
		}
	}

	return nearbyDrivers, nil
}

// ListNearbyDrivers 获取附近司机
func (r *MySQLDriverRepository) ListNearbyDrivers(ctx context.Context, lat, lng float64, radius float64, limit int) ([]*domain.Driver, error) {
	var drivers []*domain.Driver
	result := db.DB.WithContext(ctx).
		Where("status = ?", domain.DriverStatusOnline).
		Order("location_at DESC").
		Limit(limit).
		Find(&drivers)

	if result.Error != nil {
		return nil, result.Error
	}

	// 过滤距离范围内的司机
	var nearbyDrivers []*domain.Driver
	for _, driver := range drivers {
		distance := calculateDistance(lat, lng, driver.Latitude, driver.Longitude)
		if distance <= radius {
			nearbyDrivers = append(nearbyDrivers, driver)
		}
	}

	return nearbyDrivers, nil
}

// UpdateRating 更新司机评分
func (r *MySQLDriverRepository) UpdateRating(ctx context.Context, driverID int64, rating float64) error {
	return db.DB.WithContext(ctx).
		Model(&domain.Driver{}).
		Where("id = ?", driverID).
		Update("rating", rating).Error
}

// CountTotalDrivers 统计总司机数
func (r *MySQLDriverRepository) CountTotalDrivers(ctx context.Context) (int64, error) {
	var count int64
	err := db.DB.WithContext(ctx).Model(&domain.Driver{}).Count(&count).Error
	return count, err
}

// CountOnlineDrivers 统计在线司机数
func (r *MySQLDriverRepository) CountOnlineDrivers(ctx context.Context) (int64, error) {
	var count int64
	err := db.DB.WithContext(ctx).
		Model(&domain.Driver{}).
		Where("status = ?", domain.DriverStatusOnline).
		Count(&count).Error
	return count, err
}

// GetTopDrivers 获取业绩排行
func (r *MySQLDriverRepository) GetTopDrivers(ctx context.Context, limit int) ([]*domain.DriverPerformance, error) {
	var performances []*domain.DriverPerformance
	// 这里简化实现，实际应该根据订单统计
	return performances, nil
}

// calculateDistance 计算两点之间的距离（公里）
func calculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371 // 地球半径（公里）

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}
