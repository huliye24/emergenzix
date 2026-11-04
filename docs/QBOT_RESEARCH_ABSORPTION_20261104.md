# Qbot 研究方法吸收记录

## 结论与边界

本批次检查 `UFund-Me/Qbot` 的固定提交
`f0425ae4ae8bd02b79656b8f7039f4cd6874095e`。Qbot 的仓库级许可证信号与部分文件来源仍需进一步澄清，因此 Emergenzix **没有复制、安装或导入 Qbot 代码**，也没有接入其数据、通知或交易执行路径。

本次只把可解释的方法抽象成独立研究定义。所有记录均禁止自动晋级和下单；在完成独立实现、因果性测试、成本建模、样本外验证与 PAPER 审议前，不能成为可执行组合。

## 新增原子组件

| 组件 | 类型 | 吸收内容 | 关键限制 |
| --- | --- | --- | --- |
| `entry-pair-spread-zscore-definition` | 入场/退出 | 配对价差与 Z-score 回归 | 需要同步双资产、因果对冲比率和成本模型 |
| `state-arbr-sentiment-proxy-definition` | 市场状态 | 由 OHLC 构造 ARBR 多空情绪代理 | 只是价格代理，不是真实订单流 |
| `state-ssa-trend-filter-definition` | 市场状态 | 用奇异谱分析分离趋势与噪声 | 必须防止窗口泄漏；不是麻雀搜索算法 |
| `entry-adx-macd-confirmation-definition` | 入场/退出 | EMA 排列、ADX 与 MACD 联合确认 | 原示例退出规则不完整，需重新设计 |
| `state-sma-rsi-regime-filter-definition` | 市场状态 | SMA 趋势与 RSI 区域联合过滤 | 阈值与状态语义需要独立验证 |

目录文件：`research/strategy_catalog/eami_composable_strategy_genome_qbot_v1_2.json`。
它是纯组件扩展，不伪造完整策略组合。登记后组件总数由 25 增至 30，完整组合仍为 8。

## 模型研究层

`research/model_catalog/eami_qbot_model_research_candidates_v1.json` 保存三个模型研究入口：

- Qbot LSTM：只作为重新实现候选；不得导入其股票数据与交易代码；未来应与现有 Qlib LSTM 使用同一不可变特征资产比较。
- Qbot RL：只作为概念参考；原示例模型、动作、奖励与订单状态并不完整。未来实验必须进入隔离的 FinRL PAPER 环境。
- Qbot Qlib：不创建重复运行时，直接映射到 Emergenzix 已有的固定资产、GPU 训练、实验登记和不可变输出流程。

候选目录不是已训练模型注册表。只有产生可验证模型文件、代码指纹、训练输入资产和实验结果后，才能进入 EAMI 模型注册表；登记仍不授予晋级或订单权限。

## 后续验证顺序

1. 独立实现一个原子及其无未来数据单元测试。
2. 用固定历史资产验证指标值和缺失数据行为。
3. 与手续费、滑点、资金费率和下一根开盘成交语义组合。
4. 进入6状态标准考场和独立历史 PAPER 回放。
5. 失败与成功结果都写入研究账本，再决定是否组成候选策略。
