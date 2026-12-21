# 项目任务编排（Task Orchestration）

本文件是当前唯一的工作派发计划。它只规定“谁做什么、依赖什么、做到什么程度算完成”，不代替实现细节和架构裁决。

统一任务卡目录：[`ops/orchestration/tasks/`](../ops/orchestration/tasks/README.md)（17 张任务卡，命名 `<TaskID>-<slug>.md`）。

v1.0 范围与终点见 [V1_ENDPOINT.md](V1_ENDPOINT.md)；v1 已冻结，不再无限追加任务。

云端主副本（AI worker / Codex 所在节点）：

```text
kairos-r1:/data/kairos-lab/emx-platform/ops/orchestration/
```

本地 Windows 是编辑工作副本；Kairos Testbed 只执行长任务，不是任务编排主副本。

## 0. 自主测试与项目管理

```text
GPT-OSS worker 负责写代码、同步 KTB、运行测试、读取反馈和有限修复
KTB-RUNNER 负责执行测试任务
ARCH 不参与每次测试运行，只在用户询问时汇报里程碑/阻塞
最终 v1 完成时由 ARCH/VERIFIER 执行 T7.1 统一验收
```

禁止：

```text
不要把每次测试失败都升级给 ARCH
不要让 GPT-OSS 自动 merge
不要让 GPT-OSS 自动启用 live
不要把中间 worker 的自报当作最终验收
```

## 1. 编排原则

```text
先共享验证底座，再 Historical，再 Paper，最后 Live
Game Simulator 作为研究杠杆低优先级并行
一个文件同一时间只能有一个写入者
所有 Agent 使用独立 worktree
worker 不 merge、不改实盘、不创建 live 授权
所有任务必须有验收命令或可审查产物
所有 live 任务默认 blocked，除非账户所有者明确授权
```

## 2. 角色

| 角色 | 职责 |
|---|---|
| `SUPERVISOR` | 监控 4 个执行 worker、心跳、队列派发、超时、重试、奖励计分 | 
| `ARCH` | 架构裁决、任务拆解、diff 审查、合并/拒绝 |
| `WORKER-CORE` | Go core、风险、CI、traceability |
| `WORKER-HIST` | Historical 研究、数据、回放 |
| `WORKER-PAPER` | Paper/Kairos 基础设施 |
| `WORKER-GAME` | Trading Game Simulator 研究原型 |
| `VERIFIER` | 独立跑测试、TLC、回放、检查产物 |
| `KTB-RUNNER` | 在 kairos-testbed-01 运行长任务 |
| `LIVE-OPS` | 只读监控；只有明确授权后才执行 live 变更 |

## 3. 资源与并发

```text
Live CPU（moodify-cpu）
  只读监控/dry-run
  不跑开发任务、不跑长测试

KTB（kairos-testbed-01）
  16 vCPU / 61 GiB / 984G
  同一时间允许 1 个重型 soak
  回放/TLC 可串联执行，不并行重型任务

GPU A10
  GPT-OSS / Codex / 推理
  4 个执行 worker + 1 个 supervisor
  vLLM max-num-seqs = 8
```

AI worker 约束：

```text
4 个执行 worker + 1 个 supervisor，最多 5 个 active worker
supervisor 每 30 秒 heartbeat/队列检查
任务必须不同文件/不同 worktree
不并行修改 risk/state/config
每个任务最多 2 次 attempt
没有 ready 任务 → standby，不制造 busywork
失败升级给 ARCH，不自动扩大范围
奖励按验收结果计分，见 WORKER_SUPERVISOR.md / rewards.json
```

## 4. 当前任务波次

### Wave 0 — 共享验证底座（P0）

