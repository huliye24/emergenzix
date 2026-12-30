# Reho BTC-D01 工作报告

**日期:** 2026-12-30 UTC. **基线:** PR #1580 / commit `de90fb82`. **结论:** D01-A HOLD，因此 D01-D 与 F01 未启动；D01-B/D01-C 审计与合成验证完成。没有真实财务结果。

## 已执行命令

```bash
python run_reho_btc_data_readiness.py --stage inventory
python run_reho_btc_data_readiness.py --stage rights-audit
python run_reho_btc_data_readiness.py --stage temporal-audit
python run_reho_btc_data_readiness.py --stage synthetic-gap-test
python run_reho_btc_data_readiness.py --stage verify
python run_reho_btc_data_readiness.py --stage report
```

`verify` 重新调用现有 `run_reho_btc_financial.py --stage preflight`，退出码 2（HOLD）；没有进入 F01。

## 门禁状态

| 门 | 状态 | 证据 |
|---|---|---|
| D01-A 数据权利/来源 | **HOLD** | 本地 20,108×4h、KHS 4h/1h/1d、KIL 无 BTC 原始数据；均无 dataset-SHA256 绑定的许可/授权凭据 |
| 研究使用权限 | HOLD / unknown | KHS 文件自称研究数据、不是 live authority；政策要求 unknown rights 仅内部且不得发布；仍无明确授权 artifact |
| 模型训练权限 | HOLD | 无授权凭证，不训练 |
| 自动化交易权限 | HOLD | 无授权；KHS 明确非 live authority；本实验不访问账户/不下单 |
| 商业使用权限 | HOLD | 无商业许可；不得发布受限原始数据 |
| D01-B 时间合同 | **AUDIT_ONLY_WITH_DECLARED_GAPS** | 20,108 bars；32 段；31 gaps >4h；11 late availability；220 warmup；15,058 eligible；分区提案未冻结 |
| D01-C 合成缺失 | **SYNTHETIC_ONLY / PASS invariants** | 4 组 cases 均无重复决策、无泄漏、无错误成交、无前向填补；仅合成，不是实盘结论 |
| D01-D KHS/KTB 独立复验 | **HOLD / NOT_RUN** | D01-A 未通过；不得读取/冻结真实数据做模型或回放 |
| BTC-F01 preflight | **HOLD** | 退出码 2；F01 未启动；F02–F04 未启动 |

## 数据来源与版本

- 本地候选：20,108 根 4h，2017-08-17 04:00—2026-10-31 20:00 UTC，SHA256 `7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f`；来源清单标注 Binance public archive；无数据集绑定许可。
- KHS `/data/kairos-lab/data/btc-second-wave`（及 `history/inputs` 同哈希副本）：4h 15,952 根，SHA256 `7f5b9874...`；1h 63,806 根，SHA256 `4edbe7de...`；1d 2,660 根，SHA256 `6e379cf0...`；summary/events 为派生；KHS 输入清单只列哈希，无许可/授权。
- KHS README：明确“research data, not live authority”；BTC daily B1 研究记录为 `REJECTED_OOS`，ETH 研究亦无 live authority。
- KIL `kairos-kil-01`：`/data/kairos-lab/kil` 与 `/home/ubuntu/reho-offline` 未发现 BTC 原始行情数据；仅有 `DATA_RIGHTS_POLICY.md` / `KIL_DAP_RIGHTS_DELIVERY.md` 等治理模板；无 dataset-specific 授权。

## D01-B 元数据事实

- 32 个连续区段，31 个 >4h 缺口（8–60h），11 条 `available_at > close_time`（最大 14.6h）。
- 观察时间/收盘时间/实际可用时间/决策时间均只存元数据；未导出价格值。
- 预热 220 根、标签窗口 1 根；可用观察机会 15,058，成熟标签 15,058。
- 60/20/20 的分区提案（按区段边界）：train 区段 1–30，4,350 机会；validation 区段 31，3,025 机会；sealed 区段 32，7,683 机会。状态 `PROPOSED_NOT_FROZEN_RIGHTS_HOLD`；不得用于模型或回放，直到 D01-A 通过并做 D01-D。

## D01-C 合成结果

在独立合成 OHLCV（1000×4h）上，State64 与 90/30 双趋势：完整、随机缺失 10%、连续缺失 40 根、8% 延迟 2 根均满足 invariants：重复决策 0、未来泄漏 0、错误成交 0、前向填补 0；完整组 UNKNOWN=219（预热），随机缺失/延迟组因 220 根连续预热需求可全 UNKNOWN。此结果说明 fail-closed 设计与缺失脆弱性，不能外推真实市场；也不能用前向填补来“修复”。

## 仍 HOLD 与所需证据

1. `dataset_sha256` 绑定的数据权利/许可收据，包含 reviewer、license ID、有效区间、权利类型（研究/模型训练/自动化交易/商业）。
2. Owner/legal 明确书面授权或适用许可原文；KHS/KIL 的来源和许可说明。
3. 若进入 D01-D：同一冻结数据 SHA、同一时间窗口由 KHS 与 KTB 独立复核并返回账本/指标一致回执。
4. 真实市场回放许可、收益/成本/资金费率/未知条件证据；F01 可运行证明。
5. 在以上全部通过之前：禁止训练、真实回放、自动化交易、商业使用和发布受限原始数据。

## 本地产物

- `d01/data_rights_matrix.xlsx`、`d01/rights_clearance.json`
- `d01/audit/`：inventory、inventory_snapshot、temporal_segments、gap_events、late_events、temporal_metadata（无价格）、partition_proposal、synthetic_gap_results、synthetic_sensitivity、verification、report_state
- `d01/figures/`：四张 MATLAB 图（覆盖时间轴、缺口分布、延迟分布、合成敏感性）与 FIG/PDF/PNG/diary
- `d01/matlab/`：`plot_d01.m` 与输入 CSV
- `d01/reports/D01_Scientific_Report.pdf` 与 `.tex`、本工作报告、证据 ZIP
