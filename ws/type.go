package ws

import (
	"sync"

	"github.com/gorilla/websocket"
)

// 客户端结构体
type Client struct {
	Conn *websocket.Conn
	mu   sync.Mutex
}
