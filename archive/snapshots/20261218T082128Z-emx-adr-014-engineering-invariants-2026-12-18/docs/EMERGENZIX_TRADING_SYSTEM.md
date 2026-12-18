# Emergenzix 交易系统详细资料

> 版本：2026-12-17（含当日简化与模块闸门更新）/ Paper & Research Edition  
> 范围：BTC 4h V3/V4、BTC 15m 短线（已暂停自动开仓）、7B 顾问模型、反馈/ML 数据集与当前纸面账户  
> 时间口径：除非特别说明，所有日期均为 **UTC**；北京时间 = UTC + 8 小时。  
> 当前状态：**仅模拟/研究，实盘未由本系统自动下单。**  
> 最新结论：15m 模块经样本外检验未达标，**自动纸面/实盘开仓已暂停**；4h 继续；4h 金字塔加仓规则已实现为风控计划（尚未接入纸面入口）；纸面账户空仓，权益 **1,495.42 USDT**。

---

## 1. 系统一句话

**用 4h 大趋势决定方向许可，用简单设置决定何时动手，用风险引擎决定能不能动手、动用多少，用执行和反馈持续验证并删减规则。**

核心不是指标数量，而是：
1. 生存：止损、风险上限、杠杆上限、不加仓亏损单；
2. 简单：趋势 + 单一入场设置 + 单一确认；
3. 复利：只在盈利时金字塔加仓、分批止盈、移动止损；
4. 反馈：所有决策入数据集，样本外验证后再改规则。

---

## 2. 交易哲学与总原则

- 顺 4h 大趋势；只做趋势方向，不做逆势，不抄底摸顶。
- 4h 趋势为 range 时不做 15m，也不做 4h。
- 风险优先于收益：先定止损和风险，再谈仓位。
- 正常总风险 8%；只有趋势确认允许时才逐步到最高 15%。
- 15m 高频模块独立：**5 批 × 每批 2% 硬止损风险，总上限 10%**。
- 初始试仓可以用 8%，不是必须切成 1/5；加仓来自账面盈利 + 止损收紧释放的风险。
- 加仓必须在浮盈中；不做亏损摊平。
- 止损只能收紧，不能放宽。
- 分批止盈：1R / 2R / V2_low 或 +4R 规则；剩余用移动止损/时间止损。
- 模型是顾问，不是执行者；风险引擎拥有最终权限。
- 数据/反馈是系统的一部分；不能只按天重复交易。

---

## 3. 决策语法（Canonical）

系统统一使用以下 7 层。任何报告不应把“方向许可”混成“交易信号”。

| 层级 | 含义 | 例子 |
|---|---|---|
| **REGIME** | 市场状态：4h 趋势、主波、E、V2、蛛网 | 4h down；V3 NO_TRADE |
| **PERMISSION** | 4h 主趋势允许的方向 | SHORT_ONLY / LONG_ONLY / NO_TRADE |
| **MODULE** | 当前决策模块 | 4H_V3 / 15M_SCALP / NONE |
| **SETUP** | 模块的技术入场设置 | SHORT_ENTRY_SETUP / NONE |
| **SIGNAL** | SETUP + 风控 + 模型确认（v4 中模型只记录） | SHORT_ENTRY_SIGNAL / NO_SIGNAL |
| **INTENT** | 数量/止损/杠杆校验后的执行意图 | ENTER_SHORT / HOLD / TP / EXIT / NO_ORDER |
| **POSITION** | 纸面或实盘实际持仓 | FLAT / SHORT / LONG |

规则文件：`docs/manager-decision-grammar.md`  
实现：`backend/emergenzix_api/decision_grammar.py`，测试 5/5。

**示例（第 22 天）**：4h down → SHORT_ONLY；15m 无 SETUP → NO_SIGNAL → NO_ORDER → FLAT。  
**注意**：“4h down”是 PERMISSION，不是做空信号。

---

## 4. 系统模块

### 4.1 4h V3 波段系统（现有/研究中）

