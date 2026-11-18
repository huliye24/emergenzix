# 市场痕迹交易方法分类目录

> 状态：PAPER / RESEARCH
>
> 更新日期：2026-11-18
>
> LIVE 下单权限：关闭

本目录按“方法在系统中负责什么”分类，而不是按回测日期排列。现有文件保持原位，避免
破坏 MTBT 永久编号和历史链接。回测结果不等于实盘许可；未经样本外验证和账户执行
审计的方法，不能晋升为可执行策略。

## 1. 系统分层

```text
市场趋势与方向
    ↓
市场痕迹：识别现货、合约、OI留下的因果信号
    ↓
蛛网与库存结构：确定支撑、阻力、吸收、破裂和结构止损
    ↓
滚仓/复利交易引擎：把有效节点转换为独立名义仓位
    ↓
庄家博弈与拥挤防御：识别清洗，冻结新增风险或退出高成本仓
    ↓
账户与风险账本：验证本金、保证金、强平缓冲和交易所可执行性
```

## 2. 状态标签

| 标签 | 含义 |
|---|---|
| 基础方法 | 已形成清晰规则，可作为后续实验共同起点 |
| 当前候选 | 当前值得优先做样本外盲测，尚未获得实盘许可 |
| 研究有效 | 在指定样本中提供了有用证据，但尚未晋升为默认方法 |
| 消融/失败证据 | 用于说明哪些改动无效、有代价或不可执行，不应删除 |
| 账户审计 | 不改变信号，专门验证交易所会计与容量约束 |
| 归档/索引 | 保存编号、记录和复现实验入口 |

## 3. 观察模型：趋势、方向与市场特征

| 方法 | 状态 | 负责内容 |
|---|---|---|
| [BTC/ETH 非对称轮动策略 V1](MARKET_TRACE_ASYMMETRIC_BTC_ETH_ROTATION_STRATEGY_V1.md) | 当前候选 | 资本回流初期优先BTC、趋势扩张期以BTC为核心并用ETH进攻、资本流出时优先研究ETH空头或相对价值 |
| [资本潮汐模型 V1](MARKET_TRACE_CAPITAL_TIDE_MODEL_V1.md) | 当前候选 | 识别外部稀缺机会引起的资本抽离、流动性真空、配售释放、再投资搜索和资本回流 |
| [因果资金流模型 V1](MARKET_TRACE_CAUSAL_CAPITAL_FLOW_MODEL_V1.md) | 当前候选 | 追踪外部资本、内部轮动、现货执行、合约放大和库存蛛网，判断资金来源与方向 |
| [集体共识六阶段市场模型 V1](MARKET_TRACE_COLLECTIVE_CONSENSUS_SIX_STAGE_MODEL_V1.md) | 当前候选 | 区分无共识、形成、扩张、趋势内清洗、衰竭与反转，并监督滚仓权限 |
| [市场痕迹本地记录规范](MARKET_TRACE_LOCAL_RECORDS.md) | 基础方法 | 统一市场痕迹的本地记录格式、边界和研究状态 |
| [上涨蛛丝网络交易模型 V1](MARKET_TRACE_UPWARD_WEB_MODEL_V1.md) | 基础方法 | 识别上涨中的攻击、突破、承接、吸收、收复及新支撑网络 |
| [ETH 库存—价格底图](../outputs/eth-inventory-price-map-20261001-20261117-v1.md) | 当前候选 | 将 OI 新增、主动成交、吸收和平仓映射回历史价格区域 |
| [上涨窗口市场痕迹节点扫描](../outputs/market-trace-high-yield-long-bullish-nodes-20260812-0902-v2.md) | 研究有效 | 先确认多头痕迹，再向交易引擎授权节点 |
| [趋势状态与结构衰减门](../outputs/market-trace-high-yield-long-structure-state-20260812-0902-v3.md) | 研究有效 | 仅在多头状态和上涨结构完整时加仓，衰减后冻结新仓 |
| [蛛网二次扫描](../outputs/market-trace-high-yield-long-web-rescan-20260812-0902-v4.md) | 研究有效 | 用突破与新支撑对市场特征节点做第二次结构筛选 |

