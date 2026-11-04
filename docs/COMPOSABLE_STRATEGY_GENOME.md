# EAMI 可组合策略基因组 v1

## 目标

EAMI 不再把策略视为不可拆分的单个文件。每个完整策略必须表示为一份版本化组合清单，由可复用的“乐高积木”组成。增加一个父系策略时，系统既获得完整父系，也获得可以与其他家族重新组合的组件。

第一版只建立研究资产与兼容性边界，不自动生成组合、不改变现有交易引擎，也不授予任何订单权限。

## 六类组件

| 插槽 | 组件类型 | 职责 |
| --- | --- | --- |
| `market_state`（可选） | `MARKET_STATE` | 将原始市场事实转换为趋势、流体、波动或其他状态证据 |
| `entry_exit` | `ENTRY_EXIT` | 决定开仓方向、入场条件和信号失效退出 |
| `position_sizing` | `POSITION_SIZING` | 决定初始仓位与风险预算 |
| `pyramiding` | `PYRAMIDING` | 决定是否加仓、何时加仓以及加仓规模 |
| `protective_exit` | `PROTECTIVE_EXIT` | 决定初始止损、移动止损和保护性退出 |
| `execution` | `EXECUTION` | 固定完成 K 线、成交时点、手续费和滑点语义 |

每份完整组合必须填入后五个执行插槽，可以增加一个 `market_state` 观察器插槽。组件类型与插槽不匹配、缺少必需插槽或出现未知插槽时登记失败关闭。

## 数据库

组件生态与现有 AWS 研究记忆共用 `research_memory.sqlite3`，新增两张追加式表：

- `component_versions`：保存组件 ID、版本、类型、接口版本、实现引用、配置、兼容性和内容指纹；
- `strategy_compositions`：保存完整组合、源策略版本、五个组件引用、证据引用和内容指纹。

两张表都具有数据库级禁止更新、禁止删除触发器。同一 ID 与版本重复登记相同内容是幂等操作；内容不同则拒绝覆盖。每条记录包含 SHA-256，统一 `verify` 会校验组件和组合记录。

## 当前首批资产

目录文件为 `research/strategy_catalog/eami_composable_strategy_genome_v1.json`，包括：

- 16 个组件版本；
- 7 个完整组合；
- 海龟趋势 20/10；
- 双均线 20/50；
- MACD 12/26/9；
- 布林带 20/2 均值回归；
- NEMT v4b；
- NEMT v4c；
- NEMT v4.7 双亲共识候选。

NEMT v4.7 仍为未登记策略候选。组件目录记录其已经实现并经过6状态标准考场的研究行为，但不会因此把它登记为正式种群成员。

机构公开研究原子以及遗漏的 EAMI 市场流体组合已通过 v1.1 扩展目录补录，来源、适用边界和实现状态见 [机构公开研究原子与 EAMI 流体组件补录](INSTITUTIONAL_STRATEGY_ATOMS_20261104.md)。

Qbot 检查中提取的 5 个方法已通过 v1.2 纯组件扩展登记。它们没有完整组合、没有复制上游实现，也没有订单权限；模型研究入口与许可证边界见 [Qbot 研究方法吸收记录](QBOT_RESEARCH_ABSORPTION_20261104.md)。

## 兼容性契约

组件至少声明：

- 组件类型和接口版本；
- 实现代码引用；
- 固定参数；
- 方向能力；
- 仓位单位；
- 需要的特征，例如 ATR、保护止损或方向确认；
- K 线与执行时点语义；
- `automatic_promotion=false`；
- `order_permission=false`。

v1 在登记时验证插槽完整性、组件存在性和类型匹配。方向、仓位单位、依赖特征之间的自动求交仍是下一阶段工作，当前目录中的七个组合标记为 `VERIFIED_CURRENT_BEHAVIOR`，表示它们是对已有实现的无行为变化拆解，不代表任意交叉组合都安全。

## 行为一致性

本微任务没有把运行时切换到新组件编排器。七个组合继续调用原有实现，6状态标准考场的 42 场汇总内容指纹继续为：

`2bb3a5382c39ad97a57900640ac82df840131eefb1acf87b2a8c62255fe9349b`

因此当前完成的是“资产拆解与数据库登记”，不是“运行时重写”。未来组件编排器替换原实现前，必须逐笔比较决策、成交、费用、净值和最终指标；任何差异都必须建立新版本，不能冒充无行为变化迁移。

## 演化边界

未来组合生成器只能从兼容组件中产生候选，并必须保存父系组件、交叉种子、变异来源和组合指纹。新组合必须依次经过便宜的冒烟回放、6状态标准考场、独立随机仿真、真实历史 PAPER 回放和人工审议。

失败组合同样永久保留。组件评分和完整策略评分必须分开，避免一个优秀组件因为搭配了错误组件而被永久淘汰。

## 操作命令

```bash
PYTHONPATH=backend python -m emergenzix_api.research_memory_cli \
  --root /var/lib/emergenzix/research-memory \
  register-component-catalog \
  --file research/strategy_catalog/eami_composable_strategy_genome_v1.json
```

只读查询：

```bash
PYTHONPATH=backend python -m emergenzix_api.research_memory_cli --root ROOT list-components
PYTHONPATH=backend python -m emergenzix_api.research_memory_cli --root ROOT list-compositions
PYTHONPATH=backend python -m emergenzix_api.research_memory_cli --root ROOT verify
```
