package server

import (
	"bufio"
	"fmt"
	"golang-monitor/model"
	"log"
	"os/exec"
	"strconv"
	"strings"
)

func GetServerStats() []model.ServerStats {
	ServerStatsMutex.Lock()
	defer ServerStatsMutex.Unlock()

	stats := make([]model.ServerStats, 0, len(ServerStats))
	for _, s := range ServerStats {
		stats = append(stats, s)
	}
	return stats
}
func GetServerStatsByEnv(env string) []model.ServerStats {
	ServerStatsMutex.Lock()
	defer ServerStatsMutex.Unlock()

	stats := make([]model.ServerStats, 0)
	for _, s := range ServerStats {
		if s.Environment == env {
			stats = append(stats, s)
		}
	}
	return stats
}

// 获取主机资源使用情况
func GetHostResources() (model.HostResources, error) {
	var resources model.HostResources

	cpuUsage, err := getHostCPUUsage()
	if err != nil {
		log.Printf("获取CPU使用率失败: %v", err)
	} else {
		resources.CPU = model.CPUStats{Usage: cpuUsage}
	}

	memoryStats, err := getHostMemoryUsage()
	if err != nil {
		log.Printf("获取内存使用率失败: %v", err)
	} else {
		resources.Memory = memoryStats
	}

	return resources, nil
}

// 获取主机CPU使用率
func getHostCPUUsage() (int, error) {
	output, err := exec.Command("mpstat").Output()
	if err != nil {
		return 0, fmt.Errorf("执行mpstat命令失败: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	var idle float64
	found := false

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "all") {
			parts := strings.Fields(trimmedLine)
			if len(parts) >= 11 {
				idle, err = strconv.ParseFloat(parts[10], 64)
				if err != nil {
					return 0, fmt.Errorf("解析CPU使用率失败: %v", err)
				}
				found = true
				break
			}
		}
	}

	if !found {
		titleFound := false
		for _, line := range lines {
			trimmedLine := strings.TrimSpace(line)
			if strings.Contains(trimmedLine, "%idle") {
				titleFound = true
				continue
			}

			if titleFound && trimmedLine != "" {
				parts := strings.Fields(trimmedLine)
				if len(parts) >= 1 {
					idle, err = strconv.ParseFloat(parts[len(parts)-1], 64)
					if err == nil {
						found = true
						break
					}

					if len(parts) >= 2 {
						idle, err = strconv.ParseFloat(parts[len(parts)-2], 64)
						if err == nil {
							found = true
							break
						}
					}
				}
			}
		}
	}

	if !found {
		return 0, fmt.Errorf("未找到CPU使用率数据")
	}

	usage := int(100 - idle)
	return usage, nil
}

// 获取主机内存使用率
func getHostMemoryUsage() (model.MemoryStats, error) {
	var stats model.MemoryStats

	output, err := exec.Command("free", "-h").Output()
	if err != nil {
		return stats, fmt.Errorf("执行free命令失败: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) < 2 {
		return stats, fmt.Errorf("解析free命令输出失败")
	}

	memLine := lines[1]
	parts := strings.Fields(memLine)
	if len(parts) < 7 {
		return stats, fmt.Errorf("解析内存信息失败，格式不符合预期")
	}

	stats.Total = parts[1]
	stats.Used = parts[2]
	stats.Free = parts[3]
	stats.Available = parts[6]

	totalNum, _, err1 := parseHostMemorySize(parts[1])
	usedNum, _, err2 := parseHostMemorySize(parts[2])

	if err1 == nil && err2 == nil && totalNum > 0 {
		stats.Usage = (usedNum * 100) / totalNum
	}

	return stats, nil
}

// 解析主机内存大小
func parseHostMemorySize(sizeStr string) (int, string, error) {
	if sizeStr == "0B" {
		return 0, "B", nil
	}

	numStr := ""
	unit := ""
	for _, c := range sizeStr {
		if (c >= '0' && c <= '9') || c == '.' {
			numStr += string(c)
		} else {
			unit += string(c)
		}
	}

	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, "", err
	}

	switch unit {
	case "B":
		return int(num / 1024 / 1024), unit, nil
	case "Ki", "K":
		return int(num / 1024), unit, nil
	case "Mi", "M":
		return int(num), unit, nil
	case "Gi", "G":
		return int(num * 1024), unit, nil
	case "Ti", "T":
		return int(num * 1024 * 1024), unit, nil
	default:
		return 0, "", fmt.Errorf("未知单位: %s", unit)
	}
}

