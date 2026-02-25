package application

import (
	"context"
	"time"

	"6/work/exam/internal/basic/domain"
)

// RatingAppService 评价应用服务
type RatingAppService struct {
	ratingRepo     domain.RatingRepository
	orderRepo      domain.OrderRepository
	eventPublisher EventPublisher
}

// NewRatingAppService 创建评价应用服务
func NewRatingAppService(
	ratingRepo domain.RatingRepository,
	orderRepo domain.OrderRepository,
	eventPublisher EventPublisher,
) *RatingAppService {
	return &RatingAppService{
		ratingRepo:     ratingRepo,
		orderRepo:      orderRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateRatingRequest 创建评价请求
type CreateRatingRequest struct {
	OrderID   int64  `json:"order_id"`
	UserID    int64  `json:"user_id"`
	UserType  string `json:"user_type"` // passenger 或 driver
	Rating    int    `json:"rating"`    // 1-5
	Tags      string `json:"tags"`      // 标签，逗号分隔
	Comment   string `json:"comment"`   // 文字评价
	IsAnonymous bool `json:"is_anonymous"`
}

// RatingDTO 评价DTO
type RatingDTO struct {
	ID               int64   `json:"id"`
	OrderID          int64   `json:"order_id"`
	OrderNo          string  `json:"order_no"`
	PassengerID      int64   `json:"passenger_id"`
	DriverID         int64   `json:"driver_id"`
	PassengerRating  int     `json:"passenger_rating,omitempty"`
	PassengerTags    string  `json:"passenger_tags,omitempty"`
	PassengerComment string  `json:"passenger_comment,omitempty"`
	DriverRating     int     `json:"driver_rating,omitempty"`
	DriverTags       string  `json:"driver_tags,omitempty"`
	DriverComment    string  `json:"driver_comment,omitempty"`
	IsAnonymous      bool    `json:"is_anonymous"`
}

// DriverRatingStatsDTO 司机评分统计DTO
type DriverRatingStatsDTO struct {
	DriverID       int64   `json:"driver_id"`
	TotalRatings   int64   `json:"total_ratings"`
	AvgRating      float64 `json:"avg_rating"`
	FiveStarRate   float64 `json:"five_star_rate"`
	ComplaintCount int64   `json:"complaint_count"`
}

// CreateRating 创建评价
func (s *RatingAppService) CreateRating(ctx context.Context, req *CreateRatingRequest) (*RatingDTO, error) {
	// 获取订单信息
	order, err := s.orderRepo.GetByID(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}

	// 检查订单是否已完成
	if order.Status != domain.OrderStatusCompleted {
		return nil, domain.ErrOrderNotCompleted
	}

	// 检查是否已存在评价
	existingRating, err := s.ratingRepo.GetByOrderID(ctx, req.OrderID)
	if err == nil && existingRating != nil {
		// 已存在，更新评价
		return s.updateExistingRating(ctx, existingRating, req)
	}

	// 创建新评价
	rating := &domain.Rating{
		OrderID:     order.ID,
		OrderNo:     order.OrderNo,
		PassengerID: order.PassengerID,
		DriverID:    order.DriverID,
		IsAnonymous: req.IsAnonymous,
		IsVisible:   true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 根据用户类型设置评价
	if req.UserType == "passenger" {
		if err := rating.SetPassengerRating(req.Rating, req.Tags, req.Comment); err != nil {
			return nil, err
		}
	} else if req.UserType == "driver" {
		if err := rating.SetDriverRating(req.Rating, req.Tags, req.Comment); err != nil {
			return nil, err
		}
	}

	if err := s.ratingRepo.Save(ctx, rating); err != nil {
		return nil, err
	}

	// 更新司机评分统计
	if req.UserType == "passenger" {
		if err := s.updateDriverStats(ctx, order.DriverID, req.Rating); err != nil {
			// 记录错误但不影响评价创建
		}
	}

	// 发布评价创建事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishOrderRated(ctx, order.ID, order.OrderNo, req.UserType, req.Rating)
	}

	return s.toRatingDTO(rating), nil
}

// GetRatingByOrder 获取订单评价
func (s *RatingAppService) GetRatingByOrder(ctx context.Context, orderID int64) (*RatingDTO, error) {
	rating, err := s.ratingRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return s.toRatingDTO(rating), nil
}

// GetDriverRatings 获取司机评价列表
func (s *RatingAppService) GetDriverRatings(ctx context.Context, driverID int64, page, size int) ([]*RatingDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	ratings, err := s.ratingRepo.GetByDriverID(ctx, driverID, (page-1)*size, size)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*RatingDTO, len(ratings))
	for i, rating := range ratings {
		dtos[i] = s.toRatingDTO(rating)
	}

	// 获取统计信息
	stats, err := s.ratingRepo.GetDriverStats(ctx, driverID)
	if err != nil {
		return dtos, int64(len(dtos)), nil
	}

	return dtos, stats.TotalRatings, nil
}

// GetDriverRatingStats 获取司机评分统计
func (s *RatingAppService) GetDriverRatingStats(ctx context.Context, driverID int64) (*DriverRatingStatsDTO, error) {
	stats, err := s.ratingRepo.GetDriverStats(ctx, driverID)
	if err != nil {
		// 如果没有统计记录，返回空统计
		return &DriverRatingStatsDTO{
			DriverID:     driverID,
			TotalRatings: 0,
			AvgRating:    5.0,
			FiveStarRate: 0,
		}, nil
	}

	fiveStarRate := 0.0
	if stats.TotalRatings > 0 {
		fiveStarRate = float64(stats.FiveStarCount) / float64(stats.TotalRatings) * 100
	}

	return &DriverRatingStatsDTO{
		DriverID:       stats.DriverID,
		TotalRatings:   stats.TotalRatings,
		AvgRating:      stats.AvgRating,
		FiveStarRate:   fiveStarRate,
		ComplaintCount: stats.ComplaintCount,
	}, nil
}

// SubmitComplaint 提交投诉
func (s *RatingAppService) SubmitComplaint(ctx context.Context, orderID int64, userID int64, reason string) error {
	rating, err := s.ratingRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return err
	}

	rating.MarkAsComplaint()
	if err := s.ratingRepo.Update(ctx, rating); err != nil {
		return err
	}

	// 更新司机投诉统计
	stats, err := s.ratingRepo.GetDriverStats(ctx, rating.DriverID)
	if err == nil && stats != nil {
		stats.ComplaintCount++
		stats.UpdatedAt = time.Now()
		s.ratingRepo.UpdateDriverStats(ctx, stats)
	}

	// 发布投诉事件
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishComplaintCreated(ctx, orderID, rating.OrderNo, userID, reason)
	}

	return nil
}