基于 4h K 线、15m 确认和衍生品/价值特征。

**当前旧版 V3 使用：**

- 趋势：4h EMA200 斜率，20 根 bar，阈值 ±0.5%。
- 主波：4h 对数价格减去 EMA200 后做 Bollinger(20,2)、%B、wave_z、带宽。
- DF-3 谱：256×4h Hann FFT 的周期、熵、峰值占比、频段；**目前只是诊断，不是入场硬门槛**。
- DF-4 DVL：
  - E 线：taker/OI/funding/大户持仓/大户账户/全球比/盘口/蛛网加权（权重人工设定）；
  - V2：因子锚 + whale 累积成本代理；
  - 蛛网：confirmed swing pivots；
  - 多头 A/B、空头 A/B 等级。
- 入场确认：3×15m 同向。
- 风险：正常 8%，最高 15%；止损按蛛网结构/3.5%–12%，只收紧；分批止盈和移动止损。

**V3 多头等级（代码当前逻辑）：**
- 共同前提：V2 存在；价格不在 V2 上方；V 状态非 down；E 非偏空。
- A：4h up + E bullish/extreme_bull + E 斜率 >0 + 主波 normal/cold + 3×15m 向上。
- B：4h up/range + 价格在 V2 区间内 + V 状态 up/flat +（E bullish 或 E 斜率 >0.02）+ 主波 normal/cold + 蛛网 above_support/at_support/between_nodes + 3×15m 向上。

**V3 空头等级（镜像）：**
- 共同前提：V2 存在；价格不在 V2 下方；V 状态非 up；E 非偏多。
- A：4h down + E bearish/extreme_bear + E 斜率 <0 + 主波 normal/hot + 3×15m 向下。
- B：4h down/range + 价格在 V2 区间内 + V 状态 down/flat +（E bearish 或 E 斜率 <−0.02）+ 主波 normal/hot + 蛛网 below_resistance/at_resistance/between_nodes + 3×15m 向下。

> **重要现状**：V3 的 E/V2/whale/web/spectral 已按 2026-12-17 简化决策降级为研究/展示特征；但旧 V3 代码和实时过滤循环仍存在，v4 入口尚未切换。详见第 9 节。

### 4.2 15m 短线模块（已确认规则）

- 何时启用：4h V3 无 A/B，且 4h 主趋势明确 up/down；4h range 不交易。
- 方向：4h up 只做多；4h down 只做空；不做逆势。
- 入场：15m EMA200 方向 + Donchian20 突破 + 3×5m 同向确认。
- 仓位：5 批，每批 2% 当前权益硬止损风险；合计硬止损风险 ≤10%。
- 初始止损：1.5×ATR(15m)；可叠加结构止损。
- 金字塔加仓：+1R/+2R/+3R/+4R 盈利推进时，每次一批 2%；只在浮盈/方向仍顺/风险上限内。
- 移动止损：2.5×ATR(15m)，只收紧。
- 止盈：+4R 平 50%；剩余移动止损；4h 趋势反转退出。
- 时间止损：96 根 15m（24h）。
- 成本：每边 7bps（手续费 + 滑点）；未计资金费率。
- 15m 数据：K 线/5m可回测；15m OI/大户历史当前只有约 5 天，不完整。
- 规则文件：`docs/manager-15m-plan.md`。

### 4.3 风险与仓位规则

| 模块 | 风险/仓位 |
|---|---|
| 4h V3 | 正常 8%；趋势确认才可逐步到最高 15%；止损 3.5%–12%；分批止盈 1R/2R/T3；移动止损 |
| 15m | 5 批 ×2%，总硬止损 ≤10%；初始 2%；止损 1.5 ATR；移动 2.5 ATR；TP +4R 50%；时间 96 bars |
| 通用 | 杠杆上限 10×；不摊平；不逆势；止损只收紧；风险引擎最终权限；无杠杆/尺寸由模型决定 |
| 加仓 | 只在浮盈/风险释放时；总硬止损不得超过上限；先定新止损再加仓，不为了加仓把止损推得过近 |

