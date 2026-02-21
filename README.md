# TinyClaw

[English](README.md) | [中文](README.zh.md)

A lightweight AI Agent service deployable via CLI, supporting Feishu/Telegram channels. Control your server's agent through IM with long-term memory support.

## Features

- 🤖 **ReAct Agent** - Powered by [Eino](https://github.com/cloudwego/eino) framework
- 💬 **Multi-Channel** - Feishu support (Telegram coming soon)
- 🖥️ **CLI Control** - Execute shell commands through IM
- 🔒 **Safety Guard** - Dangerous command detection
- 📦 **Easy Deploy** - Single binary, simple configuration

## Quick Start

### Prerequisites

- Go 1.21+
- Feishu App (App ID & App Secret)

### Installation

```bash
git clone https://github.com/ihoooohi/TinyClaw.git
cd TinyClaw
go mod tidy
```

### Configuration

Set environment variables:

```bash
export TINYCLAW_API_KEY="your-api-key"
export TINYCLAW_BASE_URL="https://api.example.com"
export FEISHU_APP_ID="your-feishu-app-id"
export FEISHU_APP_SECRET="your-feishu-app-secret"
```

### Run

```bash
# CLI mode
go run ./cmd

# Feishu mode
go run ./cmd/feishu_gateway_test
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      TinyClaw Architecture                  │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│   Feishu/Telegram ──▶ Channel ──▶ Gateway ──▶ Agent        │
│                           │                       │         │
│                           └───────────────────────┘         │
│                         (Reply via Channel)                 │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## Project Structure

```
TinyClaw/
├── cmd/
│   ├── main.go                  # CLI entry
│   ├── feishu_channel_test/     # Channel test
│   └── feishu_gateway_test/     # Gateway test
├── internal/
│   ├── agent/                   # Agent creation
│   ├── channel/                 # Channel interface & Feishu
│   ├── config/                  # Configuration
│   ├── gateway/                 # Message processing
│   └── tool/                    # Exec tool
└── go.mod
```

## Roadmap

- [x] ReAct Agent with Eino
- [x] Feishu Channel (WebSocket)
- [x] Shell command execution
- [ ] Telegram Channel
- [ ] Bus for multi-channel
- [ ] Long-term memory
- [ ] CLI deployment tool

## License

MIT License

## Acknowledgments

- [Eino](https://github.com/cloudwego/eino) - AI Agent framework
- [picoclaw](https://github.com/sipeed/picoclaw) - Reference implementation
