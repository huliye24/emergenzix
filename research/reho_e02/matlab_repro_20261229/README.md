# Reho E02 — MATLAB reproduction edition (2026-12-29)

This directory contains the independent cloud reproduction and MATLAB re-rendering of the frozen Reho E02 v0.1 evidence package.

- Original archive (byte-identical): `../Reho_E02_完整科研证据包_v0.1.zip`
- Archive SHA-256: `64419c4c1265035bed8414ef4d3c0fea7f76cd64dbd4d02ee3dd8198eef10e98`
- Cloud archive: `/home/ubuntu/reho-research-staging/e02-archive/`
- Cloud reproduction: `/home/ubuntu/reho-research-staging/e02-repro-20261229T1345Z/`
- Cloud deliverables: `/home/ubuntu/reho-research-staging/e02-deliverables/`

## Reproduction result

- 112 worlds, 35,840 observations, 1,008 origins, 4,032/4,032 model-arm scores, zero failures.
- Python 3.12.3 / NumPy 1.26.4 on cloud CPU; single core, 1 GiB address-space limit, 600 s timeout.
- Wall time 12.329 s; peak RSS 182,224 KiB (historical archive: 35.505 s / 175,816 KiB).
- Frozen threshold 1.9398068444915886 vs historical 1.93980684449173 (abs diff 1.41e-13).
- Alert summaries and all text fields identical; maximum Energy Score difference 2.37e-10.
- H1 and H2 remain **NOT SUPPORTED** in both historical and reproduction runs.

## MATLAB

The archived `plot_e02.m` was run in MATLAB R2023b Update 11 (23.2.0.3097123) on `moodify-cpu` against the reproduced CSVs. Output marker: `REHO_E02_MATLAB_PLOTS_OK`. The four figures in `figures_matlab/` are actual MATLAB outputs. See `MATLAB_RUN_RECEIPT.json`, `figures_matlab/matlab_run.log`, and `reproduction_verification.json`.

## Files

- `Reho_E02_WorkingPaper_v0.1_MATLAB_Reproduction.pdf` — 10-page working paper with MATLAB figures and reproduction section.
- `REHO_E02_MATLAB_REPRODUCTION_REPORT.pdf` / `.md` — Chinese reproduction work report.
- `figures_matlab/` — four MATLAB PNGs and MATLAB diary log.
- `MATLAB_RUN_RECEIPT.json`, `reproduction_verification.json`.

No real financial data, GPU, trading accounts, orders, schedule changes or production modifications were involved. Issues #1562 and #1563 remain open.
