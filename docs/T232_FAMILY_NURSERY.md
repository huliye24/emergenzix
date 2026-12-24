# T232 · 按机制和稳健范围培育策略家族

[总架构](T227_T234_RESEARCH_CYCLE.md) · [修复依据](T227_REPAIR_INDEX.md)

复用 T189 的家族身份与 T203–T204 的分支逻辑。以 BTC 的共识延续与拥挤反转两种解释为起点，ETH 独立立项。研究重点是分支为何有效、有效范围有多宽、何时应放弃，不按单个最高收益参数选拔。

## [T232.1 · KRA 冻结家族中可变与不可变的部分](../ops/orchestration/tasks/T232.1-genome.md)

依赖 T189.1

绑定母版机制、可变算子、参数单位、方向、风险上限与放弃条件。改变核心失效条件时另立机制。验证改名不换代，改参数不能继承验证资格。

## [T232.2 · KRA 在看收益前生成母版邻近参数对照](../ops/orchestration/tasks/T232.2-neighborhood.md)

依赖 -

按参数单位、离散步长及约束生成双侧扰动与原值。边界不对称要记录，重复舍入合并，单点没有有效邻域则不能声称稳健。所有尝试纳入家族账。

## [T232.3 · KRA 识别平稳有效区域与孤立峰值](../ops/orchestration/tasks/T232.3-plateau.md)

依赖 -

按同一预登记窗口统计相邻参数的配对净差、最差邻点、连通范围及成本压力。最优点很高但相邻点全负时降级。不得删除失败或缺失格点美化曲面。

## [T232.4 · KRA 检查盈利来自理论还是碰巧同向敞口](../ops/orchestration/tasks/T232.4-mechanism.md)

依赖 -

在给定研究赛程逐一移除共识、分化或时钟信息，设置保持方向、频率和持有期分布的对照。无法匹配则标未知。删除核心后优势不变不得声称发现了该机制。

## [T232.5 · KRA 给专用分支扣除等待和错过行情的代价](../ops/orchestration/tasks/T232.5-specialist.md)

依赖 -

在完整机会集合中同时列出分支覆盖率、错过收益、避免损失、空仓时长及误触发。对照母版和同频简单过滤器。只靠少做交易改善胜率不能直接晋级。

## [T232.6 · KRA 用预先冻结的双因素组合检验交互](../ops/orchestration/tasks/T232.6-cross.md)

依赖 -

用母版、仅改入场、仅改退出和同时改动四组同窗实验分离两项主效应与交互。若单项都好但组合恶化则禁止直接拼接。少一组时只报已观察差异。

## [T232.7 · KRA 决定继续培育、缩小范围、休眠或另立家族](../ops/orchestration/tasks/T232.7-nursery.md)

依赖 T232.1, T232.2, T232.3, T232.4, T232.5, T232.6, T189.7

输出子代动作、证据出处、最小反例、必须新增的独立样本和剩余预算。向已有家族目录交付，原始母版不可变。任何结果均无自动交易资格。

## [T232.8 · KRA 用筛选偏差挑战家族评审](../ops/orchestration/tasks/T232.8-challenge.md)

依赖 T232.7

构造高胜率负净收益、孤峰、相邻稳健、单次暴涨主导、机制移除无差异、组合互损及零候选七组固定输入。逐一核对理由和后续研究动作，缺数据不得默认通过。

## Unified source update (2026-12-23)

Manual (`source_kind=manual`, including read-only live snapshots) and AI-generated
(`source_kind=ai_generated`) strategies enter the same KRA family, tournament,
historical validation and Kairos Paper loop. Preserve each immutable original
definition and evolution record; score source-blind; retain failed arms. Live
remains paused/no live order authority. Seed:
`/data/kairos-lab/arena/inputs/kra_live_strategy_snapshot_20261223.json`.
See [KRA_SOURCE_UNIFICATION.md](KRA_SOURCE_UNIFICATION.md). No new task cards.
