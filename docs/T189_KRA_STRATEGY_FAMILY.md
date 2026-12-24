# T189 · KRA 从原型培育专用子策略与新一代

[整体架构](T187_T197_GAME_MASTER_EVOLUTION.md) · v1.0-paper.1 · 离线研究与模拟

T36 和 T37 处理赛季换代。本组跨多个赛季保存策略家族，区分可调参数、条件分支和核心机制改变。母策略保留原有身份。孩子继承研究动机，不能继承业绩、风险资格或样本外通过状态。

| 任务 | 交付 | 前置 |
|---|---|---|
| [T189.1](../ops/orchestration/tasks/T189.1-root.md) | 登记一个策略家族最初想利用的机制 | 无 |
| [T189.2](../ops/orchestration/tasks/T189.2-taxonomy.md) | 区分参数修订、专用分支和机制换代 | 无 |
| [T189.3](../ops/orchestration/tasks/T189.3-specialist.md) | 由重复失败提出限定情形的子策略 | 无 |
| [T189.4](../ops/orchestration/tasks/T189.4-inheritance.md) | 限制子代能继承的材料 | 无 |
| [T189.5](../ops/orchestration/tasks/T189.5-duplicates.md) | 拦截改名、轻微改参导致的伪创新 | 无 |
| [T189.6](../ops/orchestration/tasks/T189.6-branch.md) | 为旧版本保留可重新参赛的位置 | 无 |
| [T189.7](../ops/orchestration/tasks/T189.7-family.md) | 交付原型、子策略和新机制的谱系清单 | T189.1、T189.2、T189.3、T189.4、T189.5、T189.6、T188.7 |
| [T189.8](../ops/orchestration/tasks/T189.8-genealogy.md) | 复验一次失败如何长出两种不同的候选 | T189.7 |

## Unified source update (2026-12-23)

Manual (`source_kind=manual`, including read-only live snapshots) and AI-generated
(`source_kind=ai_generated`) strategies enter the same KRA family, tournament,
historical validation and Kairos Paper loop. Preserve each immutable original
definition and evolution record; score source-blind; retain failed arms. Live
remains paused/no live order authority. Seed:
`/data/kairos-lab/arena/inputs/kra_live_strategy_snapshot_20261223.json`.
See [KRA_SOURCE_UNIFICATION.md](KRA_SOURCE_UNIFICATION.md). No new task cards.
