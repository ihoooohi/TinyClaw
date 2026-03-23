# Repository Guidelines

## 项目结构与模块组织
`cmd/` 存放可直接运行的入口：`main.go` 用于本地 CLI 模式，`feishu_channel_test/` 用于飞书通道连通性验证，`feishu_gateway_test/` 用于网关流程测试。核心代码位于 `internal/`：`agent/` 负责构建 Eino ReAct Agent，`channel/` 定义消息通道及飞书实现，`config/` 负责环境变量配置加载，`gateway/` 负责消息编排，`tool/` 存放内置工具，如命令执行工具。集成风格测试位于 `test/`。

## 构建、测试与开发命令
请使用 `go.mod` 中声明的 Go 1.25.4。

- `go run ./cmd`：启动本地交互式 Agent。
- `go run ./cmd/feishu_channel_test`：检查飞书通道是否可用。
- `go run ./cmd/feishu_gateway_test`：运行飞书网关入口。
- `go test ./...`：执行整个模块的测试。
- `gofmt -w ./cmd ./internal ./test`：提交前统一格式化 Go 代码。

运行 Agent 或网关前需要设置环境变量：`TINYCLAW_API_KEY`、`TINYCLAW_BASE_URL`。如需启用飞书模式，还需设置 `FEISHU_APP_ID`、`FEISHU_APP_SECRET`。

## 代码风格与命名约定
遵循 Go 默认风格，使用 `gofmt` 和制表符缩进。包名保持小写并按职责拆分，例如 `agent`、`gateway`、`tool`。导出标识符使用 PascalCase，如 `NewAgent`；非导出函数使用 camelCase，如 `execCommand`。新增业务代码优先放在 `internal/`，只有可执行入口放在 `cmd/`。

## 测试规范
测试使用标准库 `testing`。跨模块或集成测试可放在 `test/`，包内测试可按需与源码放在同目录。测试函数命名采用 `TestXxx`，名称应直接表达行为，例如 `TestAgentWithTool`。若测试依赖真实模型接口或飞书环境，请在测试说明或 PR 描述中写清所需环境变量。

## 提交与 Pull Request 规范
现有提交记录多使用简短的祈使句主题，例如 `docs: refactor bilingual README and add MIT license`、`[feat] add gateway`、`[fix] fix model's name`。建议统一使用清晰的前缀风格，并将标题控制在约 72 个字符以内。

Pull Request 应包含变更摘要、所需环境变量、已执行的验证命令；若修改飞书交互行为，附上截图或关键日志。有关联问题时请补充 issue 链接。

## 安全与配置提示
不要提交 API Key 或应用密钥。修改 [internal/tool/exec.go](/Users/ihoo/GolandProjects/ClawPrj/TinyClaw/internal/tool/exec.go) 时应保持保守，尽量保留危险命令拦截、超时控制和输出长度限制，除非有明确且充分的理由调整。

## 文档索引
需要特定信息时，请查阅 `docs/` 目录下的对应文档：

| 需要的信息 | 文档位置 |
|------------|----------|
| 系统架构、技术栈、模块设计 | [docs/架构设计/ARCHITECTURE.md](docs/架构设计/ARCHITECTURE.md) |
| 用户群体、功能需求、产品路线图 | [docs/产品需求/PRODUCT.md](docs/产品需求/PRODUCT.md) |
| 当前进度、迭代任务、里程碑 | [docs/执行计划/PLAN.md](docs/执行计划/PLAN.md) |
| 已知问题、安全风险、技术债务 | [docs/技术债务/TECH_DEBT.md](docs/技术债务/TECH_DEBT.md) |
