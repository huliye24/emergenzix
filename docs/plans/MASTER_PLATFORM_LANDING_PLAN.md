# Emergenzix / Kairos 主系统落地方案

Version: 1.0  
Date: 2026-12-20  
Status: Design only — no implementation authorized by this document alone.

## 0. 一句话目标

把当前分散的 Go/Python/TypeScript 原型，收敛成一套边界清晰、统一风险、统一策略契约、可回放、可模拟、可验证、可审计的交易系统。

最终只有四套运行系统，共享同一套领域模型和风险规则：

```text
Trading Game Simulator（Go，合成交易游戏）
Historical Simulation（Go，真实历史回放）
Paper（Go，Kairos forward 模拟）
Live（Go，Emergenzix 实盘）
```

研究层：

```text
Python：R1 / ML / 量化实验 / 离线研究
TypeScript：控制台 / 监控 / 策略与实验管理 UI
Rust：仅在性能测量证明需要时加入热路径
```

## 1. 当前问题诊断

当前仓库有能运行的部件，但不是一套完整系统：

```text
Go
  research/paper              paper 引擎
  runtime/executor            WDC/STXX reduce-only 实盘执行器

Python
  research/historical         历史回放
  research/historical/consensus_game_v1-v4  交易游戏原型
  backend/emergenzix_api      AI entry、State64 live entry、监控
  scripts                     各种研究/回测脚本

TypeScript
  web/                        UI 层，但未形成统一控制面
```

主要问题：

1. 风险、账户、止损、杠杆、盈亏计算分散在多个实现中；
2. Python live entry 与 Go reduce-only executor 的边界不一致；
3. 历史回放、paper、live 使用不同策略与数据契约；
4. 交易游戏模拟器是 Python 原型，且 v1-v4 结果不稳定；
5. 新策略没有强制的历史门禁；
6. 缺少统一的策略注册表、实验账本、运行状态和控制面；
7. UI 没有成为系统的控制平面，只是局部页面；
8. 没有统一的可观测性、对账和部署生命周期。

当前状态快照：

```text
CPU live：
  WDC/STXX reduce-only 执行器未运行
  BTC/ETH State64 live entry：paused / disabled
  旧 AI entry：disabled

GPU paper：
  Kairos paper 保持研究运行
  历史已验证策略未通过门禁

历史回放：
  State64 ladder 未通过

交易游戏模拟器：
  Python v1-v4 保留为失败研究记录
```

## 2. 最终系统边界

### 2.1 Trading Game Simulator（交易游戏模拟器）

```text
语言：Go
性质：独立合成研究系统
数据：合成场景、玩家、订单流、流动性
```

它回答：

> 当多个玩家有不同信念、资金、约束和时间周期时，共识、反身性、拥挤、脆弱、强平如何涌现？

它不回答：

> 这个策略在真实 BTC/ETH 历史上是否赚钱？

规则：

- 不读真实历史 K 线作为主数据；
- 不写 paper/live 状态；
- 不连接交易所 API；
- 不下单；
- 不参与策略 promotion；
- 用 seed 可复现；
- 所有玩家受现金、仓位、杠杆、维持保证金约束；
- 价格由有市场深度和冲击成本的订单流形成；
- 输出阶段、玩家仓位、强平、流动性、收益分布。

### 2.2 Historical Simulation（历史模拟盘）

```text
语言：Go（第一阶段与 paper 共用策略/风险内核）
性质：真实历史回放
数据：只读历史市场数据快照
```

它回答：

> 一个新策略/新参数/新状态模型，在真实历史路径和成本下是否有正期望、是否可复现、是否稳健？

规则：

- 只用事件时点之前已收盘的信息；
- 强制手续费、滑点、资金费率/可用时的成本；
- 强制统一风险内核；
- 可复现 dataset hash + config hash + git commit；
- 任何新策略进入 paper 前必须有历史 run_id；
- 历史失败不能通过加杠杆、放宽止损“修好”。

### 2.3 Paper（Kairos 模拟盘）

```text
语言：Go
性质：实时 forward 模拟
数据：公开实时行情
```

它回答：

> 策略在当前的实时市场、真实延迟和持续运行中是否仍然有效？

