# 市场痕迹交易研究记录索引（2026-11-17）

> 状态：PAPER / RESEARCH
>
> LIVE 下单权限：关闭
>
> 本页用于保存和定位当日交易方法、回测账本与实验结论，不授予任何实盘权限。

按系统职责查找方法时，优先使用[市场痕迹交易方法分类目录](MARKET_TRACE_METHOD_CATALOG.md)；
本页继续保留按日期和实验演进排列的历史记录。

## 1. 当日范围

今天完成并保存了以下研究链路：

1. ETH 2026-08-12 至 2026-09-02 的15分钟市场痕迹与趋势轮次；
2. 10%结构风险、分仓减仓和逐仓移动止损；
3. 不依赖ATR的4小时市场痕迹二次止损状态机；
4. 低成本底仓、跨保证金浮盈再开仓与利润自筹滚仓；
5. 利弗莫尔式枢轴阶梯和独立小仓拆分；
6. 下跌攻击—承接—吸收—收复蛛网；
7. 上涨攻击—突破阻力—新支撑形成蛛网；
8. ETH 2026-11-05 至 2026-11-15 的下跌蛛网镜像验证；
9. 从CPU服务器临时目录恢复的早期5倍、10倍、20倍激进滚仓账本。

## 2. 当前方法文档

本对话中的 PAPER 回测已编为 [MTBT-001—083 固定序列号](ETH_MARKET_TRACE_BACKTEST_ID_INDEX_20261117.md)。其中今日新增且有完整JSON证据的20组结果见[MTBT-055—074补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md)；高收益空头引擎严格镜像到上涨窗口的失败实验记为[MTBT-075](../outputs/market-trace-high-yield-long-20260812-0902-v1.md)，先识别多头痕迹节点再加仓的升级实验记为[MTBT-076](../outputs/market-trace-high-yield-long-bullish-nodes-20260812-0902-v2.md)，增加因果趋势状态和结构衰减防守的可执行版本记为[MTBT-077](../outputs/market-trace-high-yield-long-structure-state-20260812-0902-v3.md)，以蛛网完成突破和新支撑后二次筛选节点的版本记为[MTBT-078](../outputs/market-trace-high-yield-long-web-rescan-20260812-0902-v4.md)，单根OI再吸筹确认和利润净额预算的严格实验记为[MTBT-079](../outputs/market-trace-long-reload-profit-budget-20260812-0902-v5.md)，增加OI先收缩、现货后分配状态门的三重确认版本记为[MTBT-080](../outputs/market-trace-bullish-web-distribution-gate-20260812-0902-v6.md)，把锁定利润滚仓和立即推进全仓止损接入相同节点的实验记为[MTBT-081](../outputs/market-trace-bullish-web-profit-roll-20260812-0902-v7.md)，保持MTBT-080入场不变并在顶部序列确认后全平的版本记为[MTBT-082](../outputs/market-trace-bullish-web-campaign-exit-20260812-0902-v8.md)，将全段视为一个大上涨周期、局部顶部减高成本仓、大周期顶部全平的版本记为[MTBT-083](../outputs/market-trace-bullish-web-macro-cycle-20260812-0902-v9.md)。

MTBT-083 的相同成交序列已完成[币安全仓净仓＋策略虚拟分仓双账本审计（MTBT-083-R1）](../outputs/market-trace-bullish-web-macro-cycle-double-ledger-20260812-0902-v10.md)：权益会计逐点一致，但共享杠杆下出现负可用余额，因此原 `7.755` 倍结果保留为研究结果，暂不标记为币安全仓可执行。

相同冻结系统在2026年9月16—23日的跨区间验证记为[MTBT-084](../outputs/market-trace-bullish-web-macro-cycle-20260916-0923-v11.md)：最终权益 `2,441.51 U`（`+144.15%`），最大盘中回撤 `26.80%`；六次开仓时均有正可用余额，但窗口没有出现自然顶部退出，全部仓位按期末边界结算。

