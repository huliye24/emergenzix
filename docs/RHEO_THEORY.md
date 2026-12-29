# RHEO v0 | 江流理论：Temporal Market Flow

**研究状态：探索性，尚未通过独立市场数据、KTB 和前瞻性验收。**  
日期：2026-12-28 UTC+8。研究任务 #1138；资金池实验 #1139；双趋势实现 #1140 / Draft PR #1141。本文是可审查的研究规范与结果记录，不是投资建议或实盘指令。

JLM 双通道非对称动力学的形式化约定见 [JLM_MATH_SPEC.md](JLM_MATH_SPEC.md)（v0 研究草稿；不改变本文的研究状态与非验收边界）。

## 1. 核心命题

市场像一条向时间前方流动的江河。时间的单向性不等于价格单向性。价格是水位的可观察投影；资金迁移、市场深度、执行压力和风险预期共同影响价格。我们关心的是市场状态的演变、持续性和观察不确定性，而不是从某一瞬间的 K 线猜测下一根 K 线。

三个可证伪假设：

- H1：同等名义资金变化在不同规模和不同流动性下具有不同价格影响。不能从历史市场市值变化直接推导资金流量。
- H2：持续资金迁移与短期冲击是不同时间尺度的现象；真实可见资金与订单流是否增加未来预测能力，必须独立验证。
- H3：交易策略的价值来自可复现、成本后、风险受控的样本外表现；模型能识别不确定性并拒绝交易，比增加复杂度更重要。

## 2. 数学模型与量纲

设决策时点为 t，信息集 I(t) 仅包含实际可获得时间不晚于 t 的记录。p(t)=ln(P(t))；可研究状态空间模型：

```text
p(t) = m(t) + b(t) + ε(t)
m(t) = m(t-1) + v(t-1)Δt + η(t)
v(t) = v(t-1) + a(t-1)Δt + ξ(t)
b(t) = ρ b(t-1) + λ(t) q(t) + ζ(t), |ρ|<1
```

m 是潜在持续价格水平，v/a 是速度和加速度，b 是可能衰减的冲击。它们是统计假设，不能直接等同内在价值或泡沫。λ 随流动性、方向、市场状态变化；以滞后特征估计，不在测试集反复拟合。对不可辨识状态输出 UNKNOWN。先用固定可解释规则确定基线；没有增量证据不引入神经网络。

**RHEO-Φ（江流指数）** 是可独立验证的向量，而不是人为加权的单一分数：

| 分量 | 定义 | 边界 |
|---|---|---|
| F（外部流动） | F(h,t)=Σ可见的同渠道有符号资金流 / 窗口起始前同渠道正存量，h=7/30/90/365 UTC日 | 如ETF净流量/同基金集合期初AUM；市场规模、滞后成交额只是单独代理，不是现金池 |
| P（订单压力） | P(w,t)=已闭合窗口实际订单流失衡 / 窗口前可见的同场所固定bps深度，w=15m/1h/4h | L2序列必须连续，报价变化/成交不可重复计数；汇总L2不能推断单个订单的新增或撤销 |
| B（短暂冲击） | B(h,t)=Pr(预先定义的突破后在h内重返边界 \| I(t)) | 未来重返仅作标签；真实深度、样本外校准未验证则 UNKNOWN |

实际成交压力代理 Q=(2×主动买入计价成交额−总计价成交额)/总计价成交额。可跨窗口先求和再计算，不能简单平均各条比率。Q 不等于完整订单流 OFI，也不等于外部资金净流入。成交额、成交笔数、个体订单数、撤单率、未平仓量(OI)、资金费、清算均为不同概念。USD与USDT的近似匹配必须明示；现货与永续必须分开。

观察记录：资产/合约、市场、源、事件时刻、可获时刻、截止时刻、时区、频率、币种、分母及范围、版本/哈希、许可、覆盖率、有效掩码；区分零、缺失、休市和延迟。无当时可见记录、真实AUM或深度，不得猜值或回填。训练、验证、测试按时间分离，清除跨界标签，留出未见数据；固定模型、参数、成本和候选预算，保留失败以及所有搜索次数。

## 3. 可执行交易基线 RHEO-BASE

在日频 UTC 开盘 t，只允许使用 t−2 日收盘及之前的可见数据（完整一天延迟，91个连续日观测）。令 R_h(t)=C(t−2)/C(t−2−h)−1。

- CASH：w(t)=0；HOLD：w(t)=1；趋势90：w=1 当 R90>0，否则0。
- DUAL：w=1 当 R90>0 且 R30>0，否则0。
- DUAL+FLOW7：在 DUAL 条件下再要求截至t−2的7日累计成交压力代理>0。此门槛尚无权利及独立复验合格证据，不作为默认规则。
- 迟达、缺失、无效或不连续的输入给出显式弃权。回放按开盘到下一开盘，单位起始权益，无杠杆、无短仓，现金收益0；每次调仓及最终清仓扣除明确单边比例成本。无资金费或真实冲击模型。交易成本、资金费、滑点、最小名义金额等均需在永续迁移时独立验证。
- DUAL 只是冻结的候选研究基线，不是因果交易模型或训练后的AI。模型升级应由真实新证据触发，明确拒绝、回滚和校准逻辑。

