package state

import (
	"golang-monitor/docker"
	"golang-monitor/server"
	"time"
)

// 定期更新容器和主机资源信息
func periodicUpdate() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		docker.UpdateContainerStats()
		docker.UpdateContainers()
		server.UpdateHostResources()
	}
}