### 4.4 止盈与退出经验

- 4h 交易：TP1 1R 减 1/3；TP2 2R 再减 1/3；剩余止损到保本位或 T3；T3 参考 V2_low + extreme_cold。
- 2026-12-15–16 的空头案例：TP1/TP2/T3 全部触发，单笔从 47,575.1 分批退出，最终平仓；这是较好的分批止盈样本。
- 2026-12-11 的教训：止损 48,454 过近，被反弹扫掉；不要把止损仅为了腾出加仓空间而推近。
- 模型不能否决止损；硬止损触发时模型 HOLD 也必须执行止损（2026-12-13 案例）。

### 4.5 7B 顾问模型（A10G）

- 唯一模型：Qwen2.5-7B-Instruct-AWQ，vLLM，A10G。
- 观测：A10G 总 23,028 MiB；已用约 13,559 MiB；空闲约 9,032 MiB；一个 vLLM 进程；`max_model_len=8192`，`gpu_memory_utilization=0.60`。
- 角色：低频顾问、日志；不决定数量/止损/杠杆/订单；不能绕过风险引擎。
- 约束：prompt ≤1,200 字符；output ≤128 tokens；温度 0.1；不传历史 K 线/长上下文；不并发；不重试；输出无效/超时→HOLD；风险引擎继续。
- 调用预算：4h 每天最多 24 次（4 品种×6 bars），只有持仓或 setup 才调用；15m 每品种每天最多 3 次候选调用；禁止每根 15m 调用。
- 模型建议拦截：无 setup 的 ENTER/ADD 拒绝；高风险 ADD 拒绝；硬止损优先于模型 HOLD/ADD；模型不能改数量/止损/杠杆。
- 代码：`backend/emergenzix_api/model_guard.py`；文档：`docs/manager-model-constraints.md`；测试 5/5。
- 已观察到的模型问题：
  - 2026-12-13：价格 48,628 已高于空单止损 48,454，模型仍 HOLD，理由是“未触及止损”——风险引擎正确止损。
  - 2026-12-14：模型 EXIT 方向与 TP 规则一致，但“低于均价应退出”的理由对空单方向说错；模型只作日志。
  - 2026-12-15 15m：模型 3 次 HOLD，但确定性 15m 设置仍入场，结果 3 轮全部止损；说明模型 HOLD 可作为风险线索，但目前不够可靠。

### 4.6 反馈与机器学习

**已建立的数据集：**
- 4h：`outputs/decisions_4h.jsonl`、`outputs/feedback-summary.json`；
  - 2026-11-17 12:00 → 2026-12-17 08:00 UTC；
  - 716 行（4 品种×179）；含 NO_TRADE；前向 5 天 + 24h 标签；R=3.5% entry；7bps/边。
- 15m：`outputs/decisions_15m_btc.jsonl`、`outputs/feedback-summary-15m-btc.json`；
  - 2,864 行；4h 趋势 down 2,849 / range 15 / up 0；
  - 70 个做空 setupt；0 个做多；
  - 4h 窗口：1R 命中 61.4%，2R 命中 40.0%；
  - 15m OI/E 历史不足，仅用 4h V3 状态 + 15m 价格/EMA/Donchian/ATR/3×5m。
- 反馈模块：`backend/emergenzix_api/feedback.py`，测试 4/4。

**ML 基线（研究、未部署）：**
- 15m 做空 4h 2R 分类：训练 1,994 行、测试 855 行；测试 AUC **0.492**，接近随机；模型筛选后的信号 2R 23.1% vs 基线 26.7%（n=15）。
- 结论：当前特征/样本不足以训练有效模型；不能上线；下一步先补数据/特征，再做 walk-forward。

---

## 5. 数据来源与限制

