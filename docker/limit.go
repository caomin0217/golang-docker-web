package docker

import (
	"fmt"
	"golang-monitor/notify"
	"time"
)

func SendNotification(containerName, containerID, oldStatus, oldStatusDetail, newStatus, newStatusDetail string) {
	// 构建通知内容
	content := "🚨 🚨 容器状态变更 🚨 🚨\n\n"
	content += fmt.Sprintf("📦 名称: %s\n", containerName)
	content += fmt.Sprintf("🔍 ID: %s\n", containerID)
	content += fmt.Sprintf("🔴 旧状态: %s\n   详情: %s\n", oldStatus, oldStatusDetail)
	content += fmt.Sprintf("👉 新状态: %s\n   详情: %s\n", newStatus, newStatusDetail)
	content += fmt.Sprintf("⏰ 时间: %s\n", time.Now().Format(time.DateTime))
	content += fmt.Sprintf("📍 提示: 容器状态从%s变为%s", oldStatus, newStatus)

	notify.SendFeishu(content, containerID)
}
