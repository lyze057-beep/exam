package server

import (
	"context"
	"fmt"
	"time"

	dispatch "6/work/exam/api/rpc"
	"6/work/exam/internal/basic/application"
	cachepkg "6/work/exam/internal/basic/infrastructure/cache"
	"6/work/exam/internal/basic/infrastructure/repository"

	"google.golang.org/grpc"
)

// DispatchRPCServer 派单 gRPC 服务实现
type DispatchRPCServer struct {
	dispatch.UnimplementedDispatchServiceServer
	dispatchService *application.DispatchService
}

// NewDispatchRPCServer 创建派单 gRPC 服务
func NewDispatchRPCServer() *DispatchRPCServer {
	driverRepo := repository.NewMySQLDriverRepository()
	driverService := application.NewDriverService(driverRepo)

	// 这里需要传入 orderService，暂时创建一个新的
	// 实际项目中应该使用依赖注入
	orderRepo := repository.NewMySQLOrderRepository()
	orderCache := cachepkg.NewOrderCache()
	orderService := application.NewOrderAppService(orderRepo, orderCache)

	dispatchService := application.NewDispatchService(driverService, orderService, driverRepo)

	return &DispatchRPCServer{
		dispatchService: dispatchService,
	}
}

// DispatchOrder 派发订单
func (s *DispatchRPCServer) DispatchOrder(ctx context.Context, req *dispatch.DispatchOrderRequest) (*dispatch.DispatchOrderResponse, error) {
	dispatchReq := application.DispatchRequest{
		OrderID:     req.OrderId,
		PassengerID: req.PassengerId,
		FromLat:     req.FromLat,
		FromLng:     req.FromLng,
		ToLat:       req.ToLat,
		ToLng:       req.ToLng,
	}

	result, err := s.dispatchService.DispatchOrder(ctx, dispatchReq)
	if err != nil {
		return &dispatch.DispatchOrderResponse{
			Code:    500,
			Message: err.Error(),
			Success: false,
		}, nil
	}

	return &dispatch.DispatchOrderResponse{
		Code:     0,
		Message:  result.Message,
		Success:  result.Success,
		DriverId: result.DriverID,
		OrderId:  result.OrderID,
	}, nil
}

// CancelDispatch 取消派单
func (s *DispatchRPCServer) CancelDispatch(ctx context.Context, req *dispatch.CancelDispatchRequest) (*dispatch.CancelDispatchResponse, error) {
	if err := s.dispatchService.CancelDispatch(ctx, req.OrderId); err != nil {
		return &dispatch.CancelDispatchResponse{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &dispatch.CancelDispatchResponse{
		Code:    0,
		Message: "Dispatch cancelled successfully",
	}, nil
}

// GetEstimatedArrivalTime 获取预估到达时间
func (s *DispatchRPCServer) GetEstimatedArrivalTime(ctx context.Context, req *dispatch.GetEstimatedArrivalTimeRequest) (*dispatch.GetEstimatedArrivalTimeResponse, error) {
	eta := s.dispatchService.GetEstimatedArrivalTime(req.Distance)
	minutes := int32(eta.Minutes())

	return &dispatch.GetEstimatedArrivalTimeResponse{
		Code:             0,
		Message:          "Success",
		EstimatedMinutes: minutes,
	}, nil
}

// GetEstimatedPrice 获取预估价格
func (s *DispatchRPCServer) GetEstimatedPrice(ctx context.Context, req *dispatch.GetEstimatedPriceRequest) (*dispatch.GetEstimatedPriceResponse, error) {
	duration := time.Duration(req.EstimatedMinutes) * time.Minute
	price := s.dispatchService.GetEstimatedPrice(req.Distance, duration)

	return &dispatch.GetEstimatedPriceResponse{
		Code:       0,
		Message:    "Success",
		PriceCents: price,
	}, nil
}

// RegisterDispatchService 注册派单服务
func RegisterDispatchService(grpcServer *grpc.Server) {
	s := NewDispatchRPCServer()
	dispatch.RegisterDispatchServiceServer(grpcServer, s)
	fmt.Println("DispatchService registered")
}
