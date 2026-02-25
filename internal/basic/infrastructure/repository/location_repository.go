package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"

	"github.com/redis/go-redis/v9"
)

// RedisLocationRepository Redis地理位置仓储
type RedisLocationRepository struct {
	redisClient *redis.Client
}

// NewRedisLocationRepository 创建Redis位置仓储
func NewRedisLocationRepository(redisClient *redis.Client) application.LocationRepository {
	return &RedisLocationRepository{
		redisClient: redisClient,
	}
}

// driverLocationKey 生成司机位置的Redis key
func (r *RedisLocationRepository) driverLocationKey(driverID string) string {
	return fmt.Sprintf("driver:location:%s", driverID)
}

// driverGeoKey 生成司机地理坐标的Redis key
func (r *RedisLocationRepository) driverGeoKey() string {
	return "drivers:geo"
}

// SaveDriverLocation 保存司机位置
func (r *RedisLocationRepository) SaveDriverLocation(ctx context.Context, loc *domain.DriverLocation) error {
	// 使用GeoAdd存储位置信息
	member := redis.GeoLocation{
		Name:      loc.DriverID,
		Latitude:  loc.Location.Latitude,
		Longitude: loc.Location.Longitude,
	}

	// 添加到地理空间索引
	if err := r.redisClient.GeoAdd(ctx, r.driverGeoKey(), &member).Err(); err != nil {
		return fmt.Errorf("failed to add geo location: %w", err)
	}

	// 存储详细位置信息
	locData, err := json.Marshal(loc)
	if err != nil {
		return fmt.Errorf("failed to marshal location: %w", err)
	}

	key := r.driverLocationKey(loc.DriverID)
	if err := r.redisClient.Set(ctx, key, locData, 30*time.Minute).Err(); err != nil {
		return fmt.Errorf("failed to save location data: %w", err)
	}

	return nil
}

// GetDriverLocation 获取司机位置
func (r *RedisLocationRepository) GetDriverLocation(ctx context.Context, driverID string) (*domain.DriverLocation, error) {
	key := r.driverLocationKey(driverID)
	data, err := r.redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, fmt.Errorf("driver location not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get location: %w", err)
	}

	var loc domain.DriverLocation
	if err := json.Unmarshal([]byte(data), &loc); err != nil {
		return nil, fmt.Errorf("failed to unmarshal location: %w", err)
	}

	return &loc, nil
}

// GetNearbyDrivers 获取附近司机
func (r *RedisLocationRepository) GetNearbyDrivers(ctx context.Context, lat, lon float64, radius float64, limit int) ([]*domain.DriverLocation, error) {
	// 使用GEORADIUS获取附近司机
	locations, err := r.redisClient.GeoRadius(ctx, r.driverGeoKey(), lon, lat, &redis.GeoRadiusQuery{
		Radius: radius,
		Unit:   "m",
		Count:  limit,
		Sort:   "ASC",
	}).Result()

	if err != nil {
		return nil, fmt.Errorf("failed to get nearby drivers: %w", err)
	}

	var drivers []*domain.DriverLocation
	for _, loc := range locations {
		driverLoc, err := r.GetDriverLocation(ctx, loc.Name)
		if err != nil {
			continue // 跳过无法获取的司机
		}
		// 存储距离信息（可以扩展DriverLocation结构体来保存这个信息）
		_ = loc.Dist
		drivers = append(drivers, driverLoc)
	}

	return drivers, nil
}

// GetDriversInBounds 获取区域内的司机
func (r *RedisLocationRepository) GetDriversInBounds(ctx context.Context, bounds *domain.BoundingBox) ([]*domain.DriverLocation, error) {
	// 计算中心点和半径
	centerLat := (bounds.MinLat + bounds.MaxLat) / 2
	centerLon := (bounds.MinLon + bounds.MaxLon) / 2

	// 计算对角线距离作为半径
	center := &domain.Location{Latitude: centerLat, Longitude: centerLon}
	corner := &domain.Location{Latitude: bounds.MaxLat, Longitude: bounds.MaxLon}
	radius := center.DistanceTo(corner)

	// 获取附近司机，然后过滤
	drivers, err := r.GetNearbyDrivers(ctx, centerLat, centerLon, radius, 100)
	if err != nil {
		return nil, err
	}

	// 过滤在边界框内的司机
	var result []*domain.DriverLocation
	for _, driver := range drivers {
		if bounds.Contains(&driver.Location) {
			result = append(result, driver)
		}
	}

	return result, nil
}