- 交易所：Binance USD-M Futures。
- K 线：4h/15m/5m，用于行情、趋势、确认、标签。
- 信息：OI、topLongShortPositionRatio、topLongShortAccountRatio、globalLongShortAccountRatio、fundingRate、depth 快照。
- 历史边界：4h OI/大户/全球比约 30 天（180 根）；15m OI/大户仅约 5 天；历史盘口 depth 只有快照。
- 因子锚：WDC/STXX/BTC 的手动情景值，置信度低，ETH 无因子锚；非实时/非链上。
- 限制：因子锚静态；whale 成本是代理；E 线权重手工；V2/whale 不是真值；15m 无完整 E/V2/OI 历史；需要从现在开始采集 15m OI/盘口。
- 标签可能有截断（样本尾部的 5 天/24h 标签窗口不完整）。

---

## 6. 执行与安全规则

- 默认 DEMO/PAPER；实盘订单必须所有者明确授权。
- 实盘订单仍必须经过服务端风险检查：名义/杠杆、可用保证金、重复/幂等、持仓对账、审计。
- AI/回测/模型分数不能单独授权订单。
- 数据过期、状态不一致、未知执行模式、风控失败 → fail closed。
- 不提交密钥/Token/密码；不开启提款权限。
- 当前 BTC 模块只用于模拟；没有由 v4/15m 触发的实盘自动订单。

---

## 7. 当前纸面账户（截至 2026-12-16 12:00 UTC）

- 账户文件：`outputs/paper-account-btc-1117.json`
- 起始资金：1,000.00 USDT（2026-11-17 12:00 UTC）
- 当前权益：**1,495.42 USDT**
- 累计已实现：**+495.42 USDT**
- 当前仓位：**空仓**
- 最近结果：
  - 第 27–28 天 4h 空单：入场 47,575.10；TP1/TP2/T3 分批，累计实现约 +179.76；最终空仓；
  - 第 29 天 15m 空头：3 轮全部止损，−125.38 USDT；
- 说明：该账户包含强制试仓、手动覆盖和 15m 模拟，不是纯 v4 自动账户；仅供研究。

---

## 8. 关键价格/交易案例

| 日期 | 事件 | 结果/教训 |
|---|---|---|
| 11-17 | 强制试仓空 0.035 BTC，后 TP1/TP2/TP3 | 止损过近/加仓过重教训；后续修正 |
| 12-01 | 4h 空头 B，入场 60,630.10 | 4h 主趋势 + 分批止盈有效 |
| 12-03 | 加仓后剩余仓，TP1/TP2/T3 | 12-03 最低 50,078；T3 V2_low 回收 |
| 12-10 | 4h 空头 B，入场 47,575.10 | 次日 TP1/TP2/T3 全部触发，+179.76 |
| 12-13 | 剩余空单保本止损触发；模型 HOLD 错误 | 风险引擎优先于模型 |
| 12-15 | 15m 3 个做空设置；模型 3 次 HOLD | 3 轮全止损；15m 环境/位置过滤不足 |

---

## 9. 当前实现状态与版本

### 已实现/验证（代码）
- V3/DF-2/DF-3/DF-4 指标与快照：`duel_value_filter.py`、`wave_filter.py`、`wave_filter_sync.py`
- 影子决策/执行器：`v3_decision.py`、`v3_executor.py`
- 4h 回测/反馈：`v3_backtest_30d.py`、`build_feedback_dataset.py`、`feedback.py`
- 15m 规则/回测：`docs/manager-15m-plan.md`、每日 15m 模拟脚本、`build_feedback_15m.py`
- 最小 v4 信号引擎：`v4_signal.py`、测试 5/5（**尚未接入当前纸面/实盘入口**）
- 决策语法：`decision_grammar.py`、测试 5/5
- 模型护栏：`model_guard.py`、测试 5/5
- 反馈 ML 基线：`analyze_feedback_15m.py`；测试/报告已生成
- **15m 模块闸门**：`module_gate.py`，15m 自动开仓已禁用；样本外指标 21 信号、2R 33.3%，未达 ≥30 信号 / 2R ≥40% / 正期望的门槛；测试 4/4
- **4h 金字塔加仓规则**：`pyramid.py` 已实现同向 setup、浮盈≥1R、最多 5 批、每批 2% 权益风险、总硬止损 ≤15%、止损只收紧；测试 6/6（只有风控计划，不直接下单；尚未接入纸面入口）

