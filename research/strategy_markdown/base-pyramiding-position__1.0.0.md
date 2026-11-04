# 试仓与正金字塔加仓

> 本文件由策略事实源确定性生成。原始 JSON 是机器事实，Markdown 是可阅读、可索引、可同步的长期说明书。禁止从本文直接取得下单权限。

## 身份与安全边界

- 策略 ID：`base-pyramiding-position`
- 版本：`1.0.0`
- 生命周期状态：RESEARCH_DEFINITION
- 实现状态：PARTIAL_REFERENCE_EXISTS
- 自动晋级：禁止
- 订单权限：禁止
- 默认执行边界：研究/PAPER；未知状态必须失败关闭

## 核心假说

- 先小仓验证并只向盈利方向递减加仓可扩大正确判断收益并限制初始错误。

## 适用市场状态

- TREND

## 数据与特征输入

- SIGNAL
- OHLCV

## 认知与响应基因

- 认知类型：`PROBE_THEN_CONFIRM`
- 分类状态：`PROVISIONAL_INFERENCE`
- 需要理解的市场证据：SIGNAL, OHLCV
- 是否允许提前试仓：是
- 价格确认：状态模型可以触发小仓试探；扩大仓位必须等待价格路径确认。
- 加仓触发：内部状态与价格路径方向一致后分级加仓。
- 状态与价格冲突：状态与价格冲突时不得扩大仓位，应保留试仓、减仓或退出。
- 退出触发：内部状态失效、路径反转或保护性价格止损任一触发。

## 规则、参数与计算

### 来源定义 1

```json
{
  "entry": "外部方向模型给出试仓",
  "exit": "保护止损或证据恶化",
  "sizing": "1R和2R递减加仓"
}
```

## 风险、缺陷与失效方式

- 加仓后反转
- 相关风险累积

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
    "SIGNAL",
    "OHLCV"
  ],
  "execution_mode": "PAPER_ONLY",
  "family": "POSITION_MANAGEMENT",
  "hypothesis": "先小仓验证并只向盈利方向递减加仓可扩大正确判断收益并限制初始错误。",
  "implementation_status": "PARTIAL_REFERENCE_EXISTS",
  "order_permission": false,
  "principal_risks": [
    "加仓后反转",
    "相关风险累积"
  ],
  "rules": {
    "entry": "外部方向模型给出试仓",
    "exit": "保护止损或证据恶化",
    "sizing": "1R和2R递减加仓"
  },
  "status": "RESEARCH_DEFINITION",
  "strategy_id": "base-pyramiding-position",
  "target_regimes": [
    "TREND"
  ],
  "title": "试仓与正金字塔加仓",
  "version": "1.0.0"
}
```

## 持续扩展槽位

后续版本应按实际证据逐步补充：数学定义、特征契约、训练参数、动作空间、仓位管理、保护性退出、费用与滑点、资金费率、异常状态、数据血缘、实验索引、失败案例、状态适用性、解释方法和退役原因。

本文档只积累知识，不授予 PAPER、TESTNET 或 LIVE 订单权限。