规则：

- 实时只读公开数据；
- 不直接实盘；
- 支持多账户、每品种策略、A/B、实验配置；
- 状态、报告、交易记录可审计；
- R1 分析报告但不拥有订单权限；
- 运行至少达到规定 soak 周期。

### 2.4 Live（Emergenzix 实盘）

```text
语言：Go
性质：真钱执行
数据：交易所真实账户/订单/仓位
```

它回答：

> 经过历史与 paper 验证的策略，是否可以在受控资本和审批窗口内执行？

规则：

- CPU live 机只跑实盘执行和必要的控制面；
- 不在 CPU 上跑 research/game/historical Python；
- 统一风险内核、审批、kill switch、对账；
- 无 API key 的研究节点不能提交实盘订单；
- 任何新策略/新 action 需要 owner 审批；
- 先 reduce-only，再考虑 entry；任何 entry 都必须在历史与 paper 通过后单独审批。

## 3. 统一领域模型

所有系统共享以下 Go 领域概念：

```text
Instrument          BTCUSDT / ETHUSDT / WDCUSDT / STXXUSDT / AMDUSDT
Bar                 4h/1d/其他 K 线
State64             当前六位市场特征
ConsensusPhase      DISAGREEMENT..UNWIND
StrategySpec        id/version/family/params/schema
Signal              side/confidence/evidence
OrderIntent         side/qty/type/reduceOnly/stop/clientId
RiskDecision        approved/rejected + reason + caps
Fill                price/qty/fee/slippage
Position            signed qty/average price/stop
Tranche             entry/stop/qty/risk
Ledger              immutable account/trade/risk events
Approval            owner + action + expires_at
ExperimentRun       run_id/env/strategy/config/data hash
```

这些类型必须只定义一次，位于 Go 的核心模块。

## 4. 统一策略契约

策略不是“直接下单的脚本”，而是产生意图：

```go
type Strategy interface {
    ID() string
    Version() int
    OnEvent(ctx Context, event Event, portfolio Portfolio) []Decision
}

type Decision struct {
    Kind       string   // enter | add | reduce | exit | wait
    Side       int      // +1 long, -1 short
    RiskUSDT   float64
    Stop       float64
    Evidence   []string
    Reason     string
    Confidence float64
}
```

职责分离：

```text
Strategy     -> 观察、分析、提出决策
Risk Kernel  -> 唯一负责仓位/保证金/风险检查
Execution    -> 唯一负责 paper/live 下单适配和回报
Ledger       -> 唯一负责状态/成交/权益/审计
```

策略不得直接计算账户现金、订单数量、杠杆、止损订单，也不得直接调用交易所。

## 5. 统一风险内核

风险规则只实现一次，在 Go 的 `risk` 包中，由历史、paper、live 共享。

当前实盘/paper 规则：

```text
本金：71 USDT
加密货币总持仓风险上限：20 USDT
单档风险：5 USDT
最多 4 档
BTC 最大杠杆：20x
ETH 最大杠杆：15x
每档独立止损：2.5 × ATR4h
累计亏损上限：20 USDT（权益 51 USDT 停止）
每档独立 reduce-only 保护性止损
不加仓到亏损仓位
```

风险内核必须检查：

```text
未知/过期行情
未知/不一致仓位
杠杆/保证金不足
最大名义仓位
共享风险预算
累计亏损上限
重复 clientOrderId
订单结果未知
止损覆盖不完整
kill switch / approval 过期
```

任何一项失败都 fail closed。

## 6. Go 系统目录规划

目标目录：

```text
platform/
  go.work
  core/
    domain/
    strategy/
    risk/
    ledger/
    clock/
    events/
  marketdata/
    binance/
    historical/
    synthetic/
  engine/
    replay/
    forward/
  strategies/
    state64/
    consensus/
    registry/
  historical/
  game/
    agents/
    market/
    scenarios/
    metrics/
  paper/
  live/
    approval/
    executor/
    reconciliation/
  control/
    api/
    registry/
    experiment/
    approval/
    killswitch/
  cmd/
    emx-api/
    emx-historical/
    emx-game/
    emx-paper/
    emx-live/
web/                    TypeScript UI
contracts/              JSON/Protobuf 事件与配置 schema
research/               Python R1/ML/离线实验
docs/                   方案、ADR、runbook、验收
ops/                    systemd、部署、备份
```

