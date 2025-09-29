package model

// 通用结构体定义，自动迁移自 docker_monitor.go.bk

import (
	"time"
)

// 容器统计信息结构体 - 新增CPU限制字段
type ContainerStats struct {
	CPUPercent float64
	CPULimit   float64 // CPU限制(核心数)
	MemUsage   string
	MemLimit   string
	MemPercent float64
	Timestamp  time.Time
	Name       string // 容器名称，用于备选匹配
}

// 容器资源统计结构体 - 新增CPU限制相关字段
type ContainerResourceStats struct {
	CPUUsage    int     `json:"cpuUsage"`
	CPULimit    float64 `json:"cpuLimit"`    // CPU限制(核心数)
	CPUUsedPerc float64 `json:"cpuUsedPerc"` // CPU使用率百分比(相对于限制)
	MemoryUsage int     `json:"memoryUsage"`
	MemoryUsed  string  `json:"memoryUsed"`
	MemoryLimit string  `json:"memoryLimit"`
}

type MemoryStats struct {
	Usage     int    `json:"usage"`
	Total     string `json:"total"`
	Used      string `json:"used"`
	Available string `json:"available"`
	Free      string `json:"free"`
}

type CPUStats struct {
	Usage int `json:"usage"`
}

type HostResources struct {
	CPU    CPUStats    `json:"cpu"`
	Memory MemoryStats `json:"memory"`
}

type ContainerInfo struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Status         string                 `json:"status"`
	StandardStatus string                 `json:"standardStatus"`
	LastChange     string                 `json:"lastChange"`
	Resources      ContainerResourceStats `json:"resources"`
	Details        ContainerDetails       `json:"details"`
}

type ContainerDetails struct {
	Image        string `json:"image"`
	Created      string `json:"created"`
	RestartCount int    `json:"restartCount"`
	Ports        string `json:"ports"`
	IPAddress    string `json:"ipAddress"`
}

type Notification struct {
	ContainerName string    `json:"containerName"`
	Message       string    `json:"message"`
	Time          string    `json:"time"`
	Timestamp     time.Time `json:"timestamp"`
	Read          bool      `json:"read"`
}

type WebSocketMessage struct {
	Type             string                   `json:"type"`
	Containers       []ContainerInfo          `json:"containers,omitempty"`
	HostResources    HostResources            `json:"hostResources,omitempty"`
	Notification     *Notification            `json:"notification,omitempty"`
	ContainerCounts  ContainerCounts          `json:"containerCounts,omitempty"`
	TodayChanges     []ContainerStatusChange  `json:"todayChanges,omitempty"`
	ServerStats      []ServerStats            `json:"serverStats,omitempty"`
	EnvironmentStats map[string][]ServerStats `json:"environmentStats,omitempty"`
	ServerProcesses  map[string][]ProcessInfo `json:"serverProcesses,omitempty"`
	Environment      string                   `json:"environment,omitempty"`
	ServerName       string                   `json:"serverName,omitempty"`
}

type ContainerCounts struct {
	Running      int `json:"running"`
	Stopped      int `json:"stopped"`
	Abnormal     int `json:"abnormal"`
	TodayChanges int `json:"todayChanges"`
}

type ContainerStatusChange struct {
	ContainerName string    `json:"containerName"`
	OldStatus     string    `json:"oldStatus"`
	NewStatus     string    `json:"newStatus"`
	Time          string    `json:"time"`
	Timestamp     time.Time `json:"timestamp"`
}

type FeishuMessage struct {
	MsgType string `json:"msg_type"`
	Content struct {
		Text string `json:"text"`
	} `json:"content"`
}

type ServerConfig struct {
	Dev map[string]Server `json:"dev"`
	Pre map[string]Server `json:"pre"`
	Pro map[string]Server `json:"pro"`
}

type Server struct {
	IP      string `json:"ip"`
	User    string `json:"user"`
	KeyPath string `json:"keyPath"`
}

type ServerStats struct {
	Name        string        `json:"name"`
	Environment string        `json:"environment"`
	IP          string        `json:"ip"`
	CPUUsage    float64       `json:"cpuUsage"`
	MemoryUsage float64       `json:"memoryUsage"`
	DiskUsage   float64       `json:"diskUsage"`
	LoadAverage [3]float64    `json:"loadAverage"`
	Uptime      string        `json:"uptime"`
	LastChecked time.Time     `json:"lastChecked"`
	Status      string        `json:"status"`
	Processes   []ProcessInfo `json:"processes"`
}

type ProcessInfo struct {
	PID         int     `json:"pid"`
	Name        string  `json:"name"`
	CPUUsage    float64 `json:"cpuUsage"`
	MemoryUsage float64 `json:"memoryUsage"`
	Command     string  `json:"command"`
	User        string  `json:"user"`
}
