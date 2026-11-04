# 经典布林带均值回归

> 本文件由策略事实源确定性生成。原始 JSON 是机器事实，Markdown 是可阅读、可索引、可同步的长期说明书。禁止从本文直接取得下单权限。

## 身份与安全边界

- 策略 ID：`classic-bollinger-mean-reversion`
- 版本：`1.0.0`
- 生命周期状态：COMPOSABLE_MANIFEST, RESEARCH_CANDIDATE
- 实现状态：UNSPECIFIED
- 自动晋级：禁止
- 订单权限：禁止
- 默认执行边界：研究/PAPER；未知状态必须失败关闭

## 核心假说

- 收盘跌破下轨后买入并在回归中轨后退出可作为震荡基准。
- 该记录描述策略的可组合组件清单，不单独证明策略有效。

## 适用市场状态

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 数据与特征输入

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 认知与响应基因

- 认知类型：`STATE_RESPONSE`
- 分类状态：`PROVISIONAL_INFERENCE`
- 需要理解的市场证据：UNSPECIFIED_REQUIRES_REVIEW
- 是否允许提前试仓：是
- 价格确认：价格确认不是初始试仓的必要条件，但必须用于验证或否定状态判断。
- 加仓触发：内部市场状态持续且风险层允许时才可增加仓位。
- 状态与价格冲突：内部状态与价格路径冲突时停止加仓，缩减到试仓或退出。
- 退出触发：状态失效、反向力量出现或保护性价格止损任一触发。

## 规则、参数与计算

### 来源定义 1

```json
{
  "execution": "completed bar; next open",
  "parameters": {
    "deviation": 2,
    "window": 20
  },
  "positioning": "long-only all-cash"
}
```

### 来源定义 2

```json
{
  "components": {
    "entry_exit": {
      "component_id": "entry-bollinger-mean-reversion-20-2",
      "version": "1.0.0"
    },
    "execution": {
      "component_id": "execution-completed-bar-next-open",
      "version": "1.0.0"
    },
    "position_sizing": {
      "component_id": "sizing-long-only-all-cash",
      "version": "1.0.0"
    },
    "protective_exit": {
      "component_id": "protect-signal-exit-only",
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

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 父系与代际关系

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 证据与验证状态

- 本文件不代表盈利能力已得到证明。
- 回测、仿真、失败记录、PAPER 结果和样本外评价应保存在实验账本，而不是覆盖本策略版本。
- 参数、输入、动作空间或执行语义发生实质变化时必须建立新版本。

## 来源与内容指纹

- `research/strategy_catalog/eami_competition_2000_roster_v1.json` · CATALOG_DEFINITION · SHA-256 `646245c1cab5868533471533e7b1929b67f7e44c821b2c5b32fe256849a2d517`
- `research/strategy_catalog/eami_composable_strategy_genome_v1.json` · COMPOSITION · SHA-256 `ffd1b5f0e49aa9b184a35553e9b6b147dbe313b1f9d596197d145f0196ba3399`

## 完整机器可读定义

### 定义 1：CATALOG_DEFINITION

```json
{
  "automatic_promotion": false,
  "hypothesis": "收盘跌破下轨后买入并在回归中轨后退出可作为震荡基准。",
  "order_permission": false,
  "rules": {
    "execution": "completed bar; next open",
    "parameters": {
      "deviation": 2,
      "window": 20
    },
    "positioning": "long-only all-cash"
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "classic-bollinger-mean-reversion",
  "title": "经典布林带均值回归",
  "version": "1.0.0"
}
```

### 定义 2：COMPOSITION

```json
{
  "automatic_promotion": false,
  "compatibility_status": "VERIFIED_CURRENT_BEHAVIOR",
  "composition_id": "composition-classic-bollinger-mean-reversion",
  "evidence_ref": "nemt_v47_six_state_arena_20261104_summary.json",
  "hypothesis": "该记录描述策略的可组合组件清单，不单独证明策略有效。",
  "order_permission": false,
  "original_composition": {
    "automatic_promotion": false,
    "compatibility_status": "VERIFIED_CURRENT_BEHAVIOR",
    "components": {
      "entry_exit": {
        "component_id": "entry-bollinger-mean-reversion-20-2",
        "version": "1.0.0"
      },
      "execution": {
        "component_id": "execution-completed-bar-next-open",
        "version": "1.0.0"
      },
      "position_sizing": {
        "component_id": "sizing-long-only-all-cash",
        "version": "1.0.0"
      },
      "protective_exit": {
        "component_id": "protect-signal-exit-only",
        "version": "1.0.0"
      },
      "pyramiding": {
        "component_id": "pyramid-disabled",
        "version": "1.0.0"
      }
    },
    "composition_id": "composition-classic-bollinger-mean-reversion",
    "evidence_ref": "nemt_v47_six_state_arena_20261104_summary.json",
    "order_permission": false,
    "source_strategy_id": "classic-bollinger-mean-reversion",
    "source_strategy_version": "1.0.0",
    "title": "布林带均值回归组合",
    "version": "1.0.0"
  },
  "rules": {
    "components": {
      "entry_exit": {
        "component_id": "entry-bollinger-mean-reversion-20-2",
        "version": "1.0.0"
      },
      "execution": {
        "component_id": "execution-completed-bar-next-open",
        "version": "1.0.0"
      },
      "position_sizing": {
        "component_id": "sizing-long-only-all-cash",
        "version": "1.0.0"
      },
      "protective_exit": {
        "component_id": "protect-signal-exit-only",
        "version": "1.0.0"
      },
      "pyramiding": {
        "component_id": "pyramid-disabled",
        "version": "1.0.0"
      }
    }
  },
  "status": "COMPOSABLE_MANIFEST",
  "strategy_id": "classic-bollinger-mean-reversion",
  "title": "布林带均值回归组合",
  "version": "1.0.0"
}
```

## 持续扩展槽位

后续版本应按实际证据逐步补充：数学定义、特征契约、训练参数、动作空间、仓位管理、保护性退出、费用与滑点、资金费率、异常状态、数据血缘、实验索引、失败案例、状态适用性、解释方法和退役原因。

本文档只积累知识，不授予 PAPER、TESTNET 或 LIVE 订单权限。
