# Emergenzix 项目理解备忘（面向准备开始实盘的两人团队）

编写日期：2026-12-10
定位：对 `E:\emergenzix` 的一次只读审计，用于决定"哪些东西可以拿去用、哪些是陷阱"。
所有数字均来自仓库自身文档与代码，已标注出处；本文没有重新运行任何历史回测。

---

## 一、一句话说清它是什么

**它不是"一个策略"，而是一台证据机器**：把"市场数据 → 特征/状态 → 验证闸门 → PAPER 账本"这条链路做成了可审计的工程，
但对**是否赚钱**始终保持沉默——而且它自己的样本外结果大多是负的。

规模（实测）：

| 项 | 数量 |
|---|---|
| 后端模块 | 199 个 `.py` |
| 测试文件 / 测试函数 | 229 / 1037 |
| 文档 | 140+ 篇（含 12 篇 ADR） |
| 研究输出 | 52 份，其中 44 份 `market-trace-*` |
| 编号回测 | MTBT-001 ~ MTBT-099（永久编号索引） |

架构上的硬边界（`docs/ARCHITECTURE.md:100-131`）：

- `LIVE: no endpoint exists; real-money order placement is intentionally unavailable.`
- `PAPER` 是唯一执行模式；TESTNET 未实现；Freqtrade 只被 vendor 了，**没有接进回测引擎**。
- 风控在服务端强制（`paper_risk_gate.py`，61 行，fail-closed），不依赖 UI。

---

## 二、市场特征层：真实清单

这是仓库里最扎实的部分。逐模块核对结果：

| 模块 | 提供的特征 | 只用已完成 K 线 | 有界 | 接进运行路径 | 测试函数 |
|---|---|---|---|---|---|
| `eami_market_fluid_features.py` | `active_buy_quote`、`active_sell_quote`、`net_active_flow_quote`、`flow_imbalance`、`flow_velocity_quote_per_second`；派生 `log_return_1`、`candle_body`、`high_low_range`、`flow_acceleration`、`flow_persistence`、`impact_efficiency`、`directional_efficiency_3` | **硬门** `is_closed is True and is_imputed is not True`（:31），不足 16 根 15m 直接 raise（:69-70） | 部分（`flow_imbalance` ∈[-1,1]） | 仅训练器 | 4 |
| `symmetric_duel_features.py` | 20 字段元组：`bull_force`、`bear_force`、`dominance_gap`、`dominance_velocity`、`bull/bear_persistence`、`bull/bear_absorption`、`bull/bear_structure_confirmation`、`state`、双 `sha256`、`order_permission`… | 是（`completed` 必须 True，`end_at>as_of` 拒绝） | 全部 [0,1] / [-1,1] | ops 脚本 | 5+3 |
| `market_intelligence.py` | `rsi_14_simple`、`sma_20`、`sma_50`、`sma_20_50_spread_pct`、`bollinger_z_20`、`realized_volatility_20_pct`、`volume_ratio_20` + NEMT 相位 | 信号用 `bars[:-1]`（:63） | 否 | **LIVE API** | 4 |
| `market_battlefield.py` | `flow.imbalance`、`liquidity.depth_imbalance`、`bid/ask_depth_1pct`、`derivatives.open_interest_change`、`funding_rate`、`state.label` | 不适用（单快照） | 部分 | ops + CLI | 2 |
| `nemt_phase_observer.py` | `phase`、`dci`、`confidence`、`direction` | 依赖调用方 | 是 | 经 market_intelligence | 2 |
| `eami_g1_features.py` | 仅 `return_1`、`close` | 是 | 否 | 仅版本字符串 | 1 |
| `gs_quant_analytics.py` | 8 个指标（volatility、max_drawdown、z_score、bollinger、rsi、beta） | **无因果门**（:86-90） | 否 | **死代码** | 4 |

### 必须知道的三个缺陷（已复验）

1. **`market_intelligence` 的 25 根边界必然报错。**
   `:55` 接受 `len(raw_bars) >= 25`，`:88` 把 `completed`（= `bars[:-1]`，24 根）喂给 `observe_nemt_phase`，
   而后者要求 `periods + 1 = 25` 根已完成 K 线（`nemt_phase_observer.py:24-25` → `raise ValueError`）。
   **恰好传 25 根时 100% 返回 422。** 这是可复现的边界 bug，不是理论风险。
2. **同柱自证。** `eami_inference_cli.py:85-89` 把当根**已实现**的 `return_1` 包装成这根 K 线的"预测方向/分数"，
   而结局在 `horizon_bars` 之后才结算（`eami_inference_ledger.py:259-262`）。这不是预测，是把结果重新贴了个标签。
3. **两处不完整桶处理不一致。** `eami_g1_features.py:43-44` 对凑不齐 16 根 15m 的 4h 桶**静默丢弃**，
   而 `eami_market_fluid_features.py:69-70` 同位置是 `raise`。静默丢弃会让缺口在统计上消失。

