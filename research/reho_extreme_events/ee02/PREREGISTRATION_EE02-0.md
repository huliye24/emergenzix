# EE02-0 — Independent reproduction of EE01 (pre-reproduction protocol)

**Study:** Reho Extreme Events — EE02 Temporal Representation and Probabilistic Calibration.  
**Reproduction target:** PR #1571, branch `research/reho-extreme-events-20261231`, head commit `4afa1060dd120d861865d02e8eb0a6ba0cabd7ee` (EE00/EE01 first real results).  
**New protocol:** This is a new, independently frozen reproduction protocol created for EE02. It does not alter EE01's original freeze time, preregistration, commits, figures or scripts, and it does not claim EE01's original scripts were frozen as part of EE02. The EE01 evidence chain remains preserved on PR #1571.

## 1. Historical gap and independence

EE01 was executed as a first block with a single-seed Chronos-3-base zero-shot run and a same-machine verification path. The original EE01 froze its protocol before baseline/Chronos evaluation and recorded C0/C3-mini/C1/C2/H2/H3 as HOLD. EE02-0 is an independent re-execution designed after EE01 outcomes were known. Consequently it is a **post-hoc independent reproduction**, not a blind replication. We record this historical gap explicitly. No EE01 metric or frozen file may be changed to make the reproduction agree.

The reproduction reads the PR #1571 artifacts read-only. It writes only under `research/reho_extreme_events/ee02/repro/`. The EE01 ZIP SHA256 is expected to be `3062aeb146016385209c0fbc54805edb873719894e23e4971f5b4e5a28a6ccd5` (47 MB package; PR #1571). The expected EE01 head is `4afa1060dd120d861865d02e8eb0a6ba0cabd7ee`.

## 2. Pre-reproduction freeze checklist

Before any reproduction number is computed, the following are enumerated in `ee02/repro/ee01_frozen_manifest.json` with SHA256 and byte size:

1. every file in the EE01 commit tree under `research/reho_extreme_events/` (including raw NPZ data, contexts, config, thresholds, event statistics, simulation scripts, feature extraction, B0-B3 baselines, Chronos runner, scoring/evaluation, Bootstrap/statistics, MATLAB scripts and tests);
2. `REHO_EXTREME_EVENTS_EE00_EE01_Results.xlsx`, paper and Chinese report;
3. `DATA_MANIFEST.json`, `MODEL_MANIFEST.json`, `RUN_MANIFEST.json`, `results/freeze_manifest.json`, `results/verification_report.json`;
4. the EE01 ZIP and its `SHA256SUMS.txt`;
5. the Chronos-3-base cached model: snapshot `b65dbfd2bd25406babf520e5da5a13a5e94beca2`, config SHA256 `1ddbfda3e4cdd21e7c00868d15e23a2d4ae7ec2c6afef832cd487518b246322b`, weights SHA256 `ff8ec0605f8fa6114fa8b9a379a016babb547c7dada91c007ac9bea7643a8ccc` (946,782,092 bytes);
6. the reproduction scripts themselves (hashes recorded after they are written and before execution).

The freeze manifest is written before the independent inference/statistics runs. Any later failure is recorded as HOLD or an error receipt, not by silently editing the freeze.

## 3. Reproduction computation

A. **Package/data/config/model checks.** Verify ZIP SHA256 and ZIP test; verify all entries in `SHA256SUMS.txt`; verify `DATA_MANIFEST`/`freeze_manifest` hashes for frozen data, thresholds and event statistics; verify model weights/config SHA256 on `kairos-r1`; verify commit SHA. Record error/coverage for every check.

B. **Independent CPU statistics.** Using a separate implementation in `ee02/repro/repro_stats.py` (no import of EE01 metric functions), read EE01 raw sealed trajectories and frozen contexts/predictions. Reconstruct thresholds from TRAIN/reference, reconstruct labels and current-state exclusion, verify 38,021 paired rows, coverage by system, event counts, and recompute Brier, log loss, PR-AUC, recall at 5% FPR, H1 relative Brier skill and the paired trajectory-cluster bootstrap 95% CI. Compare numerically with EE01's `evaluation_sealed_metrics.csv`, `h1_decision.json` and `verification_report.json`; report maximum absolute error and comparison coverage. No new model selection.

C. **Independent Chronos inference.** In the authorized cached environment on `kairos-r1` (Chronos 3.0.0, torch 2.16.0+cu132, A10G, offline `HF_HOME`), rerun the official `Chronos3Pipeline.predict_quantiles(..., aggregation="max")` with the same 38,021 frozen contexts, 11 quantile levels, `cross_learning=False`, context length 256 and horizon 16. A separate implementation (`repro_inference.py`) computes threshold probabilities and bounds from the returned max quantiles. Compare per-row probabilities, bounds and bound-status coverage with EE01. Inference is not fine-tuning; no weights are changed. If the GPU is unavailable, the repro reports HOLD for the inference re-run and does not fake it.

D. **Baseline/Chronos script and test checks.** Run `python -m pytest -q` on the EE01 test suite from the PR tree. Verify that the MATLAB script and nine figure files are present with recorded hashes; a MATLAB re-render is attempted in an isolated copy if the licensed session is available. The original EE01 figure files are never overwritten.

E. **Report.** `ee02/repro/REPRODUCTION_REPORT.md` and JSON receipts report: exact SHA checks, CPU metric error/coverage, inference max absolute error/coverage, bootstrap error/coverage, tests, MATLAB status, failures/HOLDs, and whether the reproduction agrees with EE01 within pre-declared tolerances. Agreement tolerance: metric absolute error ≤1e-9 for deterministic metrics; bootstrap CI absolute error ≤1e-8 given the same fixed seed; inference mean absolute difference ≤1e-6 and probability-bound status agreement ≥99.9% (GPU nondeterminism is reported, not hidden).

## 4. Decision rule

If any required artifact fails SHA verification, if CPU metrics disagree beyond tolerance, if independent inference coverage is 0%, or if the reproduction cannot be completed within the authorized GPU window, the reproduction is **HOLD/FAIL** and PR #1571 is not merged automatically. A successful reproduction is a necessary input to the EE02-1 freeze, not a guarantee that any EE02 hypothesis will pass.