### 已降级/从决策路径移除（研究/展示）
- DF-3 谱/FFT/熵/周期
- DF-4 E 线多因子
- V2 因子锚、whale 累积成本
- 蛛网/swing nodes
- 7B 模型否决/批准权
- 手动强制试仓对系统回测的影响

### 尚未完成/待办
1. 将 v4 简单信号引擎接入纸面入口并做 walk-forward；目前纸面模拟仍包含旧规则和手动动作。
2. 4h 金字塔加仓规则已实现为风控计划（`pyramid.py`），但**尚未接入纸面执行入口**；需要把 4h 持仓管理脚本接到该规则并做纸面验证。
3. 15m 自动开仓已通过 `module_gate.py` 禁用；下一步不是加未验证的 extreme_cold/ATR 过滤（样本外反而更差），而是先补数据、预注册新假设并做 walk-forward；通过 30+ OOS 信号、2R≥40%、正期望后再恢复。
4. 15m OI/大户/盘口历史持续采集；当前只有约 5 天。
5. 模型输出校准与日志；不要把模型 HOLD/EXIT 当执行依据。
6. 机器学习需要更多信号样本，先补标签/特征，再训练 meta-labeling；AUC 0.492 的基线不可用。
7. 反馈闭环制度化：每天记录、每周/每 N 笔评估、只做有样本外改善的修改。

---

## 10. 已知问题与风险

- 15m 短线在急跌后的 extreme_cold / 高 ATR / 低位反弹环境中容易被反复扫止损（第 29 天 3 轮全止损）。
- 4h 趋势过滤只有“方向许可”，不足以判断入场位置；需要位置/波动/主波过滤。
- 止损收紧和加仓之间存在冲突：为了加仓把止损推太近会被洗掉；必须按结构/ATR，不按“用完风险”来推。
- 模型输出 confidence 未校准；HOLD/EXIT 的理由可能错误；只能作顾问。
- 大规模规则尚未全部用样本外检验；目前样本小，容易过拟合。
- 纸面账户包含强制试仓/手动覆盖，不能直接当纯策略收益。
- 反馈数据集 15m 无完整 E/V2/OI 特征；4h 因子锚手动、非实时。

---

## 11. 适用行情与不适用行情

**适合：**
- 4h 主趋势明确、趋势持续性强、回撤有结构；
- 波动率适中、流动性好；
- 4h down/up 与 15m 结构一致，且价格没有极端延伸；
- 有清晰的 1R/2R/4R 推进。

**不适合/需降风险：**
- 4h range / 横盘假突破；
- 急跌后的 extreme_cold / 价格远低于 V2_low 时追空；
- 高 ATR/跳空/消息冲击/流动性差；
- 模型与规则严重不一致且无风控确认；
- 4h V3 NO_TRADE 且 15m 只是低位破位；
- 重大基本面/安全/监管/宏观突变（V2 锚可能失效）。

---

## 12. 建议下一阶段

1. **15m 自动纸面开仓已暂停**（`module_gate.py`）；下一步先补数据、预注册新假设、做 walk-forward；不要直接把未验证的 extreme_cold/ATR 过滤加回去。
2. 4h 保留，并将 v4 简单信号引擎接入纸面；验证它与旧 V3 的差异。
3. 4h 金字塔加仓规则已实现（盈利、≥1R、同向 setup、止损只收紧、总风险 ≤15%）；下一步接入纸面执行入口并验证，不得用亏损摊平。
4. 持续采集 15m OI/大户/资金费率/盘口；积累 100+ 可训练信号再做 ML。
5. 一切新规则/模型只在样本外改善后更新；不要因单笔盈亏临时改参数。
6. 实盘切换前必须完成纸面验证、风控审计、人工确认。

---

## 13. 文件地图

