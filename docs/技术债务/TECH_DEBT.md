# 技术债务

## 1. 概述

本文档记录 TinyClaw 项目中已知的技术债务，包括问题描述、风险等级和处理建议。

## 2. 高优先级

### TD-001: 危险命令拦截依赖正则，存在绕过风险

| 属性 | 内容 |
|------|------|
| 编号 | TD-001 |
| 严重程度 | 高 |
| 类型 | 安全 |
| 代码位置 | [internal/tool/exec.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/tool/exec.go) |

**问题描述**：
当前危险命令拦截使用正则模式匹配（如 `\brm\s+-[rf]{1,2}\b`），攻击者可能通过以下方式绕过：
- 命令拼接：`rm " -rf"`
- 编码绕过：`rm\x20-rf`
- 别名利用

**当前缓解措施**：
- 超时控制（60s）
- 输出长度限制（10000 字符）
- 容器化环境限制（未来）

**建议方案**：
1. 短期：增强正则规则，覆盖更多危险模式
2. 中期：使用容器沙箱隔离执行
3. 长期：引入命令白名单机制

**状态**：待处理

---

### TD-002: 配置硬编码默认值

| 属性 | 内容 |
|------|------|
| 编号 | TD-002 |
| 严重程度 | 中 |
| 类型 | 可维护性 |
| 代码位置 | [internal/config/config.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/config/config.go) |

**问题描述**：
```go
cfg := &Config{
    Provider: ProviderConfig{
        Type:    "openai",        // 硬编码
        APIKey:  apiKey,
        BaseURL: baseURL,
        Model:   "MiniMax-M2.5",  // 硬编码
    },
}
```
模型名称和类型硬编码为固定值，不够灵活。

**建议方案**：
- 从环境变量读取（`TINYCLAW_MODEL_NAME`）
- 支持配置文件覆盖

**状态**：待处理

## 3. 中优先级

### TD-003: 缺少单元测试覆盖

| 属性 | 内容 |
|------|------|
| 编号 | TD-003 |
| 严重程度 | 中 |
| 类型 | 测试 |
| 代码位置 | 多个模块 |

**问题描述**：
- `internal/tool/exec.go`：危险命令拦截逻辑无单元测试
- `internal/gateway/gateway.go`：网关逻辑无单元测试
- `internal/channel/feishu.go`：飞书消息处理无单元测试

**建议方案**：
1. 为危险命令拦截编写边界测试用例
2. 使用 mock 方式测试 Gateway 逻辑
3. 参考 [test/agent_test.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/test/agent_test.go) 扩展测试

**状态**：待处理

---

### TD-004: 错误处理不够细化

| 属性 | 内容 |
|------|------|
| 编号 | TD-004 |
| 严重程度 | 低 |
| 类型 | 可维护性 |
| 代码位置 | 全局 |

**问题描述**：
多处使用 `fmt.Errorf` 或 `fmt.Printf`，没有统一的错误日志框架：
```go
fmt.Printf("[gateway] agent generate error: %v\n", err)
fmt.Printf("[feishu] channel started (websocket mode)\n")
```

**建议方案**：
- 引入日志库（如 `slog` - Go 1.21+ 内置）
- 统一日志格式和级别
- 错误类型定义

**状态**：待处理

---

### TD-005: 飞书消息处理在 goroutine 中调用 handler

| 属性 | 内容 |
|------|------|
| 编号 | TD-005 |
| 严重程度 | 中 |
| 类型 | 可靠性 |
| 代码位置 | [internal/channel/feishu.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/channel/feishu.go) |

**问题描述**：
```go
go c.handler(context.Background(), InboundMessage{...})
```
handler 在 goroutine 中被调用，但传入的是 `context.Background()`，无法追踪和取消。

**建议方案**：
- 使用有超时的 context
- 添加日志记录 goroutine 启动
- 考虑使用 worker pool 限制并发

**状态**：待处理

## 4. 低优先级

### TD-006: Config 缺少环境变量校验

| 属性 | 内容 |
|------|------|
| 编号 | TD-006 |
| 严重程度 | 低 |
| 类型 | 健壮性 |
| 代码位置 | [internal/config/config.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/config/config.go) |

**问题描述**：
环境变量只检查是否为空，没有校验格式和合法性：
- `TINYCLAW_BASE_URL` 未验证是否为合法 URL
- `TINYCLAW_MAX_TOKENS` 未校验数值范围

**建议方案**：
添加校验逻辑，启动时尽早失败

**状态**：待处理

---

### TD-007: Agent 生成不支持流式输出

| 属性 | 内容 |
|------|------|
| 编号 | TD-007 |
| 严重程度 | 低 |
| 类型 | 功能缺失 |
| 代码位置 | [internal/agent/agent.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/agent/agent.go) |

**问题描述**：
当前使用 `agent.Generate()` 返回完整响应，用户体验欠佳。

**建议方案**：
- 实现流式输出接口
- CLI 模式支持实时显示

**状态**：规划中（v0.3.0）

---

### TD-008: 缺少对话上下文管理

| 属性 | 内容 |
|------|------|
| 编号 | TD-008 |
| 严重程度 | 中 |
| 类型 | 功能缺失 |
| 代码位置 | [internal/gateway/gateway.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/gateway/gateway.go) |

**问题描述**：
```go
messages := []*schema.Message{
    {
        Role:    schema.User,
        Content: msg.Content,
    },
}
```
每次请求都是独立的，没有多轮对话上下文。

**建议方案**：
- 设计会话存储（内存/Redis）
- Gateway 添加会话管理

**状态**：规划中（v0.3.0）

## 5. 技术债务总览

| 编号 | 标题 | 严重程度 | 优先级 | 状态 |
|------|------|----------|--------|------|
| TD-001 | 危险命令拦截存在绕过风险 | 高 | P0 | 待处理 |
| TD-002 | 配置硬编码默认值 | 中 | P1 | 待处理 |
| TD-003 | 缺少单元测试覆盖 | 中 | P1 | 待处理 |
| TD-004 | 错误处理不够细化 | 低 | P2 | 待处理 |
| TD-005 | goroutine context 使用不当 | 中 | P1 | 待处理 |
| TD-006 | Config 缺少环境变量校验 | 低 | P2 | 待处理 |
| TD-007 | 不支持流式输出 | 低 | P2 | 规划中 |
| TD-008 | 缺少对话上下文管理 | 中 | P1 | 规划中 |

## 6. 新增技术债务

如有新增技术债务，请按以下格式添加：

```markdown
---

### TD-XXX: [标题]

| 属性 | 内容 |
|------|------|
| 编号 | TD-XXX |
| 严重程度 | 高/中/低 |
| 类型 | 安全/功能/测试/可维护性/健壮性 |
| 代码位置 | 文件路径 |

**问题描述**：
...

**建议方案**：
...

**状态**：待处理/规划中/已解决
```
