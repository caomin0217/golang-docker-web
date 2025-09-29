package server

import (
	"golang-monitor/config"
	"golang-monitor/model"
	"golang-monitor/ws"
	"log"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

var (
	ServerStats      map[string]model.ServerStats
	ServerStatsMutex sync.Mutex
	SSHClients       map[string]*ssh.Client
	SSHMutex         sync.Mutex
)

// Init 初始化服务器监控（加载配置、初始化状态、连接池）
func Init() {
	ServerStats = make(map[string]model.ServerStats)
	SSHClients = make(map[string]*ssh.Client)

	// 加载配置后初始化所有服务器的状态（不主动连接，连接由 ssh.go 管理）
	for env, group := range map[string]map[string]model.Server{
		"dev": config.ServerConfig.Dev,
		"pre": config.ServerConfig.Pre,
		"pro": config.ServerConfig.Pro,
	} {
		for name, s := range group {
			ServerStats[name] = model.ServerStats{
				Name:        name,
				Environment: env,
				IP:          s.IP,
				Status:      "init",
			}
		}
	}
	log.Printf("[server] 服务器监控初始化完成, 总数: %d", len(ServerStats))
	go monitorServers()
}

// 更新并广播主机资源信息
func UpdateHostResources() {
	resources, err := GetHostResources()
	if err != nil {
		log.Printf("获取主机资源失败: %v", err)
		return
	}

	message := model.WebSocketMessage{
		Type:          "host_resources",
		HostResources: resources,
	}

	ws.BroadcastMessage(&message)
}

// 监控所有服务器
func monitorServers() {
	// 初始收集一次所有服务器的信息
	for name := range ServerStats {
		go collectServerStats(name)
	}

	// 定时更新服务器信息（每30秒）
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// 环境统计信息推送定时器（每10秒）
	envTicker := time.NewTicker(10 * time.Second)
	defer envTicker.Stop()

	for {
		select {
		case <-ticker.C:
			// 逐个更新服务器信息，避免同时连接造成负担
			for name := range ServerStats {
				go collectServerStats(name)
				time.Sleep(1 * time.Second) // 错开时间
			}
		case <-envTicker.C:
			// 推送各环境的统计信息
			pushEnvironmentStats()
		}
	}
}

// 收集服务器统计信息
func collectServerStats(serverName string) {
	stats, exists := ServerStats[serverName]
	if !exists {
		return
	}

	// 更新服务器状态为检查中
	ServerStatsMutex.Lock()
	stats.Status = "checking"
	ServerStats[serverName] = stats
	ServerStatsMutex.Unlock()

	// 收集各项指标
	cpuUsage, cpuErr := getServerCPUUsage(serverName)
	memUsage, memErr := getServerMemoryUsage(serverName)
	diskUsage, diskErr := getServerDiskUsage(serverName)
	loadAvg, loadErr := getServerLoadAverage(serverName)
	uptime, uptimeErr := getServerUptime(serverName)
	processes, procErr := getServerGolangProcesses(serverName)

	// 更新统计信息
	ServerStatsMutex.Lock()
	defer ServerStatsMutex.Unlock()

	stats = ServerStats[serverName]
	stats.LastChecked = time.Now()

	if cpuErr == nil {
		stats.CPUUsage = cpuUsage
	}
	if memErr == nil {
		stats.MemoryUsage = memUsage
	}
	if diskErr == nil {
		stats.DiskUsage = diskUsage
	}
	if loadErr == nil {
		stats.LoadAverage = loadAvg
	}
	if uptimeErr == nil {
		stats.Uptime = uptime
	}
	if procErr == nil {
		stats.Processes = processes
	}

	// 确定服务器状态
	if cpuErr != nil || memErr != nil {
		stats.Status = "error"
	} else {
		stats.Status = "healthy"
	}

	ServerStats[serverName] = stats
}

// 推送环境统计信息
func pushEnvironmentStats() {
	ServerStatsMutex.Lock()
	defer ServerStatsMutex.Unlock()

	// 按环境分组
	envStats := make(map[string][]model.ServerStats)

	for _, stats := range ServerStats {
		env := stats.Environment
		if _, exists := envStats[env]; !exists {
			envStats[env] = []model.ServerStats{}
		}
		envStats[env] = append(envStats[env], stats)
	}

	// 发送到所有客户端
	message := model.WebSocketMessage{
		Type:             "environment_stats",
		EnvironmentStats: envStats,
	}

	ws.BroadcastMessage(&message)
}
