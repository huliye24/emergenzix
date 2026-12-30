# Reho S64-H02 v0.1 工程工作报告

**日期:** 2026-12-30 UTC  
**基线:** PR #1582 固定提交 `fab6e7ef`（已验证为祖先）；复用 H01 合成世界；不访问真实 BTC、交易所/账户、不下单、不启动实盘执行器、不改审批/杠杆/风控/生产配置。

## 启动前四项 CPU 回执

| 回执 | 结果 | 证据 |
|---|---|---|
| 01 版本复用 | PASS | `fab6e7ef` ancestor；SN8 V2 / SN50 V2 四个文件 SHA256 |
| 02 SN8 时钟 | PASS | Go V2 tests + UTC day-open、<=180s；181s gap / missing day-open => incomplete |
| 03 Chronos 边际 vs 联合 | PASS | 同边际路径；joint below-99 50% vs 100% |
| 04 SN50 mask=0 | PASS | mask 0 State64 reads=0；换账本 vs 换决策分开 |

回执目录：`independent_verification/preflight_receipts/`。

## 执行命令与状态

```bash
python run_reho_h02.py --stage preflight
python run_reho_h02.py --stage ledger-audit
python run_reho_h02.py --stage pilot
python run_reho_h02.py --stage freeze
python run_reho_h02.py --stage train-sn50 --resume
python run_reho_h02.py --stage validate-sn8 --resume
python run_reho_h02.py --stage sealed-eval
python run_reho_h02.py --stage verify
python run_reho_h02.py --stage report
```

- Pilot: 64 H01 pilot worlds，wall 2.02s，使用预算 24h 但未延长。
- SN50: 64 rows (8 masks × 2 semantics × 4 splits)；TRAIN/CAL/VALID/SEALED；VALID 选 mask 3；SEALED 未确认增量；保留 mask 0。
- SN8: 1024 synthetic risk rows (4 groups × 64 worlds × 4 cost levels)；缺失 day-open / 240s gap 诊断 incomplete；真实细粒度轨迹缺失，真实 SN8 HOLD。
- KTB: H02 账本 9/9、SN50 masks 0–7 / mask0 reads 0 / rows 64、SN8 rows 1024、diagnostics incomplete；KTB PASS（合成）。

## 门禁

| 门 | 状态 | 原因 |
|---|---|---|
| H02-0 A0/A1 账本 | PASS synthetic | KTB 9/9；A0 abs risk vs A1 separated |
| H02-1 SN50 | NO_INCREMENT / mask0 retained | mask 3 VALID selected but SEALED not confirmed; controls similar |
| H02-2 SN8 | SYNTHETIC_ONLY; real HOLD | synthetic risk reconstruction, no real fine-grained trajectory; gaps incomplete |
| H02-3 separate evidence | PASS structural | no unvalidated composite; negative results retained |
| H02-4 sealed economic | NOT_SUPPORTED / NO_PROMOTION | H01 final sealed B/E mixed; no joint C/D |
| C Chronos | **HOLD** | E08/E09 active; no H02 GPU authorization |
| D Reho+Chronos | **HOLD** | C HOLD |
| official Reho/JL | **HOLD/not used** | E08 checkpoint different task; JL 0.2 simulator; B is H01 proxy |
| real BTC / F01-F04 | **HOLD** | D01-A/D01-D rights and same-hash verification |

## 三个最终问题

1. **模型是否学到了更多信息？** SN50 synthetic feature masks did not show a robust SEALED increment; mask 0 retained. No real BTC or joint C/D evidence.
2. **风险约束下是否能够生存？** SN8 synthetic survival 0–26.6%, incomplete 31–41%; actual H01 fine-grained trajectory absent so real complete SN8 survival HOLD. No interpolation used.
3. **扣除成本后是否有可复现的增量经济价值？** No. H01 final sealed synthetic B vs A1 small net wealth gain but tail slightly worse; E worse economic; C/D HOLD; no real-cost evidence; NOT_SUPPORTED.

## 限制

- H02 SN8 paths are synthetic reconstructions from H01 final aggregate metrics, not actual H01 fine-grained trajectories; real SN8 evidence HOLD.
- SN50 logistic models are simple synthetic feature-mask learners; not Chronos/Reoh official models; negative controls retained.
- C/D HOLD; no Chronos/Reho official inference; no GPU launched; no抢 E08/E09/JL_CUDA.
- No real BTC; no live; no account; no production change.
- Source/config not published; H02 uses public H01 synthetic materials and H02 preflight hashes only.

## 成果

`PRE_RUN_MANIFEST.json`, `POST_RUN_MANIFEST.json`, `protocol.md`, `training/`, `sn50/`, `sn8/`, `ledgers/`, `experiment_results.xlsx`, `matlab/`, `figures/`（8 张 MATLAB 图）, `scientific_working_paper.md`, `engineering_work_report.md`, `negative_results.md`, `independent_verification/`。
