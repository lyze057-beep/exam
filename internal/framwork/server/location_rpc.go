package server

import (
	"context"
	"time"

	"6/work/exam/api/rpc"
	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"

	"google.golang.org/grpc"
)

// LocationRPCServer 地理位置gRPC服务
type LocationRPCServer struct {
	locationService *application.LocationService
	rpc.UnimplementedLocationServiceServer
}

// NewLocationRPCServer 创建地理位置gRPC服务
func NewLocationRPCServer(locationService *application.LocationService) *LocationRPCServer {
	return &LocationRPCServer{
		locationService: locationService,
	}
}

// RegisterLocationService 注册地理位置服务
func RegisterLocationService(grpcServer *grpc.Server, locationService *application.LocationService) {
	s := NewLocationRPCServer(locationService)
	rpc.RegisterLocationServiceServer(grpcServer, s)
}

// UpdateDriverLocation 更新司机位置
func (s *LocationRPCServer) UpdateDriverLocation(ctx context.Context, req *rpc.UpdateDriverLocationReq) (*rpc.UpdateDriverLocationResp, error) {
	loc := &domain.Location{
		Latitude:  req.Location.Latitude,
		Longitude: req.Location.Longitude,
		Accuracy:  req.Location.Accuracy,
		Altitude:  req.Location.Altitude,
		Speed:     req.Location.Speed,
		Direction: req.Location.Direction,
		Timestamp: time.Unix(req.Location.Timestamp, 0),
		Source:    req.Location.Source,
	}

	if err := s.locationService.UpdateDriverLocation(ctx, req.DriverId, loc); err != nil {
		return &rpc.UpdateDriverLocationResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &rpc.UpdateDriverLocationResp{
		Code:    0,
		Message: "Location updated successfully",
	}, nil
}

// GetDriverLocation 获取司机位置
func (s *LocationRPCServer) GetDriverLocation(ctx context.Context, req *rpc.GetDriverLocationReq) (*rpc.GetDriverLocationResp, error) {
	driverLoc, err := s.locationService.GetDriverLocation(ctx, req.DriverId)
	if err != nil {
		return &rpc.GetDriverLocationResp{
			Code:    404,
			Message: err.Error(),
		}, nil
	}

	return &rpc.GetDriverLocationResp{
		Code:    0,
		Message: "Success",
		DriverLocation: &rpc.DriverLocation{
			DriverId: driverLoc.DriverID,
			Location: &rpc.Location{
				Latitude:  driverLoc.Location.Latitude,
				Longitude: driverLoc.Location.Longitude,
				Accuracy:  driverLoc.Location.Accuracy,
				Altitude:  driverLoc.Location.Altitude,
				Speed:     driverLoc.Location.Speed,
				Direction: driverLoc.Location.Direction,
				Timestamp: driverLoc.Location.Timestamp.Unix(),
				Source:    driverLoc.Location.Source,
			},
			Status:    driverLoc.Status,
			OrderId:   driverLoc.OrderID,
			UpdatedAt: driverLoc.UpdatedAt.Unix(),
		},
	}, nil
}

// FindNearbyDrivers 查找附近司机
func (s *LocationRPCServer) FindNearbyDrivers(ctx context.Context, req *rpc.FindNearbyDriversReq) (*rpc.FindNearbyDriversResp, error) {
	drivers, err := s.locationService.FindNearbyDrivers(ctx, req.Latitude, req.Longitude, req.Radius, int(req.Limit))
	if err != nil {
		return &rpc.FindNearbyDriversResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	var rpcDrivers []*rpc.DriverLocation
	for _, d := range drivers {
		rpcDrivers = append(rpcDrivers, &rpc.DriverLocation{
			DriverId: d.DriverID,
			Location: &rpc.Location{
				Latitude:  d.Location.Latitude,
				Longitude: d.Location.Longitude,
				Accuracy:  d.Location.Accuracy,
				Altitude:  d.Location.Altitude,
				Speed:     d.Location.Speed,
				Direction: d.Location.Direction,
				Timestamp: d.Location.Timestamp.Unix(),
				Source:    d.Location.Source,
			},
			Status:    d.Status,
			OrderId:   d.OrderID,
			UpdatedAt: d.UpdatedAt.Unix(),
		})
	}

	return &rpc.FindNearbyDriversResp{
		Code:    0,
		Message: "Success",
		Drivers: rpcDrivers,
	}, nil
}

// CalculateRoute 计算路径
func (s *LocationRPCServer) CalculateRoute(ctx context.Context, req *rpc.CalculateRouteReq) (*rpc.CalculateRouteResp, error) {
	route, err := s.locationService.CalculateRoute(ctx, req.FromLat, req.FromLon, req.ToLat, req.ToLon)
	if err != nil {
		return &rpc.CalculateRouteResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	var rpcPoints []*rpc.RoutePoint
	for _, p := range route.Points {
		rpcPoints = append(rpcPoints, &rpc.RoutePoint{
			Latitude:  p.Latitude,
			Longitude: p.Longitude,
			Distance:  p.Distance,
			Duration:  int32(p.Duration),
		})
	}

	return &rpc.CalculateRouteResp{
		Code:    0,
		Message: "Success",
		Route: &rpc.Route{
			Points:        rpcPoints,
			TotalDistance: route.TotalDistance,
			TotalDuration: int32(route.TotalDuration),
			Polyline:      route.Polyline,
		},
	}, nil
}

// EstimateArrivalTime 预估到达时间
func (s *LocationRPCServer) EstimateArrivalTime(ctx context.Context, req *rpc.EstimateArrivalTimeReq) (*rpc.EstimateArrivalTimeResp, error) {
	eta, err := s.locationService.EstimateArrivalTime(ctx, req.DriverLat, req.DriverLon, req.PickupLat, req.PickupLon)
	if err != nil {
		return &rpc.EstimateArrivalTimeResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	// 计算预计耗时
	route, _ := s.locationService.CalculateRoute(ctx, req.DriverLat, req.DriverLon, req.PickupLat, req.PickupLon)
	duration := 0
	if route != nil {
		duration = route.TotalDuration
	}

	return &rpc.EstimateArrivalTimeResp{
		Code:                 0,
		Message:              "Success",
		EstimatedArrivalTime: eta.Unix(),
		DurationSeconds:      int32(duration),
	}, nil
}

// GeocodeAddress 地址解析
func (s *LocationRPCServer) GeocodeAddress(ctx context.Context, req *rpc.GeocodeAddressReq) (*rpc.GeocodeAddressResp, error) {
	result, err := s.locationService.GeocodeAddress(ctx, req.Address)
	if err != nil {
		return &rpc.GeocodeAddressResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &rpc.GeocodeAddressResp{
		Code:    0,
		Message: "Success",
		Result: &rpc.GeocodeResult{
			Address:  result.Address,
			City:     result.City,
			District: result.District,
			Street:   result.Street,
			Location: &rpc.Location{
				Latitude:  result.Location.Latitude,
				Longitude: result.Location.Longitude,
			},
		},
	}, nil
}

// ReverseGeocode 坐标解析
func (s *LocationRPCServer) ReverseGeocode(ctx context.Context, req *rpc.ReverseGeocodeReq) (*rpc.ReverseGeocodeResp, error) {
	result, err := s.locationService.ReverseGeocode(ctx, req.Latitude, req.Longitude)
	if err != nil {
		return &rpc.ReverseGeocodeResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &rpc.ReverseGeocodeResp{
		Code:    0,
		Message: "Success",
		Result: &rpc.GeocodeResult{
			Address:  result.Address,
			City:     result.City,
			District: result.District,
			Street:   result.Street,
			Location: &rpc.Location{
				Latitude:  result.Location.Latitude,
				Longitude: result.Location.Longitude,
			},
		},
	}, nil
}

// SearchNearbyPOI 搜索附近POI
func (s *LocationRPCServer) SearchNearbyPOI(ctx context.Context, req *rpc.SearchNearbyPOIReq) (*rpc.SearchNearbyPOIResp, error) {
	pois, err := s.locationService.SearchNearbyPOI(ctx, req.Latitude, req.Longitude, req.Keyword, req.Radius)
	if err != nil {
		return &rpc.SearchNearbyPOIResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	var rpcPOIs []*rpc.POI
	for _, p := range pois {
		rpcPOIs = append(rpcPOIs, &rpc.POI{
			Id:      p.ID,
			Name:    p.Name,
			Address: p.Address,
			Location: &rpc.Location{
				Latitude:  p.Location.Latitude,
				Longitude: p.Location.Longitude,
			},
			Category: p.Category,
			Distance: p.Distance,
		})
	}

	return &rpc.SearchNearbyPOIResp{
		Code:    0,
		Message: "Success",
		Pois:    rpcPOIs,
	}, nil
}

// GetOptimalPickupPoint 获取最佳上车点
func (s *LocationRPCServer) GetOptimalPickupPoint(ctx context.Context, req *rpc.GetOptimalPickupPointReq) (*rpc.GetOptimalPickupPointResp, error) {
	poi, err := s.locationService.GetOptimalPickupPoint(ctx, req.Latitude, req.Longitude)
	if err != nil {
		return &rpc.GetOptimalPickupPointResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &rpc.GetOptimalPickupPointResp{
		Code:    0,
		Message: "Success",
		PickupPoint: &rpc.POI{
			Id:      poi.ID,
			Name:    poi.Name,
			Address: poi.Address,
			Location: &rpc.Location{
				Latitude:  poi.Location.Latitude,
				Longitude: poi.Location.Longitude,
			},
			Category: poi.Category,
			Distance: poi.Distance,
		},
	}, nil
}
