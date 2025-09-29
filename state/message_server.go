package state

import (
	"golang-monitor/model"
	"golang-monitor/server"
	"golang-monitor/ws"
)

func onMessageServerStats(msg *model.WebSocketMessage, client *ws.Client) {
	if msg.Environment != "" {
		pushEnvironmentServerStats(msg.Environment, client)
	} else {
		pushAllServerStats(client)
	}
}

// 向特定客户端推送环境服务器统计
func pushEnvironmentServerStats(environment string, client *ws.Client) {
	servers := server.GetServerStatsByEnv(environment)
	message := model.WebSocketMessage{
		Type:        "server_stats",
		ServerStats: servers,
		Environment: environment,
	}

	client.SendMessage(&message)
}

// 向特定客户端推送所有服务器统计
func pushAllServerStats(client *ws.Client) {
	message := model.WebSocketMessage{
		Type:        "server_stats",
		ServerStats: server.GetServerStats(),
	}
	client.SendMessage(&message)
}

func onMessageServerProcesses(msg *model.WebSocketMessage, client *ws.Client) {
	if msg.ServerName != "" {
		pushServerProcesses(msg.ServerName, client)
	}
}

// 向特定客户端推送服务器进程信息
func pushServerProcesses(serverName string, client *ws.Client) {
	stats := server.GetServerStatsByName(serverName)
	if stats == nil {
		return
	}
	message := model.WebSocketMessage{
		Type:       "server_processes",
		ServerName: serverName,
		ServerProcesses: map[string][]model.ProcessInfo{
			serverName: stats.Processes,
		},
	}
	client.SendMessage(&message)
}
