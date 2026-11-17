# 市场痕迹回测序列号索引

> 2026-11-17 归档。`MTBT-001` 至 `MTBT-099` 是永久记录号，按研究记录首次出现的主题分组编号，**不按收益排序**；以后新增实验只追加新号，不重排旧号。
>
> 状态均为 PAPER / RESEARCH。结果沿用[本对话回测总账](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md)与[原文归档](ETH_MARKET_TRACE_CHAT_BACKTEST_TRANSCRIPT_20261117.md)中的历史口径；本索引没有重新运行回测。`—` 表示当时没有报告。除收益率记录外，最终权益均从 1,000 U 初始资金出发。

## 快速定位：上次讨论的高收益榜

最高收益几组的信号、仓位、止损、减仓与时间口径，见[高收益方法归档](ETH_MARKET_TRACE_TOP_BACKTEST_METHODS_20261117.md)。

| 上次排名 | 固定编号 | 最终权益 | 规则简述 |
|---:|---|---:|---|
| 1 | **MTBT-041** | 17,960.36 U | 11月全动作延迟15分：无减仓 |
| 2 | **MTBT-045** | 17,671.42 U | 11月全动作延迟15分：A5/B10 |
| 3 | **MTBT-042** | 16,299.75 U | 11月全动作延迟30分：无减仓 |
| 4 | **MTBT-046** | 16,157.95 U | 11月仅最终退出延迟15分：A5/B10 |
| 5 | **MTBT-023** | 15,417.25 U | 11月：单信号风险10%结构止损 |
| 6 | **MTBT-027** | 15,316.80 U | 11月原时间：A0/B0 |
| 7 | **MTBT-028** | 14,917.91 U | 11月原时间：A5/B10 |
| 8 | **MTBT-043** | 14,617.73 U | 11月全动作延迟45分：无减仓 |
| 9 | **MTBT-029** | 14,583.87 U | 11月原时间：A10/B20 |
| 10 | **MTBT-054** | 14,453.13 U | 11月新自动扫描：A5/B10 |
| 11 | **MTBT-044** | 14,426.55 U | 11月全动作延迟60分：无减仓 |
| 12 | **MTBT-053** | 14,379.02 U | 11月新自动扫描：无减仓 |
| 13 | **MTBT-030** | 14,299.91 U | 11月原时间：A15/B30 |
| 14 | **MTBT-031** | 14,031.75 U | 11月原时间：A20/B40 |

这里的“14 倍”若指 A 减 15%、B 减 30% 的方案，对应 **MTBT-030**：最终权益 14,299.91 U（初始权益的 14.30 倍，净盈利为初始权益的 13.30 倍），最大回撤 37.70%。原时间 A 减 5%、B 减 10% 是 **MTBT-028**；顺延 15 分钟的 A 减 5%、B 减 10% 是 **MTBT-045**，两者不得混为同一次复算。

## 全部记录

