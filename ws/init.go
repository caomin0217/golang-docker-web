package ws

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func Init() {
	registerHandlers()
	go handleMessages()
	go startWebSocketPing()
}

// WebSocket心跳检测
func startWebSocketPing() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		clientsMu.Lock()
		currentClients := make([]*Client, 0, len(clients))
		for client := range clients {
			currentClients = append(currentClients, client)
		}
		clientsMu.Unlock()

		for _, client := range currentClients {
			client.mu.Lock()
			err := client.Conn.WriteMessage(websocket.PingMessage, []byte{})
			client.mu.Unlock()

			if err != nil {
				log.Printf("发送心跳包失败: %v", err)
				clientsMu.Lock()
				delete(clients, client)
				clientsMu.Unlock()
				client.Conn.Close()
			}
		}
	}
}
