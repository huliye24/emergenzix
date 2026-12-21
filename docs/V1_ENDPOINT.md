# Emergenzix v1.0 — Verified Paper Release

日期：2026-12-21

## 1. 终点定义

**v1.0 的终点不是“自动赚钱”，而是一个已验证、可复现、可审计的研究到 Paper 平台。**

```text
v1.0 = Verified Paper Release
```

它包含四套系统的第一版可交付形态：

```text
Trading Game Simulator：可复现实验 runner + 可证伪假设导出
Historical Simulation：因果回放 + 数据/证据/manifest + OOS gate
Paper / Kairos：paper account + forward runner + 7 天 forward + 监控
Live / Emergenzix：只读监控 + readiness gate；没有自动实盘
```

Live 自动下单、live canary、30 天 paper、portfolio multi-strategy 都明确不在 v1.0。

## 2. v1.0 范围

### 纳入 v1.0

```text
共享底座：
  T0.1 W1a 审查/合并
  T0.2 W1c traceability + CI
  T0.3 KTB queue/artifact/heartbeat
  T0.4 告警通道
  T0.6 KTB 代码同步/测试反馈
  T0.7 反馈驱动的有限修复迭代
  T0.8 Worker supervisor / heartbeat / reward ledger
  T0.5 文档与交接

Historical：
  T1.1 新策略假设与因果回放
  T1.2 数据缓存/manifest
  T1.3 historical promotion gate
  T1.4 失败证据归档

Paper：
  T2.1 paper account/position/order
  T2.2 forward runner/fill 模型
  T2.3 paper monitor/promotion report
  T2.4 paper + KTB 集成

Game Simulator：
  T3.1 统一 consensus game runner
  T3.2 假设输送到 Historical
  T6.1 可复现实验 runner + 假设导出

发布/治理：
  T5.1 Paper 7-day forward campaign
  T5.2 发布流水线/可复现打包
  T5.3 可观测性/故障演练
  T5.4 Live readiness gate（只读，owner gate）
  T6.2 策略证据 registry/promotion audit
  T7.1 统一最终验收和全量测试
```

### 明确不纳入 v1.0

```text
T4.2 Live 自动循环
T5.5 Manual-approval live canary
T5.6 Portfolio / multi-strategy risk
30 天 paper forward
真实 live 订单
```

## 3. v1.0 Exit Criteria

只有全部满足，才宣布 v1.0：

```text
1. v1.0 in-scope 任务全部 accepted
2. W1a/W1b/W1c：go test/vet/TLC 全部通过，traceability 完整
3. Historical：OOS 报告存在；若没有正 OOS，entry_states 必须为空
4. Paper：7 天 forward 报告存在；无重复/未对账状态；无 live
5. Game Simulator：固定 seed 可复现，至少导出一个可证伪假设
6. KTB：24h 调度、artifact/heartbeat、健康告警可用
7. 代码到 KTB 的同步、测试反馈和修复任务链可用
8. Live：自动路径 disabled；owner gate 未被绕过
9. 文档、运行手册、交接清单与当前状态同步
10. T7.1 统一最终验收：ARCH/VERIFIER 一次性跑全量测试、TLC、回放和 paper 证据
11. T0.8 supervisor heartbeat 与 reward ledger 可用
```

## 4. v1.0 不能因为什么而阻塞

```text
“还没有可盈利策略”不是 v1 平台发布的阻塞项。
没有正 OOS 时，正确结果是将 entry_states 保持为空，
把平台验证完整，而不是放宽策略或开启 live。
```

## 5. v1 之后的路线

```text
v1.1：30 天 paper forward、live canary 评估（仍需 owner）
v1.2：portfolio / multi-strategy risk
v1.3：multi-venue data/execution、dashboard/operator UI
live 自动循环：单独决策，不属于 v1
```

## 6. 开工条件与提醒

v1 范围已冻结。当前状态：

```text
规划终点：已定义
任务板：25 张任务卡
live：disabled
worker：尚未派发
```

首个派发包：

```text
T0.1 W1a 审查/合并（ARCH）
T0.3 KTB queue/artifact/heartbeat（WORKER-CORE）
T1.2 Historical data cache/manifest（WORKER-HIST）
T1.4 Historical failure evidence（WORKER-HIST）
```

如果用户确认“开工”，则从上述批次开始派发；后续按依赖推进，不允许自动 live。
