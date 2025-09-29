package ws

import (
	"encoding/json"
	"golang-monitor/model"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	upgrader  = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	clients   = make(map[*Client]bool)
	clientsMu sync.Mutex
)

// registerHandlers 注册 /ws 路由
func registerHandlers() {
	http.HandleFunc("/ws", wsHandler)
}

// wsHandler 处理 WebSocket 连接
func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}
	defer conn.Close()

	client := &Client{Conn: conn}

	clientsMu.Lock()
	clients[client] = true
	log.Printf("新客户端连接，当前连接数: %d", len(clients))
	clientsMu.Unlock()

	if err := sendEvent(EVENT_ONLINE, client); err != nil {
		log.Printf("发送初始状态失败: %v", err)
		clientsMu.Lock()
		delete(clients, client)
		clientsMu.Unlock()
		return
	}

	// 处理客户端消息
	for {
		_, msg, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("读取WebSocket消息错误: %v", err)
			} else {
				log.Printf("客户端正常断开连接: %v", err)
			}
			break
		}

		// 解析客户端请求
		var clientMsg model.WebSocketMessage
		if err := json.Unmarshal(msg, &clientMsg); err == nil {
			handleMessage(&clientMsg, client)
		} else {
			log.Printf("解析客户端消息失败: %v", err)
		}
	}

	clientsMu.Lock()
	delete(clients, client)
	log.Printf("客户端断开连接，当前连接数: %d", len(clients))
	clientsMu.Unlock()
}

func (c *Client) SendMessage(msg *model.WebSocketMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return c.WriteMessage(websocket.TextMessage, data)
}

// 带锁的消息发送方法
func (c *Client) WriteMessage(messageType int, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Conn.WriteMessage(messageType, data)
}
