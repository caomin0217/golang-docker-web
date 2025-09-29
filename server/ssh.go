package server

import (
	"bytes"
	"fmt"
	"golang-monitor/config"
	"golang-monitor/model"
	"os"
	"time"

	"golang.org/x/crypto/ssh"
)

// 初始化SSH客户端
func initSSHClient(server model.Server) (*ssh.Client, error) {
	key, err := os.ReadFile(server.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("无法读取私钥文件: %v", err)
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("无法解析私钥: %v", err)
	}

	config := &ssh.ClientConfig{
		User: server.User,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	client, err := ssh.Dial("tcp", fmt.Sprintf("%s:22", server.IP), config)
	if err != nil {
		return nil, fmt.Errorf("无法连接到服务器: %v", err)
	}

	return client, nil
}

// 在远程服务器上执行命令
func executeRemoteCommand(serverName string, cmd string) (string, error) {
	client, err := loadServer(serverName)
	if err != nil {
		return "", fmt.Errorf("加载服务器失败: %v", err)
	}
	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("创建会话失败: %v", err)
	}
	defer session.Close()

	var outputBuf bytes.Buffer
	session.Stdout = &outputBuf
	session.Stderr = &outputBuf

	err = session.Run(cmd)
	output := outputBuf.String()

	if err != nil {
		return output, fmt.Errorf("命令执行失败: %v, 输出: %s", err, output)
	}

	return output, nil
}

func loadServer(serverName string) (*ssh.Client, error) {
	SSHMutex.Lock()
	client, exists := SSHClients[serverName]
	SSHMutex.Unlock()

	if !exists || client == nil {
		// 尝试重新连接
		var server model.Server
		// var env string

		// 查找服务器信息
		found := false
		for name, s := range config.ServerConfig.Dev {
			if name == serverName {
				server = s
				//env = "dev"
				found = true
				break
			}
		}
		if !found {
			for name, s := range config.ServerConfig.Pre {
				if name == serverName {
					server = s
					//env = "pre"
					found = true
					break
				}
			}
		}
		if !found {
			for name, s := range config.ServerConfig.Pro {
				if name == serverName {
					server = s
					//env = "pro"
					found = true
					break
				}
			}
		}

		if !found {
			return nil, fmt.Errorf("服务器 %s 不存在", serverName)
		}

		// 重新连接
		newClient, err := initSSHClient(server)
		if err != nil {
			return nil, fmt.Errorf("重新连接服务器失败: %v", err)
		}

		SSHMutex.Lock()
		SSHClients[serverName] = newClient
		client = newClient
		SSHMutex.Unlock()

		// 更新服务器状态
		ServerStatsMutex.Lock()
		if stats, exists := ServerStats[serverName]; exists {
			stats.Status = "connected"
			ServerStats[serverName] = stats
		}
		ServerStatsMutex.Unlock()
	}

	return client, nil
}
