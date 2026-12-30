# Engineering work report — Reho BTC Financial Validation v0.1 (HOLD)

## Scope and boundary

Implemented and audited the BTC-F stage runner, preflight gates, data provenance/quality audit, existing-contract audit, Excel audit workbook and MATLAB HOLD audit figures. F01 was not run because rights/replay/license gates are HOLD. F02–F04 were not started. No account, order, deployment, production service, E08/E09, JL_CUDA or live system was touched.

## Runner

`run_reho_btc_financial.py` implements the requested interface:

```bash
python run_reho_btc_financial.py --stage preflight
python run_reho_btc_financial.py --stage freeze
python run_reho_btc_financial.py --stage run --resume --max-hours 24
python run_reho_btc_financial.py --stage verify
python run_reho_btc_financial.py --stage report
```

It is a thin orchestrator over existing research contracts, not a new framework. `preflight` writes `audit/preflight_report.json` and returns 2 on HOLD. `freeze`, `run` and `verify` refuse to proceed unless preflight is PASS; in this package they return HOLD and create no ledger. The `run` path does not implement a bypass for rights/licensing. `report` writes `audit/report_state.json` with the HOLD answer.

## Preflight findings

| Gate | Status | Evidence |
|---|---|---|
| data_rights | HOLD | no SHA256-bound clearance |
| real_market_replay_license | HOLD | #1140 2026-12-28 review |
| referenced_gates | HOLD | #83/#1140/#955/#1463 OPEN |
| data_integrity | PASS_WITH_DECLARED_GAPS | 20,108 bars; 31 gaps >4h; 0 duplicates; 0 imputed; 11 late-availability rows |
| toolchain | PASS | Go 1.26.2; Python 3.11.9 |
| existing_modules | PASS_WITH_HOLD | #83/#1140/#1143 Go contracts present; #1463 benchmark absent |
| safety | PASS | offline audit only |
| disk | PASS | 539.5 GB free |

## Existing-contract audit

- `platform/core/historical/rheo_trend_baseline.go` SHA256 `f15e02fa…` and tests present.
- `platform/core/historical/btc_readiness.go` SHA256 `6af96fba…` and tests present.
- `platform/core/historical/rheo_belief.go` SHA256 `a5b52c06…` and tests present.
- `platform/core/historical/trend_persistence_benchmark.go` absent on this base; #1463 remains OPEN.
- Targeted `go test -count=1 ./historical -run 'TestRHEO|TestBTCReadiness'` passed (`ok`, 4.216 s). This is code-contract evidence only.
- Existing KRA/KHS/KTB/MATLAB/Python work is referenced, not copied into a new framework. No PR gate was changed.

## Data audit limits

The candidate data artifact is not committed to the package and is not redistributed. Its source/hash/coverage/quality facts are recorded in `data_provenance.json` and `audit/`. The audit does not imply rights clearance. The artifact has 31 declared gaps; future F01 must use gap-aware exclusions. A KTB pure-Python receipt independently reproduced SHA, row count, duplicate count and gap count from timestamp metadata; it grants no rights.

## Independent verification

`independent_verification/ktb_preflight_receipt.json`: host `kairos-ktb-01`; SHA match; 20,108 rows; 0 duplicates; 31 gaps >4h; 0 gaps <4h; PASS for audit facts only.

## Deliverable status

- `PRE_RUN_MANIFEST.json`: **HOLD_NOT_FROZEN** — protocol/code/input audit manifest only, not an execution authorization.
- `POST_RUN_MANIFEST.json`: **HOLD_NOT_RUN** — no run results.
- `experiment_results.xlsx`: audit workbook only.
- `ledgers/`: no ledgers.
- `figures/`: 8 preflight HOLD audit figures; requested financial figures not produced.
- `scientific_working_paper.md`, `negative_results.md`, this report.
- Evidence ZIP: code/docs/audit/figures; excludes raw market artifact.

## Next engineering action

Wait for data-rights clearance and real-market replay license. Then rerun preflight; only if PASS, freeze protocol/code/input and implement F01 baseline replay using the existing frozen contracts and complete ledgers. Do not tune thresholds or inspect sealed outcomes before that.