**规则/文档**
- `docs/manager-decision-grammar.md`
- `docs/manager-15m-plan.md`
- `docs/manager-model-constraints.md`
- `docs/manager-system-v4.md`
- `docs/manager-15m-gate.md`（15m 暂停与样本外门槛）
- `docs/manager-4h-pyramid.md`（4h 金字塔加仓规则）
- `docs/manager-system-v3.md`（历史）

**核心代码**
- `backend/emergenzix_api/wave_filter.py`（DF-2/DF-3）
- `backend/emergenzix_api/duel_value_filter.py`（DF-4/DVL E/V2/whale/web）
- `backend/emergenzix_api/v3_decision.py` / `v3_executor.py`（影子决策/执行器）
- `backend/emergenzix_api/v4_signal.py`（简化 v4）
- `backend/emergenzix_api/decision_grammar.py`
- `backend/emergenzix_api/model_guard.py`
- `backend/emergenzix_api/module_gate.py`（15m 自动开仓闸门）
- `backend/emergenzix_api/pyramid.py`（4h 金字塔加仓规则）
- `backend/emergenzix_api/feedback.py`
- `backend/emergenzix_api/binance_algo_orders.py`

**脚本**
- `scripts/run_wave_filter.py`（24h 过滤/快照/模型笔记/Telegram）
- `scripts/run_v3_executor.py`（影子执行/持仓止损对账）
- `scripts/v3_backtest_30d.py`、`scripts/v3_backtest_30d_both.py`
- `scripts/build_feedback_dataset.py`、`scripts/build_feedback_15m.py`
- `scripts/analyze_feedback_15m.py`
- `scripts/day14_15m_trade.py` … `scripts/day29_15m_trade.py`（每日纸面模拟历史）
- `scripts/day15_4h_trade.py`、`day23_4h_trade.py`、`day27_4h_trade.py` 等（4h 交易案例）

**数据/输出**
- `outputs/paper-account-btc-1117.json`（当前纸面账户）
- `outputs/decisions_4h.jsonl`、`outputs/decisions_15m_btc.jsonl`
- `outputs/feedback-summary.json`、`outputs/feedback-summary-15m-btc.json`
- `outputs/feedback-report.md`、`outputs/feedback-report-15m.md`
- `outputs/feedback-model-report-15m.md`、`outputs/model_15m_baseline.json`
- 节点：`/home/ubuntu/iron-horizon/data/user-notes/`、`data/research/feedback/`、`data/research/paper-account-btc-1117.json`

**运行/基础设施**
- CPU 节点：`moodify-cpu`，工作目录 `/home/ubuntu/iron-horizon`
- GPU 模型：Qwen2.5-7B-Instruct-AWQ，vLLM，A10G
- 24h 循环：`run_wave_filter.py --loop`、`run_v3_executor.py --loop`
- 安全：实盘 API key 只在服务器 secrets 文件；不打印/不提交；订单需风险检查和审计。

---

## 14. 给未来的约束清单

- 不把模型当止损/仓位权威。
- 不在无 setup 时因模型 ENTER/ADD 开仓。
- 不在亏损中加仓。
- 不为加仓把止损推近；先结构/ATR，再算风险容量。
- 不在 4h range 做 15m。
- 不在 extreme_cold / 低于 V2_low 时追空（待 v4.1 验证）。
- 不在高 ATR 时用固定 2% 重仓追单（待验证）。
- 不用单笔盈亏证明策略；必须看样本外与回撤。
- 记录每个 NO_TRADE、每个被拒绝的信号。
- 实盘切换需要明确的 owner 指令与服务端风控。

---

**当前结论：4h 趋势/V3 分批止盈在趋势段有效；15m 短线经样本外检验未达标，自动开仓已暂停；7B 模型只能做顾问；v4 简化方向和反馈闭环已经建立，4h 金字塔加仓规则已实现为风控计划但尚未接入纸面入口；纸面账户空仓，权益 1,495.42 USDT；未完成任何实盘自动切换。**