在相同节点上测试0.50R→0.75R→1.25R→1.75R→0.375R→0R凸形曲线及因果顶部退出的版本记为[MTBT-085](../outputs/market-trace-bullish-web-convex-stage-20260916-0923-v12.md)：最终权益降至 `2,305.19 U`（`+130.52%`），最大回撤 `25.19%`。顶部冻结有效，但过度缩小A/B导致低成本利润与C/D可用复利本金同时下降，因此保留为失败实验。

恢复“每个有效节点按当前权益10%独立结构风险、旧仓跨局部波动持有、仅大周期顶部停止”的版本记为[MTBT-086](../outputs/market-trace-bullish-web-independent-compound-20260916-0923-v13.md)：F仓被顶部状态冻结，E仓在现货分配后先退，顶部支撑破裂后退出A—D，最终权益 `2,541.48 U`（`+154.15%`），最大盘中回撤 `23.76%`。

保持MTBT-086节点与退出完全不变的基础风险容量扫描记为[MTBT-087](../outputs/market-trace-compound-frontier-20260916-0923-v14.md)：模型内下单可执行临界点约为每节点11.65%风险，最终权益 `2,836.44 U`（`+183.64%`），最大回撤 `26.01%`；11.70%开始出现开仓后负可用余额。该比例来自样本内扫描且缓冲仅4.27 U，不作为未来行情默认参数。

冻结自动空头扫描器在2026年10月2—8日的方向验证记为[MTBT-088](../outputs/market-trace-high-yield-short-20261002-1008-v15.md)：订单前币安全仓容量检查拒绝一笔杠杆切换后不可执行的仓位，4笔有效空仓最终权益 `1,677.08 U`（`+67.71%`），最大回撤 `17.67%`。结果支持多空共用账户/复利内核、分别开发方向状态模型，尚不能证明空头发动机普遍优于多头发动机。

| 文档 | 用途 |
|---|---|
| [MARKET_TRACE_4H_ROLLING_METHOD_V1.md](MARKET_TRACE_4H_ROLLING_METHOD_V1.md) | 4小时逐仓市场痕迹止损、利润锁定与滚仓方法 |
| [MARKET_TRACE_UPWARD_WEB_MODEL_V1.md](MARKET_TRACE_UPWARD_WEB_MODEL_V1.md) | 上涨蛛网模型、独立名义仓位和30% D+风险实验 |
| [MARKET_TRACE_LOCAL_RECORDS.md](MARKET_TRACE_LOCAL_RECORDS.md) | 市场痕迹本地记录格式和研究边界 |

## 3. 关键结果

| 实验 | 区间 | 最终权益 | 净收益 | 最大回撤 | 结论 |
|---|---|---:|---:|---:|---|
| 修正后4小时二次止损 | 08-12—09-02 | 3,225.16U | +222.52% | 32.98% | 当前固定10倍严格基线 |
| 上涨蛛网30% | 08-12—09-02 | 3,801.06U | +280.11% | 36.62% | 当前上涨模型最高正式结果；最低可用保证金为负，不是严格可执行结果 |
| 上涨蛛网20% | 08-12—09-02 | 3,579.63U | +257.96% | 32.77% | 收益和回撤的中间档 |
| 下跌蛛网镜像 | 11-05—11-15 | 2,861.98U | +186.20% | 36.69% | 仅覆盖35.89%的15分钟路径，D+为0，未完整吃完下跌趋势 |
| 持续痕迹＋蛛网复利层 | 11-05—11-15 | 3,515.97U | +251.60% | 32.62% | 因果信号持续开仓，覆盖率82.67%，D+为10；固定10倍、75%容量 |
| 24小时底仓＋动态容量 | 11-05—11-15 | 3,259.89U | +225.99% | 40.43% | 15/20倍容量均越界；10倍底仓低于无底仓对照 |
| 高收益发动机＋蛛网消融 | 11-04—11-15 | 14,379.48U | +1,337.95% | 41.59% | 成功复现MTBT-053；蛛网放大与退出均降低最终权益 |
| 恢复的20倍激进滚仓 | 08-12—09-02 | 6,695.81U | +569.58% | 51.69% | 盘中峰值11,292.15U；最低可用保证金−373.51U，仅作失效边界研究 |

截至本索引生成时，没有找到“最终权益14倍”的可核验账本。最接近的已恢复记录是20倍方案的盘中峰值11.292倍、最终6.696倍。不得把峰值权益、负可用保证金路径或不同杠杆结果表述为固定10倍的最终收益。

