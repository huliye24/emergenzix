# Reho S64-H01 v0.1 预注册

日期：2026-12-30 UTC。基线：S64 PR #1582 / `Live_Strategy_State64_Export_20261230.zip`（SHA256 `e15cc6de...`）。本文件在 pilot/experiment 前冻结；不修改审批、杠杆、风控、生产配置；不访问交易账户；不启动实盘执行器。

## 0. 模型与权利门

- **A0：** 原版 State64 策略与原始风险账本。
- **A1：** A1 参考风险账本（初始风险、剩余风险、锁定收益分离；take-profit 使用初始 R）。
- **B：** A1 + `RehoStateFilter-H01-v0.1`（CPU 在线贝叶斯状态滤波，仅用当前可见历史；输出状态概率、持续时间代理、转换/假设失效概率；不读取事后隐状态）。
- **C：** A1 + Chronos 概率路径。只允许使用固定版本/校验哈希的已授权现有模型与明确 H01 GPU 资源。当前审计：Chronos-3-base 缓存快照 `b65dbfd2...`、config SHA `1ddbfda...`、weights SHA `ff8ec060...`；A10G 在 2026-12-30T11:31Z 空闲但 E08/E09 活动（HOLD_WINDOW），无 H01 授权，**C HOLD**，不抢占 E08/E09/JL_CUDA。
- **D：** A1 + Reho + Chronos；C HOLD 时 **D HOLD**，不伪造融合结果。
- **E：** A1 + 相空间近邻/简单概率基线（TRAIN 世界建立特征库；k=15；未来不可见；标准化参数只用 TRAIN）。
- **融合合同（若 C 将来获批）：** 固定 `P_joint = 0.5 * P_reho + 0.5 * P_chronos`，在 SEALED 前冻结；不按测试集调权。当前未执行。

真实 BTC 数据仍受 D01-A 权利门禁；本轮只做合成世界；不得称为真实收益或交易指令。

## 1. H01-0 风险账本

复用 S64-01 已验证反例，独立研究版本记录：初始风险、当前保护距离、剩余风险、已锁定收益、部分减仓、动态保护、成交失败、跳空、重复事件。A0 使用 `abs(entry-stop)`；A1 使用 `remaining=max(0,sign*(entry-stop))` 与 `locked=max(0,sign*(stop-entry))`。A1 未通过 KTB 独立复算前不进入模型比较。

## 2. 世界与分组

四类世界：`trend`（持续趋势+局部扰动）、`range`（震荡/假突破/方向冲突）、`switch`（机制转换+短反）、`noisy`（高噪声+缺失/延迟；采用保守 timely 可见掩码，不填补、不回填）。每类 16 个 pilot 世界，按 `8 train / 4 cal / 2 valid / 2 sealed` 冻结；每日线与 4h 语义各半。另冻结 64 个独立 final sealed 世界（16/类）供 experiment 阶段；不用于调参。随机种子在 `world_plan.json` 固定；世界长度：daily 380、4h 1800；预热 221；未来标签/H=4；State64 的 BTC 日线与 ETH 4h 位语义分开，不合并。

## 3. 评价

主要：状态 Brier、log loss、校准 ECE、状态转换检测延迟、尾部事件漏判/误报、拒判/覆盖率、趋势保持、错误退出、扣成本净财富、回撤、尾部损失、换手。所有组同一可见信息、同一决策机会、同一 5 bps/边成本、同一 1% 风险预算/2.5 ATR 缩放、同一 forward H=4。配对独立世界 bootstrap 95% CI；不选有利子集。联合模型未优于最佳单模型和 E → `NOT_SUPPORTED`；本轮因 C/D HOLD，联合结论只能是 `NOT_TESTABLE_JOINT`，不能宣称 Reho+Chronos 成功。

## 4. 安全与私有边界

不下载真实数据、不连接交易所/账户、不下单、不启动实盘执行器、不改变审批/杠杆/风控/生产配置。原始基准 ZIP、State64 源码和脱敏配置保持私有；公共仓库只放可公开研究代码、合成世界结果、报告与 KTB 合成回执。KTB 独立重算 H01-0 账本与关键合成统计；未通过则 verify HOLD。
