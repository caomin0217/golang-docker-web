package docker

import (
	"bufio"
	"bytes"
	"fmt"
	"golang-monitor/model"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
)

// 全局变量应在 model/types.go 或 docker/monitor.go 定义，这里不重复声明

// UpdateContainerStats 解析 docker stats 输出并更新全局容器统计
func UpdateContainerStats() {
	cmd := exec.Command("docker", "stats", "--all", "--no-stream", "--format",
		"{{.ID}}|{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}")

	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[docker] 执行docker stats命令失败: %v, 输出: %s", err, string(output))
		return
	}

	scanner := bufio.NewScanner(bytes.NewReader(output))
	tempStats := make(map[string]model.ContainerStats)
	containerCount := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) != 5 {
			log.Printf("[docker] stats输出格式不符: %s", line)
			continue
		}
		containerID := parts[0]
		containerName := parts[1]
		cpuPercentStr := parts[2]
		memUsageStr := parts[3]
		memPercentStr := parts[4]

		cpuPercent, err := parsePercentage(cpuPercentStr)
		if err != nil {
			log.Printf("[docker] 解析CPU百分比失败 '%s': %v", cpuPercentStr, err)
			continue
		}

		cpuLimit, err := getContainerCPULimit(containerID)
		if err != nil {
			log.Printf("[docker] 获取容器 %s CPU限制失败: %v", containerID[:12], err)
			cpuLimit = 0
		}

		memParts := strings.Split(memUsageStr, "/")
		if len(memParts) != 2 {
			log.Printf("[docker] 解析内存使用失败 '%s'", memUsageStr)
			continue
		}
		memUsage := strings.TrimSpace(memParts[0])
		memLimit := strings.TrimSpace(memParts[1])

		memPercent, err := parsePercentage(memPercentStr)
		if err != nil {
			log.Printf("[docker] 解析内存百分比失败 '%s': %v", memPercentStr, err)
			continue
		}

		tempStats[containerID] = model.ContainerStats{
			CPUPercent: cpuPercent,
			CPULimit:   cpuLimit,
			MemUsage:   memUsage,
			MemLimit:   memLimit,
			MemPercent: memPercent,
			Timestamp:  time.Now(),
			Name:       containerName,
		}
		containerCount++
	}
	if err := scanner.Err(); err != nil {
		log.Printf("[docker] 解析docker stats输出失败: %v", err)
		return
	}
	StatsMutex.Lock()
	ContainerStats = tempStats
	StatsMutex.Unlock()
	log.Printf("[docker] 成功解析 %d 个容器的统计数据", containerCount)
}

// parsePercentage 解析百分比字符串
func parsePercentage(percentStr string) (float64, error) {
	cleanStr := strings.TrimSpace(strings.TrimSuffix(percentStr, "%"))
	if cleanStr == "" {
		return 0, nil
	}
	return strconv.ParseFloat(cleanStr, 64)
}

// getContainerCPULimit 获取容器CPU限制 (需由外部注入DockerCli)
func getContainerCPULimit(containerID string) (float64, error) {
	if DockerCli == nil {
		return 0, nil
	}
	inspect, err := DockerCli.ContainerInspect(Ctx, containerID)
	if err != nil {
		return 0, err
	}
	if inspect.HostConfig.NanoCPUs > 0 {
		return float64(inspect.HostConfig.NanoCPUs) / 1e9, nil
	}
	if inspect.HostConfig.CPUPeriod > 0 && inspect.HostConfig.CPUQuota > 0 {
		return float64(inspect.HostConfig.CPUQuota) / float64(inspect.HostConfig.CPUPeriod), nil
	}
	return 0, nil
}

