# Reho Extreme Events Research Program — EE00/EE01 v0.1

**Status: first real research block executed (EE00 + EE01); EE02–EE08 not executed; unavailable models are HOLD.**

This directory is the standalone package for the working paper **Learning Extreme Events in Nonlinear Dynamical Systems with Time-Series Foundation Models**. It uses synthetic nonlinear dynamical systems only. No real market data, trading-profit claim, production deployment, or live-service change is included.

## Headline results (SEALED, clean, L=256, h=16, 99%)

| System | VALID-selected baseline | Brier (baseline) | Brier (Chronos-3-base) | Relative Brier skill (95% cluster CI) |
|---|---|---|---|---|
| S01 Lorenz-63 | B3 phase-space kNN | 0.00559 | 0.01546 | -176.3% (-223.3%, -142.0%) |
| S02 forced Duffing | B2 logistic | 0.00276 | 0.00221 | +20.1% (8.0%, 29.0%) |
| S03 Lorenz-96 | B0 descriptive reference | 0.00439 | 0.00231 | exploratory only |

- **H1 available Chronos-3-base:** **NOT SUPPORTED** because S01 fails while S02 passes; the pre-registered rule requires both.
- **H1 exact requested Chronos-3-mini:** **HOLD** (not cached, no network). C3-base is an available official Chronos-3 checkpoint, not mislabeled as the mini.
- **H2 (Chronos-2 fine-tune), H3 (fine-tuned transfer): HOLD.** C0 Chronos-2, C1, C2, C3-large are HOLD/NOT_RUN.
- **S03 zero-shot** is exploratory only (H3 not claimed).
- **S02 numerical diagnostic:** Lyapunov estimate 0.024, weakly positive; not described as strongly chaotic.

## Frozen data (EE00)

| System | TRAIN/REF | VALID | SEALED | q99 processes | Primary eligible events |
|---|---|---|---|---|---|
| S01 | 64 | 32 | 32 | 272 | 250 |
| S02 | 64 | 32 | 64 | 98 | 93 |
| S03 | 32 | — | 64 | 73 | 67 |

S02 and S03 were expanded once by the pre-registered event-count-only rule (S02 primary events 46<50; S03 initial processes <50). Step-halving, short-window, long-time distribution, Lyapunov, threshold and label checks pass. Noise variants are stored for future EE05; no noise/horizon performance was computed in EE01 (Figure 6 is explicitly HOLD).

## Reproduce

From this directory (`research/reho_extreme_events/`):

```text
python -m pytest -q
python scripts/preflight.py --config configs/ee_v01.yaml
python scripts/simulate.py --config configs/ee_v01.yaml
python scripts/verify_simulation.py --config configs/ee_v01.yaml
python scripts/freeze_protocol.py --config configs/ee_v01.yaml
python scripts/run_baselines.py --config configs/ee_v01.yaml
python scripts/run_chronos.py --config configs/ee_v01.yaml --mode zero-shot
python scripts/run_chronos.py --config configs/ee_v01.yaml --mode finetune
python scripts/evaluate.py --config configs/ee_v01.yaml --split sealed
python scripts/verify_results.py --config configs/ee_v01.yaml
python scripts/export_workbook.py --config configs/ee_v01.yaml
python scripts/build_paper.py --config configs/ee_v01.yaml
```

Chronos zero-shot must run in the existing isolated environment on `kairos-r1`:
`/home/ubuntu/emergenzix-chronos-v3/.venv/bin/python`, with `HF_HOME=/home/ubuntu/emergenzix-chronos-v3/hf-cache`, `HF_HUB_OFFLINE=1`; cached `amazon/chronos-3-base`; official `chronos-forecasting` 3.0.0; `aggregation="max"`. The executed run took 29.3 s for 38,021 sealed origins on an A10G. Do not install/replace weights or restart services.

MATLAB R2023b interactive licensed session generated the nine figures:
`addpath('matlab'); reproduce_all('results','figures')`.
The script reads frozen `results/matlab_data/*.csv` and writes vector PDF, 600-dpi PNG, `.fig` and diary. Figure 6 is HOLD because EE05 was not executed.

## Key files

- `paper/Reho_Extreme_Events_WorkingPaper_v0.1.pdf` (English working paper)
- `report/Reho_EE00_EE01_中文报告_v0.1.pdf` (Chinese report)
- `REHO_EXTREME_EVENTS_EE00_EE01_Results.xlsx` (15-sheet workbook)
- `figures/Figure1..Figure9` (PDF/600-dpi PNG/fig)
- `results/chronos_predictions_sealed.csv`, `results/chronos3_base_quantiles_S*.npz`
- `results/evaluation_sealed_metrics.csv`, `results/h1_decision.json`, `results/verification_report.json`
- `DATA_MANIFEST.json`, `MODEL_MANIFEST.json`, `RUN_MANIFEST.json`, `results/freeze_manifest.json`, `CODE_MANIFEST.json`, `MATLAB_MANIFEST.json`

## Scope and honesty constraints

EE03–EE08 are not executed. There is no Chronos-2/C3-mini/fine-tuning result. No real-market or trading-profit claim is made. Failed hypotheses and missing models are reported as NOT SUPPORTED/HOLD, not filtered out. Full limitations are in the paper and Chinese report.
