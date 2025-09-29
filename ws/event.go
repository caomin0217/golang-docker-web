package ws

const (
	EVENT_ONLINE = "online"
)

var eventHandlers = make(map[string][]func(client *Client) error)

func RegisterEvent(event string, handler func(client *Client) error) {
	eventHandlers[event] = append(eventHandlers[event], handler)
}

func sendEvent(event string, client *Client) error {
	if handlers, ok := eventHandlers[event]; ok {
		for _, handler := range handlers {
			if err := handler(client); err != nil {
				return err
			}
		}
	}
	return nil
}