// 获取服务器CPU使用率
func getServerCPUUsage(serverName string) (float64, error) {
	output, err := executeRemoteCommand(serverName, "top -bn1 | grep 'Cpu(s)' | awk '{print $2 + $4}'")
	if err != nil {
		return 0, err
	}

	usage, err := strconv.ParseFloat(strings.TrimSpace(output), 64)
	if err != nil {
		return 0, fmt.Errorf("解析CPU使用率失败: %v", err)
	}

	return usage, nil
}

// 获取服务器内存使用率
func getServerMemoryUsage(serverName string) (float64, error) {
	output, err := executeRemoteCommand(serverName, "free | grep Mem | awk '{print $3/$2 * 100.0}'")
	if err != nil {
		return 0, err
	}

	usage, err := strconv.ParseFloat(strings.TrimSpace(output), 64)
	if err != nil {
		return 0, fmt.Errorf("解析内存使用率失败: %v", err)
	}

	return usage, nil
}

// 获取服务器磁盘使用率
func getServerDiskUsage(serverName string) (float64, error) {
	output, err := executeRemoteCommand(serverName, "df -P / | tail -1 | awk '{print $5}' | sed 's/%//'")
	if err != nil {
		return 0, err
	}

	usage, err := strconv.ParseFloat(strings.TrimSpace(output), 64)
	if err != nil {
		return 0, fmt.Errorf("解析磁盘使用率失败: %v", err)
	}

	return usage, nil
}

// 获取服务器负载平均值
func getServerLoadAverage(serverName string) ([3]float64, error) {
	output, err := executeRemoteCommand(serverName, "cat /proc/loadavg | awk '{print $1, $2, $3}'")
	if err != nil {
		return [3]float64{}, err
	}

	parts := strings.Fields(strings.TrimSpace(output))
	if len(parts) != 3 {
		return [3]float64{}, fmt.Errorf("负载平均值格式不正确: %s", output)
	}

	var loadAvg [3]float64
	for i := 0; i < 3; i++ {
		val, err := strconv.ParseFloat(parts[i], 64)
		if err != nil {
			return [3]float64{}, fmt.Errorf("解析负载平均值失败: %v", err)
		}
		loadAvg[i] = val
	}

	return loadAvg, nil
}

// 获取服务器运行时间
func getServerUptime(serverName string) (string, error) {
	output, err := executeRemoteCommand(serverName, "uptime | awk -F'up' '{print $2}' | awk -F',' '{print $1}' | sed 's/^ *//'")
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(output), nil
}

// 获取服务器上的Golang进程
func getServerGolangProcesses(serverName string) ([]model.ProcessInfo, error) {
	output, err := executeRemoteCommand(serverName, `ps -eo pid,user,%cpu,%mem,cmd --sort=-%cpu | grep -i 'go\|golang' | grep -v grep | head -10`)
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(strings.NewReader(output))
	var processes []model.ProcessInfo

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 5 {
			continue
		}

		pid, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		cpu, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			continue
		}

		mem, err := strconv.ParseFloat(parts[3], 64)
		if err != nil {
			continue
		}

		processes = append(processes, model.ProcessInfo{
			PID:         pid,
			User:        parts[1],
			CPUUsage:    cpu,
			MemoryUsage: mem,
			Command:     strings.Join(parts[4:], " "),
			Name:        parts[4],
		})
	}

	return processes, nil
}

// 根据服务器名称获取服务器统计信息
func GetServerStatsByName(name string) *model.ServerStats {
	ServerStatsMutex.Lock()
	defer ServerStatsMutex.Unlock()

	stats, exists := ServerStats[name]
	if !exists {
		return nil
	}
	return &stats
}
