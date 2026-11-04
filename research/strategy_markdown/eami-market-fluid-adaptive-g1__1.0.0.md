# EAMI 市场流体自适应策略第一代

> 本文件由策略事实源确定性生成。原始 JSON 是机器事实，Markdown 是可阅读、可索引、可同步的长期说明书。禁止从本文直接取得下单权限。

## 身份与安全边界

- 策略 ID：`eami-market-fluid-adaptive-g1`
- 版本：`1.0.0`
- 生命周期状态：COMPOSABLE_MANIFEST, RESEARCH_CANDIDATE
- 实现状态：EXECUTABLE_SYNTHETIC_BASELINE, UNSPECIFIED
- 自动晋级：禁止
- 订单权限：禁止
- 默认执行边界：研究/PAPER；未知状态必须失败关闭

## 核心假说

- 价格流速、加速度、成交量压力、方向惯性和不可逆程度的因果组合，可以在不同市场状态下形成有证据的方向与目标仓位，并通过先试仓、确认后加仓和保护性退出控制错误成本。
- 该记录描述策略的可组合组件清单，不单独证明策略有效。

## 适用市场状态

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 数据与特征输入

- OHLCV

## 认知与响应基因

- 认知类型：`PROBE_THEN_CONFIRM`
- 分类状态：`PROVISIONAL_INFERENCE`
- 需要理解的市场证据：OHLCV
- 是否允许提前试仓：是
- 价格确认：状态模型可以触发小仓试探；扩大仓位必须等待价格路径确认。
- 加仓触发：内部状态与价格路径方向一致后分级加仓。
- 状态与价格冲突：状态与价格冲突时不得扩大仓位，应保留试仓、减仓或退出。
- 退出触发：内部状态失效、路径反转或保护性价格止损任一触发。

## 规则、参数与计算

### 来源定义 1

```json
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
```

### 来源定义 2

```json
{
  "components": {
    "entry_exit": {
      "component_id": "entry-eami-fluid-score-g1",
      "version": "1.0.0"
    },
    "execution": {
      "component_id": "execution-completed-bar-next-open",
      "version": "1.0.0"
    },
    "market_state": {
      "component_id": "state-eami-market-fluid-g1",
      "version": "1.0.0"
    },
    "position_sizing": {
      "component_id": "sizing-eami-fluid-target-steps-g1",
      "version": "1.0.0"
    },
    "protective_exit": {
      "component_id": "protect-eami-fluid-atr-trailing-g1",
      "version": "1.0.0"
    },
    "pyramiding": {
      "component_id": "pyramid-disabled",
      "version": "1.0.0"
    }
  }
}
```

## 风险、缺陷与失效方式

- volume direction is inferred from candle body rather than aggressor trades
- weights and thresholds are frozen human-seeded G1 values, not learned parameters
- perpetual funding and liquidation mechanics are not simulated
- synthetic evidence cannot establish real-market profitability

## 父系与代际关系

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 证据与验证状态

- 本文件不代表盈利能力已得到证明。
- 回测、仿真、失败记录、PAPER 结果和样本外评价应保存在实验账本，而不是覆盖本策略版本。
- 参数、输入、动作空间或执行语义发生实质变化时必须建立新版本。

## 来源与内容指纹

- `research/strategies/eami_market_fluid_adaptive_g1_v1.json` · STANDALONE_DEFINITION · SHA-256 `1578cf724d8d341dda83c06a08ada12f77cc3508d43397202f1fdd294cef0208`
- `research/strategy_catalog/eami_composable_strategy_genome_institutional_v1_1.json` · COMPOSITION · SHA-256 `80c316fa4cdb64d09bf26c91d39eb1623219cf162917d3888ced44c86cc659c1`

## 完整机器可读定义

### 定义 1：STANDALONE_DEFINITION

