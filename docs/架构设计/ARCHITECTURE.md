# 架构设计

## 1. 系统概述

TinyClaw 是一个轻量级的 Go 语言 AI Agent 服务，基于 [CloudWeGo Eino](https://github.com/cloudwego/eino) 框架构建，提供本地 CLI 交互和飞书消息通道集成两种运行模式。

### 核心能力

- **ReAct 风格 Agent**：基于 Eino 框架的 ReAct Agent，支持工具调用和多轮对话
- **消息通道抽象**：可插拔的 Channel 设计，当前提供飞书实现
- **命令执行工具**：内置 Shell 命令执行工具，带危险命令拦截和超时控制
- **环境变量配置**：运行时配置通过环境变量注入，无需配置文件

## 2. 技术栈

| 组件 | 技术选型 | 版本 |
|------|----------|------|
| 语言 | Go | 1.25.4 |
| Agent 框架 | CloudWeego Eino | v0.7.34 |
| Chat Model | Eino OpenAI Adapter | v0.1.8 |
| 飞书 SDK | larksuite/oapi-sdk-go | v3.5.3 |
| JSON Schema | eino-contrib/jsonschema | v1.0.3 |

## 3. 模块架构

```
TinyClaw/
├── cmd/                          # 可执行入口
│   ├── main.go                   # 本地 CLI 入口
│   ├── feishu_channel_test/     # 飞书通道连通性测试
│   └── feishu_gateway_test/      # 飞书网关集成测试
│
├── internal/                     # 核心业务代码
│   ├── agent/                    # Agent 构建
│   │   └── agent.go              # NewAgent: 加载配置 → 创建 ChatModel → 绑定 Tools → 返回 ReAct Agent
│   │
│   ├── channel/                  # 消息通道抽象
│   │   ├── channel.go            # Channel 接口定义 + 消息结构
│   │   └── feishu.go             # FeishuChannel: WebSocket 长连接 + 消息收发
│   │
│   ├── config/                   # 配置加载
│   │   └── config.go             # LoadConfig: 从环境变量读取 API Key、BaseURL、Model 等
│   │
│   ├── gateway/                  # 消息编排网关
│   │   └── gateway.go            # Gateway: 接收消息 → 调用 Agent → 发送回复
│   │
│   └── tool/                     # 内置工具
│       └── exec.go               # ExecTool: Shell 命令执行 + 危险模式拦截 + 超时控制
│
└── test/                         # 集成测试
    └── agent_test.go             # Agent 调用测试
```

## 4. 核心组件设计

### 4.1 Agent 模块 (`internal/agent`)

**职责**：构建 Eino ReAct Agent，将 ChatModel 与 Tools 绑定。

**关键流程**：
```
LoadConfig() → 创建 ChatModel → 创建 ExecTool → 绑定 Tools → NewAgent
```

**代码路径**：[agent.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/agent/agent.go)

### 4.2 Channel 模块 (`internal/channel`)

**职责**：定义消息通道抽象接口，提供飞书实现。

**接口设计**：
```go
type Channel interface {
    Name() string
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    Send(ctx context.Context, msg OutboundMessage) error
}
```

**飞书实现特点**：
- 使用 WebSocket 长连接接收消息（`larkws.NewClient`）
- 支持 `AllowFrom` 白名单过滤
- 通过 `MessageHandler` 回调处理接收到的消息

**代码路径**：[channel.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/channel/channel.go)，[feishu.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/channel/feishu.go)

### 4.3 Gateway 模块 (`internal/gateway`)

**职责**：消息编排，将通道收到的消息转发给 Agent 并处理回复。

**消息流程**：
```
InboundMessage → 构建 schema.Message → agent.Generate() → sender.Send(OutboundMessage)
```

**代码路径**：[gateway.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/gateway/gateway.go)

### 4.4 Tool 模块 (`internal/tool`)

**职责**：提供 Agent 可调用的工具能力。

**ExecTool 安全机制**：
- **危险命令拦截**：基于正则匹配 `rm -rf`、`del /f`、`shutdown`、`dd` 等危险模式
- **超时控制**：默认 60 秒超时
- **输出截断**：最大返回 10000 字符
- **跨平台支持**：自动适配 Windows (PowerShell) 和 Unix-like 系统

**代码路径**：[exec.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/tool/exec.go)

### 4.5 Config 模块 (`internal/config`)

**职责**：加载和管理运行时配置。

**环境变量**：
| 变量名 | 必填 | 说明 |
|--------|------|------|
| `TINYCLAW_API_KEY` | 是 | API 密钥 |
| `TINYCLAW_BASE_URL` | 是 | OpenAI 兼容 API 地址 |
| `FEISHU_APP_ID` | 飞书模式 | 飞书应用 App ID |
| `FEISHU_APP_SECRET` | 飞书模式 | 飞书应用 App Secret |

**代码路径**：[config.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/config/config.go)

## 5. 运行模式

### 5.1 本地 CLI 模式

```
用户输入 → Agent.Generate() → 输出回复
```

**启动命令**：`go run ./cmd`

### 5.2 飞书网关模式

```
飞书平台 → FeishuChannel(WebSocket) → Gateway.OnMessage() → Agent.Generate() → FeishuChannel.Send() → 飞书平台
```

**启动命令**：`go run ./cmd/feishu_gateway_test`

## 6. 关键设计决策

### 6.1 为什么选择 Eino 框架？
- 云原生友好的组件化设计
- 内置 ReAct Agent 实现
- 丰富的 Model 和 Tool 生态

### 6.2 Channel 接口抽象的意义
- 解耦消息通道与核心逻辑
- 便于扩展其他平台（钉钉、企业微信等）
- 便于单元测试时 mock channel

### 6.3 工具安全策略
- 采用"宁可误拦，不可漏放"策略
- 危险命令拦截基于正则模式，非完美解决方案
- 后续可考虑使用容器隔离执行危险命令

## 7. 未来架构演进方向

- [ ] 支持流式输出（Streaming Response）
- [ ] 支持更多工具（文件操作、Git 操作等）
- [ ] 引入容器化工具执行环境
- [ ] 增加对话上下文管理
- [ ] 支持多租户/多 Bot
