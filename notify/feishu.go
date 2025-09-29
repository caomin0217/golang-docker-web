package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"golang-monitor/model"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	FeishuWebhookURL     string
	LastNotificationTime = make(map[string]time.Time)
	NotificationMutex    sync.Mutex
	NotificationInterval = 45 * time.Second
)

// Init 支持从环境变量读取 webhook，初始化频率控制
func Init() {
	FeishuWebhookURL = os.Getenv("FEISHU_WEBHOOK_URL")
	if FeishuWebhookURL == "" {
		// 默认值，可根据实际情况修改
		FeishuWebhookURL = "https://open.larksuite.com/open-apis/bot/v2/hook/22ea4fef-4e7d-420c-ad0c-41b3a814578d"
		log.Printf("[notify] 未检测到 FEISHU_WEBHOOK_URL 环境变量，使用默认 webhook")
	} else {
		log.Printf("[notify] 使用环境变量 FEISHU_WEBHOOK_URL: %s", FeishuWebhookURL)
	}
	NotificationInterval = 45 * time.Second // 可根据需要调整
	LastNotificationTime = make(map[string]time.Time)
}

func CanSend(identifier string) bool {
	NotificationMutex.Lock()
	defer NotificationMutex.Unlock()

	lastTime, exists := LastNotificationTime[identifier]
	now := time.Now()

	if !exists || now.Sub(lastTime) >= NotificationInterval {
		return true
	}
	return false
}

// SendFeishu 发送飞书通知，包含频率控制

func SendFeishu(message string, identifier string) {

	if !CanSend(identifier) {
		log.Printf("[notify] 频率限制，跳过发送通知: %s", message)
		return
	}

	// 发送通知的逻辑
	err := sendFeishuNotification(message)
	if err != nil {
		log.Printf("[notify] 发送飞书通知失败: %v", err)
		return
	}

	NotificationMutex.Lock()
	defer NotificationMutex.Unlock()
	LastNotificationTime[identifier] = time.Now()
	log.Printf("[notify] 成功发送飞书通知: %s", message)
}

// 发送飞书通知
func sendFeishuNotification(content string) error {

	// 创建飞书消息结构
	msg := model.FeishuMessage{
		MsgType: "text",
	}
	msg.Content.Text = content

	// 序列化消息为JSON
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞书消息失败: %v", err)
	}

	// 发送HTTP请求
	resp, err := http.Post(FeishuWebhookURL, "application/json", bytes.NewBuffer(msgBytes))
	if err != nil {
		return fmt.Errorf("发送飞书通知失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("飞书通知返回非成功状态: %s", resp.Status)
	}

	log.Printf("飞书通知发送成功: %s", content)
	return nil
}
