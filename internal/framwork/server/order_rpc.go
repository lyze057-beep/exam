package server

import (
	"6/work/exam/internal/basic/application"
	"context"
	"fmt"

	"6/work/exam/api/rpc"

	cachepkg "6/work/exam/internal/basic/infrastructure/cache"
	repo "6/work/exam/internal/basic/infrastructure/repository"

	"google.golang.org/grpc"
)

type orderServiceServer struct {
	rpc.UnimplementedOrderServiceServer
	app *application.OrderAppService
}

func NewOrderServiceServer() *orderServiceServer {
	r := repo.NewMySQLOrderRepository()
	c := cachepkg.NewOrderCache()
	app := application.NewOrderAppService(r, c)
	return &orderServiceServer{app: app}
}

func RegisterOrderService(grpcServer *grpc.Server) {
	s := NewOrderServiceServer()
	rpc.RegisterOrderServiceServer(grpcServer, s)
	fmt.Println("OrderService registered")
}

func (s *orderServiceServer) CreateOrder(ctx context.Context, req *rpc.CreateOrderReq) (*rpc.CreateOrderResp, error) {
	o, err := s.app.CreateOrder(ctx, req.RequestId, req.PassengerId, req.From, req.To)
	if err != nil {
		return &rpc.CreateOrderResp{Code: 500, Message: err.Error()}, nil
	}
	return &rpc.CreateOrderResp{Code: 200, OrderId: o.ID, OrderNo: o.OrderNo}, nil
}

func (s *orderServiceServer) CancelOrder(ctx context.Context, req *rpc.CancelOrderReq) (*rpc.CancelOrderResp, error) {
	if err := s.app.CancelOrder(ctx, req.OrderId, req.PassengerId); err != nil {
		return &rpc.CancelOrderResp{Code: 500, Message: err.Error()}, nil
	}
	return &rpc.CancelOrderResp{Code: 200, Message: "ok"}, nil
}

func (s *orderServiceServer) GetOrder(ctx context.Context, req *rpc.GetOrderReq) (*rpc.GetOrderResp, error) {
	o, err := s.app.GetOrder(ctx, req.OrderId)
	if err != nil || o == nil {
		return &rpc.GetOrderResp{Code: 404, Message: "not found"}, nil
	}
	return &rpc.GetOrderResp{
		Code:        200,
		OrderId:     o.ID,
		OrderNo:     o.OrderNo,
		PassengerId: o.PassengerID,
		DriverId:    o.DriverID,
		From:        o.From,
		To:          o.To,
		FareCents:   o.FareCents,
		Status:      o.Status.String(),
	}, nil
}

func (s *orderServiceServer) GetCurrentTrip(ctx context.Context, req *rpc.GetCurrentTripReq) (*rpc.GetCurrentTripResp, error) {
	o, err := s.app.GetCurrentTrip(ctx, req.PassengerId)
	if err != nil || o == nil {
		return &rpc.GetCurrentTripResp{Code: 404, Message: "not found"}, nil
	}
	return &rpc.GetCurrentTripResp{Code: 200, OrderId: o.ID, Status: o.Status.String()}, nil
}
