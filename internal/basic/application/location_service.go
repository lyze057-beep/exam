package application

import (
	"context"
	"fmt"
	"math"
	"time"

	"6/work/exam/internal/basic/domain"
)

// LocationService 地理位置服务
type LocationService struct {
	locationRepo LocationRepository
	geoProvider  GeoProvider
}

// LocationRepository 位置仓储接口
type LocationRepository interface {
	// 保存司机位置
	SaveDriverLocation(ctx context.Context, loc *domain.DriverLocation) error
	// 获取司机位置
	GetDriverLocation(ctx context.Context, driverID string) (*domain.DriverLocation, error)
	// 获取附近司机
	GetNearbyDrivers(ctx context.Context, lat, lon float64, radius float64, limit int) ([]*domain.DriverLocation, error)
	// 获取区域内的司机
	GetDriversInBounds(ctx context.Context, bounds *domain.BoundingBox) ([]*domain.DriverLocation, error)
	// 删除司机位置
	RemoveDriverLocation(ctx context.Context, driverID string) error
	// 更新司机状态
	UpdateDriverStatus(ctx context.Context, driverID string, status string, orderID int64) error
}

// GeoProvider 地理服务提供者接口（高德地图、百度地图等）
type GeoProvider interface {
	// 地理编码：地址转坐标
	Geocode(ctx context.Context, address string) (*domain.GeocodeResult, error)
	// 逆地理编码：坐标转地址
	ReverseGeocode(ctx context.Context, lat, lon float64) (*domain.GeocodeResult, error)
	// 路径规划
	RoutePlanning(ctx context.Context, from, to *domain.Location) (*domain.Route, error)
	// 搜索附近POI
	SearchNearbyPOI(ctx context.Context, lat, lon float64, keyword string, radius float64) ([]*domain.POI, error)
	// 计算行驶距离和时间
	CalculateDistance(ctx context.Context, from, to *domain.Location) (distance float64, duration int, err error)
}

// NewLocationService 创建地理位置服务
func NewLocationService(locationRepo LocationRepository, geoProvider GeoProvider) *LocationService {
	return &LocationService{
		locationRepo: locationRepo,
		geoProvider:  geoProvider,
	}
}

// UpdateDriverLocation 更新司机位置
func (s *LocationService) UpdateDriverLocation(ctx context.Context, driverID string, loc *domain.Location) error {
	if !loc.IsValid() {
		return fmt.Errorf("invalid location coordinates")
	}

	driverLoc := &domain.DriverLocation{
		DriverID:  driverID,
		Location:  *loc,
		UpdatedAt: time.Now(),
	}

	return s.locationRepo.SaveDriverLocation(ctx, driverLoc)
}

// GetDriverLocation 获取司机位置
func (s *LocationService) GetDriverLocation(ctx context.Context, driverID string) (*domain.DriverLocation, error) {
	return s.locationRepo.GetDriverLocation(ctx, driverID)
}

// FindNearbyDrivers 查找附近可用司机
func (s *LocationService) FindNearbyDrivers(ctx context.Context, lat, lon float64, radius float64, limit int) ([]*domain.DriverLocation, error) {
	drivers, err := s.locationRepo.GetNearbyDrivers(ctx, lat, lon, radius, limit)
	if err != nil {
		return nil, err
	}

	// 过滤出可接单的司机
	var availableDrivers []*domain.DriverLocation
	for _, driver := range drivers {
		if driver.IsAvailable() {
			availableDrivers = append(availableDrivers, driver)
		}
	}

	return availableDrivers, nil
}

// GetOptimalPickupPoint 获取最佳上车点
func (s *LocationService) GetOptimalPickupPoint(ctx context.Context, lat, lon float64) (*domain.POI, error) {
	// 搜索附近的热门上车点
	pois, err := s.geoProvider.SearchNearbyPOI(ctx, lat, lon, "", 500)
	if err != nil {
		return nil, err
	}

	if len(pois) == 0 {
		return nil, fmt.Errorf("no nearby pickup points found")
	}

	// 返回最近的POI
	return pois[0], nil
}

