package domain

import "time"

// DriverStatus 司机状态
type DriverStatus int

const (
	DriverStatusOffline     DriverStatus = iota // 离线
	DriverStatusOnline                          // 在线空闲
	DriverStatusBusy                            // 服务中
	DriverStatusResting                         // 休息中
)

func (s DriverStatus) String() string {
	switch s {
	case DriverStatusOffline:
		return "OFFLINE"
	case DriverStatusOnline:
		return "ONLINE"
	case DriverStatusBusy:
		return "BUSY"
	case DriverStatusResting:
		return "RESTING"
	default:
		return "UNKNOWN"
	}
}

// Driver 司机领域模型
type Driver struct {
	ID          int64        `gorm:"primaryKey;autoIncrement"`
	DriverNo    string       `gorm:"size:64;uniqueIndex"` // 司机编号
	UserID      int64        `gorm:"uniqueIndex"`         // 关联的用户ID
	Name        string       `gorm:"size:100"`            // 姓名
	Phone       string       `gorm:"size:20;uniqueIndex"` // 手机号
	IDCard      string       `gorm:"size:18;uniqueIndex"` // 身份证号
	LicenseNo   string       `gorm:"size:50;uniqueIndex"` // 驾驶证号
	PlateNumber string       `gorm:"size:20"`             // 车牌号
	CarType     string       `gorm:"size:50"`             // 车型
	CarColor    string       `gorm:"size:20"`             // 车颜色
	Status      DriverStatus // 司机状态
	Rating      float64      // 评分
	TotalOrders int          // 总接单数
	Latitude    float64      // 当前纬度
	Longitude   float64      // 当前经度
	LocationAt  time.Time    // 位置更新时间
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// IsAvailable 检查司机是否可接单
func (d *Driver) IsAvailable() bool {
	return d.Status == DriverStatusOnline
}

// UpdateLocation 更新司机位置
func (d *Driver) UpdateLocation(lat, lng float64) {
	d.Latitude = lat
	d.Longitude = lng
	d.LocationAt = time.Now()
}

// GoOnline 司机上线
func (d *Driver) GoOnline() error {
	if d.Status == DriverStatusBusy {
		return NewDomainError("DRIVER_BUSY", "司机正在服务中，无法上线")
	}
	d.Status = DriverStatusOnline
	d.UpdatedAt = time.Now()
	return nil
}

// GoOffline 司机下线
func (d *Driver) GoOffline() error {
	if d.Status == DriverStatusBusy {
		return NewDomainError("DRIVER_BUSY", "司机正在服务中，无法下线")
	}
	d.Status = DriverStatusOffline
	d.UpdatedAt = time.Now()
	return nil
}

// AcceptOrder 司机接单
func (d *Driver) AcceptOrder() error {
	if d.Status != DriverStatusOnline {
		return NewDomainError("DRIVER_NOT_AVAILABLE", "司机当前不可接单")
	}
	d.Status = DriverStatusBusy
	d.TotalOrders++
	d.UpdatedAt = time.Now()
	return nil
}

// CompleteOrder 完成订单
func (d *Driver) CompleteOrder() error {
	if d.Status != DriverStatusBusy {
		return NewDomainError("DRIVER_NOT_BUSY", "司机当前没有服务中的订单")
	}
	d.Status = DriverStatusOnline
	d.UpdatedAt = time.Now()
	return nil
}