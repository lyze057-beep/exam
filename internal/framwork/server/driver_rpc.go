package server

import (
	"context"
	"fmt"

	driver "6/work/exam/api/rpc"
	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"
	"6/work/exam/internal/basic/infrastructure/repository"

	"google.golang.org/grpc"
)

// DriverRPCServer 司机 gRPC 服务实现
type DriverRPCServer struct {
	driver.UnimplementedDriverServiceServer
	driverService *application.DriverService
}

// NewDriverRPCServer 创建司机 gRPC 服务
func NewDriverRPCServer() *DriverRPCServer {
	repo := repository.NewMySQLDriverRepository()
	driverService := application.NewDriverService(repo)
	return &DriverRPCServer{
		driverService: driverService,
	}
}

// RegisterDriver 司机注册
func (s *DriverRPCServer) RegisterDriver(ctx context.Context, req *driver.RegisterDriverRequest) (*driver.RegisterDriverResponse, error) {
	registerReq := application.RegisterDriverRequest{
		UserID:      req.UserId,
		Name:        req.Name,
		Phone:       req.Phone,
		IDCard:      req.IdCard,
		LicenseNo:   req.LicenseNo,
		PlateNumber: req.PlateNumber,
		CarType:     req.CarType,
		CarColor:    req.CarColor,
	}

	d, err := s.driverService.RegisterDriver(ctx, registerReq)
	if err != nil {
		return &driver.RegisterDriverResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &driver.RegisterDriverResponse{
		Code:    0,
		Message: "Driver registered successfully",
		Driver:  convertDriverToProto(d),
	}, nil
}

// GoOnline 司机上线
func (s *DriverRPCServer) GoOnline(ctx context.Context, req *driver.GoOnlineRequest) (*driver.GoOnlineResponse, error) {
	if err := s.driverService.GoOnline(ctx, req.DriverId); err != nil {
		return &driver.GoOnlineResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &driver.GoOnlineResponse{
		Code:    0,
		Message: "Driver is now online",
	}, nil
}

// GoOffline 司机下线
func (s *DriverRPCServer) GoOffline(ctx context.Context, req *driver.GoOfflineRequest) (*driver.GoOfflineResponse, error) {
	if err := s.driverService.GoOffline(ctx, req.DriverId); err != nil {
		return &driver.GoOfflineResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &driver.GoOfflineResponse{
		Code:    0,
		Message: "Driver is now offline",
	}, nil
}

// UpdateLocation 更新位置
func (s *DriverRPCServer) UpdateLocation(ctx context.Context, req *driver.UpdateLocationRequest) (*driver.UpdateLocationResponse, error) {
	if err := s.driverService.UpdateLocation(ctx, req.DriverId, req.Latitude, req.Longitude); err != nil {
		return &driver.UpdateLocationResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &driver.UpdateLocationResponse{
		Code:    0,
		Message: "Location updated successfully",
	}, nil
}

// GetDriver 获取司机信息
func (s *DriverRPCServer) GetDriver(ctx context.Context, req *driver.GetDriverRequest) (*driver.GetDriverResponse, error) {
	d, err := s.driverService.GetDriverByID(ctx, req.DriverId)
	if err != nil {
		return &driver.GetDriverResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}
	if d == nil {
		return &driver.GetDriverResponse{
			Code:    404,
			Message: "Driver not found",
		}, nil
	}

	return &driver.GetDriverResponse{
		Code:    0,
		Message: "Success",
		Driver:  convertDriverToProto(d),
	}, nil
}

// GetNearbyDrivers 获取附近司机
func (s *DriverRPCServer) GetNearbyDrivers(ctx context.Context, req *driver.GetNearbyDriversRequest) (*driver.GetNearbyDriversResponse, error) {
	drivers, err := s.driverService.GetNearbyAvailableDrivers(ctx, req.Latitude, req.Longitude, req.Radius, int(req.Limit))
	if err != nil {
		return &driver.GetNearbyDriversResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	var driverInfos []*driver.DriverInfo
	for _, d := range drivers {
		driverInfos = append(driverInfos, convertDriverToProto(d))
	}

	return &driver.GetNearbyDriversResponse{
		Code:    0,
		Message: "Success",
		Drivers: driverInfos,
	}, nil
}

// AcceptOrder 司机接单
func (s *DriverRPCServer) AcceptOrder(ctx context.Context, req *driver.AcceptOrderRequest) (*driver.AcceptOrderResponse, error) {
	if err := s.driverService.AcceptOrder(ctx, req.DriverId); err != nil {
		return &driver.AcceptOrderResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &driver.AcceptOrderResponse{
		Code:    0,
		Message: "Order accepted successfully",
	}, nil
}

// CompleteOrder 完成订单
func (s *DriverRPCServer) CompleteOrder(ctx context.Context, req *driver.CompleteOrderRequest) (*driver.CompleteOrderResponse, error) {
	if err := s.driverService.CompleteOrder(ctx, req.DriverId); err != nil {
		return &driver.CompleteOrderResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &driver.CompleteOrderResponse{
		Code:    0,
		Message: "Order completed successfully",
	}, nil
}

// convertDriverToProto 将领域模型转换为 proto 模型
func convertDriverToProto(d *domain.Driver) *driver.DriverInfo {
	return &driver.DriverInfo{
		Id:          d.ID,
		DriverNo:    d.DriverNo,
		Name:        d.Name,
		Phone:       d.Phone,
		PlateNumber: d.PlateNumber,
		CarType:     d.CarType,
		CarColor:    d.CarColor,
		Status:      d.Status.String(),
		Rating:      d.Rating,
		TotalOrders: int32(d.TotalOrders),
		Latitude:    d.Latitude,
		Longitude:   d.Longitude,
	}
}

// RegisterDriverService 注册司机服务
func RegisterDriverService(grpcServer *grpc.Server) {
	s := NewDriverRPCServer()
	driver.RegisterDriverServiceServer(grpcServer, s)
	fmt.Println("DriverService registered")
}
