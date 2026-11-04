# EAMI 试仓与金字塔加仓方法

> 本文件由策略事实源确定性生成。原始 JSON 是机器事实，Markdown 是可阅读、可索引、可同步的长期说明书。禁止从本文直接取得下单权限。

## 身份与安全边界

- 策略 ID：`eami-pyramiding`
- 版本：`1.0.0`
- 生命周期状态：RESEARCH_CANDIDATE
- 实现状态：UNSPECIFIED
- 自动晋级：禁止
- 订单权限：禁止
- 默认执行边界：研究/PAPER；未知状态必须失败关闭

## 核心假说

- 先用小仓位验证市场状态；只有价格和市场证据继续支持原判断时才逐级加仓，同时收紧保护性退出，可以在限制单笔风险的前提下扩大正确判断的收益。

## 适用市场状态

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 数据与特征输入

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 认知与响应基因

- 认知类型：`PROBE_THEN_CONFIRM`
- 分类状态：`PROVISIONAL_INFERENCE`
- 需要理解的市场证据：UNSPECIFIED_REQUIRES_REVIEW
- 是否允许提前试仓：是
- 价格确认：状态模型可以触发小仓试探；扩大仓位必须等待价格路径确认。
- 加仓触发：内部状态与价格路径方向一致后分级加仓。
- 状态与价格冲突：状态与价格冲突时不得扩大仓位，应保留试仓、减仓或退出。
- 退出触发：内部状态失效、路径反转或保护性价格止损任一触发。

## 规则、参数与计算

### 来源定义 1

```json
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

- `research/strategies/eami_pyramiding_v1.json` · STANDALONE_DEFINITION · SHA-256 `b40bb63839a97543b10b1bd4f1c2ce27f18d29492dda2cfacd3128d040964a4a`

## 完整机器可读定义

### 定义 1：STANDALONE_DEFINITION

```json
{
  "automatic_promotion": false,
  "evidence_requirements": [
    "固定数据资产和特征版本",
    "记录手续费、滑点、资金费率与成交假设",
    "保存每次目标仓位、风险否决、成交、净值和回撤",
    "独立样本外或前向PAPER验证",
    "失败与无效实验不得删除"
  ],
  "hypothesis": "先用小仓位验证市场状态；只有价格和市场证据继续支持原判断时才逐级加仓，同时收紧保护性退出，可以在限制单笔风险的前提下扩大正确判断的收益。",
  "implemented_reference": {
    "capabilities": [
      "1R/2R递减加仓",
      "ATR移动止损",
      "盈亏平衡止损",
      "风险预算",
      "分数Kelly约束",
      "回撤停机"
    ],
    "module": "backend/emergenzix_api/nemt_strategy/nemt_pyramiding_v4.py"
  },
  "learning_actions_planned": [
    "试仓比例",
    "加仓次数",
    "加仓触发间距",
    "每次加仓比例",
    "ATR倍数",
    "止盈和移动止损方法"
  ],
  "order_permission": false,
  "rules": {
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
  },
  "scope": {
    "direction": [
      "LONG",
      "SHORT"
    ],
    "execution_mode": "PAPER_ONLY",
    "markets": [
      "crypto_spot",
      "crypto_perpetual",
      "us_equities"
    ]
  },
  "status": "RESEARCH_CANDIDATE",
  "strategy_id": "eami-pyramiding",
  "title": "EAMI 试仓与金字塔加仓方法",
  "version": "1.0.0"
}
```

## 持续扩展槽位

后续版本应按实际证据逐步补充：数学定义、特征契约、训练参数、动作空间、仓位管理、保护性退出、费用与滑点、资金费率、异常状态、数据血缘、实验索引、失败案例、状态适用性、解释方法和退役原因。

本文档只积累知识，不授予 PAPER、TESTNET 或 LIVE 订单权限。