迁移原则：

- 不要求一天内重写所有东西；
- 现有 Go paper/live 可逐模块提取到 `platform/core`；
- Python 研究脚本保留，但不再新增生产路径；
- Python game v1-v4 不迁移，只保留失败记录。

## 7. 数据与回放契约

### 7.1 历史数据

```text
symbol
interval
open/close time
OHLCV
quote volume
taker buy quote
funding（可用时）
open interest（可用时）
source
dataset hash
```

历史回放要求：

- 事件时点之前的数据可见；
- 日线必须在 4h 决策前已收盘；
- 不得中心化滑动、未来收益标签；
- 数据缺口必须显式报告；
- 成本假设必须写入 run manifest；
- run 不可变，参数变化产生新 run_id。

### 7.2 交易游戏数据

```text
scenario id
seed
steps
player population
starting capital
liquidity depth
fee/spread
shock process
```

游戏数据不冒充真实历史数据；输出必须标注 synthetic。

## 8. 历史策略推广门禁

任何新策略/新方法必须走：

```text
Strategy spec
  -> Historical run (real data)
  -> Historical gate
  -> Paper forward run
  -> Paper gate
  -> Live owner approval
```

Historical gate 至少检查：

```text
可复现性
数据完整性
无未来函数
手续费/滑点压力
样本内/样本外
多市场状态
最大回撤/连亏
累计亏损上限
风险内核一致性
```

Game Simulator 的输出不是 promotion 证据，只能生成假设。

## 9. 交易游戏模拟器设计（Go）

### 9.1 玩家

```text
SmartMoney
TrendFollower
LateEntrant
MeanReversion
LiquidityProvider
OurRiskAgent
```

### 9.2 必须实现的机制

- 现金约束；
- 仓位约束；
- 杠杆/维持保证金/强平；
- 市场深度和冲击成本；
- 手续费/滑点；
- 流动性冲击；
- 玩家能力/信息差；
- 延迟/记忆；
- 多 seed 统计；
- 玩家组成敏感性分析。

### 9.3 不做的事

- 不用游戏结果直接改实盘；
- 不为了产生“聪明钱赚钱、后进者亏钱”而反向调参；
- 不用 Python 玩具价格模型继续推演；
- 不把游戏结果当作历史验证。

### 9.4 验收

```text
同 seed 完全复现
账户/保证金/强平单测通过
价格/权益是有界且符合场景假设
不同 seed 分布可解释
不依赖真实 API
不写 paper/live 状态
```

## 10. TypeScript 控制面

TypeScript 只通过 Go API 工作：

```text
策略列表/版本/参数
历史 run 与结果
paper 状态与账户
game 运行与结果
实盘状态/持仓/审批
kill switch
实验对比
日志/告警
```

边界：

- UI 可以发出批准请求，但风险判断必须在 Go；
- UI 不能直接持有交易所密钥；
- UI 不能绕过 owner approval；
- UI 不能成为唯一风控点。

## 11. Rust 引入原则

默认不引入 Rust。

只有出现以下可测量瓶颈时，才把特定模块用 Rust 重写：

```text
历史回放吞吐不足
订单簿/撮合延迟高
实时行情处理成为瓶颈
大规模多玩家模拟 CPU 成本过高
```

Rust 不使用于：

```text
策略逻辑的默认语言
UI
风控唯一实现
密钥管理
业务控制面
```

## 12. 部署与运行边界

```text
CPU live 主机：
  只运行 Emergenzix live executor 和必要控制面
  不运行历史/游戏/paper/research
  不部署研究型 LLM/Claude
  不持有研究用密钥

GPU/paper 主机：
  Kairos paper
  Historical
  Trading Game Simulator
  R1/研究
  TypeScript UI 如需
```

所有实盘 entry 必须有：

```text
owner approval
time window
risk kernel
kill switch
reconciliation
exchange stop coverage
```

## 13. 分阶段落地计划

### Phase 0 — 冻结当前风险面（今天）