| ID | 任务 | 依赖 | 状态 | 验收 |
|---|---|---|---|---|
| `T0.1` | W1a 风险测试分支审查/合并 | 无 | **review** | 审查 `agent/w1a-micro@8399275`；go test/vet；diff 无越界 |
| `T0.2` | W1c invariant → spec → test → code traceability + CI | T0.1, W1b | **blocked** | traceability 文档；CI/脚本能跑 go test、TLC |
| `T0.3` | KTB 任务队列/artifact manifest/心跳 | 无 | **ready** | 每任务有 run_id、日志、产物；调度器可恢复；不重叠重型任务 |
| `T0.4` | 微信告警修复或备用通知通道 | 无 | **ready** | 实际发送成功并有失败重试/降级；不得伪造送达 |
| `T0.5` | 交接文档与运行手册 | 无 | **done** | `docs/README.md` 等文档已提交 |

代码同步到 KTB、运行测试、生成反馈、再生成有限修复任务的闭环由 `T0.6`（同步/测试/反馈）和 `T0.7`（反馈/修复迭代）承担，详见 [KTB_FEEDBACK_LOOP.md](KTB_FEEDBACK_LOOP.md)。

`T0.8` 是 supervisor 实现任务：监控 4 个执行 worker、心跳、队列派发、超时重试和 reward ledger，规则详见 [WORKER_SUPERVISOR.md](WORKER_SUPERVISOR.md)。

### Wave 1 — Historical Simulation（P1）

| ID | 任务 | 依赖 | 状态 | 验收 |
|---|---|---|---|---|
| `T1.1` | 新策略假设 + 因果历史回放（不是给旧策略调参） | T0.1 | **ready** | 固定 train/OOS、成本/滑点、OOS 报告；没有优势则明确失败 |
| `T1.2` | 历史数据缓存、manifest、hash、更新流程 | 无 | **ready** | 数据可复现；KTB 离线可跑；不依赖实盘 key |
| `T1.3` | promotion gate 自动化 | T1.1 有正 OOS + T1.2 | **blocked** | 任何策略不得跳过历史门禁 |
| `T1.4` | 已知失败案例归档 | 无 | **ready** | 旧 ladder、breakout v2、phase gate 的失败证据可追溯 |

### Wave 2 — Paper / Kairos（P1，在策略证据后推进）

| ID | 任务 | 依赖 | 状态 | 验收 |
|---|---|---|---|---|
| `T2.1` | Paper account / position / order 模型 | T0.1, T0.2 | **blocked** | 可重放、可对账、无真实资金 |
| `T2.2` | Forward runner + fill/slippage/latency 模型 | T2.1 | **blocked** | 与历史假设一致；异常 fail closed |
| `T2.3` | Paper 监控 + promotion 报告 | T2.2 | **blocked** | 24h 监控、停止条件、报告 artifact |
| `T2.4` | Paper 与 KTB 长任务集成 | T2.2, T0.3 | **blocked** | 长任务有 deadline/checkpoint/artifact |

### Wave 3 — Trading Game Simulator（P2 研究）

| ID | 任务 | 依赖 | 状态 | 验收 |
|---|---|---|---|---|
| `T3.1` | 统一 consensus game runner / schema | T0.1 | **backlog** | 可复现实验、可输出策略假设 |
| `T3.2` | 游戏假设输送到 Historical | T3.1, T1.1 | **backlog** | 每个假设有 falsifiable 回放 |

### Wave 4 — Live / Emergenzix（P3，冻结）

| ID | 任务 | 依赖 | 状态 | 验收 |
|---|---|---|---|---|
| `T4.1` | Live 只读监控/对账维护 | 无 | **owner-maintenance** | 无新开单；只读账户、持仓、止损、告警 |
| `T4.2` | Live 自动循环/开单 | T1.3, T2.3, T0.4 + 所有者明确授权 | **blocked** | 未授权前不得开始 |

## 5. 当前派发顺序

```text
第一批（现在可派）：
  T0.4 告警修复
  T0.1 架构审查（人工/ARCH）
  T1.2 历史数据缓存/manifest
  T1.4 失败案例归档

第二批（T0.1 完成后）：
  T0.2 traceability + CI
  T1.1 新策略研究

第三批（T1.1 有正 OOS 后）：
  T1.3 promotion gate
  T2.1/T2.2 Paper 基础设施

Live 不进入默认队列。
```

## 6. 每个任务的最小任务卡格式

