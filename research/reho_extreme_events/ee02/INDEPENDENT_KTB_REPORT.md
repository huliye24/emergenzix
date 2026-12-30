# EE02 independent verification (KTB-style) report

**Scope:** same-machine independent code-path verification of the EE02 calibrated predictions, threshold selection, calibration fits, metrics and H1–H4 decisions; this is not an external KTB or human review. The EE02-0 independent reproduction of EE01 is reported separately in `repro/REPRODUCTION_REPORT.md`.

## Result

- `scripts/verify_ee02.py`: **114/114 checks passed**.
- Checks include:
  - threshold selection on TUNE for all primary S01/S02 arms/calibrators;
  - raw labels reconstructed from SEALED trajectories;
  - independent primary C1/C2 refits for R0–R4 on CALIBRATION, compared with stored calibrated columns;
  - Brier/LogLoss/PR-AUC/Recall@5% recomputation vs `metrics_ee02.csv`;
  - independent 2,000-resample trajectory-cluster bootstrap for H1, H2 and H3;
  - H1/H2/H3/H4 decision consistency and EE02-0/freeze receipts.
- Max primary calibration refit discrepancy is below `1e-5` (tolerance) and metric differences below `1e-9`; H1/H2/H3 bootstrap point/CIs match the evaluation implementation within numerical precision.
- All primary systems have more than 30 sealed extreme processes (S01 524, S02 92, S03 151) and 100% paired coverage; `unknown_hold_ee02.csv` is empty for primary comparisons. C1/C2 calibration minimums were met.

## H decisions (as independently verified)

| Family | S01 | S02 | S03 source S01 | S03 source S02 |
|---|---|---|---|---|
| H1 | supported via R4; R3 fails | supported via R3 and R4 | — | — |
| H2 | supported (R1/R3, C1/C2) | supported via R3 only; R1 fails | — | — |
| H3 | — | — | supported via R3; R4 negative | supported via R3; R4 negative |
| H4 | rule passes but misses 98.6% events | rule passes but misses 83.5% events | — | — |

## Important audit finding and correction

During the audit, the constant R0 Platt calibration Newton Hessian was found to omit the sample count `N`, causing R0-C1 to output probability 1.0 and producing impossible diagnostic metrics (Brier 0.9678, log loss 26.74). This was corrected before the final CPU/evaluation run; the final R0-C1 S01 metrics are Brier 0.0311, log loss 0.1422, ECE 0.0004. The verifier independently refits every primary C1/C2 calibration, including the constant case, and passes. The correction is recorded in `RUN_MANIFEST.json` and the README; the final paper/report use corrected values.

## Caveats

- H4 is supported only by the pre-registered accepted-risk rule; the missed-event costs (S01 507/514, S02 76/91) make it operationally weak. This is reported prominently in the paper, report, workbook and JSON.
- H3 source R1/R2 threshold transfer yields mostly zero-alarm policies; H3 acceptance is based on R3 transfer and must be read with that baseline failure. R4 shows clear negative transfer.
- S03 threshold is taken from the frozen EE01 reference set; S03 target labels are evaluation-only. Real deployment would require an accessible reference set.
- EE02-0 is a post-hoc independent reproduction of EE01 and records its historical gap; EE01 PR #1571 remains separate.
- No real market data, trading-profit claim, live trading or production changes are involved.