- 保持 live 新开仓 paused；
- 旧 AI entry disabled；
- 保留现有仓位和交易所止损；
- 不再把新逻辑加入 Python live；
- 记录当前系统快照。

### Phase 1 — Go Core

交付：

```text
platform/core/domain
platform/core/strategy
platform/core/risk
platform/core/ledger
platform/core/clock
platform/core/events
```

验收：

```text
风险单测
仓位/权益/手续费单测
止损/独立 tranche 单测
杠杆/保证金/强平单测
无未来数据/单测
```

### Phase 2 — Go Historical

交付：

```text
真实数据回放
统一 risk kernel
state64 ladder
dataset manifest / run_id
```

验收：

```text
State64 历史结果可复现
与 Python 回放结果做差异审计
当前失败策略在历史门禁继续失败
不得为了通过而放宽风险
```

### Phase 3 — Go Trading Game Simulator

交付：

```text
独立 Go 游戏模块
玩家、市场、订单流、保证金、强平
多 seed 输出
```

验收：

```text
确定性
账户守恒
强平逻辑
价格有界
不读 live/paper
不参与 promotion
```

### Phase 4 — Paper 迁移

交付：

```text
Kairos paper 使用统一 Go core
多账户/每品种策略/A-B
R1 analyst
实验 ledger
```

验收：

```text
paper 与历史使用同一策略/风险契约
paper report/state 稳定
可对比同一策略在历史/paper 的差异
```

### Phase 5 — Live 迁移

交付：

```text
Go live adapter
审批/kill switch
对账
reduce-only 先恢复
```

验收：

```text
无仓位/未知仓位 fail closed
止损覆盖检查
审批过期 fail closed
owner 明确批准
```

### Phase 6 — TypeScript UI

交付：

```text
策略/历史/paper/game/live 总览
实验管理
审批
kill switch
```

验收：

```text
UI 仅读/发 API
不绕过 Go 风险内核
不暴露密钥
```

### Phase 7 — Rust（可选项）

只在测量证明需要时做：

```text
先 profiling
再决定是否重写数据/订单簿/匹配
```

## 14. 测试与质量体系

必须覆盖：

```text
单元测试
property-based tests（风险/账本不变量）
golden replay tests
确定性 seed 测试
状态对账测试
margin/liquidation 测试
订单未知/超时/拒绝测试
止损覆盖测试
API contract tests
paper soak
live dry-run
```

历史/游戏/paper 的输出必须可以按 `run_id` 复现。

## 15. 可观测性

统一输出：

```text
risk decision
order intent
order result
fill
position
equity
stop coverage
approval
kill switch
state reconciliation
```

日志不能包含 secret；所有 API 凭据只在 live 主机。

## 16. 立即执行前的决策清单

在开始写代码前，需要确认：

1. Go module 的命名和仓库顶层目录；
2. 是否将现有 `research/paper` 逐步迁入 `platform/paper`，而不是原地继续扩；
3. 是否把历史策略失败状态设为“禁止 promotion”硬门禁；
4. 交易游戏模拟器采用哪个稳定价格模型（不能沿用 v4 玩具模型）；
5. 实盘是否继续保持 paused，直到 Go core + historical + paper 全部通过。

## 17. 预期的第一轮工程任务

按顺序只做小任务：

```text
T1: 建 Go workspace + core/domain + core/risk 骨架
T2: 统一 Position/Tranche/Risk 规则 + 单测
T3: State64 特征模块 + 单测
T4: Go historical replay 使用 T2/T3
T5: 运行当前策略，记录失败门禁
T6: 建 Go game simulator 骨架（独立 cmd）
T7: 现金/保证金/强平/市场深度单测
T8: 选择新理论/策略假设，先进入 historical
```

## 18. 原则总结

```text
一个系统，而不是很多脚本
一个风险内核，而不是多份逻辑
Go 做主干
TypeScript 做控制面
Rust 按性能测量决定
Python 只做研究
Game Simulator 独立于 Historical
Historical 是真实数据门禁
Live 只接受通过门禁和 owner 审批的策略
```

这份方案是后续执行的唯一总路线图；每次只执行一个小任务，完成一个验收，再进入下一个。
