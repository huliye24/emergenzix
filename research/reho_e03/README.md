# Reho E03 — State Identifiability and Boundaries of Conditional Scenario Generation

Frozen synthetic-only, CPU-only E03 experiment. Seed base 20261231; preregistration SHA-256 `7217e052ae12d840a17803226ea95a40e582570b11faa5ca79719b05cef893a3`.

## Decisions (sealed once)

- **H1 systematic decline: TRUE**; **H1 practical disappearance: FALSE** (base p=.025,σ=1 C-vs-B gain 24.16%, 15/16; p=.20,σ=1 -0.01%, 7/16; p=.025,σ=3 +5.37%, 12/16 still supported).
- **H2: FALSE** (G1/G2 timely correct 0/16 each; noise detectability strong).
- **H3: FALSE** (M2 stable wrong adaptation 2/16; structural POST gains 4.15%/0.93%/1.13%; always-adaptive G0 degradation 6.04% vs M2 1.58%).
- 25 grid cells: 7 SUPPORTED, 15 BELOW_PRACTICAL, 3 UNCERTAIN. Negative controls no false 5% advantage.

## Artifacts here

- `run_e03.py` — CLI (`preregister`, `develop --seed 20261231`, `freeze`, `sealed-test`); `test_e03.py` (12 tests); `verify_e03.py` (93 checks); `build_workbook.py`; `plot_e03.m`.
- `PREREGISTRATION.md`, `docs/research/REHO_E03_PREREGISTRATION.md`.
- `paper/Reho_E03_WorkingPaper_v0.1.pdf` (13 pages) and `paper/REHO_E03_WORK_REPORT.pdf` (Chinese, 2 pages).
- `REHO_E03_20261231_Results.xlsx` (21 sheets, Office checker pass); six MATLAB figures in `figures_matlab/`.
- `INDEPENDENT_REVIEW.md`, `verification_report.json`, `freeze_manifest.json`, `sealed_test_results.json`, `decisions.json`, `MATLAB_RUN_RECEIPT.json`, `FINAL_MANIFEST.json`.

Large raw data and all scenario paths remain in the local E03 workspace and cloud E03 deliverable directory (not committed here because the sealed path NPZ exceeds GitHub's single-file size limit). No E01/E02 data or code were modified. Computation: local CPU, Python 3.11.9/NumPy 2.4.6, develop 524.1 s + sealed 108.5 s = 632.6 s (<1800 s); peak RSS 325,768 KiB; no GPU; no real market data. Independent verification is same-machine/code-path, not external KTB or human review. #1562/#1563 remain open; E04 must pre-register and use new worlds.

## Full evidence release (large data)

The full 104-file E03 evidence package (raw trajectories, all scenario-path NPZ files, per-origin scoring, MATLAB figures, paper, report, Excel, verification and receipts) is attached to the GitHub Release:

- Release: https://github.com/huliye24/emergenzix/releases/tag/reho-e03-20261231-v0.1
- Package: `Reho_E03_Evidence_Package_v0.1.zip` (about 210 MB; SHA-256 `ba64d500c153df8ce0e1d9939c7e190551069b26e00f83b6f7129534921e60ec`)

The release is used because the full sealed path NPZ exceeds GitHub's 100 MB ordinary repository file limit. Small deliverables remain in this branch/PR #1570.


