package domain

import (
	"context"
	"time"
)

// OrderRepository defines persistence operations for orders.
type OrderRepository interface {
	Create(ctx context.Context, o *Order) error
	GetByID(ctx context.Context, id int64) (*Order, error)
	GetByOrderNo(ctx context.Context, orderNo string) (*Order, error)
	Update(ctx context.Context, o *Order) error
	ListByPassenger(ctx context.Context, passengerID int64) ([]*Order, error)

	// 统计相关方法
	CountByStatus(ctx context.Context, status string) (int64, error)
	CountCompletedByDate(ctx context.Context, date string) (int64, error)
	CountCancelledByDate(ctx context.Context, date string) (int64, error)
	CountTotalOrders(ctx context.Context) (int64, error)
	GetOrderStatsByDate(ctx context.Context, date string) (int64, float64, error)
	GetTotalRevenue(ctx context.Context) (float64, error)
	GetHotRoutes(ctx context.Context, limit int) ([]*HotRoute, error)
	GetPeakHours(ctx context.Context, date string) ([]*PeakHourStats, error)
}

// HotRoute 热门路线
type HotRoute struct {
	FromCity     string  `json:"from_city"`
	ToCity       string  `json:"to_city"`
	OrderCount   int64   `json:"order_count"`
	TotalRevenue float64 `json:"total_revenue"`
	AvgDistance  float64 `json:"avg_distance"`
}

// PeakHourStats 高峰时段统计
type PeakHourStats struct {
	Hour       int     `json:"hour"`
	OrderCount int64   `json:"order_count"`
	AvgFare    float64 `json:"avg_fare"`
}

// User 用户领域模型（简化定义）
type User struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Phone     string    `json:"phone" gorm:"uniqueIndex"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 表名
func (User) TableName() string {
	return "users"
}

// UserRepository 用户仓储接口
type UserRepository interface {
	Save(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByPhone(ctx context.Context, phone string) (*User, error)
	Update(ctx context.Context, user *User) error

	// 统计相关方法
	CountTotalUsers(ctx context.Context) (int64, error)
	CountActiveUsers(ctx context.Context, date string) (int64, error)
}
