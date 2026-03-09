<div align="center">

# TinyClaw

[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](./LICENSE)
[![Language](https://img.shields.io/badge/language-Go-00ADD8.svg)](https://go.dev/)
[![Go Version](https://img.shields.io/badge/go-1.25.4-00ADD8.svg)](https://go.dev/doc/devel/release)

[**English**](./README.md) | [**中文**](./README_CN.md)

</div>

---

## 项目概览

TinyClaw 是一个轻量级、基于 Go 的 AI Agent 服务，提供：

- 本地 CLI 对话模式，可直接与 Agent 交互。
- 飞书通道接入，可运行消息网关模式。
- 带危险命令防护的 Shell 执行工具。

项目基于 [CloudWeGo Eino](https://github.com/cloudwego/eino) 构建，当前通过环境变量接入 OpenAI 兼容模型端点。

## 功能特性

- 基于 Eino 的 ReAct Agent 工作流。
- 可扩展的 Channel 抽象，已提供飞书实现。
- 网关链路：入站消息 -> Agent 推理 -> 出站回复。
- 内置 `exec` 工具，包含 denylist 风险命令拦截与超时控制。
- 环境变量配置，运行依赖精简。

## 项目结构

```text
TinyClaw/
├── cmd/
│   ├── main.go                      # 本地 CLI 入口
│   ├── feishu_channel_test/         # 飞书通道连通性测试
│   └── feishu_gateway_test/         # 飞书网关集成入口
├── internal/
│   ├── agent/                       # Agent 构建（模型 + 工具）
│   ├── channel/                     # 通道抽象与飞书实现
│   ├── config/                      # 环境变量配置加载
│   ├── gateway/                     # 消息编排处理链路
│   └── tool/                        # 内置工具（exec）
├── test/
│   └── agent_test.go                # Agent 基础调用测试
├── go.mod
└── go.sum
```

## 环境要求

- Go 1.25.4（来自 `go.mod`）。
- 模型端点配置：
  - `TINYCLAW_API_KEY`
  - `TINYCLAW_BASE_URL`
- 飞书模式额外需要：
  - `FEISHU_APP_ID`
  - `FEISHU_APP_SECRET`

## 快速开始

```bash
git clone https://github.com/ihoooohi/TinyClaw.git
cd TinyClaw
go mod tidy

export TINYCLAW_API_KEY="your-api-key"
export TINYCLAW_BASE_URL="https://your-openai-compatible-endpoint"

# 可选（仅飞书网关模式需要）
export FEISHU_APP_ID="your-feishu-app-id"
export FEISHU_APP_SECRET="your-feishu-app-secret"

# 1) 本地 CLI 模式
go run ./cmd

# 2) 飞书网关模式
go run ./cmd/feishu_gateway_test
```

## 工作原理（核心流程）

1. `internal/config` 从环境变量加载模型配置。
2. `internal/agent` 初始化 ReAct Agent，并挂载 OpenAI 兼容模型与 `exec` 工具。
3. CLI 模式下，用户输入直接送入 Agent，输出回显到终端。
4. 飞书网关模式下：
   - `internal/channel/feishu` 接收飞书事件。
   - `internal/gateway` 将入站事件转换为 Agent 消息。
   - Agent 生成回复后，通过飞书通道发送回会话。

## 最小示例

本地 CLI 模式：

```bash
go run ./cmd
# 你: 请执行命令: pwd
# AI: <Agent 回复，可能触发 exec 工具>
```

飞书连通性检查：

```bash
go run ./cmd/feishu_channel_test
```

## 许可证说明

本项目采用 MIT License，详见 [LICENSE](./LICENSE)。
