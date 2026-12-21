# Emergenzix / Kairos 文档入口

本目录是当前工程与运维文档的入口。**当前状态以本页链接的文档为准**；`docs/plans/`、`docs/research/`、旧 `README.md` 中的研究与历史阶段说明仍保留，但不应单独用来判断实盘状态。

## 建议阅读顺序

1. [PROJECT_OVERVIEW.md](PROJECT_OVERVIEW.md) — 项目是什么、四个系统、边界与原则
2. [CURRENT_STATUS.md](CURRENT_STATUS.md) — 2026-12-21 当前状态与未完成事项
3. [HANDOVER.md](HANDOVER.md) — 服务器、SSH、服务、检查命令、交接清单
4. [KAIROS_TESTBED.md](KAIROS_TESTBED.md) — Kairos Testbed（KTB）24 小时试验台
5. [DEVELOPMENT_WORKFLOW.md](DEVELOPMENT_WORKFLOW.md) — Codex / GPT-OSS / MCP / workloop / 测试与正式验证
6. [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md) — 四套系统成熟度、优先级、资源分配和里程碑
7. [TASK_ORCHESTRATION.md](TASK_ORCHESTRATION.md) — 任务波次、依赖、角色、并发限制和派发规则
8. [V1_ENDPOINT.md](V1_ENDPOINT.md) — 第一个版本的范围、排除项、exit criteria 和开工条件
9. [KTB_FEEDBACK_LOOP.md](KTB_FEEDBACK_LOOP.md) — 代码同步到 KTB、测试反馈、修复迭代的闭环
10. [WORKER_SUPERVISOR.md](WORKER_SUPERVISOR.md) — 4 个执行 worker + 1 个 supervisor 的调度和奖励机制

## 当前一句话状态

```text
实盘：关闭，0 持仓、0 挂单
State64：BTC/ETH = 000000，entry_states 为空
策略证据：旧 State64 ladder 与新 breakout 候选均未通过 OOS
Kairos Testbed：kairos-testbed-01，24h 调度器运行中
正式验证：RiskKernel.tla 已通过 TLC
```

## 相关但非“当前状态”入口

- [ARCHITECTURE.md](ARCHITECTURE.md) — 产品/研究架构的较长背景
- [SERVERS.md](SERVERS.md) — 节点清单的早期版本；以 HANDOVER.md 为准
- [RISK_RULES.md](RISK_RULES.md) — 历史风险规则与暂停说明；当前有效配置见 CURRENT_STATUS.md
- [plans/ENGINEERING_SEQUENCE.md](plans/ENGINEERING_SEQUENCE.md) — W0–W7 工程顺序
- [plans/DEEP_ENGINEERING_PROGRAM.md](plans/DEEP_ENGINEERING_PROGRAM.md) — 工程原则
- [plans/HISTORICAL_SIMULATION_PLATFORM.md](plans/HISTORICAL_SIMULATION_PLATFORM.md) — 历史模拟门禁与失败记录
- [plans/CONSENSUS_PHASE_ENGINE.md](plans/CONSENSUS_PHASE_ENGINE.md) — 阶段研究与失败结果
- [AGENTS.md](../AGENTS.md) — 仓库协作规则
