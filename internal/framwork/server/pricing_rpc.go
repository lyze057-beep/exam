package server

import (
	"context"
	"time"

	"6/work/exam/api/rpc"
	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"

	"google.golang.org/grpc"
)

// PricingRPCServer 价格计算gRPC服务
type PricingRPCServer struct {
	pricingService *application.PricingService
	rpc.UnimplementedPricingServiceServer
}

// NewPricingRPCServer 创建价格计算gRPC服务
func NewPricingRPCServer(pricingService *application.PricingService) *PricingRPCServer {
	return &PricingRPCServer{
		pricingService: pricingService,
	}
}

// RegisterPricingService 注册价格计算服务
func RegisterPricingService(grpcServer *grpc.Server, pricingService *application.PricingService) {
	s := NewPricingRPCServer(pricingService)
	rpc.RegisterPricingServiceServer(grpcServer, s)
}

// EstimatePrice 预估价格
func (s *PricingRPCServer) EstimatePrice(ctx context.Context, req *rpc.EstimatePriceReq) (*rpc.EstimatePriceResp, error) {
	factors := &domain.PricingFactors{
		Distance:    req.Factors.Distance,
		Duration:    int(req.Factors.Duration),
		CityCode:    req.Factors.CityCode,
		VehicleType: req.Factors.VehicleType,
		OrderTime:   time.Unix(req.Factors.OrderTime, 0),
		DemandLevel: req.Factors.DemandLevel,
		SupplyLevel: req.Factors.SupplyLevel,
	}

	estimate, err := s.pricingService.EstimatePrice(ctx, factors)
	if err != nil {
		return &rpc.EstimatePriceResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &rpc.EstimatePriceResp{
		Code:    0,
		Message: "Success",
		Estimate: &rpc.PriceEstimate{
			BaseFare:       estimate.BaseFare,
			DistanceFare:   estimate.DistanceFare,
			TimeFare:       estimate.TimeFare,
			NightSurcharge: estimate.NightSurcharge,
			PeakSurcharge:  estimate.PeakSurcharge,
			DynamicPrice:   estimate.DynamicPrice,
			Subtotal:       estimate.Subtotal,
			Discount:       estimate.Discount,
			TotalFare:      estimate.TotalFare,
			Currency:       estimate.Currency,
		},
	}, nil
}

// CalculateFinalPrice 计算最终价格
func (s *PricingRPCServer) CalculateFinalPrice(ctx context.Context, req *rpc.CalculateFinalPriceReq) (*rpc.CalculateFinalPriceResp, error) {
	factors := &domain.PricingFactors{
		Distance:    req.Factors.Distance,
		Duration:    int(req.Factors.Duration),
		CityCode:    req.Factors.CityCode,
		VehicleType: req.Factors.VehicleType,
		OrderTime:   time.Unix(req.Factors.OrderTime, 0),
		DemandLevel: req.Factors.DemandLevel,
		SupplyLevel: req.Factors.SupplyLevel,
	}

	estimate, err := s.pricingService.CalculateFinalPrice(ctx, factors, req.UserCouponId)
	if err != nil {
		return &rpc.CalculateFinalPriceResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &rpc.CalculateFinalPriceResp{
		Code:    0,
		Message: "Success",
		Estimate: &rpc.PriceEstimate{
			BaseFare:       estimate.BaseFare,
			DistanceFare:   estimate.DistanceFare,
			TimeFare:       estimate.TimeFare,
			NightSurcharge: estimate.NightSurcharge,
			PeakSurcharge:  estimate.PeakSurcharge,
			DynamicPrice:   estimate.DynamicPrice,
			Subtotal:       estimate.Subtotal,
			Discount:       estimate.Discount,
			TotalFare:      estimate.TotalFare,
			Currency:       estimate.Currency,
		},
	}, nil
}

// GetPriceBreakdown 获取价格明细
func (s *PricingRPCServer) GetPriceBreakdown(ctx context.Context, req *rpc.GetPriceBreakdownReq) (*rpc.GetPriceBreakdownResp, error) {
	estimate := &domain.PriceEstimate{
		BaseFare:       req.Estimate.BaseFare,
		DistanceFare:   req.Estimate.DistanceFare,
		TimeFare:       req.Estimate.TimeFare,
		NightSurcharge: req.Estimate.NightSurcharge,
		PeakSurcharge:  req.Estimate.PeakSurcharge,
		DynamicPrice:   req.Estimate.DynamicPrice,
		Subtotal:       req.Estimate.Subtotal,
		Discount:       req.Estimate.Discount,
		TotalFare:      req.Estimate.TotalFare,
		Currency:       req.Estimate.Currency,
	}

	breakdown := s.pricingService.GetPriceBreakdown(estimate)

	var rpcItems []*rpc.PriceItem
	for _, item := range breakdown.Items {
		rpcItems = append(rpcItems, &rpc.PriceItem{
			Name:   item.Name,
			Amount: item.Amount,
			Type:   item.Type,
		})
	}

	return &rpc.GetPriceBreakdownResp{
		Code:    0,
		Message: "Success",
		Breakdown: &rpc.PriceBreakdown{
			Items: rpcItems,
		},
	}, nil
}

// GetAvailableCoupons 获取可用优惠券
func (s *PricingRPCServer) GetAvailableCoupons(ctx context.Context, req *rpc.GetAvailableCouponsReq) (*rpc.GetAvailableCouponsResp, error) {
	coupons, err := s.pricingService.GetAvailableCoupons(ctx, req.UserId, req.OrderAmount, req.CityCode, req.VehicleType)
	if err != nil {
		return &rpc.GetAvailableCouponsResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	var rpcCoupons []*rpc.UserCoupon
	for _, c := range coupons {
		rpcCoupon := &rpc.UserCoupon{
			Id:       c.ID,
			UserId:   c.UserID,
			CouponId: c.CouponID,
			Status:   c.Status,
			OrderId:  c.OrderID,
			ExpireAt: c.ExpireAt.Unix(),
		}

		if !c.UsedAt.IsZero() {
			rpcCoupon.UsedAt = c.UsedAt.Unix()
		}

		if c.Coupon != nil {
			rpcCoupon.Coupon = &rpc.Coupon{
				Id:             c.Coupon.ID,
				Code:           c.Coupon.Code,
				Name:           c.Coupon.Name,
				Type:           c.Coupon.Type,
				Value:          c.Coupon.Value,
				MinOrderAmount: c.Coupon.MinOrderAmount,
				MaxDiscount:    c.Coupon.MaxDiscount,
				StartTime:      c.Coupon.StartTime.Unix(),
				EndTime:        c.Coupon.EndTime.Unix(),
				Status:         c.Coupon.Status,
			}
		}

		rpcCoupons = append(rpcCoupons, rpcCoupon)
	}

	return &rpc.GetAvailableCouponsResp{
		Code:    0,
		Message: "Success",
		Coupons: rpcCoupons,
	}, nil
}

// GetCurrentMultiplier 获取当前动态调价倍数
func (s *PricingRPCServer) GetCurrentMultiplier(ctx context.Context, req *rpc.GetCurrentMultiplierReq) (*rpc.GetCurrentMultiplierResp, error) {
	multiplier, err := s.pricingService.GetCurrentMultiplier(ctx, req.CityCode, req.VehicleType)
	if err != nil {
		return &rpc.GetCurrentMultiplierResp{
			Code:    500,
			Message: err.Error(),
		}, nil
	}

	return &rpc.GetCurrentMultiplierResp{
		Code:       0,
		Message:    "Success",
		Multiplier: multiplier,
	}, nil
}
