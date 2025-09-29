package docker

import (
	"context"
	"fmt"
	"golang-monitor/model"
	"golang-monitor/ws"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
)

var (
	DockerCli      *client.Client
	Ctx            = context.Background()
	StatsMutex     sync.Mutex
	ContainerStats = make(map[string]model.ContainerStats) // 存储docker stats数据

	containerCounts = model.ContainerCounts{
		Running:      0,
		Stopped:      0,
		Abnormal:     0,
		TodayChanges: 0,
	}

	todayChanges []model.ContainerStatusChange
	changeMutex  sync.Mutex
)

// Init 初始化 Docker 客户端和全局状态
func Init() {
	var err error
	DockerCli, err = client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatalf("[docker] 初始化Docker客户端失败: %v", err)
	}
	version, err := DockerCli.ServerVersion(Ctx)
	if err != nil {
		log.Fatalf("[docker] 无法连接到Docker服务器: %v", err)
	}
	log.Printf("[docker] 成功连接到Docker服务器，版本: %s", version.Version)
	// 初始化容器 stats map
	StatsMutex.Lock()
	ContainerStats = make(map[string]model.ContainerStats)
	StatsMutex.Unlock()

	go monitorContainers()
}

// 监控容器状态变化
func monitorContainers() {
	filter := filters.NewArgs()
	filter.Add("type", "container")

	options := types.EventsOptions{
		Filters: filter,
	}

	eventsChan, errChan := DockerCli.Events(Ctx, options)

	for {
		select {
		case event := <-eventsChan:
			handleContainerEvent(event)
		case err := <-errChan:
			log.Printf("容器事件错误: %v", err)
			time.Sleep(5 * time.Second)
			eventsChan, errChan = DockerCli.Events(Ctx, options)
		}
	}
}

// 处理容器事件
func handleContainerEvent(event events.Message) {
	container, err := DockerCli.ContainerInspect(Ctx, event.ID)
	if err != nil {
		log.Printf("获取容器 %s 信息失败: %v", event.ID, err)
		return
	}

	containerName := strings.TrimPrefix(container.Name, "/")
	newStatus := getStandardStatus(event.Status)
	oldStatus := getStandardStatus(container.State.Status)
	containerShortID := truncateID(event.ID)

	// 当状态发生变化时发送通知
	if oldStatus != newStatus {
		go SendNotification(
			containerName,
			containerShortID,
			getStandardStatusText(oldStatus),
			container.State.Status,
			getStandardStatusText(newStatus),
			event.Status,
		)

		now := time.Now()
		if isToday(now) {
			change := model.ContainerStatusChange{
				ContainerName: containerName,
				OldStatus:     oldStatus,
				NewStatus:     newStatus,
				Time:          now.Format("2006-01-02 15:04:05"),
				Timestamp:     now,
			}

			changeMutex.Lock()
			todayChanges = append(todayChanges, change)
			containerCounts.TodayChanges = len(todayChanges)
			changeMutex.Unlock()
		}
	}

	notification := model.Notification{
		ContainerName: containerName,
		Message:       fmt.Sprintf("容器状态变更为: %s", getStandardStatusText(newStatus)),
		Time:          time.Now().Format("2006-01-02 15:04:05"),
		Timestamp:     time.Now(),
		Read:          false,
	}

	message := model.WebSocketMessage{
		Type:         "notification",
		Notification: &notification,
	}

	ws.BroadcastMessage(&message)
	UpdateContainers()
}

// 更新并广播容器信息
func UpdateContainers() {
	containers, err := GetContainers()
	if err != nil {
		log.Printf("获取容器列表失败: %v", err)
		return
	}

	changeMutex.Lock()
	defer changeMutex.Unlock()

	message := model.WebSocketMessage{
		Type:            "status_update",
		Containers:      containers,
		ContainerCounts: containerCounts,
		TodayChanges:    todayChanges,
	}

	ws.BroadcastMessage(&message)
}
