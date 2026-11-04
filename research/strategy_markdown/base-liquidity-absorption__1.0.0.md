# 流动性吸收反转

> 本文件由策略事实源确定性生成。原始 JSON 是机器事实，Markdown 是可阅读、可索引、可同步的长期说明书。禁止从本文直接取得下单权限。

## 身份与安全边界

- 策略 ID：`base-liquidity-absorption`
- 版本：`1.0.0`
- 生命周期状态：RESEARCH_DEFINITION
- 实现状态：DEFINITION_ONLY
- 自动晋级：禁止
- 订单权限：禁止
- 默认执行边界：研究/PAPER；未知状态必须失败关闭

## 核心假说

- 大量主动成交未能推动价格时可能存在被动吸收并引发反转。

## 适用市场状态

- ABSORPTION

## 数据与特征输入

- ORDER_BOOK
- AGGRESSOR_TRADES

## 认知与响应基因

- 认知类型：`STATE_RESPONSE`
- 分类状态：`PROVISIONAL_INFERENCE`
- 需要理解的市场证据：ORDER_BOOK, AGGRESSOR_TRADES
- 是否允许提前试仓：是
- 价格确认：价格确认不是初始试仓的必要条件，但必须用于验证或否定状态判断。
- 加仓触发：内部市场状态持续且风险层允许时才可增加仓位。
- 状态与价格冲突：内部状态与价格路径冲突时停止加仓，缩减到试仓或退出。
- 退出触发：状态失效、反向力量出现或保护性价格止损任一触发。

## 规则、参数与计算

### 来源定义 1

```json
{
  "entry": "高主动流量但低价格冲击",
  "exit": "吸收位失守或目标区到达",
  "sizing": "吸收强度与深度约束"
}
```

## 风险、缺陷与失效方式

- 隐藏流动性不可见
- 状态持续

## 父系与代际关系

- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。

## 证据与验证状态

- 本文件不代表盈利能力已得到证明。
- 回测、仿真、失败记录、PAPER 结果和样本外评价应保存在实验账本，而不是覆盖本策略版本。
- 参数、输入、动作空间或执行语义发生实质变化时必须建立新版本。

## 来源与内容指纹

- `research/strategy_catalog/eami_base_strategies_v1.json` · CATALOG_DEFINITION · SHA-256 `aed2ce14a42983aa87e84521f9121a530514bb7869b807d5ed82d8dc1b6d21cf`

## 完整机器可读定义

### 定义 1：CATALOG_DEFINITION

```json
{
  "automatic_promotion": false,
  "data_requirements": [
    "ORDER_BOOK",
    "AGGRESSOR_TRADES"
  ],
  "execution_mode": "PAPER_ONLY",
  "family": "ORDER_FLOW",
  "hypothesis": "大量主动成交未能推动价格时可能存在被动吸收并引发反转。",
  "implementation_status": "DEFINITION_ONLY",
  "order_permission": false,
  "principal_risks": [
    "隐藏流动性不可见",
    "状态持续"
  ],
  "rules": {
    "entry": "高主动流量但低价格冲击",
    "exit": "吸收位失守或目标区到达",
    "sizing": "吸收强度与深度约束"
  },
  "status": "RESEARCH_DEFINITION",
  "strategy_id": "base-liquidity-absorption",
  "target_regimes": [
    "ABSORPTION"
  ],
  "title": "流动性吸收反转",
  "version": "1.0.0"
}
```

## 持续扩展槽位

后续版本应按实际证据逐步补充：数学定义、特征契约、训练参数、动作空间、仓位管理、保护性退出、费用与滑点、资金费率、异常状态、数据血缘、实验索引、失败案例、状态适用性、解释方法和退役原因。

本文档只积累知识，不授予 PAPER、TESTNET 或 LIVE 订单权限。
