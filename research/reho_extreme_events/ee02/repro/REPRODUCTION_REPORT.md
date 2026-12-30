# EE02-0 independent reproduction report

**Target:** PR #1571, branch `research/reho-extreme-events-20261231`, head `4afa1060dd120d861865d02e8eb0a6ba0cabd7ee`.  
**Protocol:** `PREREGISTRATION_EE02-0.md` (new post-hoc reproduction protocol; EE01's original freeze remains untouched).  
**Result: PASS with explicit historical-gap note.** No EE01 artifact was modified, and PR #1571 was not merged.

## Frozen-artifact verification

- EE01 ZIP `REHO_EXTREME_EVENTS_EE00_EE01_v0.1.zip` SHA256 = `3062aeb146016385209c0fbc54805edb873719894e23e4971f5b4e5a28a6ccd5`; `testzip` = clean; ZIP contains 115 entries.
- ZIP `SHA256SUMS.txt` checked 114 entries: 114/114 match; no missing/mismatched entry. `DATA_MANIFEST`, `MODEL_MANIFEST`, `freeze_manifest`, `RUN_MANIFEST`, figure/Excel/paper files are included in the frozen ZIP manifest.
- PR #1571 checkout worktree has 70 files whose Git-blob hash differs from the Windows CRLF checkout; this is a line-ending artifact, not a data mutation. The ZIP is the authoritative reproduction artifact; all 114 ZIP hashes verify. This gap is recorded in `ee01_frozen_manifest.json` rather than hidden.
- Chronos-3-base snapshot `b65dbfd2bd25406babf520e5da5a13a5e94beca2`, config SHA256 `1ddbfda3...`, weights SHA256 `ff8ec060...` (946,782,092 bytes) verified on `kairos-r1`.
- 38,021 original eligible SEALED prediction rows; 410 event positives (S01 250, S02 93, S03 67).

## Independent CPU statistics

`repro_stats.py` (separate implementation; no import of EE01 scoring code) reproduces all 38,021 labels/current-state checks and metrics. 22/22 checks pass.

| Metric max absolute error (independent vs EE01) | Value |
|---|---:|
| Brier | 9.93e-17 |
| Log loss | 9.89e-17 |
| PR-AUC | 1.11e-16 |
| Recall at 5% FPR | 5.55e-17 |

H1 paired trajectory-cluster bootstrap (1,000 resamples, same fixed seed) reproduces EE01's point estimates and CIs exactly to numerical precision. S01 B3 remains better than Chronos-3-base; S02 Brier favours Chronos while log loss still has the EE01 divergence (0.00950 for B2 vs 0.02984 for Chronos). The reproduction does not change the EE01 H1 decision: available Chronos-3-base H1 is not supported.

## Independent GPU inference

A separate `repro_inference.py` reran the official `Chronos3Pipeline.predict_quantiles(..., aggregation="max")` on all 38,021 frozen contexts using the same quantile grid, context length, horizon, batch size and `cross_learning=False`. It completed in 47.4 s on the A10G and wrote a separate receipt, CSV and comparison table.

| System | Rows | Coverage | Max abs probability difference | Bound-status agreement |
|---|---:|---:|---:|---:|
| S01 | 7,600 | 100% | 0.0 | 100% |
| S02 | 15,211 | 100% | 0.0 | 100% |
| S03 | 15,210 | 100% | 0.0 | 100% |

The independent inference is bitwise-identical at the reported probability precision after CDF conversion (max absolute difference 0.0). Model load/run receipt includes snapshot and weight hash.

## Tests, MATLAB and figures

- EE01 test suite: `python -m pytest -q` → 6 passed.
- EE01 `MATLAB_MANIFEST.json`: 27 figure files and 12 frozen MATLAB input CSVs verified by SHA256; diary contains `REHO_EE_MATLAB_PLOTS_OK`.
- A fresh MATLAB R2023b (23.2.0.3097123, Update 11) re-render was run in an isolated directory on `moodify-cpu`; it completed all nine figures and wrote `REHO_EE_MATLAB_PLOTS_OK`. The original EE01 directory was not used as the output directory.

## Failures / deviations recorded

1. The first CPU statistics attempt failed on a dictionary key name (`logloss` vs `log_loss`) before writing any metric output; the script was fixed and the reproduction manifest was refreshed before independent inference. The old hash is recorded in `repro_code_history.json`.
2. The first manifest attempt was too strict about working-tree line endings; it was changed to verify the ZIP/SHA256SUMS authoritative artifact. The 70 CRLF Git-blob mismatches remain reported.
3. No EE01 numbers were edited. EE01's exact original freeze time and scripts are not claimed to have been frozen for EE02-0; this is explicitly a new post-hoc reproduction protocol.

**Conclusion:** EE02-0 success is a reproduction of EE01's computational evidence, not a new scientific result. It enables EE02-1; it does not assert that any EE02 hypothesis will pass.
