package domain

import (
	"math"
	"time"
)

// Location 地理位置
// 用于表示地球上的一个点，包含经纬度和时间戳
type Location struct {
	Latitude   float64   `json:"latitude"`    // 纬度，范围：-90 ~ 90
	Longitude  float64   `json:"longitude"`   // 经度，范围：-180 ~ 180
	Accuracy   float64   `json:"accuracy"`    // 精度（米），GPS定位的误差范围
	Altitude   float64   `json:"altitude"`    // 海拔高度（米）
	Speed      float64   `json:"speed"`       // 速度（米/秒）
	Direction  float64   `json:"direction"`   // 方向（度），0-360，0表示正北
	Timestamp  time.Time `json:"timestamp"`   // 定位时间
	Source     string    `json:"source"`      // 定位来源：gps, network, wifi
}

// IsValid 检查位置是否有效
func (l *Location) IsValid() bool {
	return l.Latitude >= -90 && l.Latitude <= 90 &&
		l.Longitude >= -180 && l.Longitude <= 180
}

// DistanceTo 计算到另一个位置的距离（米）
// 使用Haversine公式计算球面距离
func (l *Location) DistanceTo(other *Location) float64 {
	const earthRadius = 6371000 // 地球半径（米）

	lat1 := toRadians(l.Latitude)
	lat2 := toRadians(other.Latitude)
	deltaLat := toRadians(other.Latitude - l.Latitude)
	deltaLon := toRadians(other.Longitude - l.Longitude)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

// toRadians 将角度转换为弧度
func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}

// DriverLocation 司机位置信息
type DriverLocation struct {
	DriverID    string    `json:"driver_id"`     // 司机ID
	Location    Location  `json:"location"`      // 当前位置
	Status      string    `json:"status"`        // 司机状态：online, offline, busy
	OrderID     int64     `json:"order_id"`      // 当前订单ID（如果有）
	UpdatedAt   time.Time `json:"updated_at"`    // 更新时间
}

// IsOnline 检查司机是否在线
func (dl *DriverLocation) IsOnline() bool {
	return dl.Status == "online" && dl.Location.IsValid()
}

// IsAvailable 检查司机是否可接单
func (dl *DriverLocation) IsAvailable() bool {
	return dl.IsOnline() && dl.OrderID == 0
}

// BoundingBox 地理边界框
type BoundingBox struct {
	MinLat float64 `json:"min_lat"`
	MaxLat float64 `json:"max_lat"`
	MinLon float64 `json:"min_lon"`
	MaxLon float64 `json:"max_lon"`
}

// Contains 检查位置是否在边界框内
func (bb *BoundingBox) Contains(loc *Location) bool {
	return loc.Latitude >= bb.MinLat && loc.Latitude <= bb.MaxLat &&
		loc.Longitude >= bb.MinLon && loc.Longitude <= bb.MaxLon
}

// RoutePoint 路径点
type RoutePoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Distance  float64 `json:"distance"`  // 从起点开始的距离（米）
	Duration  int     `json:"duration"`  // 从起点开始的时间（秒）
}

// Route 路径信息
type Route struct {
	Points      []RoutePoint `json:"points"`       // 路径点列表
	TotalDistance float64    `json:"total_distance"` // 总距离（米）
	TotalDuration int        `json:"total_duration"` // 总时间（秒）
	Polyline    string     `json:"polyline"`       // 编码后的路径（用于地图显示）
}

// GeocodeResult 地理编码结果
type GeocodeResult struct {
	Address   string   `json:"address"`    // 完整地址
	City      string   `json:"city"`       // 城市
	District  string   `json:"district"`   // 区县
	Street    string   `json:"street"`     // 街道
	Location  Location `json:"location"`   // 经纬度
}

// POI 兴趣点
type POI struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`         // 名称
	Address     string   `json:"address"`      // 地址
	Location    Location `json:"location"`     // 位置
	Category    string   `json:"category"`     // 类别
	Distance    float64  `json:"distance"`     // 距离（米）
}