```text
ID:
系统:
目标:
依赖:
允许修改文件:
禁止修改:
验收命令/证据:
资源:
worktree:
状态:
```

任务卡放在：

```text
/data/kairos-lab/emx-work/.tasks/
```

worker 必须通过 workloop direct 模式运行，不自动 merge。

## 7. 当前已知阻塞

```text
W1a 分支尚未合并
W1c traceability/CI 未完成
微信告警通道 prepare failed
历史策略没有 OOS 优势
KTB 目前只有基础 24h 循环，缺 queue/manifest/health
Paper 系统未完整
Live 必须保持 disabled
```

## 8. 条件式推进：假设 T0.1 完成

当 `T0.1`（W1a 审查/合并）被 ARCH 标记为 `done` 后，按以下顺序解锁：

```text
主任务：T0.2  W1c traceability + CI
并行候选：T1.1 Historical 新策略研究
仍阻塞：T1.3 / T2.1–T2.4 / T4.2
```

派发规则：

```text
先派发 T0.2 给 WORKER-CORE
T1.1 可在 worker 容量允许时并行给 WORKER-HIST
T0.2 未完成前不派发 T2.1
T1.1 没有正 OOS 前不派发 T1.3
任何情况下不派发 T4.2
```

注意：这只是条件计划，不代表 `T0.1` 已真实完成。任务板当前仍将 `T0.1` 标为 `review`，并保留 `T0.2` 的 blocked 状态，直到 ARCH 确认。

## 9. 假设当前 17 项完成后的 Wave 5

开发完成不等于上线授权。当前 Waves 0–4 全部完成后，下一波不是直接 live，而是发布与运行验证：

| ID | 任务 | 依赖 | 状态 |
|---|---|---|---|
| `T5.1` | Paper 30 天 forward campaign | T2.3, T2.4 | blocked |
| `T5.2` | Release pipeline / 可复现打包 | T0.2, T0.3, T1.2 | blocked |
| `T5.3` | Observability / incident drills | T0.3, T0.4, T5.1 | blocked |
| `T5.4` | Live readiness gate + owner authorization | T1.3, T2.3, T0.4, T5.1 | blocked，owner gate |
| `T5.5` | Manual-approval live canary | T5.4 | blocked，no auto loop |
| `T5.6` | Portfolio risk / multi-strategy allocation | T1.3, T2.3, T5.1 | blocked |

下一波首个任务：

```text
T5.1 Paper 30-day forward campaign
```

派发规则：

```text
T5.1/T5.2/T5.3 可在前置完成后进入队列
T5.4 是 owner gate，不能由 worker 自动通过
T5.5 只有 T5.4 通过后存在，且仍是 manual approval，不是自动循环
T4.2 依赖 T5.5，保持 blocked
```

## 10. 假设 Wave 0–5 完成后的下一任务：T6.1

当前 Waves 0–5 全部完成后，下一项重点补齐 Trading Game Simulator：

```text
T6.1 Trading Game Simulator reproducible runner and hypothesis export
角色：WORKER-GAME
依赖：T3.1、T3.2、T5.2
资源：KTB
优先级：P2
```

验收：

```text
可复现的 seeded simulator run
manifest / artifacts
至少导出一个可由 Historical 证伪的假设
测试通过
不触碰 live
```

## 11. 假设 T6.1 完成后的任务：T6.2

当 `T6.1` 完成、Game Simulator 能输出可证伪假设后，下一项是：

```text
T6.2 Strategy evidence registry and promotion audit
角色：WORKER-CORE
依赖：T1.3、T2.3、T5.2
资源：KTB
优先级：P2
```

任务内容：

```text
统一策略版本记录
关联 Game / Historical / Paper / Live 证据
记录 historical/paper run hash 和状态
强制 promotion 状态机
不自动授予 live
```

## 12. 变更规则

- 任何新任务必须先进入本表并标注依赖。
- 任何 task 状态变化由 ARCH 或 VERIFIER 记录，不由 worker 自行宣称完成。
- 任何 live 相关任务不得通过普通 worker 队列派发。
- 任务失败时只升级，不自动放宽验收或风险限制。
