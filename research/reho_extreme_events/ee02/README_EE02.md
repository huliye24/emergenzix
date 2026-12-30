# Reho Extreme Events — EE02 Temporal Representation and Probabilistic Calibration (v0.2)

**Status: EE02-0 independent reproduction PASS; EE02-1 first real results executed; C1/C2/R4 available; no real-market claim.**  
**Target branch:** `research/reho-extreme-ee02-20261229` (separate from EE01 PR #1571; EE01 evidence untouched).  
**Question:** is Chronos's extreme-event limitation in representation, probability calibration, or system identifiability?

## EE02-0 independent reproduction

- Target: PR #1571, commit `4afa1060dd120d861865d02e8eb0a6ba0cabd7ee`; ZIP SHA256 `3062aeb146016385209c0fbc54805edb873719894e23e4971f5b4e5a28a6ccd5`.
- ZIP `testzip` clean; 114/114 SHA256SUMS entries pass; model snapshot/config/weights hashes verify.
- Independent CPU statistics: 38,021 rows, 410 events, 22/22 checks; max absolute metric error $\leq 1.1\times10^{-16}$; H1 bootstrap matches.
- Independent GPU inference: 38,021 rows, 47.4 s, max absolute probability/bound difference 0.0, coverage 100%.
- EE01 tests 6/6; 27 figure files and 12 MATLAB inputs hash-verified; isolated MATLAB R2023b rerun completed all nine figures.
- This is a post-hoc independent reproduction with a recorded historical gap; it does not alter EE01's original freeze. EE01 PR #1571 was not merged automatically.

## EE02-1 primary results (SEALED, L=64, h=16, 99%, clean nominal)

| | S01 | S02 |
|---|---|---|
| H1 representation | supported via R4 only (R3 fails) | supported via R3 and R4 |
| H1 R3-C1 vs R1-C1 relative Brier skill | -687.5% (CI [-870%, -556%]) | +79.5% (CI [69.5%, 88.0%]) |
| H1 R4-C1 vs R1-C1 | +77.0% (CI [65.9%, 85.3%]) | +54.2% (CI [37.5%, 69.6%]) |
| H2 calibration | supported for R1/R3 C1/C2 | supported only via R3 C1/C2; R1 fails |
| H3 cross-system | source R3 positive; R4 negative | source R3 positive; R4 heavily negative |
| H4 selective abstention | rule passes, but misses 98.6% of events | rule passes, but misses 83.5% of events |

Key interpretations:
1. **Representation vs native probability are different.** R4 (frozen official Chronos REG embedding + L2 logistic head) beats phase-space kNN R1 on both primary systems, but native Chronos max-quantile R3 is badly ranked on S01 (AP 0.410 vs R1 0.985) and cannot be repaired by calibration.
2. **Calibration helps, but is not universal.** On S01, R3 raw Brier 0.0706/ECE 0.1254/320 overconfident errors; C1 gives Brier 0.0238/ECE 0.0033, C2 Brier 0.0234. On S02 R3 C1 gives Brier 0.00045 vs raw 0.00167. S02 R1 C1 is only +3.4% (CI includes 0) and R1 C2 worsens log loss by 22.8%.
3. **Transfer is asymmetric.** R3 transfers positively to S03 from both source systems; R4 transfers negatively. Source R1/R2 thresholds produce zero-alarm transfer to S03; no target labels were used for target fitting. S03 threshold comes from the frozen EE01 reference set; deployment would require an established reference set.
4. **H4 is rule-supported but pragmatically weak.** At 80% coverage the accepted Brier risk drops dramatically, but 98.6% (S01) and 83.5% (S02) of extreme events are abstained. Do not read this as deployable early warning.

## New data and frozen contract

- Base seed `20270202`; S01/S02 256 each: 96 TRAIN / 48 TUNE / 48 CALIBRATION / 64 SEALED; S03 128 SEALED only.
- Primary: L=64, h=16, 99% threshold, clean nominal. Secondary one-factor: L=32/128; h=4/64; noise 0.25/0.50; mechanism S01 rho=26/30, S02 gamma=0.33/0.36.
- Thresholds: new TRAIN for S01/S02; frozen EE01 reference for S03 (23.219380; scale 1.883837); no S03 target labels for fitting.
- Sealed processes: S01 524, S02 92, S03 151; primary events 514/91/149; all exceed the pre-registered minimum 30. No post-sealed expansion.
- Arms: R0 historical frequency; R1 phase-space kNN; R2 multi-scale kNN; R3 native Chronos max probability; R4 frozen Chronos REG embedding + L2 logistic head. Calibration C0 raw, C1 Platt, C2 isotonic; C1/C2 fit on CALIBRATION; cutoffs selected on TUNE at 5% FPR.
- R4 is real: official Chronos-3.0.0 `embed()` was used with cached `amazon/chronos-3-base`; weights were frozen. R4 is not a substitute for an unavailable model. C0 Chronos-2 / C3-mini / fine-tuning are not part of EE02.

## Files

- `PREREGISTRATION_EE02-0.md`, `PREREGISTRATION_EE02.md`, `freeze_manifest.json`
- `paper/Reho_Extreme_Events_EE02_WorkingPaper_v0.2.pdf` (11 pp, 8 MATLAB figures)
- `report/Reho_EE02_中文报告_v0.2.pdf` (4 pp)
- `REHO_EXTREME_EVENTS_EE02_Results.xlsx` (13 sheets)
- `figures/Figure1..Figure8` (PDF vector / 600-dpi PNG / .fig / diary)
- `results/predictions_ee02_S{01,02,03}.csv` (unique-key wide tables with raw and calibrated probabilities)
- `results/metrics_ee02.csv`, `reliability_ee02.csv`, `risk_coverage_ee02.csv`, `lead_time_ee02.csv`, `h_decisions_ee02.json`
- `results/verification_ee02.json` (114/114 checks), `results/chronos_ee02_receipt.json`, R4 head NPZ files
- `repro/ee01_frozen_manifest.json`, `repro/repro_stats.json`, `repro/repro_inference.json`, `repro/REPRODUCTION_REPORT.md`, `repro/repro_verify.json`
- `models/` not needed; model provenance is in `chronos_ee02_receipt.json` and the frozen config.

## Reproduce (project directory `research/reho_extreme_events/ee02/`)

```text
python -m pytest -q
python scripts/simulate_ee02.py --config configs/ee02_v01.yaml
python scripts/run_chronos_ee02.py --config configs/ee02_v01.yaml   # GPU node kairos-r1
python scripts/run_cpu_ee02.py --config configs/ee02_v01.yaml
python scripts/evaluate_ee02.py --config configs/ee02_v01.yaml
python scripts/verify_ee02.py --config configs/ee02_v01.yaml
python scripts/export_workbook_ee02.py --config configs/ee02_v01.yaml
matlab: addpath('matlab'); reproduce_all_ee02('results','figures')
python scripts/prepare_matlab_ee02.py   # before MATLAB
python scripts/build_paper_ee02.py --config configs/ee02_v01.yaml
```

GPU run executed in the existing offline Chronos environment on `kairos-r1` (A10G; official Chronos 3.0.0; snapshot `b65dbfd2...`; weights `ff8ec060...`; 1,036 s within the 3,600 s budget; no service restart or preemption). MATLAB R2023b was run on `moodify-cpu` in an isolated directory.

## Honest implementation corrections recorded

- EE02-0 first CPU-stat script failed on a dict key before output; fixed before inference and recorded in `repro/repro_code_history.json`.
- EE02-1 CPU run initially hit a `kneighbors(n_jobs=...)` API error and a constant-calibrator summary attribute error; fixed and reran.
- During audit, R0's constant-probability Platt Newton Hessian was found to omit the sample count N, producing a 1.0 probability for R0-C1. It was fixed before the final CPU/evaluation run; `verify_ee02.py` independently refits every primary C1/C2 calibration and passes 114/114. This changed the R0-C1 diagnostics to Brier 0.0311/log loss 0.1422 on S01.
- Threshold selection was vectorized (same semantics) after an O(n^2) implementation was found; independent verification checks thresholds against TUNE.

No failed or HOLD arm was removed; EE02-0 historical gap, S03 threshold availability, H4 miss cost, and negative-transfer results are explicit.
