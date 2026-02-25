package application

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

// WSMessage WebSocket 消息结构
type WSMessage struct {
	SequenceID int64       `json:"sequence_id"` // 序列号，用于去重
	EventType  string      `json:"event_type"`  // 事件类型
	OrderID    int64       `json:"order_id"`    // 订单ID
	Data       interface{} `json:"data"`        // 数据内容
	Timestamp  time.Time   `json:"timestamp"`   // 时间戳
}

// OrderStatusMessage 订单状态变更消息
type OrderStatusMessage struct {
	OrderID    int64     `json:"order_id"`
	OldStatus  string    `json:"old_status"`
	NewStatus  string    `json:"new_status"`
	UpdatedAt  time.Time `json:"updated_at"`
	DriverID   int64     `json:"driver_id,omitempty"`
	DriverName string    `json:"driver_name,omitempty"`
	DriverLng  float64   `json:"driver_lng,omitempty"`
	DriverLat  float64   `json:"driver_lat,omitempty"`
}

// WSConnection WebSocket 连接接口
type WSConnection interface {
	Send(msg interface{}) error
	Close() error
	GetUserID() int64
}

// NotificationHub 通知中心
type NotificationHub struct {
	// 用户ID → 连接列表映射
	users map[int64][]WSConnection
	mu    sync.RWMutex

	// 离线消息缓存（Redis 实现）
	offlineMessageStore OfflineMessageStore

	// 消息序列号生成
	sequenceGenerator SequenceGenerator
}

// OfflineMessageStore 离线消息存储接口
type OfflineMessageStore interface {
	SaveOfflineMessage(ctx context.Context, userID int64, msg *WSMessage) error
	GetOfflineMessages(ctx context.Context, userID int64, lastSeqID int64) ([]*WSMessage, error)
	DeleteOfflineMessages(ctx context.Context, userID int64, seqIDs []int64) error
}

// SequenceGenerator 序列号生成器接口
type SequenceGenerator interface {
	NextSequence(ctx context.Context) (int64, error)
}

// NewNotificationHub 创建通知中心
func NewNotificationHub(offlineStore OfflineMessageStore, seqGen SequenceGenerator) *NotificationHub {
	return &NotificationHub{
		users:               make(map[int64][]WSConnection),
		offlineMessageStore: offlineStore,
		sequenceGenerator:   seqGen,
	}
}

// RegisterConnection 注册 WebSocket 连接
func (h *NotificationHub) RegisterConnection(userID int64, conn WSConnection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.users[userID] = append(h.users[userID], conn)
}

// UnregisterConnection 注销 WebSocket 连接
func (h *NotificationHub) UnregisterConnection(userID int64, conn WSConnection) {
	h.mu.Lock()
	defer h.mu.Unlock()

	conns := h.users[userID]
	for i, c := range conns {
		if c == conn {
			h.users[userID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}

	if len(h.users[userID]) == 0 {
		delete(h.users, userID)
	}
}

// BroadcastOrderStatusChange 广播订单状态变更
func (h *NotificationHub) BroadcastOrderStatusChange(ctx context.Context, statusMsg *OrderStatusMessage, recipientUserIDs ...int64) error {
	seqID, err := h.sequenceGenerator.NextSequence(ctx)
	if err != nil {
		return err
	}

	msg := &WSMessage{
		SequenceID: seqID,
		EventType:  "order_status_changed",
		OrderID:    statusMsg.OrderID,
		Data:       statusMsg,
		Timestamp:  time.Now(),
	}

	msgBytes, _ := json.Marshal(msg)

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, userID := range recipientUserIDs {
		conns := h.users[userID]
		if len(conns) == 0 {
			// 用户未在线，保存离线消息
			_ = h.offlineMessageStore.SaveOfflineMessage(ctx, userID, msg)
		} else {
			// 用户在线，直接推送至所有连接
			for _, conn := range conns {
				_ = conn.Send(msgBytes)
			}
		}
	}

	return nil
}

// GetOfflineMessages 获取离线消息
func (h *NotificationHub) GetOfflineMessages(ctx context.Context, userID int64, lastSeqID int64) ([]*WSMessage, error) {
	return h.offlineMessageStore.GetOfflineMessages(ctx, userID, lastSeqID)
}

// SendDirectMessage 直接发送消息给在线用户
func (h *NotificationHub) SendDirectMessage(ctx context.Context, userID int64, eventType string, data interface{}) error {
	seqID, err := h.sequenceGenerator.NextSequence(ctx)
	if err != nil {
		return err
	}

	msg := &WSMessage{
		SequenceID: seqID,
		EventType:  eventType,
		Data:       data,
		Timestamp:  time.Now(),
	}

	h.mu.RLock()
	conns := h.users[userID]
	h.mu.RUnlock()

	if len(conns) == 0 {
		// 用户未在线，保存离线消息
		return h.offlineMessageStore.SaveOfflineMessage(ctx, userID, msg)
	}

	msgBytes, _ := json.Marshal(msg)
	for _, conn := range conns {
		_ = conn.Send(msgBytes)
	}

	return nil
}

// GetActiveConnectionCount 获取在线用户数
func (h *NotificationHub) GetActiveConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.users)
}

// GetUserConnectionCount 获取指定用户的连接数
func (h *NotificationHub) GetUserConnectionCount(userID int64) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.users[userID])
}
