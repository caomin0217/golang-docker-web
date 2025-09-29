package ws

import (
	"encoding/json"
	"golang-monitor/model"
	"log"

	"github.com/gorilla/websocket"
)

var (
	broadcast = make(chan []byte, 100)
)

func BroadcastMessage(message *model.WebSocketMessage) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("消息序列化失败: %v", err)
		return
	}
	select {
	case broadcast <- data:
	default:
		log.Println("广播通道已满，丢弃消息")
	}
}

func sendBroadcastMessage(messageType int, message []byte) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	for client := range clients {
		client.mu.Lock()
		err := client.Conn.WriteMessage(messageType, message)
		client.mu.Unlock()
		if err != nil {
			log.Printf("发送消息失败: %v", err)
			client.Conn.Close()
			delete(clients, client)
		}
	}
}

// 处理消息广播
func handleMessages() {
	for {
		message := <-broadcast
		sendBroadcastMessage(websocket.TextMessage, message)
	}
}
