package ws

import "golang-monitor/model"

var (
	messageHandlers = make(map[string]func(msg *model.WebSocketMessage, client *Client))
)

func RegisterMessage(mstype string, handler func(msg *model.WebSocketMessage, client *Client)) {
	messageHandlers[mstype] = handler
}

func handleMessage(msg *model.WebSocketMessage, client *Client) {
	if handler, ok := messageHandlers[msg.Type]; ok {
		handler(msg, client)
	}
}
