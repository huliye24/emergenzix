# ETHUSDT 市场痕迹10%结构风险减仓对比

**PAPER_RESEARCH；不是实盘收益或下单许可。**

信号使用完成的15分钟K线并顺延15分钟成交；每个新仓结构止损风险上限为当时权益10%。

| 方案 | 期末权益 | 净收益 | 最大不利回撤 | 最大名义仓位 | 10倍所需保证金 | 10倍最低可用保证金 | 加仓次数 | 成本 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| a5_b10_c15_staged | 2294.03U | +129.40% | 13.40% | 7041.43U | 704.14U | 344.45U | 10 | 50.56U |
| hold_until_3pct_trend_reversal | 3066.93U | +206.69% | 17.74% | 10029.27U | 1002.93U | 297.98U | 2 | 25.74U |

## A减5%/B减10%/C减15%递增方案成交记录

| 时间 | 动作 | 价格 | 名义/数量 | 原因 |
| --- | --- | ---: | ---: | --- |
| 08-12 12:30 | BUY_LONG | 1889.71 | 4231.57U | initial_market_trace_long |
| 08-12 12:45 | SELL_LONG | 1888.58 | 0.111963 ETH | A_reduce_5% |
| 08-12 14:15 | SELL_LONG | 1887.65 | 0.106365 ETH | A_reduce_5% |
| 08-12 20:45 | SELL_LONG | 1909.46 | 0.101047 ETH | A_reduce_5% |
| 08-12 21:15 | SELL_LONG | 1908.61 | 0.095995 ETH | A_reduce_5% |
| 08-17 04:45 | SELL_LONG | 1883.84 | 0.091195 ETH | A_reduce_5% |
| 08-17 15:00 | BUY_LONG | 1907.06 | 3336.23U | profitable_same_direction_add |
| 08-17 15:15 | SELL_LONG | 1905.26 | 0.174941 ETH | B_reduce_10% |
| 08-17 15:15 | SELL_LONG | 1905.26 | 0.086635 ETH | A_reduce_5% |
| 08-18 00:15 | SELL_LONG | 1909.11 | 0.157447 ETH | B_reduce_10% |
| 08-18 00:15 | SELL_LONG | 1909.11 | 0.082303 ETH | A_reduce_5% |
| 08-18 03:00 | SELL_LONG | 1910.00 | 0.141702 ETH | B_reduce_10% |
| 08-18 03:00 | SELL_LONG | 1910.00 | 0.078188 ETH | A_reduce_5% |
| 08-18 04:00 | SELL_LONG | 1907.24 | 0.127532 ETH | B_reduce_10% |
| 08-18 04:00 | SELL_LONG | 1907.24 | 0.074279 ETH | A_reduce_5% |
| 08-18 05:00 | SELL_LONG | 1906.73 | 0.114779 ETH | B_reduce_10% |
| 08-18 05:00 | SELL_LONG | 1906.73 | 0.070565 ETH | A_reduce_5% |
| 08-18 06:15 | SELL_LONG | 1905.22 | 0.103301 ETH | B_reduce_10% |
| 08-18 06:15 | SELL_LONG | 1905.22 | 0.067037 ETH | A_reduce_5% |
| 08-18 09:45 | SELL_LONG | 1905.15 | 0.092971 ETH | B_reduce_10% |
| 08-18 09:45 | SELL_LONG | 1905.15 | 0.063685 ETH | A_reduce_5% |
| 08-18 22:30 | BUY_LONG | 1918.23 | 1062.33U | profitable_same_direction_add |
| 08-18 22:45 | SELL_LONG | 1912.36 | 0.083071 ETH | C_reduce_15% |
| 08-18 22:45 | SELL_LONG | 1912.36 | 0.083674 ETH | B_reduce_10% |
| 08-18 22:45 | SELL_LONG | 1912.36 | 0.060501 ETH | A_reduce_5% |
| 08-19 00:15 | SELL_LONG | 1914.95 | 0.070611 ETH | C_reduce_15% |
| 08-19 00:15 | SELL_LONG | 1914.95 | 0.075306 ETH | B_reduce_10% |
| 08-19 00:15 | SELL_LONG | 1914.95 | 0.057476 ETH | A_reduce_5% |
| 08-19 01:15 | SELL_LONG | 1915.71 | 0.060019 ETH | C_reduce_15% |
| 08-19 01:15 | SELL_LONG | 1915.71 | 0.067776 ETH | B_reduce_10% |
| 08-19 01:15 | SELL_LONG | 1915.71 | 0.054602 ETH | A_reduce_5% |
| 08-19 01:45 | SELL_LONG | 1914.15 | 0.051016 ETH | C_reduce_15% |
| 08-19 01:45 | SELL_LONG | 1914.15 | 0.060998 ETH | B_reduce_10% |
| 08-19 01:45 | SELL_LONG | 1914.15 | 0.051872 ETH | A_reduce_5% |
| 08-19 05:45 | SELL_LONG | 1911.81 | 0.043364 ETH | C_reduce_15% |
| 08-19 05:45 | SELL_LONG | 1911.81 | 0.054898 ETH | B_reduce_10% |
| 08-19 05:45 | SELL_LONG | 1911.81 | 0.049278 ETH | A_reduce_5% |
| 08-19 10:45 | SELL_LONG | 1909.07 | 0.036859 ETH | C_reduce_15% |
| 08-19 10:45 | SELL_LONG | 1909.07 | 0.049409 ETH | B_reduce_10% |
| 08-19 10:45 | SELL_LONG | 1909.07 | 0.046814 ETH | A_reduce_5% |
| 08-19 14:15 | SELL_LONG | 1907.07 | 0.031330 ETH | C_reduce_15% |
| 08-19 14:15 | SELL_LONG | 1907.07 | 0.044468 ETH | B_reduce_10% |
| 08-19 14:15 | SELL_LONG | 1907.07 | 0.044473 ETH | A_reduce_5% |
| 08-19 16:45 | BUY_LONG | 1924.35 | 1452.44U | profitable_same_direction_add |
| 08-19 17:00 | SELL_LONG | 1921.52 | 0.150953 ETH | D_reduce_20% |
| 08-19 17:00 | SELL_LONG | 1921.52 | 0.026631 ETH | C_reduce_15% |
| 08-19 17:00 | SELL_LONG | 1921.52 | 0.040021 ETH | B_reduce_10% |
| 08-19 17:00 | SELL_LONG | 1921.52 | 0.042250 ETH | A_reduce_5% |
| 08-19 17:45 | SELL_LONG | 1918.49 | 0.120763 ETH | D_reduce_20% |
| 08-19 17:45 | SELL_LONG | 1918.49 | 0.022636 ETH | C_reduce_15% |
| 08-19 17:45 | SELL_LONG | 1918.49 | 0.036019 ETH | B_reduce_10% |
| 08-19 17:45 | SELL_LONG | 1918.49 | 0.040137 ETH | A_reduce_5% |
| 08-19 21:00 | BUY_LONG | 1937.21 | 2189.71U | profitable_same_direction_add |
| 08-19 21:15 | SELL_LONG | 1935.82 | 0.282585 ETH | E_reduce_25% |
| 08-19 21:15 | SELL_LONG | 1935.82 | 0.096610 ETH | D_reduce_20% |
| 08-19 21:15 | SELL_LONG | 1935.82 | 0.019241 ETH | C_reduce_15% |
| 08-19 21:15 | SELL_LONG | 1935.82 | 0.032417 ETH | B_reduce_10% |
| 08-19 21:15 | SELL_LONG | 1935.82 | 0.038130 ETH | A_reduce_5% |
| 08-19 23:15 | BUY_LONG | 2011.73 | 2040.36U | profitable_same_direction_add |
| 08-20 00:15 | SELL_LONG | 2089.66 | 0.304269 ETH | F_reduce_30% |
| 08-20 00:15 | SELL_LONG | 2089.66 | 0.211939 ETH | E_reduce_25% |
| 08-20 00:15 | SELL_LONG | 2089.66 | 0.077288 ETH | D_reduce_20% |
| 08-20 00:15 | SELL_LONG | 2089.66 | 0.016355 ETH | C_reduce_15% |
| 08-20 00:15 | SELL_LONG | 2089.66 | 0.029175 ETH | B_reduce_10% |
| 08-20 00:15 | SELL_LONG | 2089.66 | 0.036224 ETH | A_reduce_5% |
| 08-20 06:15 | SELL_LONG | 2267.97 | 0.212988 ETH | F_reduce_30% |
| 08-20 06:15 | SELL_LONG | 2267.97 | 0.158954 ETH | E_reduce_25% |
| 08-20 06:15 | SELL_LONG | 2267.97 | 0.061831 ETH | D_reduce_20% |
| 08-20 06:15 | SELL_LONG | 2267.97 | 0.013901 ETH | C_reduce_15% |
| 08-20 06:15 | SELL_LONG | 2267.97 | 0.026258 ETH | B_reduce_10% |
| 08-20 06:15 | SELL_LONG | 2267.97 | 0.034413 ETH | A_reduce_5% |
| 08-22 16:15 | SELL_LONG | 2439.82 | 0.496973 ETH | confirmed_4h_three_percent_trend_reversal |
| 08-22 16:15 | SELL_LONG | 2439.82 | 0.476862 ETH | confirmed_4h_three_percent_trend_reversal |
| 08-22 16:15 | SELL_LONG | 2439.82 | 0.247322 ETH | confirmed_4h_three_percent_trend_reversal |
| 08-22 16:15 | SELL_LONG | 2439.82 | 0.078775 ETH | confirmed_4h_three_percent_trend_reversal |
| 08-22 16:15 | SELL_LONG | 2439.82 | 0.236320 ETH | confirmed_4h_three_percent_trend_reversal |
| 08-22 16:15 | SELL_LONG | 2439.82 | 0.653842 ETH | confirmed_4h_three_percent_trend_reversal |
| 08-24 05:15 | BUY_LONG | 2466.18 | 501.80U | initial_market_trace_long |
| 08-24 05:45 | SELL_LONG | 2461.38 | 0.010174 ETH | A_reduce_5% |
| 08-24 06:15 | SELL_LONG | 2463.57 | 0.009665 ETH | A_reduce_5% |
| 08-24 07:00 | SELL_LONG | 2455.04 | 0.009182 ETH | A_reduce_5% |
| 08-24 08:30 | SELL_LONG | 2451.29 | 0.008723 ETH | A_reduce_5% |
| 08-24 09:30 | SELL_LONG | 2444.61 | 0.008287 ETH | A_reduce_5% |
| 08-24 11:15 | SELL_LONG | 2436.38 | 0.007872 ETH | A_reduce_5% |
| 08-24 12:00 | SELL_LONG | 2430.65 | 0.007479 ETH | A_reduce_5% |
| 08-27 16:15 | BUY_LONG | 2520.00 | 596.64U | profitable_same_direction_add |
| 08-27 18:30 | SELL_LONG | 2510.91 | 0.023676 ETH | B_reduce_10% |
| 08-27 18:30 | SELL_LONG | 2510.91 | 0.007105 ETH | A_reduce_5% |
| 08-27 23:00 | SELL_LONG | 2517.44 | 0.021308 ETH | B_reduce_10% |
| 08-27 23:00 | SELL_LONG | 2517.44 | 0.006749 ETH | A_reduce_5% |
| 08-28 02:15 | SELL_LONG | 2500.12 | 0.019178 ETH | B_reduce_10% |
| 08-28 02:15 | SELL_LONG | 2500.12 | 0.006412 ETH | A_reduce_5% |
| 08-28 04:00 | SELL_LONG | 2498.22 | 0.017260 ETH | B_reduce_10% |
| 08-28 04:00 | SELL_LONG | 2498.22 | 0.006091 ETH | A_reduce_5% |
| 08-28 05:45 | SELL_LONG | 2499.63 | 0.015534 ETH | B_reduce_10% |
| 08-28 05:45 | SELL_LONG | 2499.63 | 0.005787 ETH | A_reduce_5% |
| 08-28 11:15 | SELL_LONG | 2490.54 | 0.013980 ETH | B_reduce_10% |
| 08-28 11:15 | SELL_LONG | 2490.54 | 0.005497 ETH | A_reduce_5% |
| 08-28 12:45 | SELL_LONG | 2486.91 | 0.012582 ETH | B_reduce_10% |
| 08-28 12:45 | SELL_LONG | 2486.91 | 0.005223 ETH | A_reduce_5% |
| 08-28 22:00 | BUY_LONG | 2509.17 | 209.91U | profitable_same_direction_add |
| 08-28 22:00 | SELL_LONG | 2470.79 | 0.083657 ETH | structure_stop |
| 08-28 22:15 | SELL_LONG | 2477.91 | 0.011324 ETH | B_reduce_10% |
| 08-28 22:15 | SELL_LONG | 2477.91 | 0.004961 ETH | A_reduce_5% |
| 08-28 23:45 | SELL_LONG | 2489.14 | 0.010192 ETH | B_reduce_10% |
| 08-28 23:45 | SELL_LONG | 2489.14 | 0.004713 ETH | A_reduce_5% |
| 08-29 00:15 | SELL_LONG | 2428.67 | 0.091726 ETH | structure_stop |
| 08-29 04:15 | SELL_LONG | 2435.93 | 0.089554 ETH | confirmed_4h_three_percent_trend_reversal |
| 08-30 07:15 | BUY_LONG | 2455.65 | 165.88U | initial_market_trace_long |
| 08-30 07:30 | SELL_LONG | 2455.25 | 0.003378 ETH | A_reduce_5% |
| 08-30 08:30 | BUY_LONG | 2462.64 | 30.90U | profitable_same_direction_add |
| 08-30 08:45 | SELL_LONG | 2460.83 | 0.001255 ETH | B_reduce_10% |
| 08-30 08:45 | SELL_LONG | 2460.83 | 0.003209 ETH | A_reduce_5% |
| 08-30 12:45 | SELL_LONG | 2453.39 | 0.001129 ETH | B_reduce_10% |
| 08-30 12:45 | SELL_LONG | 2453.39 | 0.003048 ETH | A_reduce_5% |
| 08-31 00:15 | BUY_LONG | 2510.70 | 229.83U | profitable_same_direction_add |
| 08-31 00:45 | BUY_LONG | 2529.15 | 134.02U | profitable_same_direction_add |
| 08-31 01:00 | SELL_LONG | 2529.27 | 0.010598 ETH | D_reduce_20% |
| 08-31 01:00 | SELL_LONG | 2529.27 | 0.013731 ETH | C_reduce_15% |
| 08-31 01:00 | SELL_LONG | 2529.27 | 0.001016 ETH | B_reduce_10% |
| 08-31 01:00 | SELL_LONG | 2529.27 | 0.002896 ETH | A_reduce_5% |
| 08-31 07:15 | SELL_LONG | 2426.80 | 0.009147 ETH | structure_stop |
| 08-31 07:15 | SELL_LONG | 2440.85 | 0.033244 ETH | structure_stop |
| 08-31 07:15 | SELL_LONG | 2440.85 | 0.044565 ETH | structure_stop |
| 08-31 07:30 | SELL_LONG | 2418.73 | 0.033244 ETH | structure_stop |
| 08-31 07:30 | SELL_LONG | 2418.73 | 0.009147 ETH | structure_stop |
| 08-31 07:30 | SELL_LONG | 2418.73 | 0.012630 ETH | structure_stop |
| 08-31 07:45 | SELL_LONG | 2412.08 | 0.042391 ETH | structure_stop |

## 限制

未计资金费率和交易所强平阶梯；15分钟K线不能恢复K线内部成交顺序；信号规则是在该历史区间已可见后冻结，尚不是样本外结果。