// RemoveDriverLocation 删除司机位置
func (r *RedisLocationRepository) RemoveDriverLocation(ctx context.Context, driverID string) error {
	// 从地理空间索引中移除
	if err := r.redisClient.ZRem(ctx, r.driverGeoKey(), driverID).Err(); err != nil {
		return fmt.Errorf("failed to remove from geo index: %w", err)
	}

	// 删除详细位置信息
	key := r.driverLocationKey(driverID)
	if err := r.redisClient.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete location data: %w", err)
	}

	return nil
}

// UpdateDriverStatus 更新司机状态
func (r *RedisLocationRepository) UpdateDriverStatus(ctx context.Context, driverID string, status string, orderID int64) error {
	loc, err := r.GetDriverLocation(ctx, driverID)
	if err != nil {
		return err
	}

	loc.Status = status
	loc.OrderID = orderID
	loc.UpdatedAt = time.Now()

	return r.SaveDriverLocation(ctx, loc)
}

// GetAllOnlineDrivers 获取所有在线司机
func (r *RedisLocationRepository) GetAllOnlineDrivers(ctx context.Context) ([]*domain.DriverLocation, error) {
	// 获取地理空间索引中的所有成员
	members, err := r.redisClient.ZRange(ctx, r.driverGeoKey(), 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get all drivers: %w", err)
	}

	var drivers []*domain.DriverLocation
	for _, member := range members {
		driverLoc, err := r.GetDriverLocation(ctx, member)
		if err != nil {
			continue
		}
		if driverLoc.IsOnline() {
			drivers = append(drivers, driverLoc)
		}
	}

	return drivers, nil
}

// GetDriverCountInArea 获取区域内的司机数量
func (r *RedisLocationRepository) GetDriverCountInArea(ctx context.Context, lat, lon float64, radius float64) (int64, error) {
	count, err := r.redisClient.GeoRadius(ctx, r.driverGeoKey(), lon, lat, &redis.GeoRadiusQuery{
		Radius: radius,
		Unit:   "m",
		Count:  1000,
	}).Result()

	if err != nil {
		return 0, fmt.Errorf("failed to count drivers: %w", err)
	}

	return int64(len(count)), nil
}

// CalculateDistanceBetweenDrivers 计算两个司机之间的距离
func (r *RedisLocationRepository) CalculateDistanceBetweenDrivers(ctx context.Context, driverID1, driverID2 string) (float64, error) {
	distance, err := r.redisClient.GeoDist(ctx, r.driverGeoKey(), driverID1, driverID2, "m").Result()
	if err != nil {
		return 0, fmt.Errorf("failed to calculate distance: %w", err)
	}

	return distance, nil
}

// GetDriverPositionsByHash 根据Geohash获取司机位置
func (r *RedisLocationRepository) GetDriverPositionsByHash(ctx context.Context, hash string) ([]*domain.DriverLocation, error) {
	// 获取所有司机
	members, err := r.redisClient.ZRange(ctx, r.driverGeoKey(), 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get drivers: %w", err)
	}

	var drivers []*domain.DriverLocation
	for _, member := range members {
		// 获取位置并计算hash
		pos, err := r.redisClient.GeoPos(ctx, r.driverGeoKey(), member).Result()
		if err != nil || len(pos) == 0 || pos[0] == nil {
			continue
		}

		// 计算geohash（简化版本）
		driverHash := calculateGeohash(pos[0].Latitude, pos[0].Longitude, 5)
		if driverHash == hash {
			driverLoc, err := r.GetDriverLocation(ctx, member)
			if err != nil {
				continue
			}
			drivers = append(drivers, driverLoc)
		}
	}

	return drivers, nil
}

// calculateGeohash 计算Geohash（简化实现）
func calculateGeohash(lat, lon float64, precision int) string {
	// 这里使用简化的geohash计算
	// 实际项目中可以使用github.com/mmcloughlin/geohash
	latInt := int((lat + 90) * 10000)
	lonInt := int((lon + 180) * 10000)
	return strconv.Itoa(latInt) + "_" + strconv.Itoa(lonInt)
}
