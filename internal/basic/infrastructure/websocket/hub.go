package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Hub WebSocket 管理中心
type Hub struct {
	// 注册的客户连接
	clients map[*Client]bool

	// 用户ID到客户端的映射（一个用户可能有多个连接）
	userClients map[int64]map[*Client]bool

	// 广播消息通道
	broadcast chan *Message

	// 注册请求通道
	register chan *Client

	// 注销请求通道
	unregister chan *Client

	mu sync.RWMutex
}

// Client WebSocket 客户端
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	userID   int64
	userType string // passenger 或 driver
}

// Message WebSocket 消息
type Message struct {
	Type      string      `json:"type"`      // 消息类型
	UserID    int64       `json:"user_id"`   // 目标用户ID
	Data      interface{} `json:"data"`      // 消息数据
	Timestamp int64       `json:"timestamp"` // 时间戳
}

// NewHub 创建 WebSocket Hub
func NewHub() *Hub {
	return &Hub{
		broadcast:   make(chan *Message),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		clients:     make(map[*Client]bool),
		userClients: make(map[int64]map[*Client]bool),
	}
}

// Run 启动 Hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			if h.userClients[client.userID] == nil {
				h.userClients[client.userID] = make(map[*Client]bool)
			}
			h.userClients[client.userID][client] = true
			h.mu.Unlock()
			log.Printf("Client registered: userID=%d, type=%s", client.userID, client.userType)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.userClients[client.userID], client)
				if len(h.userClients[client.userID]) == 0 {
					delete(h.userClients, client.userID)
				}
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("Client unregistered: userID=%d", client.userID)

		case message := <-h.broadcast:
			h.sendToUser(message.UserID, message)
		}
	}
}

// sendToUser 发送消息给指定用户
func (h *Hub) sendToUser(userID int64, message *Message) {
	h.mu.RLock()
	clients, ok := h.userClients[userID]
	h.mu.RUnlock()

	if !ok {
		return
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	for client := range clients {
		select {
		case client.send <- data:
		default:
			// 客户端发送缓冲区满，关闭连接
			close(client.send)
			h.unregister <- client
		}
	}
}

// SendToUser 公开方法：发送消息给指定用户
func (h *Hub) SendToUser(userID int64, msgType string, data interface{}) {
	message := &Message{
		Type:      msgType,
		UserID:    userID,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	h.broadcast <- message
}

// SendToUsers 发送消息给多个用户
func (h *Hub) SendToUsers(userIDs []int64, msgType string, data interface{}) {
	for _, userID := range userIDs {
		h.SendToUser(userID, msgType, data)
	}
}

// BroadcastToAll 广播消息给所有连接
func (h *Hub) BroadcastToAll(msgType string, data interface{}) {
	h.mu.RLock()
	clients := make(map[*Client]bool)
	for client := range h.clients {
		clients[client] = true
	}
	h.mu.RUnlock()

	message := &Message{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}

	msgData, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	for client := range clients {
		select {
		case client.send <- msgData:
		default:
			close(client.send)
			h.unregister <- client
		}
	}
}

// GetOnlineUserCount 获取在线用户数量
func (h *Hub) GetOnlineUserCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.userClients)
}

// IsUserOnline 检查用户是否在线
func (h *Hub) IsUserOnline(userID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	clients, ok := h.userClients[userID]
	return ok && len(clients) > 0
}
