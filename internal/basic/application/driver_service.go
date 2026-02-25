package application

import (
	"context"
	"fmt"
	"math"
	"time"

	"6/work/exam/internal/basic/domain"
)

// DriverService 司机应用服务
type DriverService struct {
	driverRepo domain.DriverRepository
}

// NewDriverService 创建司机服务
func NewDriverService(repo domain.DriverRepository) *DriverService {
	return &DriverService{
		driverRepo: repo,
	}
}

// RegisterDriverRequest 司机注册请求
type RegisterDriverRequest struct {
	UserID      int64
	Name        string
	Phone       string
	IDCard      string
	LicenseNo   string
	PlateNumber string
	CarType     string
	CarColor    string
}

// RegisterDriver 司机注册
func (s *DriverService) RegisterDriver(ctx context.Context, req RegisterDriverRequest) (*domain.Driver, error) {
	// 检查手机号是否已注册
	existing, err := s.driverRepo.GetByPhone(ctx, req.Phone)
	if err != nil {
		return nil, fmt.Errorf("check phone failed: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("phone already registered")
	}

	// 生成司机编号
	driverNo := generateDriverNo()

	driver := &domain.Driver{
		DriverNo:    driverNo,
		UserID:      req.UserID,
		Name:        req.Name,
		Phone:       req.Phone,
		IDCard:      req.IDCard,
		LicenseNo:   req.LicenseNo,
		PlateNumber: req.PlateNumber,
		CarType:     req.CarType,
		CarColor:    req.CarColor,
		Status:      domain.DriverStatusOffline,
		Rating:      5.0,
		TotalOrders: 0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.driverRepo.Create(ctx, driver); err != nil {
		return nil, fmt.Errorf("create driver failed: %w", err)
	}

	return driver, nil
}

// GoOnline 司机上线
func (s *DriverService) GoOnline(ctx context.Context, driverID int64) error {
	driver, err := s.driverRepo.GetByID(ctx, driverID)
	if err != nil {
		return fmt.Errorf("get driver failed: %w", err)
	}
	if driver == nil {
		return fmt.Errorf("driver not found")
	}

	if err := driver.GoOnline(); err != nil {
		return err
	}

	return s.driverRepo.Update(ctx, driver)
}

// GoOffline 司机下线
func (s *DriverService) GoOffline(ctx context.Context, driverID int64) error {
	driver, err := s.driverRepo.GetByID(ctx, driverID)
	if err != nil {
		return fmt.Errorf("get driver failed: %w", err)
	}
	if driver == nil {
		return fmt.Errorf("driver not found")
	}

	if err := driver.GoOffline(); err != nil {
		return err
	}

	return s.driverRepo.Update(ctx, driver)
}

// UpdateLocation 更新司机位置
func (s *DriverService) UpdateLocation(ctx context.Context, driverID int64, lat, lng float64) error {
	return s.driverRepo.UpdateLocation(ctx, driverID, lat, lng)
}

// GetNearbyAvailableDrivers 获取附近可用司机
func (s *DriverService) GetNearbyAvailableDrivers(ctx context.Context, lat, lng float64, radius float64, limit int) ([]*domain.Driver, error) {
	return s.driverRepo.ListNearbyDrivers(ctx, lat, lng, radius, limit)
}

// GetDriverByID 根据ID获取司机
func (s *DriverService) GetDriverByID(ctx context.Context, driverID int64) (*domain.Driver, error) {
	return s.driverRepo.GetByID(ctx, driverID)
}

// AcceptOrder 司机接单
func (s *DriverService) AcceptOrder(ctx context.Context, driverID int64) error {
	driver, err := s.driverRepo.GetByID(ctx, driverID)
	if err != nil {
		return fmt.Errorf("get driver failed: %w", err)
	}
	if driver == nil {
		return fmt.Errorf("driver not found")
	}

	if err := driver.AcceptOrder(); err != nil {
		return err
	}

	return s.driverRepo.Update(ctx, driver)
}

// CompleteOrder 司机完成订单
func (s *DriverService) CompleteOrder(ctx context.Context, driverID int64) error {
	driver, err := s.driverRepo.GetByID(ctx, driverID)
	if err != nil {
		return fmt.Errorf("get driver failed: %w", err)
	}
	if driver == nil {
		return fmt.Errorf("driver not found")
	}

	if err := driver.CompleteOrder(); err != nil {
		return err
	}

	return s.driverRepo.Update(ctx, driver)
}

// CalculateDistance 计算两点之间的距离（公里）
func CalculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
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

// generateDriverNo 生成司机编号
func generateDriverNo() string {
	return fmt.Sprintf("D%s", time.Now().Format("20060102150405"))
}