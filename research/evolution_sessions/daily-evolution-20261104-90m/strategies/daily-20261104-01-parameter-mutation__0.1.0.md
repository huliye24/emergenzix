# 每日演化子代 01 · PARAMETER_MUTATION

> 本策略由 EAMI Daily Evolution Loop 自动产生。精确定义保存在同目录 JSON；本文档不授予任何订单权限。

## 身份与状态

- 策略 ID：`daily-20261104-01-parameter-mutation`
- 版本：`0.1.0`
- 状态：RESEARCH_CANDIDATE
- 实现状态：GENERATED_DEFINITION_ONLY
- 内容 SHA-256：`a77f3a009e268bd4389b676e586d8411f7d682c4a73fbb3808f48726ebba69a8`
- 自动晋级：禁止
- 订单权限：禁止

## 假说

从父系 eami-g1-regime-router 通过 PARAMETER_MUTATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。

## 完整机器可读定义

```json
{
  "automatic_promotion": false,
  "execution_mode": "RESEARCH_ONLY",
  "hypothesis": "从父系 eami-g1-regime-router 通过 PARAMETER_MUTATION 产生的可验证候选；只有分层实验能够判断该变化是否有效。",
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
        -0.5,
        0.5
      ]
    },
    "generation_mode": "PARAMETER_MUTATION",
    "genome": {
      "evolution_scale": 0.946891,
      "variant": "regime_router"
    },
    "inherited_parent_rules": [
      {
        "parent": "eami-market-fluid-adaptive-g1",
        "variant": "regime_router"
      }
    ],
    "mutation": {
      "evolution_scale": 0.946891
    },
    "parents": [
      "eami-g1-regime-router"
    ]
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "daily-20261104-01-parameter-mutation",
  "target_regimes": [
    "TREND",
    "RANGE"
  ],
  "title": "每日演化子代 01 · PARAMETER_MUTATION",
  "version": "0.1.0"
}
```

## 待验证

该子代尚未完成快速筛选、6状态标准考场和历史 PAPER 回放。成功与失败结果都必须追加到研究账本。