实现候选（早期历史快照）： [PR #1141](https://github.com/huliye24/emergenzix/pull/1141)，head `23283dccfbfbcb75d01df5904054e20e3b8e1119`，tree `136c248ee6761149414e21e1e98b1a28133c6349`。两文件 `platform/core/historical/rheo_trend_baseline.go` 和 `rheo_trend_baseline_test.go`。局部历史测试、vet、build通过（Go1.26.2 Windows/386）；全仓测试未通过：既有KTB子进程 go/sh及/tmp路径问题。该早期快照尚无独立Linux Go1.22/KTB验收；不能把候选测试当作合并或实盘资格。最新 #1141 仍为独立候选，继续等待其自身审查与最新累计树验收。

## 4. 实验账本：2026-12-28（探索性方法与状态，非独立验收）

本节仅保留设计和复验流程。E01–E05 曾使用 Binance Vision 与其他公开来源进行探索；因 §8 的来源级许可与衍生输出分享权限尚未核实，正式研发分支不收录相应数值、样本统计、数据哈希、衍生分析报告或结论性绩效比较。此前计算不是商业使用、训练或公开再利用的授权。历史记录不作重写，不将其当作已验收数据。

| 实验 | 假设与同窗对照 | 状态 |
|---|---|---|
| E01 外部资金与价格 | 分别检验同期、领先及滞后回归；对照价格-only 与训练均值 | HOLD：真实可用时刻、许可、独立复验未满足 |
| E02 资金池归一化 (#1139) | 同渠道实际资金流/AUM 与滞后容量代理分开检验；不得混为资金池 | HOLD：真实 AUM、L2、权限及任务准入未证 |
| E03 慢速资本与快速成交压力 | 同一时间切分下比较价格、慢流、快流、组合；保留全部候选及失败 | HOLD：来源权限及 PIT 未证 |
| E04 泡沫/假突破 | 事前定义突破与未来重返标签；匹配初始突破幅度、波动及深度后再检验 Brier | HOLD：真实 L2、权限、独立校准未证 |
| E05 固定规则回放 | CASH、HOLD、TREND90、DUAL、DUAL+FLOW7，同窗、相同执行与成本，研究基线不等于优胜策略 | HOLD：真实市场回放许可、成本、实际可用时刻及独立市场数据复验未证 |

后续只使用明确许可且来源可复现的 BTC 现货与 USD-M 永续数据，分别计入真实资金费、执行成本和风险匹配对照；在前瞻冻结测试中保留所有候选、拒绝与失败。无真实数据则 HOLD，不用模拟替代历史。DUAL 是研究对照而非已证实的盈利策略，详见 §3。

## 5. 架构收敛（基于研究分支 c13b193，以下为文件存在性与职责候选映射）

| 层 | KEEP / CONSOLIDATE 既有入口 | 验收缺口 |
|---|---|---|
| Sense | KHS `khs_ex_asof_join.go`、`khs_ex_feature_tensor.go`、`depth_shock.go`、`research_depth_imbalance.go` | 真实可用时刻/覆盖/深度序列；先审查既有函数和调用，不能只依赖文件名 |
| Learn | KIL-FE typed DSL/RPN/stack VM; KIL-NE incremental ridge/pool beam; KIL-POOL Gram/transaction | 同预算留出、因子边际贡献及失败数据；不新增重复算法家族 |
| Decide | `historical/replay.go`、`friction_breakdown.go`、候选RHEO-BASE、KRA/Paper | 独立风险门、永续成本/资金费、最小名义金额及无交易 |
| Memory | RDAP、KHAP、KDR、DNE；`kil_data_asset_catalog_contract.go`、`kil_data_reproducible_archive_manifest.go`、`kil_dne_ability_nutrition_taxonomy.go` | 真实资产登记、权限/来源、恢复与独立验收 |
| Orchestration | `ops/orchestration/research_director.py`、`feedback_to_github.py`；T101/T102/T89 | 日循环实证及幂等验证，现有调度不改、不另建 |
| Verify | KTB 与研究分支的独立PR审查 | 最新累计树、按卡白名单、真实历史及前瞻证据 |

具体Go路径（除策略目录的KIL-FE/NE/POOL外）在 `platform/core/historical/`。表为静态清单，非完整调用图或运行证明；暂不删除/迁移任何代码。重复候选标为待审查而非删减。


### Static inventory and reuse checkpoint (target c414ea5e67be5eeb9117ed9b9ec4469bfa8ee6f5)

The following exact source and paired test declarations were inspected at the target revision. The test files are code evidence, not proof of deployed callers or actual data. KEEP means retain the existing candidate interface, CONSOLIDATE means consider reuse across layers only after contract comparison, HOLD means no operative admission yet. No archive candidate is justified by filename or test presence alone.

| Layer / classification | Existing interface / data contract | Test source checked |
|---|---|---|
| Sense / KEEP, PIT HOLD | `historical/khs_ex_asof_join.go`: `AsOfJoin([]Bar, cutoff, maxAge)` selects an eligible bar; availability semantics need separate provenance | `TestAsOfJoin_EqualCutoff`, `TestAsOfJoin_Stale`, `TestAsOfJoin_Duplicate` |
| Learn / CONSOLIDATE | `strategy/kil_fe_dsl_stack_vm.go`: `NewKILFEDSLVMV0(maxDepth,maxSteps,callbacks)`, `Execute([]string)`, `Stack()`; reuse bounded evaluator, not a second VM | `TestVMStepBudget`, `TestVMStackUnderflow`, `TestVMDivZero` |
| Learn / KEEP, integration HOLD | `strategy/kil_ne_incremental_ridge.go`: `KILNE18Matrix`, `KILNE18Gram`, `KILNE18Solution`; compare fixed-row-set incremental solve and full reference before reuse | `TestKILNE18WrongRowSetRejected`, `TestKILNE18IncrementalFeatureEquivalence` |
| Learn / KEEP, integration HOLD | `strategy/kil_pool_transaction.go`: `KILAP07NewTransaction`, Expand/ProposeDrop/Refit/Validate/Commit; preserve pool transaction semantics | `TestKILAP07TransactionRollbackOnFailure`, `TestKILAP07DuplicateEventID` |
| Decide / KEEP, RHEO binding HOLD | `historical/replay.go`: `Run(instrument,h4,d1,Config) (Result,error)`; historical strategy replays must not be mistaken for order execution | `TestRunInsufficientHistoryFailsClosedWithoutTrades`, `TestRunRejectsUnsupportedInstrument` |
| Memory / KEEP, real asset admission HOLD | `historical/kil_data_asset_catalog_contract.go`: `NewKILDA01Catalog`, Add/Get/All, content hash and size; no proof of persistence by this interface alone | `TestKILDA01UnknownRights`, `TestKILDA01SyntheticVsRealReceipt` |
| Orchestration / KEEP, deployment HOLD | `ops/orchestration/research_director.py` plan/publish; `feedback_to_github.py` collect/body/main; existing source only, no timer or worker modifications | `test_research_director.py` exists; actual scheduling and real day idempotency not established by a source declaration |

Actual runtime callers, complete call graph, overlap and duplicate/unused status remain HOLD, not inferred. First smallest existing task is #1138's real authorized USD-M complete-day pilot and replay verification; if input rights or PIT are absent, WAIT and record it, rather than adding a new card. No removals, moves, new scheduler, or replacement model.

## 6. 每日研究及模型进化

一个循环，一个证据单元：成熟真实数据→KDR→RDAP/KHAP→KHS复现→一项可证伪假设→KIL-FE/NE/GPT-OSS有限候选→KTB独立→记录正反经验→下一日。GPT-OSS负责普通/小任务，不自行批准、合并、关闭。复杂缺陷两次失败后人工/Codex，保留尝试历史。数据与任务未准入、旧修复/评审积压、缺新证据时 WAIT；禁止重复建卡、清空失败队列或绕门。训练使用独立验证的S/A级适用数据与许可，B级为研究，C待清洗，D隔离；S级负面事例同样珍贵。模型内参数可替换，数据资产和可验证工程经验持续积累。

参考每日执行/反馈：[KIL Daily Loop](KIL_DAILY_LOOP.md)、[Data Feedback](DATA_FEEDBACK_LOOP.md)、[Data First](KIL_DAP_DATA_FIRST_DOCTRINE.md)。真实一日USD-M试点的冻结原始/规范化哈希、序列缺口和重复数据审计、两次一致重放、独立KTB及恢复证明均待补，计划不等于实际运行。保留数据规模、实际耗时、独立验收与失败历史。前瞻测试需固定版本、基准、时间范围和门槛，尚未批准真实账户、实盘、部署或自动晋级。

## 7. 研究参考

- Cont, Kukanov, Stoikov: [The Price Impact of Order Book Events](https://arxiv.org/abs/1011.6402).
- Bouchaud 等: [Price impact](https://arxiv.org/abs/0903.2428).
- ETF与BTC价格相关研究参见 [doi:10.1016/j.frl.2026.111142](https://doi.org/10.1016/j.frl.2026.111142).
- 数据源与试验详细边界见 [#1138](https://github.com/huliye24/emergenzix/issues/1138)、[#1139](https://github.com/huliye24/emergenzix/issues/1139)、[#1140](https://github.com/huliye24/emergenzix/issues/1140)、[#1141](https://github.com/huliye24/emergenzix/pull/1141)。


## 8. Owner decision: BTC-first scope and data-use gate (2026-12-28, 14:27 UTC+8)

The next research iterations concentrate on Bitcoin only (BTCUSDT spot and USD-M perpetual, distinct instruments); defer ETH, other assets and cross-asset model expansion. The earlier cross-asset comparisons describe a possible longer-term scientific test, not a current assignment. Preserve existing code and experiments. The immediate question is whether a simple, fixed BTC market-state baseline remains robust after explicit settlement costs, with no live or account actions.

- Evaluate completed historical BTC windows with an identical observation cutoff, cash, hold, fixed exposure control, one-timescale and two-timescale trend baselines. For the perpetual contract, separately book mark-to-market P&L, time-stamped signed funding cashflows, fees, assumed slippage and minimum-notional/quantity constraints. Do not use future funding rates as features. Check boundary ordering when funding and a decision share a timestamp; use exact exchange receipts when available, otherwise label mark-price samples and execution prices as approximations. Validate coverage, source file hashes, revisions, expected settlement cadence, gaps and repeated replay; missing observations are HOLD, not zeros. Compare fixed parameters, regime and forward holdout; never promote based on a retrospective uplift.
- A data asset's rights are part of its identity. Before ingesting for a reusable corpus, publishing derived research, training or enabling a commercial use, record the exact source, terms version/date, permitted purpose, sharing and processor limits, source attribution and applicable license. Public download does not imply unrestricted ownership or commercial use.
- In particular, [Binance Vision Dataset Terms, version 1.1, 2026-12-21](https://github.com/binance/binance-public-data/blob/master/TERMS_AND_CONDITIONS.md) distinguish noncommercial research/personal trading from commercial use and constrain redistribution, including derived results and provider processing. E01–E05 source-derived numerical outputs and analytical results are withheld from the final research-branch document pending source-specific rights review; prior public draft history is not a permission receipt. Do not add downloaded data, derived analytics or trained model output to this public repository or its commercial asset corpus without the applicable permission and license checks. Personal offline research and commercial data production remain separate. A commercial rights receipt is not established by this document.
- New BTC funding-aware evaluation: private research review only; public numerical results and dataset artifacts withheld pending rights review. No claim of KTB independence, forward performance, completed data-asset admission, commercial license, deployment or execution authority. Keep the independent test contract and objective here; use a rights-cleared source and run the same test before any commercial use.


## 9. RHEO-ANCHOR | 现货价格锚与衍生品冲击（owner, 2026-12-28 14:32 UTC+8）

The BTC research process observes spot and USD-M perpetual together, not an isolated futures price. Spot is an economic reference for exchange of the underlying asset; the location of *information discovery* is an empirical question. A leveraged contract can transmit information and liquidity shocks through arbitrage, liquidation and hedging. Neither price level nor a large futures volume alone establishes cash entering BTC, an intrinsic price, or a bubble.

Define S(t) as an independently observed point-in-time spot midprice (or explicit trade-price proxy), F(t) as the actual perpetual traded/midprice on a matched clock, I(t) as the specified spot index, M(t) as mark price (risk/funding reference, not necessarily executable). In common quote units:

- Basis b(t) = ln(F(t)/S(t)); Δb = Δln F − Δln S. Track signed basis, absolute deviations, mean reversion and duration relative to lagged history; report index and mark separately. A price premium or discount is not necessarily mispricing after financing, fees, liquidity, stablecoin and hedge risks.
- Spot capital evidence: independently scoped ETF flows, actual spot trade/quote/order-flow imbalance, liquidity and on-chain movement only when available and rights-cleared. None are interchangeable with global cash flows.
- Derivative evidence: OI in contract/base units (separate from USD-notional revaluation), signed funding, basis, liquidation side and volume, L2 depth/dislocations and real executions. OI growth alone cannot identify direction (each contract has counterparties); funding is a carry/crowding proxy, not proof of directional cash movement.
- Shared latent price versus transient deviations: p_s=m+u_s; p_f=m+u_f. The common m and deviations are estimated with uncertainty, rather than asserting u_s=0. Investigate error correction Δp_s=α_s b(t-1)+lags+ε_s, Δp_f=α_f b(t-1)+lags+ε_f. A stationary basis alone cannot tell which market leads; test both adjustment coefficients and short-horizon returns, microstructure noise, asynchronous trades, common external news and volatility regimes. Daily closing prices can test co-movement and daily basis, not second/minute price leadership.

**Preregister E07 evidence gates.** (1) Align independent closed BTC spot and perpetual observations on UTC grids, as-of and event times, same quote/venue or explicitly bridge stablecoin/venue, no stale fill. Compare same-day and symmetric lead-lag correlation with 1d/4h/15m windows where rights permit; finer trade/quote data and noise-robust lead-lag methods needed for actual discovery. (2) Test lagged basis reversion, both error-correction equations, compare low/high basis and funding/OI regimes under common volatility and liquidity; event labels use subsequent data only after decision. (3) Fixed train/validation/test, matched baseline using spot-only and perpetual-only returns, then joint data. Evaluate incremental OOS accuracy, calibration, abstention and net risk-adjusted return on an untouched interval; disclose failure and selection bias. Include costs and actual funding if evaluated as a perpetual strategy, never present last price as fill or index as a trade. (4) Learn whether derivatives shocks close via spot following or futures reverting, without conflating lead with causal effects. If observations conflict or rights/coverage/availability are incomplete, UNKNOWN. No fixed causal assertion, arbitrary weighted composite, or automatic trading signal.

The user initially suggested spot anchors price and derivatives may introduce more transient fluctuation; the formulation above tests that hypothesis and its counterexample. Public research indicates results depend on venue, sampling and period. For example, [Baur and Dimpfl, Price Discovery in Bitcoin Spot or Futures?](https://papers.ssrn.com/sol3/papers.cfm?abstract_id=3171464) reports spot leadership in its setting; [Alexander and Heck, 2020](https://doi.org/10.1016/j.jfs.2020.100776) reports stronger derivatives discovery in its crypto exchange sample; [Price Discovery in Bitcoin Spot or Futures? The Jury Is Out](https://doi.org/10.1002/fut.22560) finds time variation and sensitivity to methods. These are evidence for testing, not a substitute for our synchronized BTC sample. See [2025 study on high-frequency price discovery and asynchronous trades](https://doi.org/10.1016/j.jimonfin.2025.103415).

Private exploratory daily paired-price evaluation has been performed, but no public derived numerical output is included due to Section 8 rights review. Higher-frequency/actual arrival time, real L2, independent data rights and KTB gates remain HOLD. Preserve BTC-only scope and existing baseline. No duplicate framework, new scheduler, production activity or live execution.


## 10. E08 | BTC 现货独立来源趋势确认与衰减反证（2026-12-28）

**Objective:** 降低双趋势在临界点反复进出时的成本，同时不损害其躲避大回撤的能力。基线不变，先研究再决定是否实现候选。This section contains aggregate observations from a separate published spot-data source, not the restricted E06/E07 material.

**Source and license provenance.** Bitstamp BTC/USD minute observations, [ff137/bitstamp-btcusd-minute-data](https://github.com/ff137/bitstamp-btcusd-minute-data) historical bulk gzip, attributed to **Zielak (mczielinski), Bitcoin Historical Data, Kaggle**, version 706. See [publisher data license](https://github.com/ff137/bitstamp-btcusd-minute-data/blob/main/DATA_LICENSE) and [source manifest](https://github.com/ff137/bitstamp-btcusd-minute-data/blob/main/data/original/source-manifest.json). Publisher declares the historical input and adaptations [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/); any redistribution of that input/adaptations must comply with attribution/share-alike. This section reports our own aggregate research, not raw data or a relicensing of project code. Original Kaggle license page not independently readable at this check; source-specific commercial corpus admission still HOLD. Source gzip SHA-256 `1be152060b39327b669cbed236eeb283191fadaf3862f76c1e974be54ceb1a20`, matched publisher manifest; exactly 6,847,200 ordered minute rows verified. Daily aggregates (2015-09-01 through 2025-01-01 inclusive, 3411 days) digest `ca9c45f34fa5d3350129377b2e59d53c110a4f47977d90e2919c3f1e6b2efeec`. No raw market-data redistribution.

Data caveat: publisher fills missing minutes with zero-volume flat candles. Ignore these as execution quotes; daily opening and ending price are respectively first and last positive-volume minute open/close, requiring the first within 15 minutes of UTC day open and last within final 16 minutes, 1440 minute records and finite positive valid OHLC. Times are closed-data proxies, not executable guaranteed prices. Actual historical receipt timestamps unavailable; assume complete day observed by t−1, decisions at t use t−2 close or earlier. 2020-04-25 last positive-volume minute 19:57 UTC and 2020-04-26 first 00:45 UTC fail boundary checks. Thus **2019–21 and full 2016–24 are HOLD** for every arm. Do not bridge these gaps or cherry-pick uninterrupted days. Evaluate separately the remaining predefined complete 2016–18 and 2022–24 blocks, each 1096 intervals, resetting equity to one and including final exit. No intraday drawdown, funding or shorting in this spot experiment.

### Fixed rules, no optimization

Let r_h(t)=C(t−2)/C(t−2−h)−1 with valid contiguous lookback, D(t)=[r90(t)>0 and r30(t)>0]. Let V(t)=[r7(t)<0 and r30(t)<r30(t−7)].

- BASE: D(t) (existing dual horizon).
- CONFIRM2: D(t) and D(t−1). Two eligible successive days to enter; exit immediately on invalidation/unknown, never wait twice to cut risk.
- DECAY: D(t) and not V(t). A single falsifiable short-term acceleration proxy; not a latent-flow estimator.
- CONFIRM2+DECAY: D(t) and D(t−1) and not V(t) and not V(t−1).
- CASH, HOLD and constant 40% target-weight controls. No asset switching; zero cash yield, no leverage. An unknown signal abstains; missing execution price prevents a complete backtest. Position size after friction is exact fraction w of equity: for current BTC quantity q, price p, equity e, one-way proportional cost c, target q* = w(e+c p q)/(p(1+w c)) on buy, or w(e−c p q)/(p(1−w c)) on sell. Deduct c p|q*−q|, accrue q*(p_next−p), charge final exit. This includes rebalancing costs on the 40% control; no actual order fills/min-notional/spread model. Use 10bp and 25bp one-way stress; no parameter fitting; report target changes, actual normalized notional turnover, exposure, equity/MDD/Sharpe. Input corpus had no unknown decisions in the two complete blocks.

### Results (net cumulative return / daily-open max drawdown / annualized Sharpe / target changes)

| Period and cost | BASE | CONFIRM2 | DECAY | CONFIRM2+DECAY |
|---|---|---|---|---|
| 2016–18, 10bp | +833.19% / 48.69% / 1.653 / 58 | +736.97% / 46.06% / 1.591 / 40 | +557.06% / 52.54% / 1.590 / 96 | +404.15% / 56.09% / 1.427 / 76 |
| 2016–18, 25bp | +755.43% / 50.13% / 1.599 / 58 | +688.23% / 46.94% / 1.554 / 40 | +468.94% / 53.87% / 1.486 / 96 | +349.83% / 56.94% / 1.342 / 76 |
| 2022–24, 10bp | +117.03% / 24.51% / .984 / 60 | +124.14% / 28.45% / 1.036 / 46 | +109.35% / 23.78% / 1.047 / 98 | +111.61% / 30.04% / 1.125 / 72 |
| 2022–24, 25bp | +98.35% / 25.63% / .887 / 60 | +109.19% / 29.94% / .960 / 46 | +80.73% / 26.47% / .864 / 98 | +89.95% / 32.10% / .980 / 72 |

10bp controls HOLD: 2016–18 +755.55%/83.42%/1.303, 2022–24 +101.52%/67.00%/.700; 40% daily target +192.25%/46.85%/1.296, +46.59%/33.41%/.693. At 25bp HOLD +752.98%/83.42%, +100.91%/67.00%; 40% +188.81%/47.07%, +45.29%/33.54%. BASE exposure47.63%/37.96%; CONFIRM2 45.07%/35.22%. CONFIRM2 reduces binary target changes 58→40 (−31.0%) and 60→46 (−23.3%), but costs return in the older period and increases drawdown in the recent period. DECAY creates more switches and lowers stressed returns in both blocks. Note BASE at 25bp underperforms passive HOLD on 2022–24 cumulative return even while reducing drawdown. Preserve all adverse evidence.

Re-run on identical aggregate input produced byte-identical output, result JSON SHA-256 `bf6f2b66722496b1f168685164f01ef518131b5cfcab95128cc301a65481fea7`. Local research replay is not KTB, and block results are retrospective; earlier calendar period differs from earlier Binance backtest but is not a sealed prospective test. No promotion: retain BASE as reference; CONFIRM2 is a research contender for lower turnover, not proven superiority; hard decay gate rejected as default candidate. Neither confirmation nor decay should be deployed or merged by this document. Spot confirmation against a perpetual signal separately requires rights-cleared synchronized observations and same execution/risk budgets (E07); no new claim yet.

### Next single experiment task (reuse #1138/#1140; not a new queue dispatch)

Determine whether failure episodes are attributable to one-bar positive runs, post-entry volatility, delayed re-entry or missed trend continuation. Freeze the event unit to a contiguous baseline long episode, use matching first eligible signal time and cost budget, compare BASE vs CONFIRM2 and report avoided false entries, missed profitable days, delay, extra drawdown, unknown and no-trade outcomes. Include exact counterexamples: one-day spike followed by invalidation (confirmation stays cash); sustained trend (enters at second observation, misses first interval return); negative or unknown observation resets after one day and exits immediately. No more parameter sweeps; require genuinely untouched or prospective held-out interval, independent source rights, KTB on candidate/latest cumulative tree and same-market friction. If no positive net increment under risk-matched cost stress and acceptable drawdown, reject promotion. The published [Open Bitcoin Metrics dataset](https://github.com/diegorllanos/open-bitcoin-metrics) ([release DOI](https://doi.org/10.5281/zenodo.21156871)) declares CC BY 4.0 for its dataset; separately evaluate metric-specific licenses and reconstruction from a Bitcoin Core node before using on-chain facts as independent slow-flow observations. On-chain transfers are not automatically external cash flow.


## 11. RHEO-BELIEF | 贝叶斯信念更新与策略失效（2026-12-28）

Owner requested the belief layer. Long thesis is a falsifiable hypothesis H_t defined over a fixed target horizon, not a certainty about the next price or a license to hold unbounded risk. Evidence can be late, noisy, correlated or conflicting; absence of information is not evidence against H.

```text
p^-_t = a p_(t-1) + b (1 - p_(t-1))
a = P(H_t | H_(t-1)); b = P(H_t | not H_(t-1))
logit(p_t) = logit(p^-_t) + Σ_g ln[P(e_g | H_t) / P(e_g | not H_t)]
```

The likelihood groups are predeclared independent conditional on the hypothesis, with a fixed calibration/version identity. Spot trend and its derived moving averages, or price/basis and related derivatives metrics, are correlated and cannot be counted as independent merely by assigning distinct names. If dependence is not established, use one joint likelihood, not repeated evidence multiplication. All observations and calibration samples must be point-in-time. Prior transition and likelihoods are real model parameters to estimate and validate on rights-cleared past windows, not invented confidence. A model version change invalidates its prior state until a new initial state is explicitly supplied. Risk is independent of belief.

Candidate decision rules (offline, long/flat): a higher entry threshold and a lower exit threshold establish persistence. Sufficient evidence and strong non-conflicted posterior may propose entry; existing long positions may propose keeping while thesis remains above exit threshold; if posterior falls below the exit threshold with adequate evidence, propose exit. Conflicting evidence does not justify a new position. Missing required evidence and unknown risk produce UNKNOWN, not a hold instruction. Independent risk EXIT overrides missing evidence and high confidence; NO_NEW prevents entry. Opposite-direction/reversal needs its own hypothesis, evidence and risk budget; v0 does not support shorting.

[Issue #1143](https://github.com/huliye24/emergenzix/issues/1143) / [Draft PR #1144](https://github.com/huliye24/emergenzix/pull/1144) commits two offline Go files. Candidate code is not a calibrated AI model and does not replace #1140. Synthetic hand calculation: p=0.5, identity prior transition, likelihood ratio 3 gives 0.75; subsequent ratio 2/3 gives 2/3; ratio 1/9 then falsifies the example thesis below 0.3. Opposing ratios 3 and 1/3 cancel rather than double-counting direction; conflict bars entry. All example numbers are fixtures, not market estimates, recommended thresholds or profit claims.

Next experiment: preregister hypothesis definition/horizon, label availability and decision cutoff, estimate transition and likelihoods on past only with smoothing and uncertainty, validate correlation/grouping, Brier/log-loss/calibration and selective coverage against constant prior, spot-only and dual trend. Stress input outage, contrary evidence, stale duplicate and false breakout; compare risk-matched cost-aware BTC spot and USD-M replay and prospective holdout, including false exits, delay, drawdown and abstention. No calibration or sample-outcome claims until independent rights and KTB verification. Preserve failed outcomes. No deployment, trading authority or self-approval.


## 12. E09 | 真实 BTC 历史数据的贝叶斯信念初步校准（2026-12-28）

**Do not promote.** This is an independent Python arithmetic research reference for the RHEO-BELIEF probability contract (#1144), not a live integration, independently validated Go calibration, or a training corpus.

Source: same distinct Bitstamp BTC/USD minute corpus attributed in E08 to **Zielak (mczielinski), Bitcoin Historical Data, Kaggle** (historical CC BY-SA 4.0 as declared by publisher); recent updates attributed to **Bitstamp BTC/USD minute data, github.com/ff137/bitstamp-btcusd-minute-data** (publisher CC BY 4.0). [Source terms](https://github.com/ff137/bitstamp-btcusd-minute-data/blob/015b49b10edd0dc97477b067b64fc3e435ae7af9/DATA_LICENSE); license/source-specific admission still requires independent review; do not redistribute raw data or assume unrestricted commercial corpus rights. Frozen publisher commit `015b49b10edd0dc97477b067b64fc3e435ae7af9`; historical file 6,847,200 rows SHA256 `1be152060b39327b669cbed236eeb283191fadaf3862f76c1e974be54ceb1a20` Git blob `82175ab2da5d4acb24542b8ed254a5b320885f73`; recent file 1,037,006 rows SHA256 `c031941d86d6f4e26baf7dbabba43c61fadf49bad26489db969fda684355bdcb` blob `8eb0dafca167d19f1a844f5de99c121f4bd7c434`; both matched pinned source blobs. 7,884,206 consecutive minute rows across two files. Use complete daily positive-volume opening/closing observations exactly as E08 (publisher fills missing minutes with flat zero-volume candles, no fictitious fills); daily 2015-09-01–2026-11-30 4109 rows, normalized SHA256 `c918290c30e5d5e90e2f24d60b6f371408b285cd9634c337a576c2ae0f72885e`; invalid 2020-04-25/26 boundary observations explicitly excluded from dependent examples. Actual historical receipt time unavailable; full-day availability assumption and t−2 cutoff remain.

### Frozen prediction target and model

H_t = whether an unlevered spot long from first eligible UTC open t to first eligible open t+7 days is positive net of 10bp each way, i.e. `O(t+7)/O(t)*(1−.001)/(1+.001)>1`. This is a deliberately operational label, not an intrinsic market regime. Require contiguous valid execution boundaries over label and contiguous 91-day observation window through t−2; include previous observation category for all arms. Train only 2016–21 with horizon purged at split, validation 2022–24, test 2025-01-01 through 2026-11-30 exclusive with labels ending strictly before boundary. Test is time-separated for this fit and a new Bitstamp interval for this calibration, not a genuinely prospective blind market era. No parameter sweep. Evaluate daily overlapping labels and primary nonoverlapping Monday 7-day labels. The apparent persistence of seven-day overlapping outcomes is not proof of fundamental regime stability.

Define one joint categorical evidence group C_t from signs of r90 and r30 (four possibilities; 0=both nonpositive, 1=short positive only, 2=long positive only, 3=both positive); do not multiply these correlated signals as separate groups. Fixed Beta(1,1)/Dirichlet-one smoothing. Train n=2083 of 2185 possible days, H count1153 true/930 false; prior p0=.553477, a=P(H_t|H_prev)=.841421, b=P(H_t|not H_prev)=.195489 (adjacent eligible labels; counts 00=748,01=181,10=182,11=970). Empirical likelihood P(C|H)=[.195333,.112360,.165082,.527226], P(C|not H)=[.226981,.117773,.211991,.443255]. These are frozen historical estimates, **not validated deployable parameters**. Compare:
1. Constant p0.
2. Static Bayesian P(H|C_t) from p0 and likelihood, no recursion.
3. Recursive transition + unconditional C likelihood each day.
4. Recursive transition + P(C_t|H_t,C_prev) likelihood, conditioning on preceding category to reduce repeated same-price evidence. It is still an approximate model; conditional independence and Markov property not established. Estimate conditional counts using train-only adjacent past feature values. In each validation/test run initialize p0 once and update sequentially; unknown days use transition only and abstain from evaluation. No test-based calibration.

### Results (Brier / log-loss; lower is better)

| Model | 2022–24 daily (n1089) | 2025–26 daily (n691) | 2022–24 Monday (n156) | 2025–26 Monday (n98) |
|---|---|---|---|---|
| Constant | .252123/.697421 | .257116/.707445 | .255602/.704406 | .259408/.712047 |
| Static Bayes | .251996/.697227 | .257969/.709331 | .254031/.701336 | .260893/.715242 |
| Recur unconditional | .258991/.711874 | .265951/.726552 | .260334/.714933 | .270922/.736722 |
| Recur conditioned | .252456/.698836 | .262648/.719822 | .260459/.716577 | .262508/.718266 |

Validation observed rate 50.69%; test observed rate 46.02% (training 55.35%). Test daily sign accuracies constant/static/unconditional/conditioned =46.02%/49.06%/47.61%/45.73%; weekly 43.88%/46.94%/44.90%/42.86%. High-confidence conditioned forecasts (p≥.7 or≤.3) only 2.03% of test daily forecasts, correct 28.57%; weekly coverage 1/98, insufficient to assess quality. Test weekly paired Brier difference vs static: unconditional +.01003 (approx. 95% moving four-week bootstrap interval [−.00195,.02499]), conditioned +.00162 [−.00601,.01189], 1000 replicates seed1143; positive is worse, uncertainty includes zero. Both recursive variants failed to show robust improvement; conditioning attenuated degradation on test but did not outperform constant. No trading cost-aware portfolio profitability conclusion from these label probabilities.

Twice reproduced result byte-for-byte, JSON SHA256 `75e0924c55101a963cef1d8041b02e4797fd0b6058fad9e525eb26b786d35c68`. Real result invalidates the idea that recursive repetition of one price family by itself creates useful high-confidence belief. Keep BASE and the general Bayesian mechanism only; do not promote these estimates, use posterior to control live capital or manufacture confidence. Next test independent, rights-cleared observation channels, joint/innovation likelihoods, changed base rates, calibrated abstention and genuinely prospective holdout. If they do not add incremental Brier/log-loss or net risk-controlled evidence, keep the simpler baseline.

## 13. E10 | 进场事件归因：错过真实趋势与避免错误进场（2026-12-28）

User requested experience-level evidence instead of aggregate-return optimization. Same frozen Bitstamp source/attribution/rights conditions as E09. A unit is one **complete, non-overlapping BASE long episode**, with known previous false signal, first true signal t, contiguous true days, known false exit x, and valid positive-volume execution boundaries throughout. Exclude left-censored, unknown origin/exit, crossing split or missing execution; no reconstruction or shifting market prices. Train 2016–21 (55 episodes; one left-censored start, one unknown-origin entry and 92 unknown signal days excluded), validation 2022–24 (30), test 2025–26 through Nov29 UTC (14). Same t−2 availability. In both counterfactual arms start from the same event/time and end at the same exit: BASE enters t; CONFIRM2 enters t+1 only if signal remains true, else stays cash. Net-log-return per episode = ln(exit/entry)+ln[(1−c)/(1+c)]. For a multi-day confirmation episode, difference is exactly −ln(O(t+1)/O(t)); for a one-day episode, skipping effect is negative BASE net-log-return. No leakage of future episode duration into the decision.

**10bp each-way results:**

| Split | Episodes | One-day negative / total | Multi-day wait beneficial / total | Durable profitable (≥7d) wait beneficial / total | Sum wait−base log-return |
|---|---:|---:|---:|---:|---:|
| 2016–21 | 55 | 8/14 | 23/41 | 4/14 | +.18133 |
| 2022–24 | 30 | 6/7 | 10/23 | 2/9 | +.03223 |
| 2025–26 | 14 | 3/6 | 4/8 | 1/4 | −.03795 |

Across 99 completed episodes 27 last one day; 17 were losing after cost, 10 profitable. The waiting rule avoided 17 losing one-day entries but missed 10 winning one-day entries. For 27 retrospectively identified durable profitable episodes, delay benefited only 7 and cost return in 20. Durable denotes a **future outcome label**, never a live feature. Last test's one-day skips saved .03710 and missed .05523 log return; multi-day delay saved .05755 and missed .07737. Test aggregated event contributions: BASE +.07248 log, CONFIRM2 +.03453 log; 25bp stress BASE +.03048, CONFIRM2 +.01053, difference −.01995. These paired log contributions cover only complete eligible episodes, not a complete continuous portfolio backtest or acceptance proof.

An observable entry-strength proxy was fixed before test: min(log r30 price ratio, log r90 price ratio) / (standard deviation of trailing 30 closed daily log returns × sqrt(30)). Threshold from training median .169333; low/high bins were not tuned using later outcomes. 10bp sum wait−base log-return by low/high: train −.02206 / +.20339; validation +.06083 / −.02860; test −.08574 / +.04779 (test n5/n9). Signs reverse across periods. No reliable price-only method for knowing when a one-day wait pays. Test has just 14 episodes; do not promote any bin or claim statistically robust classification.

Repeated same-input result byte-identical, aggregate JSON SHA256 `a594e7d8cfc8f9e3278d12b284e244a47bd35b38d8fb91be95d0a62c7e153a41`. No raw observations or per-event market prices published. This is the proposed private DNE experience record schema: frozen dataset/rights/version, UTC signal and as-of times, event/feature version, entry strength and uncertainty, BASE and delay counterfactual decision, realized one-day/multi-day/net-cost outcomes (post-decision only), risk/unknown, outcome availability, episode duration and exit reason. A profitable future label must never be backfilled into the original decision. KTB independently verifies sample eligibility and counterfactual accounting before data-grade admission. Keep negative outcomes and missed winners equally. Researcher reference only; actual corpus rights, independent KTB and forward evidence HOLD.

**Next research:** collect a lawful independent slow observation (e.g. full-node-derived Bitcoin data with documented CC BY provenance) and distinct spot-flow observations, align arrival times, test whether they add time-separated predictive value for waiting-benefit/false-entry risk over price-only baseline. Reuse RHEO-BELIEF and existing data protocols; no additional live system, automatic execution or strategy replacement. Given sample scarcity, prioritize prospective event collection and independent feature validity over optimizing a threshold on the 14 test episodes.


## 14. E11 | 同预算因果滤波实证比较（2026-12-28）

**Result: generic smoothing does not establish a superior trading rule.** Same frozen Bitstamp sources and attribution/license boundaries as E09. Both downloads initially timed out; resumed pinned files and verified original SHA256, reconstructed identical 4109 daily rows/hash `c918290c30e5d5e90e2f24d60b6f371408b285cd9634c337a576c2ae0f72885e`. No synthetic gap fill, no source substitution. Only the input observation is filtered; every candidate retains the same dual 90/30 positive-horizon long/flat rule, t−2 close availability, observed UTC first positive-volume minute execution-price proxy and fee-adjusted quantity math from E08. Reset filters on missing observations, same 91-day valid prefix, same final liquidation. 2016–21 training-only robust daily return scale `1.4826*MAD=0.024636901916` from 2188 eligible adjacent returns. No optimization or selection of parameters on validation/test. Model assumes observation noise scale from log-price increments, not a verified decomposition.

Five candidates:
- RAW, one-sided EMA7 (α=.25).
- Local-linear Kalman state (level, slope), transition matrix [[1,1],[0,1]], observation [1,0], R=scale², Q=diag(.05R,.0025R), initial covariance diag(R,R).
- ROBUST: same model; observation covariance inflated by max(1,(abs(z)/3)²) where z is normalized innovation using predicted covariance + nominal R.
- ADAPTIVE: ROBUST plus signed innovation CUSUM, clip z to ±3, drift .5, threshold 8; at trigger inflate predicted level/velocity variance by 25R/.5R, nominal observation R for that update, reset CUSUM. This is a deterministic change-candidate detector, not a proven change point.

Synthetic 400 paths, seed1144, 240 observations: known level slope +.0025, switches to −.0025 at t120, measurement SD .01, temporary +.08/−.08 spikes at t60/t180. Separate persistent level jump +.06 at t120; same measurement SD and temporary spike at t60. No market inference from simulated ground truth. Reversal delay: first of three consecutive correct negative seven-day slopes after reversal; step delay first of three estimates within .015 of new level. Mean results:

| Method | Latent-level RMSE | Shock MAE (4 observations) | Wrong slope sign | Reversal delay days | Permanent-step delay days |
|---|---:|---:|---:|---:|---:|
| RAW | .012543 | .025926 | .11511 | 5.18 | 1.09 |
| EMA7 | .008118 | .006933 | .00778 | 6.54 | 4.47 |
| Kalman | .006215 | .017818 | .02483 | 5.60 | 2.54 |
| Robust | .005118 | .006020 | .00549 | 5.60 | 3.29 |
| Adaptive | .005119 | .006020 | .00549 | 5.60 | 3.29 |

Robust lowers latent-state error about 59% vs noisy raw in this simulation, but costs delay. Adaptive detector almost never triggers in this synthetic slope-reversal setting (mean .0075 triggers/path); no improvement claim.

Real historical results, identical rule/costs, no live leverage/funding. Validation block 2022–24, test 2025–26 to Nov30 exclusive. Same previously examined Bitstamp era, **not blind forward test**. All candidate signals use causal prefix; truncation prefix checks match full-run results. No unknown decisions in these two complete windows. Results net return / maximum daily-open drawdown / annualized Sharpe / target changes:

| Period / fee | Raw | EMA7 | Kalman | Robust | Adaptive |
|---|---|---|---|---|---|
| 2022–24 10bp | +117.03%/24.51%/.984/60 | +108.90%/30.19%/.934/20 | +107.29%/26.76%/.938/26 | +101.58%/26.76%/.909/26 | +98.86%/25.53%/.887/36 |
| 2022–24 25bp | +98.35%/25.63%/.887/60 | +102.72%/31.02%/.903/20 | +99.36%/27.20%/.896/26 | +93.87%/27.20%/.867/26 | +88.40%/26.42%/.830/36 |
| 2025–26 10bp | +7.52%/16.65%/.292/28 | −17.22%/24.56%/−.427/18 | −2.08%/17.71%/.035/16 | −2.08%/17.71%/.035/16 | −1.06%/16.85%/.064/16 |
| 2025–26 25bp | +3.10%/18.14%/.179/28 | −19.42%/25.68%/−.501/18 | −4.41%/18.69%/−.032/16 | −4.41%/18.69%/−.032/16 | −3.41%/17.84%/−.002/16 |

Event attribution against complete unfiltered BASE episodes at 10bp: validation 6 one-day losing entries, each filter avoided 4; original 9 durable profitable episodes, EMA/adaptive missed first day on 6, Kalman/robust on 7. Test 3 one-day losing entries, Kalman/robust/adaptive avoided 2, EMA 1; original 4 durable profitable episodes, Kalman/robust/adaptive missed the first day of all 4, EMA 3. In these observed episodes no durable episode was missed in its entirety, but entry delay is costly. Price smoothing reduction in turnover is not sufficient to promote. Record aggregate SHA256 `8248e41954d75a1f1a536ccc3881330a6576b34d6c19c1e762ddc79c206d9c6c`. Source code arithmetic reference SHA256 `c07263d808e96c1973c88984044c3d5c6f0757a5e8116a4741bd17ed668cf39b`; not independently KTB-tested.

Download fallback separate protocol (specified due to initial transfer interruption): complete recent-only CC BY-declared file, matched E09 hash; train Jan9–Apr30 2025 scale .0177059062 (112 returns), validate May–Dec2025 and test Jan–Nov2026; not a second blind test. In 2026 test adaptive +2.24% versus RAW +.99% at 10bp, but May–Dec2025 adaptive +5.43% versus RAW +8.80%; test protocol sensitivity again argues against promotion. Recent-only result SHA256 `7495e5a624fa6640385adfed5073f51790c8266d1d8a74e2f4e63c39c73d958f`. No selected favorable window as the final answer. Retain RAW reference; reject blanket price filtering as a default decision rule, and use robust filter as a state-estimation candidate only.

Literature: [Kalman 1960](https://doi.org/10.1115/1.3662552), [Bayesian online changepoint detection](https://arxiv.org/abs/0710.3742), [Student-t robust Bayesian filtering](https://arxiv.org/abs/1703.02428). These motivate causal methods, not empirical trading gains.

## 15. RHEO-CURRENT | 江流双市场状态分解过滤器（owner 15:16–15:19）

**Specialized mathematical prototype, not an accepted trading strategy.** Rather than discard fast prices, separate economically distinct latent states and learn what changes are supported by independent observations. Define spot log mid/last-trade proxy s, same-quote synchronized perpetual log executable-mid/last-trade proxy f. State x=[m,v,u,b] where m = persistent shared log-price component, v = its velocity, u = temporary common liquidity/price displacement, b = derivative-specific basis deviation. None is an observable intrinsic BTC value.

```text
m_t = m_(t-1) + Δt v_(t-1) + β F_(t-1) + η_m
v_t = φ v_(t-1) + κ F_(t-1) + η_v
u_t = ρ_u u_(t-1) + γ_s O_s(t-1) + γ_f O_f(t-1) + η_u
b_t = ρ_b b_(t-1) + δ' D_(t-1) + η_b
s_t = m_t + u_t + ε_s
f_t = m_t + u_t + b_t + ε_f
```

F is scoped external-flow / prior-stock ratio (e.g. actual ETF universe AUM, separate channels; no global cash estimate); O_s/O_f are signed order-flow/depth ratios, not raw volume; D includes signed basis/carry/funding and changes in OI in original units and liquidation side when genuinely observable. OI alone has no directional sign and market cap isn't money injected. Coefficients and ρ cannot be guessed from a short coincident price series. F only enters when actually available; no zero-filled unavailable flow. Fit causal lagged inputs, estimate uncertainty and separate the endogenous bidirectional price/flow feedback; independent controls and future outcome required.

Use observations [s, f−s] and H=[[1,0,1,0],[0,0,0,1]]. Tracking the spread separately prevents a derivative-only deviation from being mistaken for a permanent common trend. Its observation error contains negative spot error; retain the transformed covariance rather than treating spread and spot as independent. Common level m and temporary u enter spot additively, so **one timestamp cannot identify their allocation**. Dynamic persistence priors and truly independent market evidence are necessary; simultaneous persistent shock is an explicit counterexample.

Robust observation update: y=observation−H x^-, S=H P^- H' + R; scale each marginal residual z_i=y_i/sqrt(S_ii); inflate R to D R D' with D_ii=max(1,|z_i|/3) (cross-covariance retained); K=P^- H' (H P^- H' + D R D')^-1; x^+=x^-+K y. Joseph covariance update preserves symmetry/positive-semidefinite behavior. This is a fixed synthetic Huber-like prototype, not the exact optimal Student-t filter. Production research should estimate observation covariance from lagged spread/depth/quote freshness, support genuine missing groups and no lookahead. Change-state component must have distinct transition covariances and be selected by calibrated online innovation/change likelihood with independent real-market evidence; do not label a large common innovation noise solely because it is large.

RHEO-BELIEF consumes **innovation/evidence conditioned on prior information** and estimated state uncertainty, not repeatedly multiplying smoothed price and derivative transforms of the same price. Candidate decisions: posterior on long thesis and confidence in v plus risk gate; if uncertain, abstain/retain no-new status. Must not automatically trade basis, reset state or reverse direction without separate calibrated evidence. All financial evaluation uses same cost/risk baseline and actual/frozen execution data.

### E12 synthetic comparison (actual Python prototype; no real L2/AUM or external-flow inputs used)

Fixed test only: T=[[1,1,0,0],[0,1,0,0],[0,0,.4,0],[0,0,0,.25]], R=0.0001 × [[1,−.5],[−.5,1]] in spot/spread space, Q=R_scalar × diag(.05,.0025,.25,.5), initial diagonal covariance R_scalar, initial state (spot,0,0,perp−spot), robust covariance as above. No externally supplied F/O/D in this experiment; absent data does not establish those effects. 200 seeded paths per scenario, length240, seed1145. Common transient u AR(.4) innovations SD .003 with temporary ±.08 impulses at t60/180; derivative b AR(.25) innovations SD .004 with ±.10 impulses at t40/160; two measurement noises each SD .01, correlation .5. True m evolves slope +.0025/−.0025 with reversal at120 or permanent +.06 common level step at120. Compare raw spot, prior robust spot-only and joint state filter; use level RMSE after20 warmup, MAE over 4 observations after each common shock, and E11 delay definitions.

| Scenario | Method | Latent-level RMSE | Common-shock MAE | Change delay |
|---|---|---:|---:|---:|
| Temporary shocks + reversal | Raw spot | .013431 | .033916 | 5.425 |
| | Robust spot | .006290 | .013890 | 5.530 |
| | Joint Current | .006050 | .014515 | 5.605 |
| Permanent common step | Raw spot | .013418 | .033857 | 1.315 |
| | Robust spot | .007932 | .014070 | 3.365 |
| | Joint Current | .007491 | .014753 | 3.255 |

Synthetic joint basis RMSE .009984 / .009995. Joint estimates m modestly better (about 3.8% and 5.6% lower RMSE than robust spot) in this model-generated world, but common-shock MAE worsens and persistent step still recognized later than raw. This is not a market result or proof of superior filtering. Result SHA256 `093ba8541384706650cd1d67152be7d88d775ab852e9b89e974405b51853a6a0`, prototype SHA256 `25a315d8be17e19cd8afdfe6e43a1a4062df0931a11d51ae30474f39d12f9ae4`. No candidate promotion.

Next single implementation/research gate (reuse #1138/#1143/#1144): isolate deterministic 4-state predictor/update with correlated observation covariance, numerical tests for PSD, missing/stale/as-of, same-date prefix invariance, transient common vs derivative-only versus permanent common shocks; retain simple raw decision benchmark. Actual coefficient calibration, state identifiability, genuine per-market data rights and PIT feature evidence are HOLD. Evaluate a prospective aligned BTC spot/perp holdout including E10 false-entry and missed durable first-day metrics, latency, costs/funding and risk. No large new framework, automatic deployment or live execution.


## 16. E13 | 混合研发分工的首个实证交付（2026-12-28）

Owner authorized CPU persistent research staging, KTB isolated-host tests and RHEO-CURRENT core development. A private research staging asset `BTC-SPOT-BITSTAMP-UTC-DAILY-c918290c` was assembled on an authorized CPU node: 4109 daily records (2015-09-01 to 2026-11-30), normalized SHA256 `c918290c30e5d5e90e2f24d60b6f371408b285cd9634c337a576c2ae0f72885e`, source commit/attribution/license/invalid execution days and point-in-time limitations in manifest. Two decompressed reads matched the hash and row count. Grade B research staging; license and independently reproducible data acceptance remain separate HOLD, no new RDAP/KHAP runtime, source data or host secrets in the public repository.

CPU independently re-executed the frozen RAW dual trend arithmetic on the same persisted daily input (not an independent reviewer). Wall computation including asset read, hash and four runs ~0.105s; 2022–24 10bp +117.0253%/24.5100% MDD, 25bp +98.3461%/25.6339%; 2025–26 10bp +7.5168%/16.6498%, 25bp +3.0946%/18.1366%, same E11 values to rounding. This timing excludes transfer, queue, rights review and KTB; it demonstrates lightweight CPU research, not a comparable model-token throughput benchmark. The result file is saved in the private staging directory; raw licensed data is not committed.

[Issue #1145](https://github.com/huliye24/emergenzix/issues/1145) and [Draft PR #1146](https://github.com/huliye24/emergenzix/pull/1146): actual Go deterministic 4-state estimator candidate, only `platform/core/historical/rheo_current_filter.go` and `rheo_current_filter_test.go`. Exact head `45aaae4bfd23e1bd5f1d660065c9c9cfacd507c8`, tree `44ba3edbc1f08a3412a733ced3da0a64d2128ec8`. Author CPU Go1.22.2 five named fixtures passed. Separate KTB machine, independent isolated checkout via authorized connection, verified exact Git head/tree; Go1.22.2 Linux targeted tests, full go test ./..., go vet ./... and go build ./... all exit0. Only isolated log files untracked, no tracked change. Tests were orchestrated by the coding author; cross-machine reproducibility is not independent reviewer approval or cumulative-tree acceptance.

The implemented core validates synchronized spot/perpetual source IDs, quote, observation slot/arrival/decision lag, fixed version/config, positive-definite correlated covariance, finite state, robust component covariance inflation and Joseph covariance update. Missing spot yields predict-only UNKNOWN; spot-only measurement produces PARTIAL_SPOT without asserting observed basis. External flow and liquidity input coefficients, change-state model, actual joint calibration and OOS signal improvement remain separate research gates. No public raw data, runtime changes, account orders, risk permissions, auto merging or model promotion. GPT-OSS ordinary execution remains subject to real queue intake, existing repair limits and no duplicate dispatch.


## 17. E14 | Independent on-chain evidence vs price-only forecasting（2026-12-28）

The goal is to discover reliable incremental economic value, not to increase parameter/data volume. CPU research staging now contains a second independent-channel asset: OBM 4-metric normalized time series, 4194 UTC days 2015-07-01 to 2026-12-23. Attribute [Diego R. Llanos, Open Bitcoin Metrics (OBM)](https://github.com/diegorllanos/open-bitcoin-metrics), [dataset DOI 10.5281/zenodo.21156871](https://doi.org/10.5281/zenodo.21156871), [paper arXiv:2607.03124](https://arxiv.org/abs/2607.03124). [Source data license](https://github.com/diegorllanos/open-bitcoin-metrics/blob/6c1338c5ce874daf3ab3d0723aafee60f2dd252f/metrics/DATA_LICENSE.md) explicitly CC BY 4.0. Pinned commit `6c1338c5ce874daf3ab3d0723aafee60f2dd252f`; Git blobs tx-count `ff4f7de43c5b9b00cd9871ce5e01e8b9956247d4`, fees `1ab99f6d4f1c2f05445716a134aa36bbb214af9c`, spent >=155-day `d466b28fb1efd936119d90f4871ad9e9d14c8854`, total spent `f8365735863583d771e5bad3a540cbcfc04fba25`. CPU direct download reset; used authorized GitHub connector to read exact fixed blobs, validated contiguous dates/nonnegative finite/same-scope aged≤total and transferred normalized little-endian float64 snapshot to private CPU staging. Normalized SHA256 `00dc09db0a144162a446c20c8dec46250ce642e234127046af40cebe2fd57e91`, verified readback. Bitcoin transaction counts include coinbase, spent output volume includes change/self-transfers/consolidation and is **not net market capital or holder identity**. Actual historical publication/availability time not recorded; t−2 is a conservative reconstruction assumption, not verified PIT. Independent grade/rights admission still HOLD. Price asset E09 same SHA and publisher attribution/licensing; no raw source data published.

Fixed label H =7-day spot open-to-open positive net return with 10bp each way; same execution/provenance checks as E09. One feature family for price: 7/30/90 day log trend and trailing30 daily-return SD; one family for chain: log ratio of completed 7d mean transaction count vs preceding 30d mean, same fee metric, 7d aged≥155d share of total spent minus preceding 30d share. All use closed t−2 or earlier, no future data, same common rows. Train 2016–21 n2084 (101 excluded, label purge), validation 2022–24 n1089, test 2025–26 n691. Four candidates: constant smoothed training prior; price-only ridge logistic; chain-only; joint. Training-only centering/scaling, clip standardized features ±5; fixed mean log-loss+L2 .05/2 without intercept penalty, 800 full-batch steps LR .15, max final gradient <1e-7. No parameter sweep or genuine prospective test.

| Forecast | Validation weekly Brier n156 | Test weekly Brier n98 | Test daily Brier n691 |
|---|---:|---:|---:|
| Constant | .255636 | .259457 | .257156 |
| Price | .255752 | .260962 | .258753 |
| Chain | .261728 | .256792 | .257714 |
| Joint | .260850 | .257560 | .258635 |

Joint test weekly logloss .708225 vs price .715212; paired weekly Brier joint−price −.003402, approximate block bootstrap 95% [−.009380,+.002598], includes zero. Joint worsened validation Brier. Test weekly direction accuracy 42.86% joint vs 43.88% price; no robust predictive superiority.

Profit-facing secondary check: nonoverlapping Mondays, one-timeslot long/flat (enter if predicted H≥.55, close at next Monday; mandatory roundtrip cost each occupied interval even consecutive; no leverage/short/funding; drawdown weekly open only). Same time and cost for raw dual comparator; different from E11 daily strategy. Predeclared threshold not trading recommendation. At 10bp:

| Rule | 2022–24 net / MDD | 2025–26 net / MDD |
|---|---|---|
| Price | +220.02% / 27.63% | −33.99% / 44.85% |
| Chain | −31.86% / 54.50% | −33.83% / 37.80% |
| Joint | −49.52% / 61.82% | −39.21% / 45.40% |
| Raw dual weekly | +68.90% / 23.52% | −17.74% / 20.12% |
| Always long weekly | +44.82% / 68.66% | −48.89% / 55.99% |
| Cash | 0 / 0 | 0 / 0 |

25bp test price −45.19%, chain −43.56%, joint −47.67%, raw dual −25.27%, always long −61.91%. Thus slightly lower prediction-score error is not a trading advantage. The joint probability candidate is rejected for promotion; keep as negative experiment. CPU runtime observed 7.5956s (asset read, fit, evaluation, no network/queue); result SHA256 `52faed68ffac3269a7b16aa7ca073bdd924e4d254cbd8670b0fbbe2f096a3464`. All results retrospective and self-run; no KTB or live inference.

## 18. E15 | RHEO-ACTION：反事实决策价值，而非单纯价格预测

The user called for original thinking, diverse exploration and independent engineering. A distinct research objective is to estimate incremental expected **decision utility** from the available evidence, rather than predict next price. E10 identified 99 complete baseline episodes. On the same CPU assets and point-in-time assumption, use those same entry-time features from E14, never future episode length. Label Δ = counterfactual log-return(wait one day and enter only if valid) − log-return(enter now), identical exit, exact one-way proportional cost; if one-day signal waiting is flat. Fit a small deterministic ridge regression to **this economic target**, price/chain/joint feature groups, train only 55 episodes (2016–21), validate 30 (2022–24), test 14 (2025–26). Fixed L2 .25 mean squared error, train-only normalization ±5, intercept unpenalized, no search. A primary policy waits when predicted Δ>0, otherwise enters BASE; fixed joint +.01 margin sensitivity separately reported. Fit labels at 10bp and stress same decisions at 25bp without refitting. Always-enter and always-wait paired controls; oracle best-of-two is only a hindsight upper bound.

| Arm | Validation Δ log vs enter, 10bp | Test Δ log vs enter, 10bp | Test Δ log, 25bp |
|---|---:|---:|---:|
| Always wait | +.032235 | −.037949 | −.019949 |
| Price ridge | +.032235 | −.037949 | −.019949 |
| Chain ridge | +.050550 | +.000128 | +.003128 |
| Joint ridge | +.084300 | +.006926 | +.012926 |
| Joint margin .01 | −.048991 | +.012207 | +.012207 |

Primary joint chooses wait on 17/30 validation and 6/14 test entries; correct action count19/30 and7/14, test three missed immediate winners, four missed waiting winners. Joint test selected +.079403 log versus enter +.072477 log (roughly +0.69% relative compound contribution on these eligible episodes, not full portfolio gains); under stressed costs +.043403 versus +.030477. Hindsight oracle test gain .094650 log, never available ex ante. Margin sensitivity has poor validation despite slightly higher small test contribution, not selected. Test sample too small; improved objective **is a promising research clue, not proven edge**; no p-hacking, no market guarantee, no live approval. Source/feature conversion as E14; result SHA256 `6546287248ea304a5697ca5804aa4d62652e55d861ce018d8c82be9de7c007a6`, saved in CPU private staging. Keep E14 failures and E15 marginal result together. No strategy replacement pending forward evidence.

## 19. E16 | Prospective research preregistration and live-readiness gates

Owner's goal is an advanced BTC AI trading model with actual economic value. No model-size competition and no claim of guaranteed profit. CPU private research preregistration `RHEO-E16-FORWARD-ACTION-VALUE` persisted before prospective window, hash `93d0cb02cde5620eba976c019b470e92eecd79008761feee56324d36466a6d0e`; candidate frozen to E15 **primary joint** ridge Δ policy score>0, not the post-hoc higher-margin variant, benchmark raw dual immediate. Window 2026-12-29 UTC through 2027-03-29 UTC exclusive (90 calendar days, checkpoint only). Actual forward ledger is empty until a new eligible observation becomes available. **PREREGISTERED HOLD: actual source arrival/rights/independent review unmet.** Do not claim a running strategy, fabricate backdated decisions or use realized outcomes as inputs.

For each fresh cutoff, actual observed source and availability timestamps, rights, complete 91-day price/37-day chain history, code/model/data IDs, immutable input/output, decision or explicit UNKNOWN/abstain, and later outcome; same entry/exit clock and fixed cost assumptions. No fitting or threshold selection within this held-out window. Require at least 20 completed independent prospective paired episodes and independent risk/cost/rights evidence before considering model promotion; if 90 days yield insufficient evidence, continue with same frozen spec or mark HOLD. A baseline or new family may be evaluated only with a separate preregistered forward interval, preserving failed hypotheses. CPU retains private source/manifest/experiment result; KTB verifies exact model, scope and cumulative tree; GPT-OSS can generate bounded diverse hypotheses and tests subject to actual admission, no authority to self-promote. Separate observations, estimators, decision utility, independent risk, execution and learning. Proposed live gates: validated source rights/as-of, no learner overriding risk, net cost/funding/latency/min-notional/market-impact and stress evidence, adequately sized prospective observations, independent review, protected execution and owner-specific explicit approval. No automatic live trading, account access, orders, leverage permissions, deployment or strategy promotion from the preregistration.

The originality is not claiming that Bayesian or Kalman methods are new; it is the economic decomposition and decision/experience protocol that can be measured, falsified and improved. Keep multiple genuinely distinct mechanisms in research, not redundant hyperparameter variants.


## 20. E17 | RHEO-LIFECYCLE：持有与提前退出的反事实价值（2026-12-28）

Future-facing question: once a long thesis has been established, which decision adds value over the life of the position? A one-time entry forecast cannot answer whether holding today or exiting today is preferable. CPU ran a new experiment using the identical *licensed-source, rights-review-pending* Bitstamp/OBM research assets from E09/E14, same frozen data hashes `c918290c30e5d5e90e2f24d60b6f371408b285cd9634c337a576c2ae0f72885e` / `00dc09db0a144162a446c20c8dec46250ce642e234127046af40cebe2fd57e91`. See attribution/license/arrival caveats above. No new dataset or live activity.

Use the 99 complete BASE episodes from E10/E15: same entry and known baseline exit. Within each eligible t at least two days after entry and before BASE exit x, construct a counterfactual label V_hold(t)=ln(O_x/O_t), i.e. hold-to-reference-exit incremental return relative to liquidating immediately (both arms incur one exit fee; no reentry). The label uses future exit price only in training/evaluation, never available during the action. This is not the Bellman-optimal continuation value. Features at t use observed t−2 close or earlier; known episode age, unrealized log return versus entry, observed drawdown from entry/max known close, r7/30/90 and trailing30 volatility; optional E14 three chain ratios. No future duration or exit information in features. Earliest early-exit candidate after enough observed post-entry history. Use past-only standardization/clipping and deterministic episode-equal weighted ridge, L2=.25; overlapping daily label rows share total weight one per episode. Train 2016–21 (55 complete episodes, 31 with 880 eligible decision rows); validate 2022–24 (30, 19 eligible); test 2025–26 (14, 8 eligible). One choice per step, first qualifying early exit closes the episode, stays cash until a new BASE episode. Compare fixed BASE hold, negative r7 early exit, price model V_hold<0, price+chain joint model V_hold<0 and predeclared −.01 joint-margin sensitivity. No test fitting or threshold sweeps.

| Policy | Train Δ log vs BASE hold | Validation Δ log | Test Δ log | Test early exits / saved loss / cut gain |
|---|---:|---:|---:|---|
| Hold BASE | 0 | 0 | 0 | 0 |
| Negative7 | −4.00170 | −.80337 | −.04177 | 7/3/4 |
| Price ridge | −3.77788 | +.21128 | −.01139 | 4/2/2 |
| Joint ridge | −2.81236 | −.56961 | +.07080 | 7/4/3 |
| Joint margin | −1.42771 | −.43903 | +.05450 | 5/3/2 |

At 10bp test sum complete-episode log returns BASE .07248, joint .14327; at 25bp BASE .03048, joint .10127. Increment identical across costs because all arms enter and exit once per complete episode; does not demonstrate robustness to extra execution or new fills. Max within-episode open drawdown BASE 11.19%, joint 9.11% on test, but validation joint 8.91% vs BASE15.33% at substantial return sacrifice. Drawdown measured excluding execution fees from within-episode open paths; not continuous portfolio MDD/equity. Test only 14 episodes, just 8 eligible early-exit episodes; favorable late period **conflicts with negative training and validation**, so no promotion, no threshold selection. Independent test market and genuine prospective evidence remain necessary. Result SHA256 `37ad37f74e99dc37e2dbb569be9036c1aeef623b6473fd58fe6d4b111c1c8597` persisted privately. This is researcher-run reference, not independent KTB or prospective proof.

### Next research hypotheses (one smallest experiment at a time)

1. **Optimal stopping / continuation utility**: rather than using return to fixed BASE exit as the target, formulate Q_hold(s)=E[r_next−risk_penalty+V(s_next)|I_t] and Q_exit(s)=execution/transaction effect + outside option. V=max of eligible action utilities under independent risk constraints. Learn with training-only trajectories and walk-forward evaluation; never use hindsight max as an actionable live label. Penalize early stopping model error and opportunity cost explicitly. Finite-horizon alternatives can be evaluated before considering DRL; no new model expansion or reward optimization on the 14 test episodes.
2. **Regret and abstention learning**: estimate distribution and uncertainty of WAIT vs ENTER and HOLD vs EXIT increments rather than only expected point value. Track action regret, missed upside, avoided tail loss, costs, confidence calibration/coverage with block/episode-level uncertainty; choose abstention or existing BASE only when genuine evidence is insufficient, not a made-up safe outcome. Preserve all decision contexts and post-decision labels, including no-trade and rejected alternatives.
3. **Liquidity-dependent risk budgeting**: estimate expected payoff after venue-specific execution, funding, slippage and market impact, and size only after independent risk gating. Spot/futures prices, real order flow, depth and long-horizon external observations are separate hypotheses. Missing synchronized data/rights => HOLD, never synthesize true fills.
4. **Regime-adaptive belief and evidence memory**: freeze prior and observation feature versions, test gradual distribution shift versus structural changes with held-out data; distinguish measurement shocks from actual invalidation of the trade thesis using RHEO-CURRENT, then calibrated RHEO-BELIEF. Compare distinct economic mechanisms, not repeated variants of a single indicator.

E16 prospective ACTION candidate remains frozen and unchanged. E17 is retrospective supporting research, **not** authorization to replace the candidate, initiate another live strategy, or tune on future E16 results. Capital risk and owner's explicit live approval remain independent.

## Evidence boundary for the BTC UTC batch (2026-12-28 review)

A historical BTC UTC-day engineering replay of spot and USD-M bars and daily Open Bitcoin Metrics indicators was recorded as a decoder-consistency check, without publishing exchange-derived row counts or numerical results here. Separate CPU and KTB decoders agreed on the normalized records. Preserve the private source manifests and checksums. Data credit goes to Diego R. Llanos, [Open Bitcoin Metrics v0.1.0](https://github.com/diegorllanos/open-bitcoin-metrics/tree/6c1338c5ce874daf3ab3d0723aafee60f2dd252f), [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), normalized from daily series.

**HOLD for training, calibration, strategy validation and live use.** Acquisition timestamps document this later retrieval only. Original point-in-time availability is missing for all three sources. The scope of exchange data permission remains unverified. Exclude these rows from features and labels. No funding, depth, execution or forward-performance claim is supported. This replay contributes zero prospective observations to E16. Any historical numerical results that remain in this document originate from separately attributed sources; underlying market-data rights and permission for corpus use remain HOLD. Reproducible arithmetic does not resolve source permission, as-of timing or independent approval.


## Code delivery status (2026-12-28 independent review)

RHEO-CURRENT (#1146) and RHEO-BELIEF (#1144) have since been independently code-reviewed and exact candidate/latest cumulative trees passed isolated CPU KTB Go test, vet and build before authorized merge into `agent/ksl-20261224`. These receipts establish offline code acceptance only; the earlier candidate references above are historical snapshots. They do not clear real source rights, PIT availability, market calibration, prospective E16, execution or live gates. The documentation-only #1138 remains open for actual data and daily-loop acceptance; there is no new scheduler or runtime change.
