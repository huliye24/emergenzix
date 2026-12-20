# Model-Driven Paper Lab — 落地方案（2026-12-19）

## 0. 目标

构建一个**模型驱动、可迭代的模拟研究系统**，区别于传统固定规则 paper：

```text
确定性 paper 执行
  → R1 32B 观察报告、推理分析
  → 云端 Claude Code 实施代码/配置变更
  → verifier 测试
  → 新实验配置 / 新策略上线到 paper
  → 产生新报告
  → 回到 R1 分析
```

模型不接触实盘，不直接下单，不直接改 CPU live；所有模型改动都先落在 paper 仓库/实验配置，经过验证。

## 1. 边界

- CPU `moodify-cpu`：实盘控制面，不能跑 paper、R1 analyst 或工程 Agent。
- GPU：paper/research；当前两张 A10 跑 32B R1 TP=2；GPU paper 服务继续运行。
- 云端 Claude Code：安装在新 A10（paper 侧），用云端 DeepSeek API，修改 paper repo。
- R1 32B：本地/微信公众号，只做推理分析、复盘、审计，不直接调用工具改代码。
- 不接交易所 API key，不产生真实订单。
- 任何实盘升级仍需独立审批。

## 2. 三层架构

```text
┌──────────────────────────────────────────────┐
│ Paper Execution Plane                        │
│ Go paper engine                              │
│ config-driven accounts / per-symbol strategy │
│ 10 baseline + system accounts / state/report │
└───────────────────┬──────────────────────────┘
                    │ report.json / state/trades
                    ▼
┌──────────────────────────────────────────────┐
│ Model Analysis Plane                         │
│ DeepSeek R1 32B TP=2                         │
│ - strategy diagnosis                         │
│ - math/risk review                           │
│ - drawdown / parameter proposal              │
│ - wechat finance agent                       │
└───────────────────┬──────────────────────────┘
                    │ proposal.json + task.md
                    ▼
┌──────────────────────────────────────────────┐
│ Engineering Plane                            │
│ Cloud Claude Code (new A10, paper repo)      │
│ - implement code/config changes              │
│ - go test / build                            │
│ - task scoped, no live                       │
│ Verifier: deterministic go test + diff +    │
│ secret/live path checks                      │
└──────────────────────────────────────────────┘
```

## 3. 现有基础

```text
Go paper engine：GPU paper active
10 baseline accounts + 3 system shadow accounts
O1：PaperConfig loader
O2（cloud commit 346f03c）：PaperConfig 接入账户创建
Strategy IDs 目前透传，参数/注册表仍待 T4
R1 32B：TP=2 across old/new A10，32k context
Cloud Claude Code：新 A10 paper 侧
WeChat finance：R1 32B
CPU live：WDC/STXX active，未改
```

## 4. 今日 MVP（今天必须完成）

### 4.1 账户/策略配置

- 复用 O2 的 `--paper-config`；
- 用独立状态/报告路径运行 paper 实验，不能覆盖 GPU 主 paper 的主状态；
- 先不强行改 GPU 主 paper 服务；模型分析读取主 paper 报告。

### 4.2 R1 analyst

新增：

```text
research/paper/analysis/paper_analyst.py
```

职责：

```text
读取 GPU paper report（通过新 A10 → 旧 GPU SSH）
构造精简分析上下文
调用本地 R1 32B /v1/chat/completions
保存原始回答 + 结构化 analysis.json + analysis.md
不执行任何交易、不修改代码
```

结构化输出：

```json
{
  "iteration_id": "...",
  "paper_report_at": "...",
  "diagnosis": "...",
  "evidence": ["..."],
  "proposed_changes": [
    {"scope": "strategy|config|engine|risk", "target": "...", "change": "...", "why": "...", "risk": "..."}
  ],
  "priority": 1,
  "confidence": 0.0,
  "needs_code_change": true,
  "human_review_required": true
}
```

### 4.3 工程任务文件

新增：

```text
research/paper/analysis/paper_iteration.py
```

职责：

```text
fetch report
→ write iterations/<id>/paper-report.json
→ call R1 analyst
→ write analysis.json / analysis.md
→ write task.md for cloud Claude Code
→ print summary
```

默认不自动改代码；有明确 `task.md` 后由云端 Claude Code 在 paper repo 内实施，verifier 跑测试。

### 4.4 验证

```text
python3 -m py_compile
至少一次真实调用 R1，保存完整 artifact
GPU paper report 不被修改
CPU live 未改
Go paper tests 通过
```

## 5. 后续阶段（不阻塞今天）

### Phase 2：Strategy Registry

```text
strategy_id + version + params
baseline.* / research.* / system.*
per-symbol assignment
```

### Phase 3：A/B 实验

```text
同 symbol、不同账户、不同策略
experiment_id + config hash
对比收益/回撤/胜率/交易数
```

### Phase 4：Model Engineer Loop

```text
R1 proposal → task.md → Cloud Claude Code
→ go test / build → verifier
→ paper experiment → new report
```

### Phase 5：Real-time data / hardening

```text
WebSocket / data freshness / OI / funding
systemd persistence
24h soak
```

## 6. 今日完成判据

```text
[ ] PaperConfig O2 commit 在 paper repo 可测试
[ ] R1 analyst 脚本存在并可运行
[ ] 读取真实 GPU paper report 成功
[ ] 结构化 analysis.json 产生
[ ] task.md 产生
[ ] 迭代目录保存
[ ] CPU live active 未变
[ ] GPU paper active 未变
[ ] go test 通过
```

## 7. 关键原则

> 模型负责提出假设和审查；Claude 负责实现；verifier 负责裁决；paper 负责运行；实盘永远人工审批。

Token 不是目标；**可验证的迭代**才是目标。