// 获取容器列表并关联统计数据和CPU限制
func GetContainers() ([]model.ContainerInfo, error) {
	listOptions := types.ContainerListOptions{
		All: true,
	}

	containers, err := DockerCli.ContainerList(Ctx, listOptions)
	if err != nil {
		return nil, err
	}

	var result []model.ContainerInfo
	runningCount := 0
	stoppedCount := 0
	abnormalCount := 0

	// 先获取所有统计数据的ID和名称，便于匹配
	StatsMutex.Lock()
	statsIDs := make([]string, 0, len(ContainerStats))
	statsNames := make(map[string]string) // 名称到ID的映射
	for id, stats := range ContainerStats {
		statsIDs = append(statsIDs, id)
		// 容器名称可能包含"/"前缀，统一处理
		cleanName := strings.TrimPrefix(stats.Name, "/")
		statsNames[cleanName] = id
	}
	StatsMutex.Unlock()

	for _, c := range containers {
		inspect, err := DockerCli.ContainerInspect(Ctx, c.ID)
		if err != nil {
			log.Printf("获取容器 %s 详情失败: %v", c.ID, err)
			continue
		}

		standardStatus := getStandardStatus(inspect.State.Status)

		switch standardStatus {
		case "running":
			runningCount++
		case "exited", "dead":
			stoppedCount++
		default:
			abnormalCount++
		}

		resources := model.ContainerResourceStats{
			CPUUsage:    0,
			CPULimit:    0,
			CPUUsedPerc: 0,
			MemoryUsage: 0,
		}

		// 获取容器CPU限制
		cpuLimit, err := getContainerCPULimit(c.ID)
		if err != nil {
			log.Printf("获取容器 %s CPU限制失败: %v", c.ID[:12], err)
		} else if cpuLimit > 0 {
			resources.CPULimit = cpuLimit
		}

		// 容器信息中的名称（去除前缀）
		containerName := strings.TrimPrefix(c.Names[0], "/")
		containerShortID := truncateID(c.ID)
		matchedID := ""

		StatsMutex.Lock()
		// 1. 尝试短ID匹配（容器列表是短ID，统计数据是长ID）
		for id := range ContainerStats {
			if strings.HasPrefix(id, containerShortID) {
				matchedID = id
				break
			}
		}

		// 2. 如果ID匹配失败，尝试用名称匹配
		if matchedID == "" {
			if id, exists := statsNames[containerName]; exists {
				matchedID = id
				log.Printf("容器 %s 名称匹配成功: %s", containerShortID, containerName)
			}
		}

		// 3. 如果找到匹配项，提取统计数据
		if matchedID != "" {
			stats := ContainerStats[matchedID]
			resources.CPUUsage = int(stats.CPUPercent + 0.5)
			resources.MemoryUsage = int(stats.MemPercent + 0.5)
			resources.MemoryUsed = stats.MemUsage
			resources.MemoryLimit = stats.MemLimit

			// 计算相对于CPU限制的使用率百分比
			if cpuLimit > 0 {
				resources.CPUUsedPerc = stats.CPUPercent / (cpuLimit * 100) * 100
			}
		} else {
			// 详细的匹配失败日志
			log.Printf("容器匹配失败 - ID: %s, 名称: %s, 可用统计ID: %v",
				containerShortID, containerName, statsIDs)
		}
		StatsMutex.Unlock()

		var ports []string
		for _, p := range c.Ports {
			if p.PublicPort > 0 {
				ports = append(ports, fmt.Sprintf("%d->%d/%s", p.PublicPort, p.PrivatePort, p.Type))
			} else {
				ports = append(ports, fmt.Sprintf("%d/%s", p.PrivatePort, p.Type))
			}
		}

		restartCount := 0
		if inspect.HostConfig != nil {
			restartCount = inspect.HostConfig.RestartPolicy.MaximumRetryCount
		}

		details := model.ContainerDetails{
			Image:        c.Image,
			Created:      time.Unix(c.Created, 0).Format(time.RFC3339),
			RestartCount: restartCount,
			Ports:        strings.Join(ports, ", "),
		}

		if inspect.NetworkSettings != nil && inspect.NetworkSettings.IPAddress != "" {
			details.IPAddress = inspect.NetworkSettings.IPAddress
		}

		lastChange := getLastChangeTime(inspect)

		containerInfo := model.ContainerInfo{
			ID:             containerShortID,
			Name:           containerName,
			Status:         c.Status,
			StandardStatus: standardStatus,
			LastChange:     lastChange,
			Resources:      resources,
			Details:        details,
		}

		result = append(result, containerInfo)
	}

	containerCounts.Running = runningCount
	containerCounts.Stopped = stoppedCount
	containerCounts.Abnormal = abnormalCount

	return result, nil
}

// 获取容器最后变更时间
func getLastChangeTime(inspect types.ContainerJSON) string {
	createdAt, err := time.Parse(time.RFC3339Nano, inspect.Created)
	if err != nil {
		createdAt = time.Now()
	}

	startedAt, err1 := time.Parse(time.RFC3339Nano, inspect.State.StartedAt)
	finishedAt, err2 := time.Parse(time.RFC3339Nano, inspect.State.FinishedAt)

	lastChange := createdAt

	if err1 == nil && !startedAt.IsZero() && startedAt.After(lastChange) {
		lastChange = startedAt
	}

	if err2 == nil && !finishedAt.IsZero() && finishedAt.After(lastChange) {
		lastChange = finishedAt
	}

	return lastChange.Format("2006-01-02 15:04:05")
}

// 缩短容器ID显示（取前12位）
func truncateID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

// 标准化容器状态
func getStandardStatus(status string) string {
	status = strings.ToLower(status)
	switch {
	case strings.Contains(status, "running"):
		return "running"
	case strings.Contains(status, "exited"):
		return "exited"
	case strings.Contains(status, "dead"):
		return "dead"
	case strings.Contains(status, "restarting"):
		return "restarting"
	case strings.Contains(status, "paused"):
		return "paused"
	case strings.Contains(status, "created"):
		return "created"
	case strings.Contains(status, "removing"):
		return "removing"
	default:
		return "unknown"
	}
}

// 获取标准状态文本 - 更新为新的中文描述映射
func getStandardStatusText(status string) string {
	switch status {
	case "created":
		return "已创建（未启动）"
	case "running":
		return "运行中"
	case "restarting":
		return "重启中"
	case "exited":
		return "已停止"
	case "paused":
		return "已暂停"
	case "dead":
		return "状态异常"
	case "removing":
		return "正在删除"
	default:
		return "未知状态"
	}
}

// 判断时间是否是今天
func isToday(t time.Time) bool {
	now := time.Now()
	return t.Year() == now.Year() && t.Month() == now.Month() && t.Day() == now.Day()
}

func GetContainerCounts() model.ContainerCounts {
	return containerCounts
}

func GetTodayChanges() []model.ContainerStatusChange {
	return todayChanges
}
