package state

import (
	"fmt"
	"golang-monitor/docker"
	"golang-monitor/model"
	"golang-monitor/server"
	"golang-monitor/ws"
)

func Init() {
	ws.RegisterEvent(ws.EVENT_ONLINE, onEventOnline)
	initMessageHandlers()
	go periodicUpdate()
}

func onEventOnline(client *ws.Client) error {

	containers, err := docker.GetContainers()
	if err != nil {
		return fmt.Errorf("获取容器列表失败: %v", err)
	}

	hostResources, err := server.GetHostResources()
	if err != nil {
		return fmt.Errorf("获取主机资源失败: %v", err)
	}

	message := model.WebSocketMessage{
		Type:            "full_state",
		Containers:      containers,
		HostResources:   hostResources,
		ContainerCounts: docker.GetContainerCounts(),
		TodayChanges:    docker.GetTodayChanges(),
		ServerStats:     server.GetServerStats(),
	}

	return client.SendMessage(&message)
}
