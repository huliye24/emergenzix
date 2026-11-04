# EAMI 基础策略目录 v1

## 状态

本目录固定保存 30 个不同研究假说，源文件为
[`eami_base_strategies_v1.json`](../research/strategy_catalog/eami_base_strategies_v1.json)。
它们是后续实现、回放、变异和竞争的基础资产，不是盈利证明。

- `PARTIAL_REFERENCE_EXISTS`：仓库已有部分可复用实现，但仍需逐项接入统一训练与评估契约。
- `DEFINITION_ONLY`：只有可追踪的研究定义，尚无可执行策略。
- 目录登记不会创建种群成员、运行回测、晋级策略或授予下单权限。

## 组成

| 类别 | 数量 | 代表性假说 |
| --- | ---: | --- |
| 趋势 | 5 | 海龟、双均线、三重 EMA、ADX、时间序列动量 |
| 突破 | 4 | Donchian、布林压缩、ATR 扩张、成交量确认 |
| 均值回归 | 5 | 布林带、RSI、收益 Z 分数、VWAP、随机指标 |
| 订单流 | 5 | OFI、深度失衡、CVD、吸收、流动性真空 |
| 合约结构 | 5 | 资金费率、持仓量、基差、强平、空头挤压 |
| 仓位与风险 | 2 | 正金字塔、波动率目标 |
| 状态与组合 | 2 | 多周期路由、异质策略集成 |
| 跨资产 | 2 | 横截面动量、统计配对 |
| **合计** | **30** | |

每项定义都包含不可变 ID、版本、假说、入场/退出/仓位规则、数据需求、适用状态和主要风险，并强制：

- `execution_mode = PAPER_ONLY`
- `automatic_promotion = false`
- `order_permission = false`

## 登记

```bash
python -m emergenzix_api.research_memory_cli \
  --root /path/to/research-memory \
  register-catalog \
  --file research/strategy_catalog/eami_base_strategies_v1.json
```

登记是幂等的；同一策略 ID 与版本若内容不同会被拒绝。v1 批量入口只接受恰好 30 项，拒绝重复 ID、不安全权限或未知实现状态。

## 后续边界

下一阶段应逐个策略家族添加统一的信号适配器和回放测试。只有通过实现验证的策略才可以生成种群根成员；参数变体应作为后代基因保存，不能伪装成新的基础思想。

首轮固定月度覆盖实验见
[`EAMI_BASE_STRATEGY_SIMULATION_202610.md`](EAMI_BASE_STRATEGY_SIMULATION_202610.md)。
