package geo

import (
	"context"
	"fmt"
	"math"

	"6/work/exam/internal/basic/application"
	"6/work/exam/internal/basic/domain"
)

// AMapProvider 高德地图服务提供者
type AMapProvider struct {
	apiKey string
}

// NewAMapProvider 创建高德地图提供者
func NewAMapProvider(apiKey string) application.GeoProvider {
	return &AMapProvider{
		apiKey: apiKey,
	}
}

// Geocode 地理编码：地址转坐标
func (p *AMapProvider) Geocode(ctx context.Context, address string) (*domain.GeocodeResult, error) {
	// 模拟实现，实际项目中调用高德地图API
	// https://restapi.amap.com/v3/geocode/geo?address=地址&key=用户Key

	// 模拟返回结果
	return &domain.GeocodeResult{
		Address:  address,
		City:     "北京市",
		District: "朝阳区",
		Street:   "建国路",
		Location: domain.Location{
			Latitude:  39.9042,
			Longitude: 116.4074,
		},
	}, nil
}

// ReverseGeocode 逆地理编码：坐标转地址
func (p *AMapProvider) ReverseGeocode(ctx context.Context, lat, lon float64) (*domain.GeocodeResult, error) {
	// 模拟实现，实际项目中调用高德地图API
	// https://restapi.amap.com/v3/geocode/regeo?location=经度,纬度&key=用户Key

	return &domain.GeocodeResult{
		Address:  fmt.Sprintf("%.6f,%.6f 附近", lat, lon),
		City:     "北京市",
		District: "朝阳区",
		Street:   "建国路88号",
		Location: domain.Location{
			Latitude:  lat,
			Longitude: lon,
		},
	}, nil
}

// RoutePlanning 路径规划
func (p *AMapProvider) RoutePlanning(ctx context.Context, from, to *domain.Location) (*domain.Route, error) {
	// 模拟实现，实际项目中调用高德地图API
	// https://restapi.amap.com/v3/direction/driving?origin=起点&destination=终点&key=用户Key

	// 计算直线距离
	distance := from.DistanceTo(to)

	// 模拟路径点（实际应该从API获取）
	points := generateMockRoutePoints(from, to, distance)

	// 估算时间（假设平均速度30km/h）
	duration := int(distance / 30 * 3.6) // 转换为秒

	return &domain.Route{
		Points:        points,
		TotalDistance: distance,
		TotalDuration: duration,
		Polyline:      encodePolyline(points),
	}, nil
}

// SearchNearbyPOI 搜索附近POI
func (p *AMapProvider) SearchNearbyPOI(ctx context.Context, lat, lon float64, keyword string, radius float64) ([]*domain.POI, error) {
	// 模拟实现，实际项目中调用高德地图API
	// https://restapi.amap.com/v3/place/around?location=经度,纬度&keywords=关键词&radius=半径&key=用户Key

	// 返回模拟POI数据
	pois := []*domain.POI{
		{
			ID:       "POI001",
			Name:     "国贸大厦",
			Address:  "北京市朝阳区建国路88号",
			Location: domain.Location{Latitude: lat + 0.001, Longitude: lon + 0.001},
			Category: "商务楼宇",
			Distance: 150,
		},
		{
			ID:       "POI002",
			Name:     "万达广场",
			Address:  "北京市朝阳区建国路89号",
			Location: domain.Location{Latitude: lat - 0.002, Longitude: lon + 0.002},
			Category: "购物中心",
			Distance: 300,
		},
		{
			ID:       "POI003",
			Name:     "北京饭店",
			Address:  "北京市东城区东长安街33号",
			Location: domain.Location{Latitude: lat + 0.003, Longitude: lon - 0.001},
			Category: "酒店",
			Distance: 450,
		},
	}

	return pois, nil
}

// CalculateDistance 计算行驶距离和时间
func (p *AMapProvider) CalculateDistance(ctx context.Context, from, to *domain.Location) (distance float64, duration int, err error) {
	route, err := p.RoutePlanning(ctx, from, to)
	if err != nil {
		return 0, 0, err
	}

	return route.TotalDistance, route.TotalDuration, nil
}

// generateMockRoutePoints 生成模拟路径点
func generateMockRoutePoints(from, to *domain.Location, totalDistance float64) []domain.RoutePoint {
	// 生成5个路径点
	numPoints := 5
	points := make([]domain.RoutePoint, numPoints)

	latStep := (to.Latitude - from.Latitude) / float64(numPoints-1)
	lonStep := (to.Longitude - from.Longitude) / float64(numPoints-1)

	for i := 0; i < numPoints; i++ {
		lat := from.Latitude + latStep*float64(i)
		lon := from.Longitude + lonStep*float64(i)
		dist := totalDistance * float64(i) / float64(numPoints-1)
		duration := int(dist / 30 * 3.6) // 假设30km/h

		points[i] = domain.RoutePoint{
			Latitude:  lat,
			Longitude: lon,
			Distance:  dist,
			Duration:  duration,
		}
	}

	return points
}

// encodePolyline 编码路径为polyline格式（简化实现）
func encodePolyline(points []domain.RoutePoint) string {
	// 实际项目中应该使用Google Polyline Encoding Algorithm
	// 这里简化处理
	if len(points) == 0 {
		return ""
	}
	return fmt.Sprintf("%f,%f|%f,%f",
		points[0].Latitude, points[0].Longitude,
		points[len(points)-1].Latitude, points[len(points)-1].Longitude)
}

// calculateDistance 计算两点间距离（简化版）
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // 地球半径（米）
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	deltaPhi := (lat2 - lat1) * math.Pi / 180
	deltaLambda := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(deltaPhi/2)*math.Sin(deltaPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*
			math.Sin(deltaLambda/2)*math.Sin(deltaLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}
