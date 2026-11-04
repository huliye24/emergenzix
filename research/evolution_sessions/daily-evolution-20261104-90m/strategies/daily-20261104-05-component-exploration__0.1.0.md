# 每日演化子代 05 · COMPONENT_EXPLORATION

> 本策略由 EAMI Daily Evolution Loop 自动产生。精确定义保存在同目录 JSON；本文档不授予任何订单权限。

## 身份与状态

- 策略 ID：`daily-20261104-05-component-exploration`
- 版本：`0.1.0`
- 状态：RESEARCH_CANDIDATE
- 实现状态：GENERATED_DEFINITION_ONLY
- 内容 SHA-256：`dcb053edb2493f9452bf115c7d06f1a13361798fec5a6c669c7f3f961da49862`
- 自动晋级：禁止
- 订单权限：禁止

## 假说

从父系 nemt-v4c 通过 COMPONENT_EXPLORATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。

## 完整机器可读定义

```json
{
  "automatic_promotion": false,
  "execution_mode": "RESEARCH_ONLY",
  "hypothesis": "从父系 nemt-v4c 通过 COMPONENT_EXPLORATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。",
  "implementation_status": "GENERATED_DEFINITION_ONLY",
  "known_limitations": [
    "candidate has not completed the six-state arena",
    "candidate has no independent historical PAPER evidence",
    "generated novelty is not evidence of profitability"
  ],
  "order_permission": false,
  "rules": {
    "action_space": {
      "direction": [
        -1,
        1
      ],
      "trailing_stop_atr": [
        0.5,
        5
      ]
    },
    "generation_mode": "COMPONENT_EXPLORATION",
    "genome": {
      "add": "disabled",
      "component_slot_experiment": "market_state",
      "variant": "v4c"
    },
    "inherited_parent_rules": [
      {
        "direction": "NEMT momentum v2",
        "execution_variant": "v4_c_trailing_only",
        "position": "v3 stop-risk sizing"
      }
    ],
    "mutation": {
      "component_slot_experiment": "market_state"
    },
    "parents": [
      "nemt-v4c"
    ]
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "daily-20261104-05-component-exploration",
  "target_regimes": [
    "TREND",
    "DISORDER"
  ],
  "title": "每日演化子代 05 · COMPONENT_EXPLORATION",
  "version": "0.1.0"
}
```

## 待验证

该子代尚未完成快速筛选、6状态标准考场和历史 PAPER 回放。成功与失败结果都必须追加到研究账本。
