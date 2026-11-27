# superAgent · Go 独立产品分阶段计划

> 目标：将 dsh-superagent 从 DeepSeek Harness 进程内插件，重写为独立的 Go 产品。
> 策略：先以现成 coding CLI（codex / claude code headless）作为 agent 运行时，Phase 0 冻结 `AgentRuntime` 接口，为自研 agent loop 预留第二实现。
> 源仓库：`/home/chr/agentsTeam/dsh-superagent-prototype`

## 总体原则

- 每一阶段不改 `core` 的领域规则；CLI 表达不了的语义在适配层做近似，并标记为自研 loop 的动机证据。
- 每个 Phase 结束写一份简短 ADR，记录放弃的语义及原因，作为 Phase 5 决策输入。
- `src/core/*` 为纯领域逻辑（不 import DSH），`tests/core-engine.spec.ts` 是迁移对照基准。

## 资产盘点

可直接带走：
- `src/core/*` 全部：Engine、Intake、Evals、Tickets、Assignments、Replies、Policy
- Store 设计：单 SQLite 文件、聚合即 JSON 行、effect 队列、outbox receipts（docs/007-architecture.md）
- Sources 主体：GitHub/Feishu 通过 spawn `gh`、`lark-cli` 子进程工作
- Prompts 组合、panel 的 React 前端、路由/订阅/授权语义

必须重建：
- Agent 运行时（session 持久化、inbox 投递、turn 事件、已读追踪、后台任务唤醒、compaction、工具沙箱）——占重建工作量约 60–70%
- 工具面：bash、文件读写、grep/glob、jobs、web、skill、todo、subagent
- 安全边界：worktree + 受限 PATH 为最低配置，容器（Docker）为正式方案
- Web 服务与 panel 托管

---

## Phase 0 · 契约冻结与骨架

- 定义 Go 模块布局：`core`（纯领域，禁止 import 任何 runtime/CLI 包）、`store`、`sources`、`runtime`、`host`（HTTP/MCP/panel）、`cmd`
- 编写 `AgentRuntime` 接口（全项目最重要的文件），覆盖能力：
  - `Ensure(sessionID, role)`
  - `Deliver(sessionID, requestID, text, mode)`
  - `Cancel`
  - `WhenIdle`
  - turn/input 事件流
  - 只表达语义，不出现 "codex/claude" 字样
- 出口标准：`core` 编译通过、接口评审定稿、CI 骨架（lint + test）就位

## Phase 1 · 领域内核移植（无 agent）

- 逐文件翻译 `src/core/*`：Trigger/Thread/Eval/Ticket/Assignment/Subscription/Policy/Engine
- SQLite store 按 docs/007-architecture.md 表设计实现，含 effect 队列与 outbox receipts
- 验收标准：`tests/core-engine.spec.ts` 用例逐条译成 Go 测试并全绿

## Phase 2 · CLI 适配器跑通最小闭环

- Go host 内嵌 MCP server，向 CLI worker 暴露 `orchestrator_report`、`orchestrator_ack`、`orchestrator_read`
  - 领域规则由 Engine 强制，不靠 prompt 自觉（不可妥协）
- worker session = CLI 进程/会话；会话 ID 映射存 kv；用 CLI resume 能力续接
- Router = 持久 CLI 会话；relay/notice 变成新一轮输入，经 MCP 调 `orchestrator_route`、`orchestrator_reply`
- 出口：手工注入 trigger → accept → CLI worker 干活 → report → router 回复，全链路走通（可无 panel）

## Phase 3 · Sources 与投递语义

- GitHub source 移植（spawn `gh`）；trigger intake、去重、订阅扇出、follow-up 归属
- 已读追踪近似策略：CLI 无法告知"消息进入某个 step"，按 docs/003-execution.md 兜底语义——投递后记 delivered，首个后续 report 或 turn 结束计为已读（与内核现有逻辑兼容，不改领域模型）
- Outbox 回复真实发到 GitHub；暂停/恢复语义接上
- 出口：真实仓库 @mention → PR → 评论 follow-up → 续作 → 结果回复，幂等可重放

## Phase 4 · 产品化外壳

- 设置与 Policy 管理、并发槽（含 human 消息专用槽）、host 重启恢复（interrupted assignment 语义）、管理 HTTP API
- Panel 二选一：内嵌现有 React 前端（Go 重实现 `/orchestrator/api`）或先做极简状态页——建议后者
- 出口：单 Go 二进制 + 内嵌 SQLite + 本地 Web，全新环境 30 分钟跑起来

## Phase 5 · 能力补齐与自研评估

- 后台 job 语义（5 秒转后台是架构命脉；CLI 不支持则 prompt 约定 + host 侧超时兜底）
- status 请求、Feishu source、容器级隔离（Docker 替代 permission preset）
- 用积累的 CLI 适配痛点清单，评审是否启动自研 agent loop；`AgentRuntime` 已在 Phase 0 冻结，自研只是第二实现
- 出口：自研 vs CLI 的决策记录（ADR），而不是直接开写

---

## 待办（下一步候选）

1. Phase 0 的 `AgentRuntime` Go 接口草案 + 每个方法与现有 DSH 语义对应表
2. Go 仓库初始化与模块布局落地
3. Phase 1 对照测试翻译清单（从 core-engine.spec.ts 逐条拆分）
