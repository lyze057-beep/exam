package domain

import "time"

// Order represents a passenger ride order.
type Order struct {
	ID          int64  `gorm:"primaryKey;autoIncrement"`
	OrderNo     string `gorm:"size:64;uniqueIndex"`
	PassengerID int64
	DriverID    int64
	From        string `gorm:"size:255"`
	To          string `gorm:"size:255"`
	FareCents   int64
	Status      OrderStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