**另一个环境事实**：`docs/MIGRATION_INVENTORY.md:154-155` 说 gs-quant 只是可选项，
但 `backend/requirements.txt:10` 把它钉成了强制依赖。

---

## 三、"市场网络"的真相：它是隐喻，不是图

这是最需要纠正的一个认知偏差。

- 全仓库搜索 `networkx` / `add_edge` / `adjacency_matrix`：项目代码**零命中**（只在 `.venv` 里的 ccxt、numpy 出现）。
- 文档自己定义了什么是"蛛网节点"：*"只有完成'突破—接受—新支撑形成'，该价位才成为新的蛛网节点"*
  （`docs/MARKET_TRACE_UPWARD_WEB_MODEL_V1.md:47-48`），紧接着的章节标题就是 `## 4. 上涨蛛网状态机`（:60）。
- 代码就是这个状态机：`ops/backtest_market_trace_profit_roll.py:90-91`
  `resistance = max((prior["high"] for prior in recent_rows[-16:]), ...)`，`:92` `near_resistance = close >= resistance * .985`。
  唯一的"邻接"是**前 16 根 K 线**，不是图。

**所以：节点 = 价格带；边 = 时间先后；"网络"是供需意象。没有拓扑、没有中心性、没有传播。**

### 哪些有代码，哪些只是散文

| 模型 | 代码 | 说明 |
|---|---|---|
| 上涨蛛网 Web V1 | **有** `profit_roll.py:78-131` | 但测试只断言源代码里含某个字符串（`test_run_market_trace_upward_web.py:14-22`），**没有任何 K 线流过这个状态机** |
| 蛛网波动率止损 V1 | **有** `run_market_trace_high_yield_web_ablation.py:68-82` | 这是唯一有**真实数值断言**的 web 测试 |
| 4H 分仓滚仓账本 | **有** `profit_roll.py:134-144` | 有账本测试 |
| 因果资金流 V1 | **无** | 状态名只出现在文档 `:231-240`；仓库里没有任何 ETF / 稳定币数据摄取 |
| 资本潮汐 V1 | **无** | 纯文档 `:266-282` |
| 集体共识六阶段 V1 | **无** | 纯文档 `:304-311` |
| 赢家侧状态机 V1 | **无** | `C_inv` / `E_damage` 只有公式没有阈值 |
| BTC/ETH 非对称轮动 V1 | **无** | 无代码；`cointegration_pairs.py` 是另一个通用残差 z 基线 |
| 反身性管道 BRMG/BRLA/BRPM/BRGC | **只有契约** | `reflexive_pipeline_contracts.py` 8 个 pydantic 契约；文档自认"本轮只冻结接口，没有接入"（`REFLEXIVE_PIPELINE_CONTRACTS.md:24-26`） |

**结论：8 个"候选模型"里有 4 个无法证伪**——它们没有任何可运行的实现，也没有上游数据管道。

---

## 四、研究报告的真实证据等级

把 52 份输出按"数据是否真实、是否样本外"分层后，出现一个非常整齐的规律：
**所有漂亮数字都在样本内或合成数据；所有真正未触碰的样本外结果都是负的或判定失败。**

| 报告 | 数据 | 关键数字 | 样本外? |
|---|---|---|---|
| `MARKET_TRACE_UPWARD_WEB_MODEL_V1.md:229` | 真实 ETH 15m，2026-08-12→09-02 | +280.11%，3.801x，回撤 36.62%，**最低可用保证金 −109.48 U** | 样本内 |
| `ETH_MARKET_TRACE_TOP_BACKTEST_METHODS_20261117.md:11,25` | 真实 ETH 15m，11/05–11/15 | +1,696.04%，回撤 40.09% | 样本内，**28 个入场时间是手工标的**，无冻结检测器 |
| `TURTLE_WALK_FORWARD_MATRIX_20261103.md:54-57,73` | 真实 Binance 15m 镜像 | BTC 4h 20/10 **+0.55%**，买入持有 **+19.68%** | **真样本外**（4 折）→ 输了 |
| 过拟合法庭（CPCV 66 折）| 真实 BTC 4h 2017-08→2026-10 | **PBO 56.06%**，上限 20% → **失败** | **真样本外** |
| `ETH_MARKET_TRACE_GPU_RESEARCH_20261116.md:49-52` | 真实 ETH 15m | 验证集 +8.87%，**held-out −17.54% / −15.74%** | **真样本外** → 负 |
| 协整 CPU 盲测 | 真实 BTC/ETH 4h | 8 个候选里 **3 个**弱支持，`n=4` 窗口，未做显著性检验 | 盲测，样本极小 |
| `TSMOM_FAMILY_DERIVATION_20261105.md:42-46` | 真实 BTC 4h + 256 bootstrap | P05 −3.95%，PBO 6.06%，DSR 0.9863；冻结结果 +65.88%，回撤 15.07%，**峰度约 194** | CPCV/bootstrap，但只在 3 个预筛成员间比较 |
| `EAMI_*_SYNTHETIC_*` | **合成** | 2000 局胜率 58.7%、61.20%… | 不可外推 |

