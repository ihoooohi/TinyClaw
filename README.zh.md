# TinyClaw

[English](README.md) | [中文](README.zh.md)

一个轻量级的 AI Agent 服务，支持通过 CLI 部署，接入飞书/Telegram 等通道。用户可在 IM 里指挥服务器上的 Agent 工作，支持长期记忆。

## 特性

- 🤖 **ReAct Agent** - 基于 [Eino](https://github.com/cloudwego/eino) 框架
- 💬 **多通道支持** - 已支持飞书（Telegram 即将支持）
- 🖥️ **CLI 控制** - 通过 IM 执行 Shell 命令
- 🔒 **安全防护** - 危险命令检测
- 📦 **易于部署** - 单二进制文件，配置简单

## 快速开始

### 环境要求

- Go 1.21+
- 飞书应用（App ID & App Secret）

### 安装

```bash
git clone https://github.com/ihoooohi/TinyClaw.git
cd TinyClaw
go mod tidy
```

### 配置

设置环境变量：

```bash
export TINYCLAW_API_KEY="your-api-key"
export TINYCLAW_BASE_URL="https://api.example.com"
export FEISHU_APP_ID="your-feishu-app-id"
export FEISHU_APP_SECRET="your-feishu-app-secret"
```

### 运行

```bash
# CLI 模式
go run ./cmd

# 飞书模式
go run ./cmd/feishu_gateway_test
```

## 架构

```
┌─────────────────────────────────────────────────────────────┐
│                      TinyClaw 架构                          │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│   飞书/Telegram ──▶ Channel ──▶ Gateway ──▶ Agent          │
│                         │                       │           │
│                         └───────────────────────┘           │
│                       (通过 Channel 回复)                   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## 项目结构

```
TinyClaw/
├── cmd/
│   ├── main.go                  # CLI 入口
│   ├── feishu_channel_test/     # Channel 测试
│   └── feishu_gateway_test/     # Gateway 测试
├── internal/
│   ├── agent/                   # Agent 创建
│   ├── channel/                 # Channel 接口 & 飞书实现
│   ├── config/                  # 配置管理
│   ├── gateway/                 # 消息处理
│   └── tool/                    # Exec 工具
└── go.mod
```

## 开发路线

- [x] 基于 Eino 的 ReAct Agent
- [x] 飞书 Channel（WebSocket 模式）
- [x] Shell 命令执行
- [ ] Telegram Channel
- [ ] Bus 消息总线（多通道支持）
- [ ] 长期记忆
- [ ] CLI 部署工具

## 许可证

MIT License

## 致谢

- [Eino](https://github.com/cloudwego/eino) - AI Agent 框架
- [picoclaw](https://github.com/sipeed/picoclaw) - 参考实现
