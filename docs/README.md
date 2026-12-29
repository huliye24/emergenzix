# Emergenzix / Kairos 文档入口

本目录是当前工程、研究与运维文档的入口。Emergenzix 当前的研究优先级以 [Quant Model First Doctrine](QUANT_MODEL_FIRST_DOCTRINE.md) 为准：**Build Better Quantitative Models, Not More Trading Software.** 工程和自动化是研究基础设施，经过验证的量化模型才是核心研究资产。`META_RULES.md` 仍是数据有效性与风险安全的最高约束；本页不把研究计划或任务创建描述为已完成成果。

## 建议阅读顺序

0. [QUANT_MODEL_FIRST_DOCTRINE.md](QUANT_MODEL_FIRST_DOCTRINE.md) — **研发北极星：建设更好的量化模型，而不是制造更多交易软件**
1. [META_RULES.md](META_RULES.md) — **最高元规则 M0**：未来函数、数据泄漏、风险计算错误使回测/结果无效
2. [PROJECT_OVERVIEW.md](PROJECT_OVERVIEW.md) — 项目是什么、四个系统、边界与原则
3. [CURRENT_STATUS.md](CURRENT_STATUS.md) — 2026-12-21 当前状态与未完成事项
4. [HANDOVER.md](HANDOVER.md) — 服务器、SSH、服务、检查命令、交接清单
5. [KAIROS_TESTBED.md](KAIROS_TESTBED.md) — Kairos Testbed（KTB）24 小时试验台
6. [DEVELOPMENT_WORKFLOW.md](DEVELOPMENT_WORKFLOW.md) — Codex / GPT-OSS / MCP / workloop / 测试与正式验证
7. [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md) — 四套系统成熟度、优先级、资源分配和里程碑
8. [TASK_ORCHESTRATION.md](TASK_ORCHESTRATION.md) — 任务波次、依赖、角色、并发限制和派发规则
9. [V1_ENDPOINT.md](V1_ENDPOINT.md) — 第一个版本的范围、排除项、exit criteria 和开工条件
10. [KTB_FEEDBACK_LOOP.md](KTB_FEEDBACK_LOOP.md) — 代码同步到 KTB、测试反馈、修复迭代的闭环
11. [WORKER_SUPERVISOR.md](WORKER_SUPERVISOR.md) — 4 个执行 worker + 1 个 supervisor 的调度和奖励机制
12. [STRATEGY_FACTORY.md](STRATEGY_FACTORY.md) — Game → Historical → Kairos → Live 的策略工厂、BTC/ETH 策略分散、多账户和 live 反馈闭环
13. [STRATEGY_FACTORY_DEVELOPER.md](STRATEGY_FACTORY_DEVELOPER.md) — Strategy Factory 的契约、状态机、模块、测试矩阵和 T8 任务映射
14. [ADR-015](adr/ADR-015-strategy-factory-live-policy-envelope.md) — 提案中的 owner 预授权 live policy envelope（Proposed，未启用 live）
15. [SELF_EVOLUTION_ARCHITECTURE.md](SELF_EVOLUTION_ARCHITECTURE.md) — Self-Evolving Research Engine：数据/受限 AI/训练/评估/漂移/live 反馈闭环与 T10 任务群
16. [EXECUTION_REALISM.md](EXECUTION_REALISM.md) — 执行真实性、订单簿/延迟/部分成交、冲击成本、容量、多 venue 与 T11 任务群
17. [AUTONOMOUS_TASK_CLAIM_REPORT.md](AUTONOMOUS_TASK_CLAIM_REPORT.md) — Coordinator-Reporter AI：claim/lease、worker handoff、证据报告与 T12 任务群
18. [MODEL_SERVING.md](MODEL_SERVING.md) — 模型制品、特征契约、确定性推理、shadow/canary、健康/漂移/回滚与 T13 任务群
19. [INITIAL_PAPER_RELEASE_2026-12.md](INITIAL_PAPER_RELEASE_2026-12.md) — 2026-12 初步交付物 `v1.0-paper.1`：范围、排除项、时间表和 T14 任务群
20. [TEST_CPU_LONG_RUNS.md](TEST_CPU_LONG_RUNS.md) — 测试 CPU/KTB 长时间验证：seed sweep、race soak、TLC、资源隔离与 T15 任务群
21. [GO_TEST_MATRIX.md](GO_TEST_MATRIX.md) — Go-first 运行路径、现有 Go 包测试清单、CPU/GPU/live 测试边界与 T16 任务群
22. [GO_LIVE_EXECUTION.md](GO_LIVE_EXECUTION.md) — Go 实盘执行与风险控制面：决策→风控→订单状态机→适配器→对账/审计→kill switch 与 T17 任务群
23. [MULTI_ACCOUNT_PORTFOLIO_RISK.md](MULTI_ACCOUNT_PORTFOLIO_RISK.md) — 多账户注册、单账户/跨账户风险、分配、相关性、容量、账户隔离与 T18 任务群