// updateExistingRating 更新已存在的评价
func (s *RatingAppService) updateExistingRating(ctx context.Context, rating *domain.Rating, req *CreateRatingRequest) (*RatingDTO, error) {
	if req.UserType == "passenger" {
		if err := rating.SetPassengerRating(req.Rating, req.Tags, req.Comment); err != nil {
			return nil, err
		}
		rating.IsAnonymous = req.IsAnonymous
	} else if req.UserType == "driver" {
		if err := rating.SetDriverRating(req.Rating, req.Tags, req.Comment); err != nil {
			return nil, err
		}
	}

	if err := s.ratingRepo.Update(ctx, rating); err != nil {
		return nil, err
	}

	return s.toRatingDTO(rating), nil
}

// updateDriverStats 更新司机评分统计
func (s *RatingAppService) updateDriverStats(ctx context.Context, driverID int64, newRating int) error {
	stats, err := s.ratingRepo.GetDriverStats(ctx, driverID)
	if err != nil {
		// 创建新的统计记录
		stats = &domain.DriverRatingStats{
			DriverID:     driverID,
			TotalRatings: 0,
			AvgRating:    5.0,
			UpdatedAt:    time.Now(),
		}
	}

	stats.UpdateStats(newRating)
	return s.ratingRepo.UpdateDriverStats(ctx, stats)
}

// toRatingDTO 转换为DTO
func (s *RatingAppService) toRatingDTO(rating *domain.Rating) *RatingDTO {
	if rating == nil {
		return nil
	}

	return &RatingDTO{
		ID:               rating.ID,
		OrderID:          rating.OrderID,
		OrderNo:          rating.OrderNo,
		PassengerID:      rating.PassengerID,
		DriverID:         rating.DriverID,
		PassengerRating:  rating.PassengerRating,
		PassengerTags:    rating.PassengerTags,
		PassengerComment: rating.PassengerComment,
		DriverRating:     rating.DriverRating,
		DriverTags:       rating.DriverTags,
		DriverComment:    rating.DriverComment,
		IsAnonymous:      rating.IsAnonymous,
	}
}
