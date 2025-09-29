package config

import (
	"encoding/json"
	"golang-monitor/model"
	"log"
	"os"
)

var ServerConfig model.ServerConfig

// Init 加载 servers.json 配置到全局 ServerConfig
func Init() {
	data, err := os.ReadFile("servers.json")
	if err != nil {
		log.Printf("[config] 加载 servers.json 失败: %v", err)
		ServerConfig = model.ServerConfig{} // 空配置，后续可判空
		return
	}
	err = json.Unmarshal(data, &ServerConfig)
	if err != nil {
		log.Printf("[config] 解析 servers.json 失败: %v", err)
		ServerConfig = model.ServerConfig{}
		return
	}
	log.Printf("[config] 服务器配置加载成功, dev:%d, pre:%d, pro:%d", len(ServerConfig.Dev), len(ServerConfig.Pre), len(ServerConfig.Pro))
}
