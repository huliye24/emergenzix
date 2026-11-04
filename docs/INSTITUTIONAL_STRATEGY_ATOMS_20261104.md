# 机构公开研究原子与 EAMI 流体组件补录

## 边界

本批次只根据量化机构官网公开论文和研究文章提取可复现的研究结构。它们不是机构私有生产策略、真实参数或收益承诺。没有公开的参数一律记录为未知，不根据文章描述自行补造。

机构研究原子当前状态为 `RESEARCH_DEFINITION`，不能直接进入 PAPER、TESTNET 或 LIVE，也不能因来源机构知名而跳过实现、成本、样本外和风险验证。

## AQR 公开研究原子

### 跨资产价值与动量

AQR 的 [Value and Momentum Everywhere](https://www.aqr.com/Insights/Research/Journal-Article/Value-and-Momentum-Everywhere) 在多个市场与资产类别研究价值和动量溢价，并讨论两者在资产内及跨资产之间的相关结构。AQR 同时公开了[原论文数据](https://www.aqr.com/Insights/Datasets/Value-and-Momentum-Everywhere-Original-Paper-Data)。

据此登记两个独立原子：

- `entry-aqr-cross-sectional-value-definition`：对可比较资产进行价值排序，研究性表达为做多相对便宜资产、做空相对昂贵资产；
- `entry-aqr-cross-sectional-momentum-definition`：对可比较资产进行动量排序，研究性表达为做多相对强势资产、做空相对弱势资产。

这两个组件需要多资产横截面，不能直接套用到单一 BTC 序列。

### Quality Minus Junk

AQR 的 [Quality Minus Junk](https://www.aqr.com/insights/research/working-paper/quality-minus-junk) 使用盈利能力、成长性、安全性和分配等维度描述质量，并研究做多高质量、做空低质量股票的组合。

据此登记：

- `entry-aqr-quality-minus-junk-definition`。

它依赖股票基本面和横截面股票池，当前明确标记为不兼容加密货币单品种。

## Man AHL 公开研究原子

### 多速度趋势混合

Man AHL 的 [The Need for Speed in Trend-Following Strategies](https://www.man.com/insights/need-for-speed-trend-following) 公开讨论不同趋势速度之间的收益、偏度、成本和危机表现差异，并描述将多个速度组合的研究框架。

据此登记：

- `entry-man-ahl-multispeed-trend-definition`。

目录只保存“多速度趋势混合”这一结构，不声称知道 Man AHL 的真实生产参数、权重或执行算法。

### 逆波动率缩放

Man AHL 在 [In Crypto We Trend](https://www.man.com/insights/in-crypto-we-trend) 和 [Rolling With the Punches](https://www.man.com/insights/trend-following-rolling-with-punches) 中讨论根据市场波动调整敞口，使风险水平相对稳定，并在波动上升时降低仓位。

据此登记：

- `sizing-man-inverse-volatility-definition`。

它仍需要因果波动估计、杠杆上限、流动性与成本检查后才能实现。

## EAMI 市场流体理论补录

EAMI G1 此前没有出现在可组合目录，是因为 v1 首批目录严格跟随 NEMT v4.7 的 7 个考场选手，而 EAMI G1 没有参加那一轮。这是目录范围遗漏，不是流体策略被删除。

本批次补录四个已经实现的 EAMI 原子：

1. `state-eami-market-fluid-g1`：计算价格流速、加速度、量能力、惯性和不可逆程度；
2. `entry-eami-fluid-score-g1`：根据流体评分、方向持续性和阈值决定方向或退出；
3. `sizing-eami-fluid-target-steps-g1`：输出 10%、25%、50% 分级目标仓位，并在高波动时限制仓位；
4. `protect-eami-fluid-atr-trailing-g1`：使用 2 ATR、只能收紧不能放宽的移动止损。

完整组合登记为：

- `composition-eami-market-fluid-adaptive-g1@1.0.0`。

当前 G1 仍只使用 OHLCV 推导流体特征。订单簿、主动买卖、未平仓量、资金费率和强平录像尚未接入这个组合，因此不能把 G1 的“流体状态”误写成完整的真实多空力量观测。

## 本批次结果

- 新增机构公开研究原子：5 个；
- 新增 EAMI 已实现原子：4 个；
- 新增 EAMI 完整组合：1 个；
- 组件总数由 16 增至 25；
- 完整组合总数由 7 增至 8；
- 所有新增记录均禁止自动晋级和下单。