### 一个必须盯住的细节

`outputs/market-trace-high-yield-long-web-rescan-20260812-0902-v4.md:48`：

```
初始权益 1,000.00 U → 最终权益 5,868.86 U，净收益率 +486.89%，最大回撤 55.92%，
最低可用保证金 −1,850.98 U
```

**最低可用保证金为负 = 真实交易所会先拒单、再强平。** 文档自己写了这一点（`:61`），
后面的 `MTBT-078`、`0x` 版本同样带负保证金。
换句话说：那 +486% 在真实账户里**不存在**，因为它需要一张账户里从未有过的保证金。

---

## 五、给两人团队的判断

### 好消息：这套东西的定位是对的

它的价值是**防坑**，不是**赚钱**。验证栈是真的，而且比多数散户团队强：

- `walk_forward.py` / `walkforward.py`：因果外推式 walk-forward
- `overfitting_tribunal.py`：PBO + 多重检验
- `parameter_stability.py`：参数高原优先，而不是最优单点
- `stationary_bootstrap.py`：平稳 bootstrap 指数生成
- `paper_risk_gate.py` / `position_sizing.py`：fail-closed，纯函数不落单
- 完工柱语义（`is_closed` / `is_imputed`）在全仓库贯彻
- `research_memory.py`：SQLite 触发器禁止 update/delete，证据不可篡改

**这些是可以直接搬进你们项目的基础设施，比策略本身值钱。**

### 坏消息：目前没有可交易的 edge

- 他们自己的样本外：Turtle 输给买入持有，PBO 判定失败，ETH 神经网络 held-out −17%；
- 唯一像样的正结果是样本内手工标时的 28 个点；
- 文档里**没有任何一篇**声称有实盘优势，反而处处写"不证明盈利能力"。

这不是我在唱衰——是他们写在自己的报告里的。

### 危险：三个具体会亏钱的坑

1. **看到 +280% / +1,696% 就上杠杆。** 这两个数都伴随负可用保证金和 36%–56% 回撤。
2. **把蛛网状态机当已验证组件。** 它的测试只检查源码里有没有某个字符串，改坏比较符号仍然会通过。
3. **用合成竞技场的排名选策略。** 2000 局合成数据上胜率 61% 的策略，在真实数据上是负的（见 ETH held-out）。

---

## 六、如果我是你们，第一个项目怎么做

**不要先做策略。先做"能不能被打败"的基座。**

| 步骤 | 目标 | 验收标准 |
|---|---|---|
| 1 | 把 `paper_risk_gate.py`、`position_sizing.py`、完工柱语义、`walkforward.py`、`overfitting_tribunal.py` 抽成一个独立可测的小包 | 用自己的数据跑通一个从信号到 PAPER 成交的闭环，且每一笔都有决策记录 |
| 2 | 建立**基准线**：任何策略必须和同标的买入持有、以及同杠杆买入持有对比 | 报告里强制出现 buy-and-hold 列；跑不赢就不进下一阶段 |
| 3 | 把执行成本做实：手续费、资金费、维持保证金分档、强平、跳空穿损、部分成交 | 出现"负可用保证金"即判定该路径不可执行，直接淘汰 |
| 4 | 冻结参数，跑一次真正的盲测 | 与 `market-trace` 那套不同：**参数在见到样本外之前完全冻结**，且样本外窗口只跑一次 |

这四步里，第 2 步和第 3 步正是原仓库最大的空白——它们没有基准对比，也没有把执行成本模拟到保证金层面。
补上这两块，你们就已经比这份代码更接近能交易的状态。

---

## 七、复现与验证说明

本备忘的可复验部分：

```powershell
cd E:\emergenzix
python -m pytest backend -q          # 1070 passed, 25 failed, 102 errors, 319s
```

失败分布（已逐个定位，**都不在回测/风控/验证核心**）：

- `test_date_range_comparison`（5 个）：本地 starlette/httpx 版本不兼容，`Client.__init__() got an unexpected keyword argument 'app'`
- `test_research_batch_compose`（10 个）：`assert 1 == 2`，docker compose 服务计数
- `test_strategy_markdown_export`（3 个）：`research/strategies/brla_nemt_v4_position_prior_v1.json` **缺 `title` 字段**（真实的仓库内容缺陷）
- 其余为同源的 fixture/setup 错误（102 errors）

本文**没有**重新运行任何历史回测，也不声称复现了第四节的数字——那些数字是引用仓库文档原文。
