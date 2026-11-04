# 每日演化子代 06 · PARAMETER_MUTATION

> 本策略由 EAMI Daily Evolution Loop 自动产生。精确定义保存在同目录 JSON；本文档不授予任何订单权限。

## 身份与状态

- 策略 ID：`daily-20261104-06-parameter-mutation`
- 版本：`0.1.0`
- 状态：RESEARCH_CANDIDATE
- 实现状态：GENERATED_DEFINITION_ONLY
- 内容 SHA-256：`cb084aebcda3361fac2cf3ae98301f322b960544c1909231d2188163984f31c7`
- 自动晋级：禁止
- 订单权限：禁止

## 假说

从父系 eami-pyramiding 通过 PARAMETER_MUTATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。

## 完整机器可读定义

```json
{
  "automatic_promotion": false,
  "execution_mode": "RESEARCH_ONLY",
  "hypothesis": "从父系 eami-pyramiding 通过 PARAMETER_MUTATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。",
  "implementation_status": "GENERATED_DEFINITION_ONLY",
  "known_limitations": [
    "candidate has not completed the six-state arena",
    "candidate has no independent historical PAPER evidence",
    "generated novelty is not evidence of profitability"
  ],
  "order_permission": false,
  "rules": {
    "action_space": {
      "add_reduce_fraction": [
        -1.0,
        1.0
      ],
      "exit_probability": [
        0.0,
        1.0
      ],
      "probe_fraction": [
        0.0,
        0.25
      ],
      "stop_distance_atr": [
        0.5,
        5.0
      ],
      "target_position": [
        -1.0,
        1.0
      ],
      "trailing_stop_atr": [
        0.5,
        5.0
      ]
    },
    "generation_mode": "PARAMETER_MUTATION",
    "genome": {
      "add_fractions": [
        0.5,
        0.25
      ],
      "add_thresholds_r": [
        1.0,
        2.0
      ],
      "atr_trailing_multiple": 2.0,
      "evolution_scale": 1.146402,
      "maximum_notional_to_equity": 3.0,
      "probe_fraction": 0.1
    },
    "inherited_parent_rules": [
      {
        "add_only_to_winner": true,
        "baseline_add_fractions_of_initial": [
          0.5,
          0.25
        ],
        "baseline_add_thresholds_r": [
          1.0,
          2.0
        ],
        "confirmation": "价格朝有利方向运动且市场流、状态质量与方向继续一致。",
        "entry": "方向由独立的市场状态/策略模型决定，本方法不自行产生入场方向。",
        "position_shape": "后一次加仓小于前一次，形成正金字塔。",
        "probe_position": "先以风险预算内的小仓位试仓；试仓比例需要由实验学习，不能因模型输出直接绕过风险层。",
        "protective_exit_candidates": [
          "ATR",
          "BOLLINGER",
          "SWING_HIGH_LOW",
          "SUPPORT_RESISTANCE",
          "TRAILING_STOP"
        ],
        "risk_invariants": [
          "亏损方向不得加仓",
          "每次加仓必须重新计算总持仓止损风险",
          "保护性止损不得向扩大风险的方向移动",
          "回撤、证据恶化或风险检查失败时停止加仓",
          "模型只输出目标仓位和保护参数，风险层拥有否决权"
        ]
      }
    ],
    "mutation": {
      "evolution_scale": 1.146402
    },
    "parents": [
      "eami-pyramiding"
    ]
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "daily-20261104-06-parameter-mutation",
  "target_regimes": [
    "TREND",
    "RANGE",
    "VOLATILITY_EXPANSION",
    "LIQUIDITY_IMBALANCE"
  ],
  "title": "每日演化子代 06 · PARAMETER_MUTATION",
  "version": "0.1.0"
}
```

## 待验证

该子代尚未完成快速筛选、6状态标准考场和历史 PAPER 回放。成功与失败结果都必须追加到研究账本。
