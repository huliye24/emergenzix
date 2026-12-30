# EE03-A0 — EE02 evidence freeze and independent reproduction protocol

**Study:** Reho EE03-A. **Target:** EE02 PR #1575 / commit `ff46c10bf1fca11eb42994aab59a680629d6bbb2`, release `reho-ee02-20261230-v0.2`.  
**Nature:** New post-hoc reproduction protocol written for EE03-A. It does not change EE02's original freeze time, gate, data, predictions, or decisions.

## 1. Known historical limitation

EE02's `freeze_manifest.json` records only 4 code files (`ee02_common.py`, `freeze_ee02.py`, `run_chronos_ee02.py`, `simulate_ee02.py`) at protocol freeze. The final `CODE_MANIFEST.json` contains 22 code files, because calibration, evaluation, verification, figure, workbook and finalization code were added after that freeze. This is a real historical gap; the A0 reproduction does not relabel the final list as a pre-freeze list.

EE02's release ZIP is expected to have SHA256 `3f119d73b7e9c49beaf82cc6cbb54bccdc114f2c237896e6a9ec97bbb5f76532` (121,752,471 bytes). The release contains predictions and results, not raw Chronos embedding tensors. EE02's model is the cached `amazon/chronos-3-base` snapshot `b65dbfd2bd25406babf520e5da5a13a5e94beca2` with weights SHA256 `ff8ec0605f8fa6114fa8b9a379a016babb547c7dada91c007ac9bea7643a8ccc`; no weights were changed.

## 2. New reproduction freeze

Before executing A0, `ee03a/repro/ee02_manifest.json` enumerates SHA256 and byte sizes of every file in the EE02 release ZIP, the fixed check script, the model hashes, Python/torch/Chronos versions, and the execution environment. The complete release code, including all 22 final code files and prediction/scoring/MATLAB scripts, is listed in the new freeze; this is a new EE03-A0 freeze, not a retroactive EE02 freeze. The reproduction reads EE02 artifacts read-only and writes only under `research/reho_ee03a/repro/`.

## 3. A0 computations

1. Verify release ZIP SHA256 and `testzip`; verify every entry of its `SHA256SUMS.txt`; verify EE02 `PACKAGE_RECEIPT.json`, `MODEL_MANIFEST.json`, `freeze_manifest.json` history and model snapshot/weights/config hashes.
2. Enumerate and hash all EE02 scripts (including `run_cpu_ee02.py`, `evaluate_ee02.py`, `verify_ee02.py`, `prepare_matlab_ee02.py`, `build_paper_ee02.py`, MATLAB script and tests), data, thresholds, predictions, and model head files.
3. Independently recompute EE02 key primary metrics from frozen predictions and labels with a new implementation (no import of EE02 scoring/evaluation functions): Brier, Log Loss, Average Precision, Recall at the TUNE-selected 5% FPR cutoff, and H1/H2/H3/H4 point decisions for the primary SEALED comparisons. Reconstruct labels from EE02 SEALED trajectories and thresholds; verify row counts/coverage per system.
4. Report value error and coverage separately for (a) SHA verification, (b) CPU metric recomputation, and (c) label/coverage reconstruction. No new Chronos inference is performed in A0 because EE03-A does not have an approved new GPU window; the existing EE02 independent inference receipt (38,021 rows, 47.4 s, max difference 0.0) is cited as historical evidence, not re-generated.
5. Run EE02's test suite from the frozen source if available; record test count and result. MATLAB re-render is not required for A0; the existing MATLAB manifest and figure hashes are checked.

## 4. Decision

A0 passes only if ZIP/SHA verification is exact, all required files are enumerated, independent primary metrics agree with EE02 within numerical tolerance, and label/coverage reconstruction covers all primary SEALED rows. Failures are recorded as FAIL/HOLD; no EE02 number is edited. A0 does not merge PR #1575 and does not assert any new scientific result.