## 4. 结构与止损方法

| 方法 | 状态 | 负责内容 |
|---|---|---|
| [4小时分仓止损与利润滚仓 V1](MARKET_TRACE_4H_ROLLING_METHOD_V1.md) | 基础方法 | 临时止损后等待完整4小时复核，逐仓推进市场结构止损 |
| [蛛网结构波动率止损法 V1](MARKET_TRACE_WEB_VOLATILITY_STOP_METHOD_V1.md) | 当前候选 | 蛛网决定结构基准，已完成4小时波动率只提供清洗缓冲 |
| [纯蛛网结构止损](../outputs/market-trace-pure-web-stop-20260506-0606-v7.md) | 消融/失败证据 | 证明仅移除 ATR 并不能自动提高收益和安全性 |
| [底仓/进攻仓分层蛛网止损](../outputs/market-trace-hierarchical-web-stop-20260506-0606-v8.md) | 研究有效 | 底仓使用大周期结构，进攻仓使用局部结构 |
| [蛛网＋0.5×4小时 ATR](../outputs/market-trace-web-plus-half-atr-20260506-0606-v9.md) | 消融/失败证据 | 验证固定 ATR 缓冲不是主要矛盾 |
| [散户清算尾巴硬止损](../outputs/market-trace-retail-tail-hard-stop-20260506-0606-v10.md) | 消融/失败证据 | 复杂尾巴代理使止损过远、名义仓位过小 |
| [蛛网高点×4小时波动率实验](../outputs/market-trace-web-volatility-stop-20260506-0606-v11.md) | 当前候选证据 | 保存波动率止损公式、容量扫描和 MTBT-099 案例 |

## 5. 滚仓、复利与利润发动机

| 方法 | 状态 | 负责内容 |
|---|---|---|
| [连续滚仓实验](../outputs/market-trace-profit-funded-continuous-roll-v1.md) | 基础研究 | A/B/C 使用本金风险，D+ 使用锁定利润净额，战役间持续运行 |
| [利润自筹滚仓](../outputs/market-trace-profit-funded-roll-fixed-10x-v2.md) | 基础研究 | 比较锁定利润与开放止损风险后再授权新仓 |
| [市场痕迹枢轴阶梯](../outputs/market-trace-profit-pivot-ladder-fixed-10x-v1.md) | 研究有效 | 将后期巨大仓位提前拆到多个更低成本的独立枢轴仓 |
| [独立小仓加仓](../outputs/market-trace-web-independent-adds-v2.md) | 研究有效 | 每个有效结构按独立止损反推新的名义仓位 |
| [独立基础风险复利＋大周期顶部退出](../outputs/market-trace-bullish-web-independent-compound-20260916-0923-v13.md) | 当前候选 | 有效节点使用增长后的权益复利，顶部状态冻结和退出 |
| [独立风险复利容量前沿](../outputs/market-trace-compound-frontier-20260916-0923-v14.md) | 样本内容量研究 | 扫描保证金临界点；临界参数不能直接作为未来默认值 |
| [高收益空头发动机与容量审计](../outputs/market-trace-high-yield-short-20261002-1008-v15.md) | 方向验证 | 验证共同账户/复利内核下，空头需要独立方向状态模型 |
| [高收益方法归档](ETH_MARKET_TRACE_TOP_BACKTEST_METHODS_20261117.md) | 归档/复现 | 保存 28 节点、独立结构风险和高收益历史回放方法 |

## 6. 庄家博弈与拥挤防御

| 方法 | 状态 | 负责内容 |
|---|---|---|
| [赢家侧状态机 V1](MARKET_TRACE_WINNER_SIDE_STATE_MACHINE_V1.md) | 当前候选 | 识别散户拥挤、攻击吸收、结构收复、仓位清洗和网络重组，并控制交易引擎权限 |
| [SHORT_SQUEEZE_RESET](../outputs/market-trace-short-squeeze-reset-20260506-0606-v2.md) | 研究有效 | 识别同方向空头清洗，冻结连续加空并等待结构重组 |
| [空头拥挤大尾巴博弈引擎](../outputs/market-trace-crowded-tail-game-20260506-0606-v3.md) | 当前候选 | 用 OI、价格破坏效率、主动成交与仓位密度判断拥挤清洗 |
| [拥挤防御收益前沿](../outputs/market-trace-crowding-frontier-20260506-0606-v4.md) | 样本内研究 | 比较冻结、保留和恢复加仓对收益与清洗风险的影响 |