## 4. 主要账本

| 文件 | 内容 |
|---|---|
| `research/training_runs/20261117-market-trace-stop-cycle-state-machine-v2.json` | 4/6/8/24小时二次止损状态机比较 |
| `research/training_runs/20261117-market-trace-upward-web-fixed-10x-v1.json` | 上涨蛛网10%/20%/30%完整逐根账本 |
| `research/training_runs/20261117-market-trace-downward-web-20261105-15-v1.json` | 11月下跌蛛网逐根账本和11笔独立空仓 |
| `research/training_runs/20261117-market-trace-compound-web-20261105-15-v3.json` | 持续市场痕迹主引擎与蛛网复利层对照账本 |
| `research/training_runs/20261117-market-trace-compound-web-core24-20261105-15-v4.json` | 24小时底仓与10/15/20倍容量对照账本 |
| `research/training_runs/20261117-market-trace-high-yield-web-ablation-v2.json` | 自动高收益发动机与四组蛛网消融完整账本 |
| `research/training_runs/20261117-market-trace-web-model-fixed-10x-v1.json` | 攻击—吸收—收复初版蛛网实验 |
| `research/training_runs/20261117-market-trace-web-independent-adds-v2.json` | 每次加仓作为独立名义仓位的实验 |
| `research/training_runs/20261117-market-trace-profit-pivot-ladder-fixed-10x-v1.json` | 利润自筹枢轴阶梯实验 |
| `research/training_runs/20261117-market-trace-risk-isolated-grid-fixed-10x-v1.json` | 风险隔离拆分实验 |
| `research/training_runs/20261117-market-trace-adaptive-core-cross-margin-v2.json` | 币安全仓浮盈容量修正版 |
| `research/training_runs/20261117-market-trace-profit-roll-recovered-v1.json` | CPU `/tmp`恢复的5/10/20倍早期激进滚仓账本 |

恢复账本 SHA-256：

`A8CAC3D3D0F2728495E70D90EBCB46070CFB7F0E52024160BE1239846FFEBACC`

## 5. 主要结果报告

