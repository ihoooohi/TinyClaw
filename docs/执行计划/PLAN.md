# 执行计划

## 1. 当前版本进度

### v0.1.0-v0.2.0 已完成

| 功能 | 状态 | 代码位置 |
|------|------|----------|
| CLI 交互模式 | ✅ 完成 | [cmd/main.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/cmd/main.go) |
| ReAct Agent | ✅ 完成 | [internal/agent/agent.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/agent/agent.go) |
| Exec 工具 | ✅ 完成 | [internal/tool/exec.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/tool/exec.go) |
| 环境配置 | ✅ 完成 | [internal/config/config.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/config/config.go) |
| Channel 抽象 | ✅ 完成 | [internal/channel/channel.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/channel/channel.go) |
| 飞书通道实现 | ✅ 完成 | [internal/channel/feishu.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/channel/feishu.go) |
| Gateway 编排 | ✅ 完成 | [internal/gateway/gateway.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/gateway/gateway.go) |
| 飞书网关入口 | ✅ 完成 | [cmd/feishu_gateway_test/main.go](file:///Users/ihoo/GolandProjects/ClawPrj/TinyClaw/cmd/feishu_gateway_test/main.go) |

## 2. v0.3.0 执行计划

### 目标：能力增强

#### 任务 1: 定时任务调度模块

| 属性 | 内容 |
|------|------|
| 优先级 | P1 |
| 工作量 | 大 |
| 依赖 | Eino 流式 API |
| 参考实现 | [myclaw/internal/cron/](file:///Users/ihoo/GolandProjects/ClawPrj/myclaw/internal/cron/) |

**功能描述**：支持 Agent 根据自然语言指令生成 Cron 任务，实现自动化定时执行。参考 myclaw 的设计思路重新实现。

**设计要点**（参考 myclaw）：
- 支持三种调度类型：`cron`（标准 Cron 表达式）、`every`（固定间隔）、`at`（单次执行）
- 使用 robfig/cron 库实现 Cron 解析
- 任务存储采用 JSON 文件持久化（MVP 阶段可先用内存存储）
- 设计回调机制，让业务方自定义任务执行逻辑

**具体任务**：
- [x] 设计定时任务数据模型（任务名称、Cron 表达式、触发动作、执行策略）
- [x] 实现 Cron 解析与调度逻辑（基于 robfig/cron）
- [x] 设计任务存储接口，支持内存存储（MVP）
- [x] 实现任务创建、更新、删除、查询 API
- [ ] Agent 集成：自然语言转 Cron 任务
- [x] 实现任务执行与结果记录
- [ ] 添加任务超时与并发控制
- [x] 编写单元测试

#### 任务 3: 流式输出支持

| 属性 | 内容 |
|------|------|
| 优先级 | P1 |
| 工作量 | 中 |
| 依赖 | Eino 流式 API |

**具体任务**：
- [ ] 研究 Eino 流式输出 API
- [ ] 修改 Agent 生成逻辑支持流式
- [ ] CLI 模式适配流式展示
- [ ] 飞书模式评估是否支持（WebSocket 限制）

#### 任务 4: 扩展内置工具集

| 属性 | 内容 |
|------|------|
| 优先级 | P1 |
| 工作量 | 中 |

**新增工具**：

| 工具名 | 功能 | 复杂度 |
|--------|------|--------|
| file_read | 读取文件内容 | 低 |
| file_write | 写入文件内容 | 中 |
| glob | 文件模式匹配 | 低 |

**具体任务**：
- [ ] 实现 file_read 工具
- [ ] 实现 file_write 工具
- [ ] 实现 glob 工具
- [ ] 添加对应安全检查
- [ ] 编写单元测试

#### 任务 5: 对话上下文管理

| 属性 | 内容 |
|------|------|
| 优先级 | P1 |
| 工作量 | 大 |
| 依赖 | 会话存储设计 |

**具体任务**：
- [ ] 设计会话存储接口
- [ ] 实现内存会话存储（MVP）
- [ ] 修改 Gateway 支持上下文传递
- [ ] 添加会话超时清理

## 3. v0.4.0 执行计划

### 目标：平台扩展

#### 任务 6: 多租户支持

| 属性 | 内容 |
|------|------|
| 优先级 | P2 |
| 工作量 | 大 |

**具体任务**：
- [ ] 设计租户隔离方案
- [ ] 修改 Config 支持多租户配置
- [ ] 飞书通道支持多 Bot

#### 任务 7: 多平台通道

| 属性 | 内容 |
|------|------|
| 优先级 | P2 |
| 工作量 | 中 |

**新增通道**：

| 平台 | 优先级 | 备注 |
|------|--------|------|
| 钉钉 | P2 | 企业版需求 |
| 企业微信 | P2 | 企业版需求 |

**具体任务**：
- [ ] 定义通道接口不变
- [ ] 实现钉钉通道
- [ ] 实现企业微信通道

## 4. v1.0.0 执行计划

### 目标：生产可用

#### 任务 8: 容器化工具执行

| 属性 | 内容 |
|------|------|
| 优先级 | P1 |
| 工作量 | 大 |
| 安全相关 | 是 |

**具体任务**：
- [ ] 调研 Docker/go-container 方案
- [ ] 设计工具执行沙箱接口
- [ ] 实现容器化 exec 工具
- [ ] 安全审计和测试

#### 任务 9: 监控与告警

| 属性 | 内容 |
|------|------|
| 优先级 | P2 |
| 工作量 | 中 |

**具体任务**：
- [ ] 集成 Prometheus metrics
- [ ] 添加关键指标埋点
- [ ] 实现健康检查接口
- [ ] 告警规则配置

#### 任务 10: 配置中心化

| 属性 | 内容 |
|------|------|
| 优先级 | P2 |
| 工作量 | 中 |

**具体任务**：
- [ ] 支持 YAML 配置文件
- [ ] 支持远程配置中心
- [ ] 配置热更新能力

## 5. 迭代里程碑

| 里程碑 | 目标日期 | 交付内容 |
|--------|----------|----------|
| v0.3.0 | TBD | 流式输出 + 扩展工具 + 上下文 |
| v0.4.0 | TBD | 多租户 + 多平台通道 |
| v1.0.0 | TBD | 容器隔离 + 监控 + 配置中心 |

## 6. 日常工作流程

### 开发流程
1. 从 `main` 分支创建 feature 分支
2. 完成开发后提交 PR
3. PR 需要包含：变更摘要、测试说明、截图/日志（如有 UI）
4. 代码格式化检查通过（`gofmt`）
5. 至少一个 reviewer  approve

### 测试策略
- 单元测试：核心工具函数、危险命令拦截逻辑
- 集成测试：Agent 完整调用流程
- 手动测试：飞书通道消息收发

### 发布流程
1. 更新版本号（遵循语义化版本）
2. 更新 CHANGELOG
3. 打 Git tag
4. GitHub Release 发布

## 7. 资源与依赖

### 内部依赖
- Eino 框架更新跟进
- 飞书 SDK 更新跟进

### 外部依赖
- AI 模型服务商（OpenAI 兼容 API）
- 飞书开放平台