// CalculateRoute 计算路径
func (s *LocationService) CalculateRoute(ctx context.Context, fromLat, fromLon, toLat, toLon float64) (*domain.Route, error) {
	from := &domain.Location{Latitude: fromLat, Longitude: fromLon}
	to := &domain.Location{Latitude: toLat, Longitude: toLon}

	return s.geoProvider.RoutePlanning(ctx, from, to)
}

// EstimateArrivalTime 预估到达时间
func (s *LocationService) EstimateArrivalTime(ctx context.Context, driverLat, driverLon, pickupLat, pickupLon float64) (time.Time, error) {
	_, duration, err := s.geoProvider.CalculateDistance(ctx,
		&domain.Location{Latitude: driverLat, Longitude: driverLon},
		&domain.Location{Latitude: pickupLat, Longitude: pickupLon})
	if err != nil {
		return time.Time{}, err
	}

	return time.Now().Add(time.Duration(duration) * time.Second), nil
}

// GeocodeAddress 地址解析
func (s *LocationService) GeocodeAddress(ctx context.Context, address string) (*domain.GeocodeResult, error) {
	return s.geoProvider.Geocode(ctx, address)
}

// ReverseGeocode 坐标解析
func (s *LocationService) ReverseGeocode(ctx context.Context, lat, lon float64) (*domain.GeocodeResult, error) {
	return s.geoProvider.ReverseGeocode(ctx, lat, lon)
}

// SearchNearbyPOI 搜索附近POI
func (s *LocationService) SearchNearbyPOI(ctx context.Context, lat, lon float64, keyword string, radius float64) ([]*domain.POI, error) {
	return s.geoProvider.SearchNearbyPOI(ctx, lat, lon, keyword, radius)
}

// CalculateTripDistance 计算行程距离（直线距离）
func (s *LocationService) CalculateTripDistance(fromLat, fromLon, toLat, toLon float64) float64 {
	from := &domain.Location{Latitude: fromLat, Longitude: fromLon}
	to := &domain.Location{Latitude: toLat, Longitude: toLon}
	return from.DistanceTo(to)
}

// IsInServiceArea 检查位置是否在服务区域内
func (s *LocationService) IsInServiceArea(lat, lon float64, serviceArea *domain.BoundingBox) bool {
	loc := &domain.Location{Latitude: lat, Longitude: lon}
	return serviceArea.Contains(loc)
}

// GetBoundingBox 根据中心和半径获取边界框
func (s *LocationService) GetBoundingBox(lat, lon float64, radiusKm float64) *domain.BoundingBox {
	// 1度纬度约等于111公里
	latDelta := radiusKm / 111.0
	// 1度经度随纬度变化
	lonDelta := radiusKm / (111.0 * math.Cos(lat*math.Pi/180))

	return &domain.BoundingBox{
		MinLat: lat - latDelta,
		MaxLat: lat + latDelta,
		MinLon: lon - lonDelta,
		MaxLon: lon + lonDelta,
	}
}

// TrackDriverMovement 追踪司机移动
func (s *LocationService) TrackDriverMovement(ctx context.Context, driverID string, locations []domain.Location) error {
	if len(locations) == 0 {
		return nil
	}

	// 保存最新位置
	latestLoc := locations[len(locations)-1]
	return s.UpdateDriverLocation(ctx, driverID, &latestLoc)
}

// BatchUpdateDriverLocations 批量更新司机位置
func (s *LocationService) BatchUpdateDriverLocations(ctx context.Context, locations map[string]*domain.Location) error {
	for driverID, loc := range locations {
		if err := s.UpdateDriverLocation(ctx, driverID, loc); err != nil {
			return fmt.Errorf("failed to update location for driver %s: %w", driverID, err)
		}
	}
	return nil
}
