package application

import (
	"time"

	"6/work/exam/internal/basic/infrastructure/websocket"
)

// WSNotificationService WebSocket 通知服务
type WSNotificationService struct {
	hub *websocket.Hub
}

// NewWSNotificationService 创建 WebSocket 通知服务
func NewWSNotificationService(hub *websocket.Hub) *WSNotificationService {
	return &WSNotificationService{
		hub: hub,
	}
}

// NotifyOrderCreated 通知订单已创建
func (s *WSNotificationService) NotifyOrderCreated(userID int64, orderID int64, orderNo string) {
	s.hub.SendToUser(userID, "order_created", map[string]interface{}{
		"order_id": orderID,
		"order_no": orderNo,
		"message":  "订单已创建，正在为您寻找司机",
	})
}

// NotifyDriverFound 通知已找到司机
func (s *WSNotificationService) NotifyDriverFound(passengerID, driverID int64, driverName, plateNumber string) {
	// 通知乘客
	s.hub.SendToUser(passengerID, "driver_found", map[string]interface{}{
		"driver_id":    driverID,
		"driver_name":  driverName,
		"plate_number": plateNumber,
		"message":      "已为您找到司机",
	})

	// 通知司机
	s.hub.SendToUser(driverID, "new_order", map[string]interface{}{
		"passenger_id": passengerID,
		"message":      "您有新的订单",
	})
}

// NotifyOrderAccepted 通知订单已被接单
func (s *WSNotificationService) NotifyOrderAccepted(passengerID, driverID int64, driverInfo map[string]interface{}) {
	// 通知乘客
	s.hub.SendToUser(passengerID, "order_accepted", map[string]interface{}{
		"driver_id":   driverID,
		"driver_info": driverInfo,
		"message":     "司机已接单，正在前往接您",
	})

	// 通知司机
	s.hub.SendToUser(driverID, "order_accepted_confirm", map[string]interface{}{
		"message": "您已成功接单",
	})
}

// NotifyDriverArriving 通知司机即将到达
func (s *WSNotificationService) NotifyDriverArriving(passengerID, driverID int64, etaMinutes int) {
	// 通知乘客
	s.hub.SendToUser(passengerID, "driver_arriving", map[string]interface{}{
		"driver_id":   driverID,
		"eta_minutes": etaMinutes,
		"message":     "司机即将到达",
	})
}

// NotifyDriverArrived 通知司机已到达
func (s *WSNotificationService) NotifyDriverArrived(passengerID, driverID int64) {
	// 通知乘客
	s.hub.SendToUser(passengerID, "driver_arrived", map[string]interface{}{
		"driver_id": driverID,
		"message":   "司机已到达上车地点",
	})

	// 通知司机
	s.hub.SendToUser(driverID, "arrived_confirm", map[string]interface{}{
		"message": "您已到达，等待乘客上车",
	})
}

// NotifyTripStarted 通知行程开始
func (s *WSNotificationService) NotifyTripStarted(passengerID, driverID int64) {
	data := map[string]interface{}{
		"message": "行程已开始",
		"status":  "on_trip",
	}

	s.hub.SendToUser(passengerID, "trip_started", data)
	s.hub.SendToUser(driverID, "trip_started", data)
}

// NotifyTripCompleted 通知行程完成
func (s *WSNotificationService) NotifyTripCompleted(passengerID, driverID, orderID int64, fare int64) {
	data := map[string]interface{}{
		"order_id":   orderID,
		"fare_cents": fare,
		"message":    "行程已完成",
		"status":     "completed",
	}

	s.hub.SendToUser(passengerID, "trip_completed", data)
	s.hub.SendToUser(driverID, "trip_completed", data)
}

// NotifyOrderCancelled 通知订单已取消
func (s *WSNotificationService) NotifyOrderCancelled(userIDs []int64, orderID int64, reason string) {
	for _, userID := range userIDs {
		s.hub.SendToUser(userID, "order_cancelled", map[string]interface{}{
			"order_id": orderID,
			"reason":   reason,
			"message":  "订单已取消",
		})
	}
}

// NotifyLocationUpdate 广播司机位置更新
func (s *WSNotificationService) NotifyLocationUpdate(passengerID, driverID int64, lat, lng float64) {
	s.hub.SendToUser(passengerID, "driver_location_update", map[string]interface{}{
		"driver_id": driverID,
		"latitude":  lat,
		"longitude": lng,
		"timestamp": time.Now().Unix(),
	})
}

// IsUserOnline 检查用户是否在线
func (s *WSNotificationService) IsUserOnline(userID int64) bool {
	return s.hub.IsUserOnline(userID)
}

// GetOnlineCount 获取在线用户数量
func (s *WSNotificationService) GetOnlineCount() int {
	return s.hub.GetOnlineUserCount()
}
