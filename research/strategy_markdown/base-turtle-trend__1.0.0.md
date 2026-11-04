# 海龟趋势跟随

> 本文件由策略事实源确定性生成。原始 JSON 是机器事实，Markdown 是可阅读、可索引、可同步的长期说明书。禁止从本文直接取得下单权限。

## 身份与安全边界

- 策略 ID：`base-turtle-trend`
- 版本：`1.0.0`
- 生命周期状态：COMPOSABLE_MANIFEST, RESEARCH_DEFINITION
- 实现状态：PARTIAL_REFERENCE_EXISTS, UNSPECIFIED
- 自动晋级：禁止
- 订单权限：禁止
- 默认执行边界：研究/PAPER；未知状态必须失败关闭

## 核心假说

- 价格突破长期通道后可能因趋势惯性继续运行。
- 该记录描述策略的可组合组件清单，不单独证明策略有效。

## 适用市场状态

- TREND
- VOLATILITY_EXPANSION

## 数据与特征输入

- OHLCV

## 认知与响应基因

- 认知类型：`PATH_FOLLOWING`
- 分类状态：`PROVISIONAL_INFERENCE`
- 需要理解的市场证据：OHLCV
- 是否允许提前试仓：否
- 价格确认：必须等待突破、趋势或其他已完成价格路径确认。
- 加仓触发：只有价格继续沿确认方向运行时才可增加仓位。
- 状态与价格冲突：解释性状态不得覆盖已定义的价格路径与风险退出规则。
- 退出触发：价格路径失效、反向确认或保护性价格止损任一触发。

## 规则、参数与计算

### 来源定义 1

```json
{
  "entry": "Donchian向上或向下突破",
  "exit": "短周期通道或ATR保护退出",
  "sizing": "ATR风险单位与递减金字塔"
}
```

### 来源定义 2

```json
{
  "components": {
    "entry_exit": {
      "component_id": "entry-turtle-donchian-20-10",
      "version": "1.0.0"
    },
    "execution": {
      "component_id": "execution-completed-bar-next-open",
      "version": "1.0.0"
    },
    "position_sizing": {
      "component_id": "sizing-turtle-atr-risk-unit",
      "version": "1.0.0"
    },
    "protective_exit": {
      "component_id": "protect-turtle-atr-stop",
      "version": "1.0.0"
    },
    "pyramiding": {
      "component_id": "pyramid-turtle-atr-units",
      "version": "1.0.0"
    }
  }
}
```

## 风险、缺陷与失效方式

- 假突破
- 震荡磨损

## 父系与代际关系

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 证据与验证状态

- 本文件不代表盈利能力已得到证明。
- 回测、仿真、失败记录、PAPER 结果和样本外评价应保存在实验账本，而不是覆盖本策略版本。
- 参数、输入、动作空间或执行语义发生实质变化时必须建立新版本。

## 来源与内容指纹

- `research/strategy_catalog/eami_base_strategies_v1.json` · CATALOG_DEFINITION · SHA-256 `aed2ce14a42983aa87e84521f9121a530514bb7869b807d5ed82d8dc1b6d21cf`
- `research/strategy_catalog/eami_composable_strategy_genome_v1.json` · COMPOSITION · SHA-256 `ffd1b5f0e49aa9b184a35553e9b6b147dbe313b1f9d596197d145f0196ba3399`

## 完整机器可读定义

### 定义 1：CATALOG_DEFINITION

```json
{
  "automatic_promotion": false,
  "data_requirements": [
    "OHLCV"
  ],
  "execution_mode": "PAPER_ONLY",
  "family": "TREND",
  "hypothesis": "价格突破长期通道后可能因趋势惯性继续运行。",
  "implementation_status": "PARTIAL_REFERENCE_EXISTS",
  "order_permission": false,
  "principal_risks": [
    "假突破",
    "震荡磨损"
  ],
  "rules": {
    "entry": "Donchian向上或向下突破",
    "exit": "短周期通道或ATR保护退出",
    "sizing": "ATR风险单位与递减金字塔"
  },
  "status": "RESEARCH_DEFINITION",
  "strategy_id": "base-turtle-trend",
  "target_regimes": [
    "TREND",
    "VOLATILITY_EXPANSION"
  ],
  "title": "海龟趋势跟随",
  "version": "1.0.0"
}
```

### 定义 2：COMPOSITION

```json
{
  "automatic_promotion": false,
  "compatibility_status": "VERIFIED_CURRENT_BEHAVIOR",
  "composition_id": "composition-classic-turtle-20-10",
  "evidence_ref": "nemt_v47_six_state_arena_20261104_summary.json",
  "hypothesis": "该记录描述策略的可组合组件清单，不单独证明策略有效。",
  "order_permission": false,
  "original_composition": {
    "automatic_promotion": false,
    "compatibility_status": "VERIFIED_CURRENT_BEHAVIOR",
    "components": {
      "entry_exit": {
        "component_id": "entry-turtle-donchian-20-10",
        "version": "1.0.0"
      },
      "execution": {
        "component_id": "execution-completed-bar-next-open",
        "version": "1.0.0"
      },
      "position_sizing": {
        "component_id": "sizing-turtle-atr-risk-unit",
        "version": "1.0.0"
      },
      "protective_exit": {
        "component_id": "protect-turtle-atr-stop",
        "version": "1.0.0"
      },
      "pyramiding": {
        "component_id": "pyramid-turtle-atr-units",
        "version": "1.0.0"
      }
    },
    "composition_id": "composition-classic-turtle-20-10",
    "evidence_ref": "nemt_v47_six_state_arena_20261104_summary.json",
    "order_permission": false,
    "source_strategy_id": "base-turtle-trend",
    "source_strategy_version": "1.0.0",
    "title": "海龟趋势 20/10 组合",
    "version": "1.0.0"
  },
  "rules": {
    "components": {
      "entry_exit": {
        "component_id": "entry-turtle-donchian-20-10",
        "version": "1.0.0"
      },
      "execution": {
        "component_id": "execution-completed-bar-next-open",
        "version": "1.0.0"
      },
      "position_sizing": {
        "component_id": "sizing-turtle-atr-risk-unit",
        "version": "1.0.0"
      },
      "protective_exit": {
        "component_id": "protect-turtle-atr-stop",
        "version": "1.0.0"
      },
      "pyramiding": {
        "component_id": "pyramid-turtle-atr-units",
        "version": "1.0.0"
      }
    }
  },
  "status": "COMPOSABLE_MANIFEST",
  "strategy_id": "base-turtle-trend",
  "title": "海龟趋势 20/10 组合",
  "version": "1.0.0"
}
```

## 持续扩展槽位

后续版本应按实际证据逐步补充：数学定义、特征契约、训练参数、动作空间、仓位管理、保护性退出、费用与滑点、资金费率、异常状态、数据血缘、实验索引、失败案例、状态适用性、解释方法和退役原因。

本文档只积累知识，不授予 PAPER、TESTNET 或 LIVE 订单权限。
