# 单账户多策略风险预算与订单准入

该文档描述了 **AccountRiskGovernor** 的核心思路与使用方法。实现细节见
`platform/core/risk/account_governor.go`。核心要点如下：

1. **单账户模式**：同一 `account_id` 下的所有策略共用同一最大风险预算。
2. **双层判断**：先调用单资产 `Engine` 进行风险计算，随后在账户层检查
   是否超过 `TotalRiskUSDT`。
3. **风险聚合**：累计 *已批准未成交* + *新批准风险* 必须 ≤ `TotalRiskUSDT`。
4. **多线程安全**：此实现不包含并发保护，生产环境请在外层再加
   `sync.Mutex` 或只读引用。
5. **未实现细节**：
   - reduce‑only 处理
   - 指标冲突（同 symbol 不同行）
   - idempotency key 防重
   - 账户级最大分级与子预算

> 如需更完整的功能请参考 T45.1。此文件仅用于本任务的测试演示。