| 固定编号 | 区间与规则版本 | 当时报告的结果 | 最大回撤 | 总账位置 |
|---|---|---:|---:|---|
| MTBT-001 | GPU 9–10月：模型 | −17.54% | 19.47% | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-002 | GPU 9–10月：固定痕迹规则 | −8.44% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-003 | GPU 9–10月：持续做多 | −37.98% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-004 | GPU 9–10月：持续做空 | −25.76% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-005 | GPU 11月：模型 | −15.74% | 18.47% | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-006 | GPU 11月：固定痕迹规则 | −0.20% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-007 | GPU 11月：持续做多 | −22.58% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-008 | GPU 11月：持续做空 | +3.67% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-009 | 阶段候选历史8笔：3× | −5.25% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-010 | 阶段候选历史8笔：5× | −8.65% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-011 | 阶段候选近期1笔：3× | −1.70% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-012 | 阶段候选近期1笔：5× | −2.84% | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-013 | 11/5 单事件：3× | 1,046.08 U | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-014 | 11/5–16 连续4小时扫描：3× | 1,203.22 U | — | [§一](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-015 | 11月：25%底仓＋阶段仓 | 1,579.82 U | 7.19% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-016 | 11月：三轮全平 | 1,528.78 U | — | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-017 | 11月：浮盈滚仓无中途止损 | 1,741.69 U | 8.66% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-018 | 11月：浮盈滚仓独立止损 | 1,699.95 U | 8.77% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-019 | 11月：细分A/B信号独立止损 | 1,744.65 U | 8.77% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-020 | 11月：细分A/B信号无中途止损 | 1,779.86 U | 8.72% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-021 | 11月：单信号风险1% | 1,932.45 U | 9.98% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-022 | 11月：1%仅A信号 | 1,718.97 U | 8.73% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-023 | 11月：单信号风险10%结构止损 | 15,417.25 U | 41.36% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-024 | 11月：单信号风险8%结构止损 | 13,528.36 U | 40.86% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-025 | 11月：8%统一移动止损 | 9,906.05 U | 40.36% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-026 | 11月：8%分层独立移动止损 | 10,268.63 U | 40.83% | [§二](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-027 | 11月原时间：A0/B0 | 15,316.80 U | 41.11% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-028 | 11月原时间：A5/B10 | 14,917.91 U | 39.94% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-029 | 11月原时间：A10/B20 | 14,583.87 U | 38.80% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-030 | 11月原时间：A15/B30 | 14,299.91 U | 37.70% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-031 | 11月原时间：A20/B40 | 14,031.75 U | 36.64% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-032 | 11月：有效杠杆上限7.5× | 5,331.09 U | 24.16% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-033 | 11月：有效杠杆上限7× | 4,898.12 U | 22.83% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-034 | 11月：有效杠杆上限6× | 4,134.19 U | 20.06% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-035 | 11月：峰值利润保护 | 5,875.39 U | 28.09% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-036 | 11月：反向痕迹清B、减半A | 11,635.02 U | 31.08% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-037 | 11月原时间：动态目标回撤35% | 6,842.34 U | 25.03% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-038 | 11月原时间：动态目标回撤37% | 7,499.06 U | 26.32% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-039 | 11月原时间：动态目标回撤40% | 8,577.29 U | 28.22% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-040 | 11月原时间：动态目标回撤45% | 9,757.14 U | 31.33% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-041 | 11月全动作延迟15分：无减仓 | 17,960.36 U | 40.09% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-042 | 11月全动作延迟30分：无减仓 | 16,299.75 U | 41.65% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-043 | 11月全动作延迟45分：无减仓 | 14,617.73 U | 42.12% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-044 | 11月全动作延迟60分：无减仓 | 14,426.55 U | 40.73% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-045 | 11月全动作延迟15分：A5/B10 | 17,671.42 U | 38.95% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-046 | 11月仅最终退出延迟15分：A5/B10 | 16,157.95 U | — | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-047 | 11月延迟版：动态目标回撤35% | 8,310 U | 25.19% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-048 | 11月延迟版：动态目标回撤40% | 10,251 U | 28.42% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-049 | 11月延迟版：动态目标回撤45% | 11,624 U | 31.57% | [§三](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-050 | 10月自动扫描：无减仓 | 4,409.98 U | 61.16% | [§四](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-051 | 10月自动扫描：A5/B10 | 3,274.14 U | 62.46% | [§四](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-052 | 10月自动扫描：A10/B20 | 2,470.38 U | 66.57% | [§四](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-053 | 11月新自动扫描：无减仓 | 14,379.02 U | 37.32% | [§四](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-054 | 11月新自动扫描：A5/B10 | 14,453.13 U | 36.20% | [§四](ETH_MARKET_TRACE_CHAT_BACKTEST_LEDGER_20261117.md) |
| MTBT-055 | 11月下跌蛛网：D+风险10% | 2,861.98 U | 36.69% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#一11月下跌蛛网镜像) |
| MTBT-056 | 11月下跌蛛网：D+风险20% | 2,861.98 U | 36.69% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#一11月下跌蛛网镜像) |
| MTBT-057 | 11月下跌蛛网：D+风险30% | 2,861.98 U | 36.69% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#一11月下跌蛛网镜像) |
| MTBT-058 | 11月持续痕迹复利＋蛛网：1.00× | 3,513.83 U | 32.62% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#二持续痕迹复利与蛛网确认) |
| MTBT-059 | 11月持续痕迹复利＋蛛网：1.25× | 3,515.97 U | 32.62% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#二持续痕迹复利与蛛网确认) |
| MTBT-060 | 11月持续痕迹复利＋蛛网：1.50× | 3,515.97 U | 32.62% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#二持续痕迹复利与蛛网确认) |
| MTBT-061 | 24小时底仓：10×、蛛网1.00× | 3,259.89 U | 40.43% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#三24小时跨阶段底仓与容量) |
| MTBT-062 | 24小时底仓：10×、蛛网1.25× | 3,253.85 U | 40.43% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#三24小时跨阶段底仓与容量) |
| MTBT-063 | 24小时底仓：15×、蛛网1.25× | 4,671.32 U | 53.79% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#三24小时跨阶段底仓与容量) |
| MTBT-064 | 24小时底仓：20×、蛛网1.25× | 5,267.96 U | 59.13% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#三24小时跨阶段底仓与容量) |
| MTBT-065 | 高收益引擎＋蛛网风险分级 | 13,737.47 U | 40.65% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#四高收益引擎蛛网消融) |
| MTBT-066 | 高收益引擎＋蛛网退出 | 12,253.47 U | 41.59% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#四高收益引擎蛛网消融) |
| MTBT-067 | 高收益引擎＋完整蛛网 | 12,212.06 U | 40.65% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#四高收益引擎蛛网消融) |
| MTBT-068 | 恢复的早期激进滚仓：5× | 2,307.77 U | 19.40% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#五恢复的早期激进滚仓) |
| MTBT-069 | 恢复的早期激进滚仓：10× | 3,110.83 U | 40.52% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#五恢复的早期激进滚仓) |
| MTBT-070 | 恢复的早期激进滚仓：20× | 6,695.81 U | 51.69% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#五恢复的早期激进滚仓) |
| MTBT-071 | 8–9月4小时状态机严格基线 | 3,225.16 U | 32.98% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#六上涨蛛网与严格基线) |
| MTBT-072 | 8–9月上涨蛛网：D+风险10% | 3,041.68 U | 28.47% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#六上涨蛛网与严格基线) |
| MTBT-073 | 8–9月上涨蛛网：D+风险20% | 3,579.63 U | 32.77% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#六上涨蛛网与严格基线) |
| MTBT-074 | 8–9月上涨蛛网：D+风险30% | 3,801.06 U | 36.62% | [今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md#六上涨蛛网与严格基线) |
| MTBT-075 | 8–9月高收益空头引擎的严格多头镜像 | 748.27 U | 66.06% | [实验报告](../outputs/market-trace-high-yield-long-20260812-0902-v1.md) |
| MTBT-076 | 8–9月多头痕迹节点＋高收益引擎 | 5,574.65 U | 62.06% | [实验报告](../outputs/market-trace-high-yield-long-bullish-nodes-20260812-0902-v2.md) |
| MTBT-077 | 8–9月多头趋势状态＋结构衰减防守 | 4,655.48 U | 50.79% | [实验报告](../outputs/market-trace-high-yield-long-structure-state-20260812-0902-v3.md) |
| MTBT-078 | 8–9月多头痕迹＋蛛网二次扫描 | 5,868.86 U | 55.92% | [实验报告](../outputs/market-trace-high-yield-long-web-rescan-20260812-0902-v4.md) |
| MTBT-079 | 8–9月多头再吸筹痕迹＋利润净额预算 | 959.81 U | 8.39% | [实验报告](../outputs/market-trace-long-reload-profit-budget-20260812-0902-v5.md) |
| MTBT-080 | 8–9月多头痕迹＋蛛网＋现货分配门 | 6,809.04 U | 40.58% | [实验报告](../outputs/market-trace-bullish-web-distribution-gate-20260812-0902-v6.md) |
| MTBT-081 | 8–9月三重确认节点＋锁定利润滚仓 | 5,404.18 U | 48.41% | [实验报告](../outputs/market-trace-bullish-web-profit-roll-20260812-0902-v7.md) |
| MTBT-082 | 8–9月三重确认入场＋顶部序列全平 | 7,303.38 U | 29.26% | [实验报告](../outputs/market-trace-bullish-web-campaign-exit-20260812-0902-v8.md) |
| MTBT-083 | 8–9月大周期上涨滚仓：局部减仓＋宏观顶部全平 | 7,754.87 U | 29.79% | [实验报告](../outputs/market-trace-bullish-web-macro-cycle-20260812-0902-v9.md) |
| MTBT-084 | 9月16—23日相同多头滚仓系统＋双账本审计 | 2,441.51 U | 26.80% | [实验报告](../outputs/market-trace-bullish-web-macro-cycle-20260916-0923-v11.md) |
| MTBT-085 | 9月16—23日中段凸形仓位＋顶部冻结失败实验 | 2,305.19 U | 25.19% | [实验报告](../outputs/market-trace-bullish-web-convex-stage-20260916-0923-v12.md) |
| MTBT-086 | 9月16—23日独立基础风险复利＋大周期顶部退出 | 2,541.48 U | 23.76% | [实验报告](../outputs/market-trace-bullish-web-independent-compound-20260916-0923-v13.md) |
| MTBT-087 | 9月16—23日独立风险复利容量前沿（11.65%） | 2,836.44 U | 26.01% | [实验报告](../outputs/market-trace-compound-frontier-20260916-0923-v14.md) |
| MTBT-088 | 10月2—8日高收益空头发动机＋净仓容量检查 | 1,677.08 U | 17.67% | [实验报告](../outputs/market-trace-high-yield-short-20261002-1008-v15.md) |
| MTBT-089 | 5月6日—6月6日重采集与多空方向敏感性复核 | 不可执行上界：10,240.59—13,116.28 U | 36.85%—58.82% | [实验报告](../outputs/market-trace-full-window-20260506-0606-v1.md) |
| MTBT-090 | 5月6日—6月6日SHORT_SQUEEZE_RESET防清洗状态 | 2,456.61—2,552.14 U | 26.72%—34.96% | [实验报告](../outputs/market-trace-short-squeeze-reset-20260506-0606-v2.md) |
| MTBT-091 | 5月6日—6月6日空头拥挤大尾巴博弈引擎 | 2,569.06—2,720.57 U | 18.47%—20.02% | [实验报告](../outputs/market-trace-crowded-tail-game-20260506-0606-v3.md) |
| MTBT-092 | 5月6日—6月6日滚仓＋庄家博弈双口径理论前沿 | 4,730.59—5,518.27 U | 26.06%—46.67% | [实验报告](../outputs/market-trace-crowding-frontier-20260506-0606-v4.md) |
| MTBT-093 | MTBT-092原样复跑：本金—浮盈双层风险账本 | 4,730.59—5,518.27 U | 本金侵蚀87.73—299.48 U | [实验报告](../outputs/market-trace-principal-profit-ledger-20260506-0606-v5.md) |
| MTBT-094 | 900U组合本金底线＋4小时强结构移动止损 | 900.00—3,365.88 U | 21.97%—22.43% | [实验报告](../outputs/market-trace-principal-floor-trailing-20260506-0606-v6.md) |
| MTBT-095 | 纯蛛网初始/移动止损，彻底移除ATR | 900.00—2,611.77 U（900U底线） | 22.48%—27.33% | [实验报告](../outputs/market-trace-pure-web-stop-20260506-0606-v7.md) |
| MTBT-096 | 底仓72小时宏观/进攻仓24小时局部分层蛛网止损 | 900.00—1,082.18 U（900U底线） | 12.42%—21.84% | [实验报告](../outputs/market-trace-hierarchical-web-stop-20260506-0606-v8.md) |
| MTBT-097 | 分层蛛网止损外加0.5×已完成4小时ATR缓冲 | 900.00—1,033.19 U（900U底线） | 11.75%—19.79% | [实验报告](../outputs/market-trace-web-plus-half-atr-20260506-0606-v9.md) |
| MTBT-098 | 散户清算尾巴85%分位＋蛛网失效硬止损 | 1,225.96—2,043.84 U（700U底线） | 8.96%—16.23% | [实验报告](../outputs/market-trace-retail-tail-hard-stop-20260506-0606-v10.md) |
| MTBT-099 | 蛛网高点×最近6根已完成4小时中位波动率硬止损 | 1,234.88—2,993.84 U（800U底线） | 13.66%—17.07% | [实验报告](../outputs/market-trace-web-volatility-stop-20260506-0606-v11.md) |

`MTBT-083-R1` 是同一信号、规则与成交序列的双账本审计，不分配新永久编号。审计确认虚拟分仓与币安净仓权益最大误差仅 `8.19e-12 U`，但发现净仓共享杠杆后最低可用余额为 `-1,929.58 U`，所以 MTBT-083 暂不具备币安全仓路径可执行性。[双账本审计](../outputs/market-trace-bullish-web-macro-cycle-double-ledger-20260812-0902-v10.md)

### 使用约定

- 一个编号对应一个**规则、数据窗和执行时间口径**的结果；同一数值在比较表里重复出现时沿用原编号，例如原时间无减仓与 0 分钟延迟都是 MTBT-027。
- 同规则、同数据窗的复算使用原编号加复核后缀，不占用新永久号。例如高收益纯引擎复算为 **MTBT-053-R1**；它复得 14,379.48 U，与 MTBT-053 相差 0.46 U。
- MTBT-041—049 的执行延迟与动态减仓版本曾在已经观察过的 11 月行情上挑选参数；不能据排行榜宣布未来最优方案。
- MTBT-050—054 使用新自动扫描器；其信号集与 11 月手选候选点不同。完整 10 月 JSON 与交易流水见[总账产物目录](../research/backtest_records/20261117-chat)。
- MTBT-055—074 的参数、保证金容量和机器证据见[今日补编](ETH_MARKET_TRACE_BACKTEST_IDS_055_074_20261117.md)；其中最低可用保证金小于零的结果只作研究证据，不视为可执行收益。
- 早期 GPU、阶段候选及三倍杠杆版本的收益率没有统一的 1,000 U 账户权益口径，因此保留原报告的百分比，不推造最终权益。
- 这些序列号是文档定位符，不代表策略批准、结果复现或实盘权限。