| 文件 | 内容 |
|---|---|
| `outputs/market-trace-stop-cycle-state-machine-v2.md` | 4小时完整周期二次止损结果 |
| `outputs/market-trace-upward-web-fixed-10x-v1.md` | 上涨蛛网结果与数学解释 |
| `outputs/market-trace-downward-web-20261105-15-v1.md` | 11月下跌蛛网镜像验证 |
| `outputs/market-trace-compound-web-20261105-15-v1.md` | 持续市场痕迹开仓与蛛网复利改良结果 |
| `outputs/market-trace-compound-web-core24-20261105-15-v1.md` | 跨阶段底仓与动态杠杆容量结果 |
| `outputs/market-trace-high-yield-web-ablation-v2.md` | 14倍自动发动机复现与蛛网消融结果 |
| `outputs/market-trace-high-yield-long-20260812-0902-v1.md` | 14倍空头引擎严格多头镜像的MTBT-075失败证据 |
| `outputs/market-trace-high-yield-long-bullish-nodes-20260812-0902-v2.md` | 27个多头市场特征节点与MTBT-076复利账本 |
| `outputs/market-trace-high-yield-long-structure-state-20260812-0902-v3.md` | 多头趋势状态、结构衰减防守与MTBT-077账本 |
| `outputs/market-trace-high-yield-long-web-rescan-20260812-0902-v4.md` | 蛛网二次筛选17个多头节点与MTBT-078账本 |
| `outputs/market-trace-long-reload-profit-budget-20260812-0902-v5.md` | 多头再吸筹假设、利润净额预算与MTBT-079失败证据 |
| `outputs/market-trace-bullish-web-distribution-gate-20260812-0902-v6.md` | 多头痕迹、蛛网结构、现货分配门与MTBT-080账本 |
| `outputs/market-trace-bullish-web-profit-roll-20260812-0902-v7.md` | 锁定利润滚仓、止损后权益容量与MTBT-081失败证据 |
| `outputs/market-trace-bullish-web-campaign-exit-20260812-0902-v8.md` | 三重确认入场、顶部序列全平与MTBT-082账本 |
| `outputs/market-trace-bullish-web-macro-cycle-20260812-0902-v9.md` | 大周期上涨、局部波浪减仓、宏观顶部全平与MTBT-083账本 |
| `outputs/eth-long-cycle-market-trace-analysis-v1.md` | 8月上涨周期的市场痕迹、OI先降后现货分配及蛛网结构复核 |
| `outputs/market-trace-web-model-fixed-10x-v1.md` | 初版蛛网路径实验 |
| `outputs/market-trace-web-independent-adds-v2.md` | 独立小仓实验 |
| `outputs/market-trace-profit-pivot-ladder-fixed-10x-v1.md` | 枢轴阶梯实验 |
| `outputs/market-trace-risk-isolated-grid-fixed-10x-v1.md` | 风险隔离网格实验 |
| `outputs/market-trace-adaptive-core-cross-margin-v2.md` | 全仓浮盈再开仓修正结果 |
| `outputs/market-trace-full-window-20260506-0606-v1.md` | MTBT-089重采集、旧OI时间口径敏感性与容量不可执行审计 |
| `outputs/market-trace-short-squeeze-reset-20260506-0606-v2.md` | MTBT-090同方向拥挤清洗检测、冻结加仓与进攻仓退出实验 |
| `outputs/market-trace-crowded-tail-game-20260506-0606-v3.md` | MTBT-091空头拥挤大尾巴、价格破坏效率与短线战役博弈实验 |
| `outputs/market-trace-crowding-frontier-20260506-0606-v4.md` | MTBT-092滚仓保留、拥挤冻结与双OI口径容量约束前沿 |
| `outputs/market-trace-principal-profit-ledger-20260506-0606-v5.md` | MTBT-093峰值回撤、浮盈回吐、止损后权益与本金侵蚀双层账本 |
| `outputs/market-trace-principal-floor-trailing-20260506-0606-v6.md` | MTBT-094绝对本金底线、强结构移动止损及永久停机风险消融 |
| `outputs/market-trace-pure-web-stop-20260506-0606-v7.md` | MTBT-095纯蛛网结构止损、无ATR回退与本金底线消融 |
| `outputs/market-trace-hierarchical-web-stop-20260506-0606-v8.md` | MTBT-096底仓/进攻仓分层蛛网止损及机械长窗口失败证据 |
| `outputs/market-trace-web-plus-half-atr-20260506-0606-v9.md` | MTBT-097蛛网结构外加0.5倍4小时ATR缓冲消融 |
| `outputs/market-trace-retail-tail-hard-stop-20260506-0606-v10.md` | MTBT-098散户清算尾巴代理、700/800U底线与远端硬止损实验 |
| `outputs/market-trace-web-volatility-stop-20260506-0606-v11.md` | MTBT-099蛛网高点乘4小时中位波动率、700/800U底线对照 |
| `docs/MARKET_TRACE_WEB_VOLATILITY_STOP_METHOD_V1.md` | 蛛网结构波动率止损法V1正式方法、仓位公式与MTBT-099案例 |
| `outputs/eth-inventory-price-map-20261001-20261117-v1.md` | 10月1日至11月17日ETH价格—库存底图V1、当前支阻与历史库存带 |

## 6. 当日提交链

从原始市场痕迹到下跌蛛网验证的主要提交依次为：

`1bad95a → 8c53d79 → cad859e → d4d50a0 → 473a09f → 4823fb3 → ddc9952 → 6b80f9b → ac72af8 → 1a604c0 → 9853c3b → d6da7d3 → aea153b → e07f6c4 → 83dfa47 → aa0fb18 → 705d564 → 6f325a0`

## 7. 研究边界

- 所有结果均为PAPER回测，不授权实盘下单；
- 固定10倍是保证金容量约束，不是固定风险倍数；
- 最低可用保证金小于零的路径必须标记为容量不可执行；
- 当前账本未完整模拟资金费率、维持保证金阶梯、标记价格强平、盘口滑点和部分成交；
- 回测峰值不能替代趋势结束时的最终权益；
- 模型、报告和账本必须共同保存，不能只保存收益数字。
