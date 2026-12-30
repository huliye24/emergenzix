# Reho BTC-D01 — data rights, temporal integrity and synthetic missing-data audit

**Date:** 2026-12-30 UTC. **Base:** PR #1580, commit `de90fb82`. **Status:** D01-A HOLD; D01-D and F01 NOT STARTED. No real-market training, replay, order, account, production or GPU action.

## Question

Can a rights-clear, leak-free, independently reproducible real BTC dataset be built for BTC-F01?

**Answer:** Not yet. No existing BTC dataset has a dataset-SHA256-bound rights clearance and real-market replay authorization. Public Binance provenance, KHS input hashes and “research data” labels are not authorization. F01 remains HOLD.

## Results

- **D01-A HOLD:** local 20,108 4h candidate; KHS 15,952 4h / 63,806 1h / 2,660 1d; KIL no raw BTC dataset. All research/model-training/automated-trading/commercial permissions are HOLD/unknown; no valid credential.
- **D01-B audit:** 20,108 bars → 32 continuous segments, 31 gaps >4h (max 60h), 11 `available_at > close_time` (max 14.6h); 220-bar warmup, 1-bar label horizon, 15,058 eligible observations; partition proposal only, not frozen.
- **D01-C synthetic-only:** complete/random-missing/contiguous-gap/delayed cases satisfy no duplicate decision, no future leakage, no erroneous fills, no forward-fill; random missing 5% or delay 1 bar drives almost all decisions UNKNOWN under the strict 220-bar contiguous warmup rule. This is synthetic invariant evidence, not real-market validity.
- **D01-D HOLD:** KHS/KTB same-hash independent verification not run; F01 preflight still returns exit 2/HOLD.

## Commands

```bash
python run_reho_btc_data_readiness.py --stage inventory
python run_reho_btc_data_readiness.py --stage rights-audit
python run_reho_btc_data_readiness.py --stage temporal-audit
python run_reho_btc_data_readiness.py --stage synthetic-gap-test
python run_reho_btc_data_readiness.py --stage verify
python run_reho_btc_data_readiness.py --stage report
```

## Deliverables

- `d01/data_rights_matrix.xlsx`, `d01/rights_clearance.json`
- `d01/audit/` (inventory, temporal metadata/segments/gaps/late events, partition proposal, synthetic results, verification)
- `d01/figures/` (4 MATLAB audit figures) and `d01/matlab/`
- `d01/reports/D01_Scientific_Report.pdf` and `D01_Work_Report.md`
- `d01/test_d01.py` (5 tests pass)
- No raw restricted BTC data is included in the evidence ZIP; only timestamp/availability metadata and audit artifacts.
