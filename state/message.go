package state

import "golang-monitor/ws"

func initMessageHandlers() {
	ws.RegisterMessage("request_server_stats", onMessageServerStats)
	ws.RegisterMessage("request_server_processes", onMessageServerProcesses)
}