```json
{
  "automatic_promotion": false,
  "available_inputs": [
    "OHLCV"
  ],
  "hypothesis": "价格流速、加速度、成交量压力、方向惯性和不可逆程度的因果组合，可以在不同市场状态下形成有证据的方向与目标仓位，并通过先试仓、确认后加仓和保护性退出控制错误成本。",
  "implementation_status": "EXECUTABLE_SYNTHETIC_BASELINE",
  "known_limitations": [
    "volume direction is inferred from candle body rather than aggressor trades",
    "weights and thresholds are frozen human-seeded G1 values, not learned parameters",
    "perpetual funding and liquidation mechanics are not simulated",
    "synthetic evidence cannot establish real-market profitability"
  ],
  "order_permission": false,
  "rules": {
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
  },
  "scope": {
    "directions": [
      "LONG",
      "FLAT",
      "SHORT"
    ],
    "execution_mode": "PAPER_ONLY",
    "market": "BTCUSDT",
    "timeframe": "4h"
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "eami-market-fluid-adaptive-g1",
  "title": "EAMI 市场流体自适应策略第一代",
  "unavailable_inputs": [
    "ORDER_BOOK",
    "OPEN_INTEREST",
    "FUNDING",
    "LIQUIDATIONS"
  ],
  "version": "1.0.0"
}
```

### 定义 2：COMPOSITION

```json
{
  "automatic_promotion": false,
  "compatibility_status": "VERIFIED_CURRENT_BEHAVIOR",
  "composition_id": "composition-eami-market-fluid-adaptive-g1",
  "evidence_ref": "eami_market_fluid_g1_synthetic_v1_1000_summary.json",
  "hypothesis": "该记录描述策略的可组合组件清单，不单独证明策略有效。",
  "order_permission": false,
  "original_composition": {
    "automatic_promotion": false,
    "compatibility_status": "VERIFIED_CURRENT_BEHAVIOR",
    "components": {
      "entry_exit": {
        "component_id": "entry-eami-fluid-score-g1",
        "version": "1.0.0"
      },
      "execution": {
        "component_id": "execution-completed-bar-next-open",
        "version": "1.0.0"
      },
      "market_state": {
        "component_id": "state-eami-market-fluid-g1",
        "version": "1.0.0"
      },
      "position_sizing": {
        "component_id": "sizing-eami-fluid-target-steps-g1",
        "version": "1.0.0"
      },
      "protective_exit": {
        "component_id": "protect-eami-fluid-atr-trailing-g1",
        "version": "1.0.0"
      },
      "pyramiding": {
        "component_id": "pyramid-disabled",
        "version": "1.0.0"
      }
    },
    "composition_id": "composition-eami-market-fluid-adaptive-g1",
    "evidence_ref": "eami_market_fluid_g1_synthetic_v1_1000_summary.json",
    "order_permission": false,
    "source_strategy_id": "eami-market-fluid-adaptive-g1",
    "source_strategy_version": "1.0.0",
    "title": "EAMI 市场流体自适应策略 G1",
    "version": "1.0.0"
  },
  "rules": {
    "components": {
      "entry_exit": {
        "component_id": "entry-eami-fluid-score-g1",
        "version": "1.0.0"
      },
      "execution": {
        "component_id": "execution-completed-bar-next-open",
        "version": "1.0.0"
      },
      "market_state": {
        "component_id": "state-eami-market-fluid-g1",
        "version": "1.0.0"
      },
      "position_sizing": {
        "component_id": "sizing-eami-fluid-target-steps-g1",
        "version": "1.0.0"
      },
      "protective_exit": {
        "component_id": "protect-eami-fluid-atr-trailing-g1",
        "version": "1.0.0"
      },
      "pyramiding": {
        "component_id": "pyramid-disabled",
        "version": "1.0.0"
      }
    }
  },
  "status": "COMPOSABLE_MANIFEST",
  "strategy_id": "eami-market-fluid-adaptive-g1",
  "title": "EAMI 市场流体自适应策略 G1",
  "version": "1.0.0"
}
```

## 持续扩展槽位

后续版本应按实际证据逐步补充：数学定义、特征契约、训练参数、动作空间、仓位管理、保护性退出、费用与滑点、资金费率、异常状态、数据血缘、实验索引、失败案例、状态适用性、解释方法和退役原因。

本文档只积累知识，不授予 PAPER、TESTNET 或 LIVE 订单权限。