## KSL / KRA naming and the T93-T97 chain

- [KSL_NAMING.md](KSL_NAMING.md)
- [GITHUB_ISSUE_GPT_OSS.md](GITHUB_ISSUE_GPT_OSS.md) — GitHub issue to GPT-OSS task pipeline
- [AUTO_REPAIR_LOOP.md](AUTO_REPAIR_LOOP.md) — bounded GPT-OSS needs_fix auto-repair loop
- [T316_AUTONOMOUS_OPERATIONS.md](T316_AUTONOMOUS_OPERATIONS.md) — automation roadmap (review, merge, self-heal, timers, owner inbox, concurrency, report)
- [T317_S3_DATA_ARCHIVE.md](T317_S3_DATA_ARCHIVE.md) — two-target S3 data archive plan and task batch
- [T318_PAPER_ALPHA_MINING.md](T318_PAPER_ALPHA_MINING.md) — AlphaGen/Alpha2/AlphaFormer paper-derived KRA methods and cards
- [T319_PAPER_DIGESTION.md](T319_PAPER_DIGESTION.md) — paper digestion: claims, replication, crypto adaptation, ablations, KRA decisions
- [T320_CRYPTO_ALPHA_PILOT.md](T320_CRYPTO_ALPHA_PILOT.md) — first reproducible crypto alpha pilot (paper methods -> KRA/Paper)
- [T321_STRATEGY_LIBRARY.md](T321_STRATEGY_LIBRARY.md) — strategy library 37, 2 active slots, weekly batch
- [T322_BULL_TREND_CHALLENGER.md](T322_BULL_TREND_CHALLENGER.md) — bull/trend regime challenger batch
- [T323_CONSENSUS_REFLEXIVITY.md](T323_CONSENSUS_REFLEXIVITY.md) — BTC long / ETH short consensus-divergence-reflexivity research
- [T324_TREND_PERSISTENCE.md](T324_TREND_PERSISTENCE.md) — trend persistence, noise materiality, pullback tolerance, terminal wealth and capital survival
- [T326_JIANGLIU_EXPERIMENT_BATTERY.md](T326_JIANGLIU_EXPERIMENT_BATTERY.md) — recurring SN8/SN50/SN10, Bull/Bear asymmetry, trend-persistence, negative-control and feedback experiments
- [T327_JIANGLIU_POSITION_MANAGEMENT_LAB.md](T327_JIANGLIU_POSITION_MANAGEMENT_LAB.md) — position sizing, pyramiding, exposure reduction, stops, profit realization, runner persistence and portfolio validation
- [QUANT_MODEL_FIRST_DOCTRINE.md](QUANT_MODEL_FIRST_DOCTRINE.md) — research priority, AI role, MATLAB → Python → Go gates and model promotion rules
- [T328 mathematical laboratory program](https://github.com/huliye24/emergenzix/issues/1488) — Jiangliu mathematical modeling and validation plan
- [T331 24H Market State Runtime](https://github.com/huliye24/emergenzix/issues/1499) — read-only market-state runtime foundation; implementation remains gated by model validation
- [KRA_SOURCE_UNIFICATION.md](KRA_SOURCE_UNIFICATION.md) — manual + AI-generated KRA source unification (existing cards)
- [KRA_EXISTING_LIBRARY.md](KRA_EXISTING_LIBRARY.md) — existing theories and strategies catalog for KRA — manual + AI-generated KRA source unification (existing cards)
- [KHS_DEPLOYMENT.md](KHS_DEPLOYMENT.md) — KHS historical simulator node deployment status
- [CLOUD_HOSTS.md](CLOUD_HOSTS.md) — current 2 GPU + 6 CPU Elastic IP/host map
- [GPT_OSS_CLUSTER.md](GPT_OSS_CLUSTER.md) — two-A10 GPT-OSS-20B TP=2 Ray cluster and model-only cleanup
- [PAPER_DEPLOYMENT.md](PAPER_DEPLOYMENT.md) — Kairos Paper migration to the sixth CPU node — canonical names: **KSL** (Kairos Strategy Loop), **KRA** (Kairos Research Arena), KTB, Kairos Paper, Emergenzix; host roles and handoff boundaries
- [T93_HORIZON_SEARCH.md](T93_HORIZON_SEARCH.md) — 1m/5m/15m/tick/orderbook horizon search and per-symbol selection
- [T94_CLOSED_LOOP_STRATEGY.md](T94_CLOSED_LOOP_STRATEGY.md) — four-system closed-loop strategy production
- [T95_LIVE_GRADUATION.md](T95_LIVE_GRADUATION.md) — owner-approved live graduation and rollback
- [T96_RUNTIME_FABRIC.md](T96_RUNTIME_FABRIC.md) — isolated four-host research runtime, with KRA on `kairos-arena-01`
- [T97_FIRST_LIVE_PILOT.md](T97_FIRST_LIVE_PILOT.md) — first owner-approved live canary
- [T98_KSL_PRODUCTION_OPERATIONS.md](T98_KSL_PRODUCTION_OPERATIONS.md) — KSL ledger, owner queue, fleet, budget and production operations
- [T99_KSL_PORTFOLIO_ROLLOUT.md](T99_KSL_PORTFOLIO_ROLLOUT.md) — multi-candidate campaign, per-symbol portfolio shortlist and staged fleet rollout
- [T100_KSL_V1_RELEASE.md](T100_KSL_V1_RELEASE.md) — KSL v1.0 scope, preflight, release manifest and owner signoff
- [T101_KSL_IMPROVEMENT_LOOP.md](T101_KSL_IMPROVEMENT_LOOP.md) — KIL daily micro-improvement loop with Improver/Verifier agents
- [T102_KSL_DAILY_OPERATIONS.md](T102_KSL_DAILY_OPERATIONS.md) — KSL daily operations cadence for KRA/KIL/KTB/Kairos/Paper duty shifts
- [T103_KSL_DUTY_ACTIVATION.md](T103_KSL_DUTY_ACTIVATION.md) — duty manifest, read-only probes, receipts, missed-shift detection and timer activation
- [T156_NIGHT_DEVELOPMENT.md](T156_NIGHT_DEVELOPMENT.md) — night-safe micro development batch (no real-time long tests or live)
- [T157_NIGHT_DEVELOPMENT_2.md](T157_NIGHT_DEVELOPMENT_2.md) — night-safe micro development batch 2
- [T158_NIGHT_OPERATIONS.md](T158_NIGHT_OPERATIONS.md) — night shift operations and maintenance templates
- [T235_HORIZONTAL_TECH_RESEARCH.md](T235_HORIZONTAL_TECH_RESEARCH.md) — cross-system horizontal technical research batch
- [T236_HORIZONTAL_TECH_RESEARCH_2.md](T236_HORIZONTAL_TECH_RESEARCH_2.md) — horizontal technical research 2 (schema, backup, observability, cache, conservation, AI boundary, performance, contracts)
- [T237_HORIZONTAL_TECH_RESEARCH_3.md](T237_HORIZONTAL_TECH_RESEARCH_3.md) — horizontal technical research 3 (permissions, audit, data quality, build reproducibility, backpressure, leases, fairness, fuzz)
- [T238_DEEP_DETAIL_OPTIMIZATION.md](T238_DEEP_DETAIL_OPTIMIZATION.md) — measured deep-detail micro-optimization batch
- [T239_DEEP_DETAIL_OPTIMIZATION_2.md](T239_DEEP_DETAIL_OPTIMIZATION_2.md) — deep-detail optimization batch 2
- [T240_DEEP_DETAIL_OPTIMIZATION_3.md](T240_DEEP_DETAIL_OPTIMIZATION_3.md) — deep-detail optimization batch 3
- [T241_DEEP_DETAIL_OPTIMIZATION_4.md](T241_DEEP_DETAIL_OPTIMIZATION_4.md) — deep-detail optimization batch 4
- [T242_DEEP_DETAIL_OPTIMIZATION_5.md](T242_DEEP_DETAIL_OPTIMIZATION_5.md) — deep-detail optimization batch 5 (concurrency/read paths)
- [T243_OPTIMAL_STOPPING_37.md](T243_OPTIMAL_STOPPING_37.md) — KOS 37% optimal-stopping contract and integration
- [T244_KOS_RULE_SYSTEMS.md](T244_KOS_RULE_SYSTEMS.md) — KOS rule-family registry (Secretary, Bandit, SPRT, CUSUM, Multiple, VOI)
- [T245_KOS_ADVANCED_RULES.md](T245_KOS_ADVANCED_RULES.md) — KOS advanced rules (Bayes, contextual bandit, racing, BOCPD, EVSI, calibration, Pareto)
- [T246_HORIZONTAL_TECH_RESEARCH_4.md](T246_HORIZONTAL_TECH_RESEARCH_4.md) — horizontal research 4 (trace, drift, kill switch, recovery, quota, retention, topology, telemetry)
- [T247_HORIZONTAL_TECH_RESEARCH_5.md](T247_HORIZONTAL_TECH_RESEARCH_5.md) — horizontal research 5 (calendar, SBOM, egress, attestation, sandbox, migration, incident replay, policy)
- [T248_HORIZONTAL_TECH_RESEARCH_6.md](T248_HORIZONTAL_TECH_RESEARCH_6.md) — horizontal research 6 (PIT join, CAS, quorum, identity, randomization, fault injection, model provenance, disclosure)
- [T249_CAUSAL_EXPERIMENTAL_VALIDITY.md](T249_CAUSAL_EXPERIMENTAL_VALIDITY.md) — causal/experimental validity (DAG, DID, synthetic control, IV/RDD, sensitivity, transport, selection, claim ledger)
- [T250_DAILY_OPERATIONS.md](T250_DAILY_OPERATIONS.md) — daily operations/maintenance templates (T250.1-T250.8)
- [T251_WEEKLY_MONTHLY_OPERATIONS.md](T251_WEEKLY_MONTHLY_OPERATIONS.md) — weekly/monthly maintenance and operations templates
- [T252_VERTICAL_ARCHITECTURE.md](T252_VERTICAL_ARCHITECTURE.md) — vertical architecture chain (KRA -> KSL -> KTB -> Paper -> KIL -> KOS -> owner)
- [T253_VERTICAL_DEPLOYMENT_RECOVERY.md](T253_VERTICAL_DEPLOYMENT_RECOVERY.md) — vertical deployment/recovery chain (KHS, Paper migration, A10 model-only, admission, incident loop, scorecard, owner gate)
- [T254_VERTICAL_LIFECYCLE.md](T254_VERTICAL_LIFECYCLE.md) — strategy lifecycle vertical (family, KRA tournament, soak, Paper forward, KIL, knowledge, owner gate)
- [T255_VERTICAL_KOS_RUNTIME.md](T255_VERTICAL_KOS_RUNTIME.md) — vertical KOS decision runtime (input, decision, ledger, harness, adapters, adversarial, owner report)
- [T256_VERTICAL_RISK_EXECUTION.md](T256_VERTICAL_RISK_EXECUTION.md) — vertical risk/execution safety chain (Paper only, no live)
- [T257_ENGINEERING_DATA_FOUNDATION.md](T257_ENGINEERING_DATA_FOUNDATION.md) — engineering data inventory, importer, quality, resampling, gaps, manifest, split, readiness
- [T258_ENGINEERING_DATA_ACQUISITION.md](T258_ENGINEERING_DATA_ACQUISITION.md) — engineering data adapters, gaps, backfill, reconciliation, dataset build, owner acquisition runbook
- [T259_ENGINEERING_FEATURES.md](T259_ENGINEERING_FEATURES.md) — engineering feature/label pipeline (catalog, basic features, labels, manifest, PIT, parity, cache, readiness)

## 当前一句话状态

```text
实盘：State64 v1 自动开仓已按 owner 授权启用（32 个趋势对齐状态）；当前 0 持仓、0 挂单；T5.4 通用 readiness 仍未通过
State64：BTC/ETH = 001010（趋势对齐，允许）；等待下一个新 4h bar
策略证据：旧 State64 ladder 与新 breakout 候选均未通过 OOS
Kairos Testbed：kairos-testbed-01，24h 调度器运行中
正式验证：RiskKernel.tla 已通过 TLC
```

## KRA / Kairos Strategy Loop status

```text
2026-12-22: KRA (Kairos Research Arena) deployed on kairos-arena-01; deterministic game CLI and 1M seed sweep running.
KSL (Kairos Strategy Loop) overall is not complete; KTB is separate; no automatic live promotion or live key access.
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
