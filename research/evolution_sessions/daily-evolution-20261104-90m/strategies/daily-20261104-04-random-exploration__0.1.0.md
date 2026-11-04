# 每日演化子代 04 · RANDOM_EXPLORATION

> 本策略由 EAMI Daily Evolution Loop 自动产生。精确定义保存在同目录 JSON；本文档不授予任何订单权限。

## 身份与状态

- 策略 ID：`daily-20261104-04-random-exploration`
- 版本：`0.1.0`
- 状态：RESEARCH_CANDIDATE
- 实现状态：GENERATED_DEFINITION_ONLY
- 内容 SHA-256：`e8cea8cf6609ab416e8d5e1776b2f875ea959dba14b9ce9d9db54a5feeb594e1`
- 自动晋级：禁止
- 订单权限：禁止

## 假说

从父系 eami-g2-flow-drawdown-guard 通过 RANDOM_EXPLORATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。

## 完整机器可读定义

```json
{
  "automatic_promotion": false,
  "execution_mode": "RESEARCH_ONLY",
  "hypothesis": "从父系 eami-g2-flow-drawdown-guard 通过 RANDOM_EXPLORATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。",
  "implementation_status": "GENERATED_DEFINITION_ONLY",
  "known_limitations": [
    "candidate has not completed the six-state arena",
    "candidate has no independent historical PAPER evidence",
    "generated novelty is not evidence of profitability"
  ],
  "order_permission": false,
  "rules": {
    "action_space": {
      "target_position": [
        -0.45,
        0.45
      ]
    },
    "generation_mode": "RANDOM_EXPLORATION",
    "genome": {
      "drawdown_exit": 0.08,
      "drawdown_reduce": 0.04,
      "novelty_axis": "multi_horizon_confirmation",
      "variant": "flow_drawdown_guard"
    },
    "inherited_parent_rules": [
      {
        "maximum_drawdown_gate": 0.08,
        "parent": "eami-g1-flow-persistence",
        "variant": "flow_drawdown_guard"
      }
    ],
    "mutation": {
      "novelty_axis": "multi_horizon_confirmation"
    },
    "parents": [
      "eami-g2-flow-drawdown-guard"
    ]
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "daily-20261104-04-random-exploration",
  "target_regimes": [
    "TREND",
    "SQUEEZE",
    "FALSE_BREAKOUT"
  ],
  "title": "每日演化子代 04 · RANDOM_EXPLORATION",
  "version": "0.1.0"
}
```

## 待验证

该子代尚未完成快速筛选、6状态标准考场和历史 PAPER 回放。成功与失败结果都必须追加到研究账本。
