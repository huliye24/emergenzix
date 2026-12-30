# Reho BTC Financial Validation v0.1 — PREFLIGHT HOLD

**Program:** Reho BTC Financial Validation v0.1 (BTC-F01–F04).  
**Repository:** huliye24/emergenzix. **Date:** 2026-12-30 UTC.  
**Status:** **HOLD at preflight. F01 was not executed; F02–F04 were not started.** No financial ledger, return, wealth curve, or strategy claim was produced.

## The question

> “We use Reho — is that better than not using Reho?”

**Answer in this package: UNKNOWN / HOLD.** It cannot be answered from this run because the mandatory data-rights and real-market replay gates are not satisfied. Reporting a wealth or drawdown number from the available Binance-derived artifact would violate the task's own “rights or completeness unclear => HOLD” rule.

## Why HOLD

1. **Data-rights clearance is not SHA256-bound and not recorded as CLEARED.** The only large candidate is a Binance public-archive BTCUSDT 4h frozen artifact (SHA256 `7e5c8e…`). Its local provenance/hash and quality audit pass, but public-archive provenance is not a rights-clearance receipt. PR #1141's own body says earlier Binance-derived numerical results/source-derived artifacts are withheld pending source-specific rights review.
2. **Real-market replay license is explicitly unmet.** The latest 2026-12-28 review on #1140 says: **“HOLD，原任务保持开放。PR #1141 已独立审查/KTB 合并；真实市场回放许可、原始实际可用时间、真实前瞻回放和费用/风险门未满足。”**
3. **Referenced data gates are still open.** #83 (E0 real data readiness), #1140 (RHEO-BASE; code merged, real data HOLD), #955 (KHS independent replay/real frozen-data gate), and #1463 (T324.7 trend-persistence financial benchmark) remain OPEN. No accepted #1463 benchmark module exists on this base.
4. **The available artifact has 31 declared gaps > 4h.** It is not a continuous series; any future F01 must exclude gap-intersecting windows and never forward-fill. Its quality audit is `PASS_WITH_DECLARED_GAPS`, not a clean completeness pass. 11 rows have `available_at` later than `close_time`; actual historical availability cannot be invented.

These are blocking gates, not tunable parameters.

## What was audited

- Existing Go contracts: `rheo_trend_baseline.go`, `btc_readiness.go`, `rheo_belief.go` and tests exist; targeted Go tests passed (`go test -count=1 ./historical -run 'TestRHEO|TestBTCReadiness'`). This proves code-contract presence, not real-market replay or profitability.
- Candidate data: 20,108 closed 4h bars, 2017-08-17 04:00 UTC through 2026-10-31 20:00 UTC; zero duplicate timestamps, zero imputed rows, OHLC coherent, no non-positive prices, **31 gaps > 4h** (gap lengths 8–60h; max gap 60h). Artifact SHA256 matches its manifest.
- Existing references: #83, #1140, #955, #1463 OPEN; #1141 and #1144 are code-only merges with data/rights HOLD notes.
- Independent KTB preflight: SHA256, row count, duplicate and gap counts reproduced with pure Python; PASS for the *audit facts only*, no rights grant.

## Deliverables in this package

| Artifact | Status |
|---|---|
| `run_reho_btc_financial.py` (`preflight`, `freeze`, `run --resume --max-hours`, `verify`, `report`) | Implemented; freeze/run/verify refuse on HOLD |
| `audit/preflight_report.json` | Produced; HOLD |
| `data_provenance.json` | Produced; rights HOLD_UNRESOLVED |
| `PRE_RUN_MANIFEST.json` | **HOLD_NOT_FROZEN** — protocol/code/input audit only; not an execution authorization |
| `POST_RUN_MANIFEST.json` | **HOLD_NOT_RUN** — no run results, no ledgers |
| `experiment_results.xlsx` | Audit/gate workbook; no financial results |
| MATLAB audit figures | 8 preflight HOLD audit figures (`Hold_Figure_01..08`); **not** the requested financial-performance figures |
| `scientific_working_paper.md`, `engineering_work_report.md`, `negative_results.md` | HOLD paper/report/negative record |
| `ledgers/` | No ledgers — F01 not executed |
| Evidence ZIP | Audit/code/docs only; raw market artifact excluded |

The eight financial figure classes required by the task were **not produced**: producing them without F01 would be fabrication. The eight delivered MATLAB figures are explicitly preflight audit figures.

## Minimal next experiment

1. Obtain a `data_sha256`-bound data-rights clearance and a real-market replay license for one frozen BTC dataset; record reviewer, license ID, effective interval and artifact SHA.
2. Re-run `preflight`; require PASS. Then freeze F01 protocol/code/input, run F01 only, and compare KHS raw replay vs KTB independent recomputation on the exact ledger.
3. Only after F01 real-evidence gate PASS may F02–F04 begin. Until then, keep all four stages HOLD.

No account, order, deployment, production service, E08/E09/JL_CUDA or live trading system was touched. All work is offline research and isolated audit.
