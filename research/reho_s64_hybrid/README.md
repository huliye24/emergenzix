# Reho S64-H01 v0.1 — Hybrid Temporal Intelligence (synthetic gated)

**Status:** H01-0 ledger KTB PASS; A0/A1/B/E run on 64 pilot + 64 independent final sealed synthetic worlds. **C (Chronos) and D (Reho+Chronos) are HOLD**: Chronos-3-base is cached with frozen hashes, but E08/E09 are active and no H01 GPU authorization exists; do not disturb E08/E09/JL_CUDA. B uses the transparent CPU `RehoStateFilter-H01-v0.1` proxy, not the E08 Reho checkpoint. No real BTC training/replay; D01-A rights remain HOLD.

## Commands

```bash
python run_s64_hybrid.py --stage preflight
python run_s64_hybrid.py --stage ledger-fixtures
python run_s64_hybrid.py --stage pilot
python run_s64_hybrid.py --stage freeze
python run_s64_hybrid.py --stage experiment --resume --max-hours 24
python run_s64_hybrid.py --stage verify
python run_s64_hybrid.py --stage report
```

## Key results

- H01-0: A0 `abs(entry-stop)` overstates remaining risk when the stop moves beyond entry; A1 separates remaining risk and locked profit. KTB recomputed 9/9 ledger rows.
- Final sealed (64 worlds): B vs A1 Brier 1.1331 vs 1.2498 (paired -0.1167, 95% CI [-0.1425,-0.0921]); net wealth 1.0160 vs 1.0066 (+0.0095 CI [0.0017,0.0179]); tail loss slightly worse. E has the best Brier 0.6039 and ECE 0.1727, but higher turnover and lower net wealth (0.7743).
- Trend retention remains ~0 for all groups; B does not beat the best probability baseline E. No evidence for Reho+Chronos; joint result `NOT_TESTABLE_JOINT`; no promotion.
- Test suite: `python -m pytest -q test_h01.py` → 6 passed. KTB receipt: PASS (synthetic only).

## Files

- `h01/S64_H01_Evidence.xlsx`
- `h01/reports/H01_Scientific_Report.pdf`
- `S64_H01_Work_Report.md`
- `S64_H01_PREREGISTRATION.md`
- `h01/figures/` 7 MATLAB figures; `h01/matlab/plot_h01.m`
- `h01/pilot_results.csv`, `h01/final_results.csv`, states, KTB receipt
- `S64_H01_Evidence_20261230.zip` public synthetic evidence

No exchange/account/order, no live executor, no production config or approval change, no real data download. Public repository contains synthetic research material only; original private source/config are not included.
