package domain

import (
	"context"
	"errors"
	"time"
)

// Rating 订单评价
type Rating struct {
	ID              int64     `json:"id" gorm:"primaryKey"`
	OrderID         int64     `json:"order_id" gorm:"uniqueIndex"`
	OrderNo         string    `json:"order_no" gorm:"index"`
	PassengerID     int64     `json:"passenger_id" gorm:"index"`
	DriverID        int64     `json:"driver_id" gorm:"index"`
	
	// 乘客对司机的评价
	PassengerRating int       `json:"passenger_rating"`      // 评分 1-5
	PassengerTags   string    `json:"passenger_tags"`        // 评价标签，逗号分隔
	PassengerComment string   `json:"passenger_comment"`     // 文字评价
	PassengerRatedAt *time.Time `json:"passenger_rated_at"`   // 评价时间
	
	// 司机对乘客的评价
	DriverRating    int       `json:"driver_rating"`         // 评分 1-5
	DriverTags      string    `json:"driver_tags"`           // 评价标签
	DriverComment   string    `json:"driver_comment"`        // 文字评价
	DriverRatedAt   *time.Time `json:"driver_rated_at"`      // 评价时间
	
	// 平台处理
	IsAnonymous     bool      `json:"is_anonymous"`          // 是否匿名
	IsVisible       bool      `json:"is_visible"`            // 是否显示
	PlatformReply   string    `json:"platform_reply"`        // 平台回复
	IsComplaint     bool      `json:"is_complaint"`          // 是否投诉
	ComplaintStatus string    `json:"complaint_status"`      // 投诉处理状态
	
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName 表名
func (Rating) TableName() string {
	return "ratings"
}

// DriverRatingStats 司机评分统计
type DriverRatingStats struct {
	DriverID        int64   `json:"driver_id" gorm:"primaryKey"`
	TotalRatings    int64   `json:"total_ratings"`     // 总评价数
	AvgRating       float64 `json:"avg_rating"`        // 平均评分
	FiveStarCount   int64   `json:"five_star_count"`   // 五星评价数
	FourStarCount   int64   `json:"four_star_count"`   // 四星评价数
	ThreeStarCount  int64   `json:"three_star_count"`  // 三星评价数
	TwoStarCount    int64   `json:"two_star_count"`    // 二星评价数
	OneStarCount    int64   `json:"one_star_count"`    // 一星评价数
	ComplaintCount  int64   `json:"complaint_count"`   // 投诉数
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName 表名
func (DriverRatingStats) TableName() string {
	return "driver_rating_stats"
}

// RatingRepository 评价仓储接口
type RatingRepository interface {
	Save(ctx context.Context, rating *Rating) error
	Update(ctx context.Context, rating *Rating) error
	GetByID(ctx context.Context, id int64) (*Rating, error)
	GetByOrderID(ctx context.Context, orderID int64) (*Rating, error)
	GetByDriverID(ctx context.Context, driverID int64, offset, limit int) ([]*Rating, error)
	GetByPassengerID(ctx context.Context, passengerID int64, offset, limit int) ([]*Rating, error)
	
	// 统计
	GetDriverStats(ctx context.Context, driverID int64) (*DriverRatingStats, error)
	UpdateDriverStats(ctx context.Context, stats *DriverRatingStats) error
}

// 错误定义
var (
	ErrRatingNotFound      = errors.New("rating not found")
	ErrRatingAlreadyExists = errors.New("rating already exists")
	ErrInvalidRating       = errors.New("invalid rating value")
	ErrOrderNotCompleted   = errors.New("order not completed")
)

// CanRate 检查是否可以评价
func (r *Rating) CanRate() bool {
	// 订单完成后才能评价
	return true
}

// SetPassengerRating 设置乘客评价
func (r *Rating) SetPassengerRating(rating int, tags, comment string) error {
	if rating < 1 || rating > 5 {
		return ErrInvalidRating
	}
	
	r.PassengerRating = rating
	r.PassengerTags = tags
	r.PassengerComment = comment
	now := time.Now()
	r.PassengerRatedAt = &now
	r.UpdatedAt = now
	
	return nil
}

// SetDriverRating 设置司机评价
func (r *Rating) SetDriverRating(rating int, tags, comment string) error {
	if rating < 1 || rating > 5 {
		return ErrInvalidRating
	}
	
	r.DriverRating = rating
	r.DriverTags = tags
	r.DriverComment = comment
	now := time.Now()
	r.DriverRatedAt = &now
	r.UpdatedAt = now
	
	return nil
}

// MarkAsComplaint 标记为投诉
func (r *Rating) MarkAsComplaint() {
	r.IsComplaint = true
	r.ComplaintStatus = "pending"
	r.UpdatedAt = time.Now()
}

// UpdateStats 更新司机评分统计
func (s *DriverRatingStats) UpdateStats(newRating int) {
	s.TotalRatings++
	
	switch newRating {
	case 5:
		s.FiveStarCount++
	case 4:
		s.FourStarCount++
	case 3:
		s.ThreeStarCount++
	case 2:
		s.TwoStarCount++
	case 1:
		s.OneStarCount++
	}
	
	// 重新计算平均分
	totalScore := s.FiveStarCount*5 + s.FourStarCount*4 + s.ThreeStarCount*3 + s.TwoStarCount*2 + s.OneStarCount*1
	if s.TotalRatings > 0 {
		s.AvgRating = float64(totalScore) / float64(s.TotalRatings)
	}
	
	s.UpdatedAt = time.Now()
}
