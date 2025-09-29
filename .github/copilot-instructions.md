# Copilot Instructions for docker-monitor (Golang 容器与服务器监控平台)

## 项目架构概览
- **核心服务**：`docker_monitor.go` 实现了 WebSocket 服务、Docker 容器监控、服务器 SSH 监控、飞书告警推送等全部后端逻辑。
- **前端页面**：`public/index.html` 提供仪表盘、容器管理、历史、性能、告警、环境与升级等多视图，全部通过 WebSocket 实时获取后端推送数据。
- **依赖**：主要依赖 `github.com/docker/docker`、`github.com/gorilla/websocket`、`golang.org/x/crypto/ssh` 等。

## 主要数据流与交互
- **WebSocket**：前端通过 `/ws` 连接，后端推送容器、主机、服务器、通知等多种类型消息（详见 `WebSocketMessage` 结构体）。
- **容器监控**：定时调用 `docker stats`，解析后推送资源数据。容器状态变更通过 Docker 事件流实时捕获。
- **服务器监控**：通过 SSH 连接多台服务器，定时采集 CPU/内存/磁盘/进程等信息，按环境分组推送。
- **告警通知**：容器状态变更时，频率受控地推送飞书通知。

## 开发与调试
- **启动服务**：直接运行 `go run docker_monitor.go`，服务监听 `:9999`，静态文件目录为 `./static`（需将 `public/index.html` 拷贝或软链至 `static/`）。
- **依赖管理**：使用 Go modules，依赖声明在 `go.mod`。
- **配置文件**：服务器监控依赖 `servers.json`，需包含各环境服务器 SSH 信息。
- **WebSocket 调试**：可用浏览器或 WebSocket 客户端连接 `/ws`，发送/接收 JSON 消息。

## 约定与模式
- **容器ID/名称匹配**：容器资源数据与 Docker API 结果通过短ID和名称双重匹配，确保前端展示准确。
- **状态标准化**：所有容器状态通过 `getStandardStatus` 归一化，前后端均用统一的中英文描述。
- **消息推送**：所有状态、资源、通知等均通过广播 channel 实现多客户端实时同步。
- **前端交互**：所有页面切换、数据刷新、操作（如容器启动/停止）均通过 WebSocket 或 REST API 实时驱动。

## 重要文件/结构体
- `docker_monitor.go`：所有后端逻辑，重点关注 `WebSocketMessage`、`ContainerInfo`、`ServerStats` 等结构体。
- `public/index.html`：前端页面结构、交互逻辑、WebSocket 消息处理。
- `go.mod`：依赖声明。

## 常见问题
- **静态资源目录**：需确保 `public/index.html` 可被后端静态服务访问。
- **服务器配置**：`servers.json` 缺失或格式错误会导致服务器监控功能不可用，但不影响容器监控。
- **飞书通知**：需配置有效的 webhook 地址。

---

如需扩展：
- 新增监控项时，需同步更新前端 WebSocket 消息处理与后端消息结构体。
- 跨环境/多服务器支持通过 `ServerConfig` 结构体和 SSH 连接池实现。

> 本文件用于指导 AI 代理理解本项目架构、数据流、开发约定与常见陷阱，便于高效协作和自动化开发。