蛛网模型在这里是防御层，不替代利润发动机：它负责判断网络是否承受攻击、是否破裂，
并据此冻结新增风险或优先退出高成本仓；基础收益仍来自独立节点、名义仓位和权益复利。

## 7. 账户、风险与可执行性

| 方法 | 状态 | 负责内容 |
|---|---|---|
| [币安全仓与虚拟分仓双账本](../outputs/market-trace-bullish-web-macro-cycle-double-ledger-20260812-0902-v10.md) | 账户审计 | 对齐净持仓、混合开仓价、分仓止损、权益和共享杠杆容量 |
| [本金—浮盈双层风险账本](../outputs/market-trace-principal-profit-ledger-20260506-0606-v5.md) | 账户审计 | 分开统计本金侵蚀、浮盈回吐、止损后权益和本金安全垫 |
| [本金保护线＋移动止损](../outputs/market-trace-principal-floor-trailing-20260506-0606-v6.md) | 研究有效 | 新仓成交后组合止损权益不得低于本金保护线 |
| [自适应底仓全仓账本](../outputs/market-trace-adaptive-core-cross-margin-v2.md) | 账户研究 | 验证低成本底仓、浮盈再开仓和全仓保证金关系 |

## 8. 失败证据如何使用

失败实验不应从仓库删除。它们至少回答三类问题：

1. 信号更少是否一定更好；
2. 止损更远是否一定更安全；
3. 样本内收益更高是否真的具备交易所可执行性。

典型反例包括：

- [固定凸形阶段仓位曲线](../outputs/market-trace-bullish-web-convex-stage-20260916-0923-v12.md)：过度缩小早期低成本仓，复利本金同时下降；
- [高收益引擎＋蛛网消融](../outputs/market-trace-high-yield-web-ablation-v2.md)：蛛网放大与退出并未自然提高最终权益；
- [固定底仓保留](../outputs/market-trace-core-retention-fixed-10x-v1.md)：低成本不等于值得跨阶段保留；
- [双账本审计](../outputs/market-trace-bullish-web-macro-cycle-double-ledger-20260812-0902-v10.md)：权益数学一致仍可能因共享杠杆出现负可用余额。

## 9. 归档与查找入口

| 入口 | 用途 |
|---|---|
| [MTBT-001—099 永久序列号索引](ETH_MARKET_TRACE_BACKTEST_ID_INDEX_20261117.md) | 按永久编号定位每一次正式回测和证据文件 |
| [对话回测总账](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) | 按实验过程查看规则、结果和结论 |
| [对话回测逐项记录](ETH_MARKET_TRACE_CHAT_BACKTEST_TRANSCRIPT_20261117.md) | 追溯对话中的方法演化 |
| [交易研究记录索引](MARKET_TRACE_TRADING_RECORDS_20261117.md) | 查看当日研究链路和关键结果 |
| [MTBT-055—074 补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md) | 定位有完整 JSON 证据的补编实验 |

## 10. 推荐研究顺序

1. 用市场痕迹确定趋势、方向和因果节点；
2. 用蛛网与库存—价格底图判断结构是否形成、承受攻击或破裂；
3. 用独立结构止损反推每一笔名义仓位；
4. 用滚仓/复利引擎分配风险，不让后期仓因浮盈扩大而自动变成巨仓；
5. 用拥挤防御识别清洗阶段，只关闭新增风险权限，不随意平掉仍正确的低成本仓；
6. 用双账本验证本金底线、共享杠杆、可用保证金和强平缓冲；
7. 最后到永久编号索引核对结果、数据窗口和样本内限制。
