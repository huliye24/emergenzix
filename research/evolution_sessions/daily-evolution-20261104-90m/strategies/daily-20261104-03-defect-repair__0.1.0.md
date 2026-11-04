# 每日演化子代 03 · DEFECT_REPAIR

> 本策略由 EAMI Daily Evolution Loop 自动产生。精确定义保存在同目录 JSON；本文档不授予任何订单权限。

## 身份与状态

- 策略 ID：`daily-20261104-03-defect-repair`
- 版本：`0.1.0`
- 状态：RESEARCH_CANDIDATE
- 实现状态：GENERATED_DEFINITION_ONLY
- 内容 SHA-256：`b5f5cc59fe4d7606f2610375775432d59e6f84fe7a58c6033b9df36f18a97a00`
- 自动晋级：禁止
- 订单权限：禁止

## 假说

从父系 eami-market-fluid-adaptive-g1 通过 DEFECT_REPAIR 产生的可验证候选；只有分层实验能够判断该变化是否有效。

## 完整机器可读定义

```json
{
  "automatic_promotion": false,
  "execution_mode": "RESEARCH_ONLY",
  "hypothesis": "从父系 eami-market-fluid-adaptive-g1 通过 DEFECT_REPAIR 产生的可验证候选；只有分层实验能够判断该变化是否有效。",
  "implementation_status": "GENERATED_DEFINITION_ONLY",
  "known_limitations": [
    "candidate has not completed the six-state arena",
    "candidate has no independent historical PAPER evidence",
    "generated novelty is not evidence of profitability"
  ],
  "order_permission": false,
  "rules": {
    "action_space": {
      "confirmation_bars": [
        1,
        6
      ],
      "probe_fraction": [
        0.0,
        0.25
      ],
      "target_position": [
        -0.5,
        0.5
      ],
      "trailing_stop_atr": [
        0.5,
        5.0
      ]
    },
    "generation_mode": "DEFECT_REPAIR",
    "genome": {
      "acceleration_weight": 0.2,
      "confirmed_fraction": 0.25,
      "flat_threshold": 0.25,
      "inertia_weight": 0.18,
      "irreversibility_weight": 0.14,
      "maximum_fraction": 0.5,
      "probe_fraction": 0.1,
      "repair_gate": "regime_conflict",
      "trailing_stop_atr": 2.0,
      "velocity_weight": 0.28,
      "volume_force_weight": 0.2
    },
    "inherited_parent_rules": [
      {
        "execution": "completed 4h candle decision, next candle open fill",
        "feature_weights": {
          "acceleration": 0.2,
          "inertia": 0.18,
          "irreversibility": 0.14,
          "velocity": 0.28,
          "volume_force": 0.2
        },
        "protective_exit": "2 ATR non-widening trailing stop",
        "risk_invariants": [
          "absolute target exposure cannot exceed 50% of equity",
          "missing or future data cannot be substituted",
          "protective stop cannot widen",
          "model output cannot bypass the risk layer"
        ],
        "target_position_thresholds": {
          "confirmed_fraction": 0.25,
          "flat_below_score": 0.25,
          "high_volatility_cap": 0.1,
          "maximum_fraction": 0.5,
          "minimum_confirmation_bars": 2,
          "probe_fraction": 0.1
        }
      }
    ],
    "mutation": {
      "repair_gate": "regime_conflict"
    },
    "parents": [
      "eami-market-fluid-adaptive-g1"
    ]
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "daily-20261104-03-defect-repair",
  "target_regimes": [
    "TREND",
    "RANGE",
    "VOLATILITY_EXPANSION",
    "CRASH",
    "SQUEEZE",
    "DISORDER"
  ],
  "title": "每日演化子代 03 · DEFECT_REPAIR",
  "version": "0.1.0"
}
```

## 待验证

该子代尚未完成快速筛选、6状态标准考场和历史 PAPER 回放。成功与失败结果都必须追加到研究账本。
