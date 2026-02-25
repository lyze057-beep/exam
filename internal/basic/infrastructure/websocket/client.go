package websocket

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// 写入超时时间
	writeWait = 10 * time.Second

	// 读取超时时间
	pongWait = 60 * time.Second

	// Ping 发送间隔
	pingPeriod = (pongWait * 9) / 10

	// 发送缓冲区大小
	maxMessageSize = 512
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// 允许所有来源，生产环境应该限制
		return true
	},
}

// readPump 从 WebSocket 连接读取消息
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		message = bytes.TrimSpace(bytes.Replace(message, newline, space, -1))
		c.handleMessage(message)
	}
}

// writePump 向 WebSocket 连接写入消息
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub 关闭了通道
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// 添加队列中的其他消息
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write(newline)
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage 处理收到的消息
func (c *Client) handleMessage(message []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("Failed to unmarshal message: %v", err)
		return
	}

	msgType, ok := msg["type"].(string)
	if !ok {
		return
	}

	switch msgType {
	case "location_update":
		// 处理位置更新
		c.handleLocationUpdate(msg)
	case "ping":
		// 处理心跳
		c.sendPong()
	default:
		log.Printf("Unknown message type: %s", msgType)
	}
}

// handleLocationUpdate 处理位置更新
func (c *Client) handleLocationUpdate(msg map[string]interface{}) {
	// 只有司机可以更新位置
	if c.userType != "driver" {
		return
	}

	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	lat, latOk := data["latitude"].(float64)
	lng, lngOk := data["longitude"].(float64)

	if !latOk || !lngOk {
		return
	}

	// TODO: 调用司机服务更新位置
	log.Printf("Driver %d location update: lat=%f, lng=%f", c.userID, lat, lng)

	// 广播位置更新给相关乘客
	c.hub.SendToUser(c.userID, "driver_location", map[string]interface{}{
		"driver_id": c.userID,
		"latitude":  lat,
		"longitude": lng,
		"timestamp": time.Now().Unix(),
	})
}

// sendPong 发送心跳响应
func (c *Client) sendPong() {
	response := map[string]interface{}{
		"type":      "pong",
		"timestamp": time.Now().Unix(),
	}
	data, _ := json.Marshal(response)
	c.send <- data
}

// ServeWs 处理 WebSocket 请求
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request, userID int64, userType string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		userID:   userID,
		userType: userType,
	}
	client.hub.register <- client

	// 启动 goroutine 处理读写
	go client.writePump()
	go client.readPump()
}