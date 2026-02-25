package application

import (
	"context"
	"time"
)

// OrderRating 订单评价
type OrderRating struct {
	ID          int64     `json:"id"`
	OrderID     int64     `json:"order_id"`
	PassengerID int64     `json:"passenger_id"`
	DriverID    int64     `json:"driver_id"`
	Rating      int       `json:"rating"`  // 1-5 星
	Comment     string    `json:"comment"` // 评论文本
	IsAnonymous bool      `json:"is_anonymous"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DriverRatingAggregate 司机评分聚合
type DriverRatingAggregate struct {
	DriverID      int64     `json:"driver_id"`
	TotalRating   float64   `json:"total_rating"`   // 平均评分
	TotalCount    int       `json:"total_count"`    // 评价总数
	Rating1Count  int       `json:"rating_1_count"` // 1 星数量
	Rating2Count  int       `json:"rating_2_count"`
	Rating3Count  int       `json:"rating_3_count"`
	Rating4Count  int       `json:"rating_4_count"`
	Rating5Count  int       `json:"rating_5_count"`
	LastUpdatedAt time.Time `json:"last_updated_at"`
}

// RatingRepository 评价仓储接口
type RatingRepository interface {
	SaveRating(ctx context.Context, rating *OrderRating) error
	GetRatingByOrderID(ctx context.Context, orderID int64) (*OrderRating, error)
	ListRatingsByDriver(ctx context.Context, driverID int64, limit int, offset int) ([]*OrderRating, error)
	UpdateRating(ctx context.Context, rating *OrderRating) error
	GetDriverRatingAggregate(ctx context.Context, driverID int64) (*DriverRatingAggregate, error)
	UpdateDriverRatingAggregate(ctx context.Context, agg *DriverRatingAggregate) error
}

// RatingService 评价服务
type RatingService struct {
	repo RatingRepository
}

// NewRatingService 创建评价服务
func NewRatingService(repo RatingRepository) *RatingService {
	return &RatingService{
		repo: repo,
	}
}

// SubmitRating 提交评价
func (s *RatingService) SubmitRating(ctx context.Context, orderID int64, passengerID int64, driverID int64, rating int, comment string, isAnonymous bool) (*OrderRating, error) {
	// 验证评分有效性
	if rating < 1 || rating > 5 {
		return nil, &ValidationError{Field: "rating", Message: "rating must be between 1 and 5"}
	}

	// 检查是否已评价
	existing, err := s.repo.GetRatingByOrderID(ctx, orderID)
	if err == nil && existing != nil {
		return nil, &BusinessError{Code: 400, Message: "order already rated"}
	}

	// 创建评价记录
	now := time.Now()
	orderRating := &OrderRating{
		OrderID:     orderID,
		PassengerID: passengerID,
		DriverID:    driverID,
		Rating:      rating,
		Comment:     comment,
		IsAnonymous: isAnonymous,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.SaveRating(ctx, orderRating); err != nil {
		return nil, err
	}

	// 异步更新司机评分聚合（可通过事件驱动）
	go func(ctx context.Context) {
		_ = s.updateDriverRatingAggregate(ctx, driverID)
	}(context.Background())

	return orderRating, nil
}

// UpdateRating 修改评价（7天内可修改）
func (s *RatingService) UpdateRating(ctx context.Context, orderID int64, rating int, comment string) (*OrderRating, error) {
	existing, err := s.repo.GetRatingByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if existing == nil {
		return nil, &NotFoundError{Message: "rating not found"}
	}

	// 检查是否超过修改期限（7天）
	if time.Since(existing.CreatedAt) > 7*24*time.Hour {
		return nil, &BusinessError{Code: 400, Message: "rating cannot be modified after 7 days"}
	}

	// 验证评分有效性
	if rating < 1 || rating > 5 {
		return nil, &ValidationError{Field: "rating", Message: "rating must be between 1 and 5"}
	}

	existing.Rating = rating
	existing.Comment = comment
	existing.UpdatedAt = time.Now()

	if err := s.repo.UpdateRating(ctx, existing); err != nil {
		return nil, err
	}

	// 重新计算司机评分
	go func(ctx context.Context) {
		_ = s.updateDriverRatingAggregate(ctx, existing.DriverID)
	}(context.Background())

	return existing, nil
}

// GetRating 获取订单评价
func (s *RatingService) GetRating(ctx context.Context, orderID int64) (*OrderRating, error) {
	return s.repo.GetRatingByOrderID(ctx, orderID)
}

// GetDriverRatings 获取司机评价列表
func (s *RatingService) GetDriverRatings(ctx context.Context, driverID int64, limit int, offset int) ([]*OrderRating, error) {
	return s.repo.ListRatingsByDriver(ctx, driverID, limit, offset)
}

// GetDriverRatingAggregate 获取司机评分聚合
func (s *RatingService) GetDriverRatingAggregate(ctx context.Context, driverID int64) (*DriverRatingAggregate, error) {
	return s.repo.GetDriverRatingAggregate(ctx, driverID)
}

// updateDriverRatingAggregate 更新司机评分聚合
func (s *RatingService) updateDriverRatingAggregate(ctx context.Context, driverID int64) error {
	// 获取司机所有评价
	allRatings, err := s.repo.ListRatingsByDriver(ctx, driverID, 10000, 0)
	if err != nil {
		return err
	}

	// 计算聚合数据
	agg := &DriverRatingAggregate{
		DriverID:      driverID,
		LastUpdatedAt: time.Now(),
	}

	totalScore := 0
	for _, r := range allRatings {
		totalScore += r.Rating
		switch r.Rating {
		case 1:
			agg.Rating1Count++
		case 2:
			agg.Rating2Count++
		case 3:
			agg.Rating3Count++
		case 4:
			agg.Rating4Count++
		case 5:
			agg.Rating5Count++
		}
	}

	agg.TotalCount = len(allRatings)
	if agg.TotalCount > 0 {
		agg.TotalRating = float64(totalScore) / float64(agg.TotalCount)
	}

	return s.repo.UpdateDriverRatingAggregate(ctx, agg)
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// BusinessError 业务错误
type BusinessError struct {
	Code    int
	Message string
}

func (e *BusinessError) Error() string {
	return e.Message
}

// NotFoundError 未找到错误
type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}
