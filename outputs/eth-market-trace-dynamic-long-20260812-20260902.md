# ETHUSDT 市场痕迹动态多仓回测

**PAPER_RESEARCH；不是实盘收益或下单许可。**

信号使用完成的15分钟K线并顺延15分钟成交；每笔结构止损风险为当时权益1%。

| 战役回撤目标 | 期末权益 | 净收益 | 最大不利回撤 | 最大名义仓位 | 10倍所需保证金 | 加仓次数 | 成本 |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 5% | 1246.42U | +24.64% | 4.97% | 1953.21U | 195.32U | 10 | 18.33U |
| 10% | 1388.57U | +38.86% | 9.80% | 2717.54U | 271.75U | 10 | 24.80U |
| 15% | 1417.40U | +41.74% | 14.35% | 3086.36U | 308.64U | 10 | 26.05U |

## 10%回撤目标成交记录

| 时间 | 动作 | 价格 | 名义/数量 | 原因 |
| --- | --- | ---: | ---: | --- |
| 08-12 12:30 | BUY_LONG | 1889.71 | 486.16U | initial_market_trace_long |
| 08-16 22:30 | SELL_LONG | 1882.05 | 0.257265 ETH | opposite_market_trace |
| 08-17 00:30 | BUY_LONG | 1888.15 | 1348.34U | initial_market_trace_long |
| 08-17 05:30 | SELL_LONG | 1874.19 | 0.714108 ETH | structure_stop |
| 08-17 15:00 | BUY_LONG | 1907.06 | 460.47U | initial_market_trace_long |
| 08-18 22:30 | BUY_LONG | 1918.23 | 535.35U | profitable_same_direction_add |
| 08-19 16:45 | BUY_LONG | 1924.35 | 568.80U | profitable_same_direction_add |
| 08-19 21:00 | BUY_LONG | 1937.21 | 419.24U | profitable_same_direction_add |
| 08-19 23:15 | BUY_LONG | 2011.73 | 179.02U | profitable_same_direction_add |
| 08-20 09:15 | SELL_LONG | 2257.44 | 0.001404 ETH | dynamic_drawdown_reduction |
| 08-20 09:30 | SELL_LONG | 2254.67 | 0.032549 ETH | dynamic_drawdown_reduction |
| 08-20 11:00 | SELL_LONG | 2251.88 | 0.033191 ETH | dynamic_drawdown_reduction |
| 08-20 11:15 | SELL_LONG | 2228.63 | 0.021843 ETH | dynamic_drawdown_reduction |
| 08-20 11:15 | SELL_LONG | 2228.63 | 0.216414 ETH | dynamic_drawdown_reduction |
| 08-20 11:15 | SELL_LONG | 2228.63 | 0.021867 ETH | dynamic_drawdown_reduction |
| 08-20 23:30 | BUY_LONG | 2313.78 | 81.16U | profitable_same_direction_add |
| 08-21 17:15 | SELL_LONG | 2398.71 | 0.019506 ETH | dynamic_drawdown_reduction |
| 08-21 17:30 | SELL_LONG | 2389.47 | 0.015569 ETH | dynamic_drawdown_reduction |
| 08-21 17:30 | SELL_LONG | 2389.47 | 0.039218 ETH | dynamic_drawdown_reduction |
| 08-21 19:15 | SELL_LONG | 2386.34 | 0.018569 ETH | dynamic_drawdown_reduction |
| 08-21 19:30 | SELL_LONG | 2385.79 | 0.003478 ETH | dynamic_drawdown_reduction |
| 08-21 19:45 | SELL_LONG | 2374.09 | 0.062195 ETH | dynamic_drawdown_reduction |
| 08-21 20:00 | SELL_LONG | 2370.48 | 0.019286 ETH | dynamic_drawdown_reduction |
| 08-21 20:15 | SELL_LONG | 2379.01 | 0.011813 ETH | dynamic_drawdown_reduction |
| 08-21 20:30 | SELL_LONG | 2375.19 | 0.016686 ETH | dynamic_drawdown_reduction |
| 08-22 06:15 | BUY_LONG | 2541.62 | 164.09U | profitable_same_direction_add |
| 08-22 13:15 | SELL_LONG | 2445.19 | 0.064563 ETH | dynamic_drawdown_reduction |
| 08-22 13:15 | SELL_LONG | 2445.19 | 0.037992 ETH | dynamic_drawdown_reduction |
| 08-22 13:30 | SELL_LONG | 2438.41 | 0.029081 ETH | dynamic_drawdown_reduction |
| 08-22 13:45 | SELL_LONG | 2433.24 | 0.019929 ETH | dynamic_drawdown_reduction |
| 08-22 14:15 | SELL_LONG | 2428.09 | 0.015467 ETH | dynamic_drawdown_reduction |
| 08-22 14:15 | SELL_LONG | 2428.09 | 0.003440 ETH | dynamic_drawdown_reduction |
| 08-22 18:15 | SELL_LONG | 2400.93 | 0.056188 ETH | dynamic_drawdown_reduction |
| 08-23 13:00 | SELL_LONG | 2378.67 | 0.033372 ETH | dynamic_drawdown_reduction |
| 08-23 13:15 | SELL_LONG | 2366.49 | 0.043463 ETH | dynamic_drawdown_reduction |
| 08-24 05:15 | BUY_LONG | 2466.18 | 318.16U | profitable_same_direction_add |
| 08-26 05:15 | SELL_LONG | 2430.76 | 0.129011 ETH | opposite_market_trace |
| 08-26 05:15 | SELL_LONG | 2430.76 | 0.142624 ETH | opposite_market_trace |
| 08-26 05:15 | SELL_LONG | 2430.76 | 0.241457 ETH | opposite_market_trace |
| 08-27 16:15 | BUY_LONG | 2520.00 | 400.16U | initial_market_trace_long |
| 08-29 00:15 | SELL_LONG | 2428.67 | 0.158794 ETH | structure_stop |
| 08-30 07:15 | BUY_LONG | 2455.65 | 954.08U | initial_market_trace_long |
| 08-30 08:30 | BUY_LONG | 2462.64 | 986.72U | profitable_same_direction_add |
| 08-30 08:45 | SELL_LONG | 2460.83 | 0.006663 ETH | dynamic_drawdown_reduction |
| 08-30 09:00 | SELL_LONG | 2458.94 | 0.024414 ETH | dynamic_drawdown_reduction |
| 08-30 09:15 | SELL_LONG | 2456.39 | 0.033342 ETH | dynamic_drawdown_reduction |
| 08-30 09:30 | SELL_LONG | 2454.18 | 0.028311 ETH | dynamic_drawdown_reduction |
| 08-31 00:15 | BUY_LONG | 2510.70 | 527.31U | profitable_same_direction_add |
| 08-31 00:45 | BUY_LONG | 2529.15 | 424.75U | profitable_same_direction_add |
| 08-31 04:45 | SELL_LONG | 2488.46 | 0.064710 ETH | dynamic_drawdown_reduction |
| 08-31 05:15 | SELL_LONG | 2474.24 | 0.103233 ETH | dynamic_drawdown_reduction |
| 08-31 05:15 | SELL_LONG | 2474.24 | 0.173740 ETH | dynamic_drawdown_reduction |
| 08-31 06:15 | SELL_LONG | 2474.57 | 0.014738 ETH | dynamic_drawdown_reduction |
| 08-31 06:30 | SELL_LONG | 2467.40 | 0.021546 ETH | dynamic_drawdown_reduction |
| 08-31 06:30 | SELL_LONG | 2467.40 | 0.076967 ETH | dynamic_drawdown_reduction |
| 08-31 07:15 | SELL_LONG | 2464.72 | 0.038425 ETH | dynamic_drawdown_reduction |
| 08-31 07:15 | SELL_LONG | 2426.80 | 0.192552 ETH | structure_stop |
| 08-31 07:30 | SELL_LONG | 2426.74 | 0.242296 ETH | dynamic_drawdown_reduction |
| 08-31 07:30 | SELL_LONG | 2418.73 | 0.146227 ETH | structure_stop |
| 08-31 22:45 | BUY_LONG | 2465.32 | 206.20U | initial_market_trace_long |
| 08-31 23:00 | SELL_LONG | 2467.57 | 0.002002 ETH | dynamic_drawdown_reduction |
| 08-31 23:15 | SELL_LONG | 2459.49 | 0.010895 ETH | dynamic_drawdown_reduction |
| 09-01 01:30 | SELL_LONG | 2463.74 | 0.000589 ETH | dynamic_drawdown_reduction |
| 09-01 07:15 | SELL_LONG | 2464.41 | 0.002482 ETH | dynamic_drawdown_reduction |
| 09-01 09:30 | SELL_LONG | 2461.13 | 0.004004 ETH | dynamic_drawdown_reduction |
| 09-01 10:15 | SELL_LONG | 2457.94 | 0.003153 ETH | dynamic_drawdown_reduction |
| 09-01 16:30 | SELL_LONG | 2448.10 | 0.011033 ETH | dynamic_drawdown_reduction |
| 09-01 17:00 | SELL_LONG | 2448.18 | 0.000523 ETH | dynamic_drawdown_reduction |
| 09-01 17:15 | SELL_LONG | 2444.72 | 0.002358 ETH | dynamic_drawdown_reduction |
| 09-01 20:45 | SELL_LONG | 2446.22 | 0.000557 ETH | dynamic_drawdown_reduction |
| 09-01 20:45 | SELL_LONG | 2446.22 | 0.046042 ETH | opposite_market_trace |

## 限制

未计资金费率和交易所强平阶梯；15分钟K线不能恢复K线内部成交顺序；信号规则是在该历史区间已可见后冻结，尚不是样本外结果。
