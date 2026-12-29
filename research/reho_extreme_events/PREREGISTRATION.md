# Reho Extreme Events v0.1 — Pre-registration

## 0. Scope and status

Synthetic nonlinear-dynamical-system study. First execution block: **EE00 (data/validation/freeze)** and **EE01 (traditional baselines and available zero-shot Chronos baseline)**. No real market data, no trading account, no production change, no Chronos fine-tuning was executed in this block. Model/hardware limitations are recorded as HOLD, not replaced with fabricated results.

Seed base: `20270101`. Protocol frozen after EE00 simulation/verification and before any baseline or Chronos test-set evaluation. Code, config, data hashes and pre-registration hash are in `results/freeze_manifest.json` and `DATA_MANIFEST.json`.

## 1. Mathematical target

Systems: `dX/dt = F(X,t; theta)`, observation `y(t) = g(X(t)) + eps(t)`. Future h-step maximum `M(t,h)=max(y(t+1),...,y(t+h))`; extreme event `E(t,h)=1[M(t,u)>u]`. Primary estimand `P(E(t,h)=1 | H_t)`. Primary context `L=256`, `h=16`, upper 99% threshold; 95% sensitivity. No future labels/values in H_t. Pre-warning samples exclude the currently extreme state (`y(t) > u` at the origin) and require a matured future label. Repeated crossings separated by less than `gap=16` steps are one extreme process; event-process counts are reported for adequacy and never used to drop failed samples.

## 2. Systems, data, and leakage contract

- **S01 Lorenz-63**: sigma=10, rho=28, beta=8/3; RK4 dt=0.01; burn-in 2000 steps; 4096 observed z values per trajectory; random normal initial conditions; seed-isolated.
- **S02 forced Duffing**: x''+delta x'+alpha x+beta x^3=gamma cos(omega t), delta=0.2, alpha=-1, beta=1, gamma=0.3, omega=1.2; RK4 dt=0.01; burn-in 5000; observable |x|; 4096 values. Actual dynamics (Lyapunov estimate) is verified/reported, not assumed chaotic.
- **S03 Lorenz-96**: N=40, F=8; RK4 dt=0.01; burn-in 5000; observable mean energy `mean_i x_i^2`, local x_1 also stored; 4096 values; 32 isolated reference trajectories + sealed test; reference and sealed seeds separated; S03 never participates in fine-tuning.
- S01/S02 splits: TRAIN 64, VALID 32, SEALED 32. S03: REFERENCE 32, SEALED 32 initially. Fixed seed streams use `SeedSequence([20270101, system_code, split_code, trajectory_index])`; no random splitting of windows.
- Thresholds/scales: clean TRAIN (S01/S02) or clean REFERENCE (S03), 95% and 99% quantiles; sealed never used for thresholds/scale. Main test clean (`noise=0`); deterministic sealed noise variants (0.1/0.25/0.5 x reference/train observation std) are generated for future EE05 and are not used in EE01.
- Sealed event-count expansion: triggered only when distinct q99 event processes <50, full sealed event trajectories <12, primary eligible event windows <50, or primary event trajectories <12; add 32 independent sealed trajectories (new indices/seeds), maximum 64; trigger uses event labels only, never model outcomes. Actual EE00 trigger: S01 no expansion (32 trajectories, 272 processes, 250 primary eligible events); S02 expanded once (32→64, 98 processes, 93 primary events); S03 expanded once (32→64, 73 processes, 67 primary events).
- Numerical verification: same-state dt-halving on short 1.0-time-unit window, long-term train/reference vs sealed distribution comparison, Lyapunov estimates, threshold/event/data integrity. Results saved in `data/frozen/simulation_verification.json`; all checks pass in EE00.

## 3. EE01 models and availability

Traditional baselines (fit/calibrated on TRAIN/reference only; strongest selected on VALID for S01/S02):
- **B0**: TRAIN event frequency constant probability (empirical distribution baseline).
- **B1**: AR(1) residual circular-block bootstrap (64 paths; block length 4; event probability over bootstrap maxima).
- **B2**: causal context features (`last,mean,std,q05,q50,q95,max,lag1_acf,slope,range`) + L2 logistic regression (C=1.0), fit on TRAIN origins.
- **B3**: phase-space delay-embedding kNN (dim 3, delay 4, k=50), local event probability from TRAIN/reference origins.

Chronos:
- **C3_mini (requested `amazon/chronos-3-mini`)**: **HOLD** — no cached weights and no network on `kairos-r1`; not substituted or fabricated.
- **C3_base_available (`amazon/chronos-3-base`)**: cached official Chronos-3 checkpoint; zero-shot; official API `predict_quantiles(..., aggregation="max")`; `cross_learning=False`, context 256, horizon 16; quantile grid 0.01..0.99 plus 0.995/0.999. This is reported as **C3-available / Chronos-3-base** and is the available Chronos-3 model for exploratory H1; it is not mislabeled as C3-mini.
- **C3_large_available (`amazon/chronos-3-large`)**: cached but not run in EE01 (budget); HOLD/NOT_RUN.
- **C0 (`amazon/chronos-2`)**: **HOLD** — no weights, no network; EE01 C0 not run, no fake Chronos-2 results.
- **C1/C2 (Chronos-2 fine-tune / frozen encoder head)**: **HOLD** — EE02 not executed; no Chronos-2 weights/fine-tune budget in this block.
- Chronos event probability: use the max-aggregation quantile CDF; linear interpolation within the available grid; outside [q_min,q_max] report probability bounds (and midpoint for Brier only, bounds saved). Never combine independent marginal time-step probabilities into a joint event probability.

## 4. Primary evaluation and metrics

Primary test: S01/S02/S03 SEALED, clean, L=256,h=16,99%, all non-overlapping future windows `start=L+k*h`; context `y[start-L:start]`, future `y[start:start+h]`; origin `start-1`; exclude origin if current observation > threshold; require `start+h<=4096`. Metrics: Brier Score, relative Brier Skill `1 - BS_model/BS_baseline`, log loss (clipped 1e-12), PR-AUC, recall at 5% false-positive budget, lead time, tail pinball for 95/99% max quantiles, interval coverage/width, true event count, event base rate, full paired coverage and compute cost. Cluster bootstrap 95% CI by trajectory (1000 resamples, fixed seed 20270201); no dropped failures. 95% thresholds, other L/h horizons and noise levels are exploratory for first version.

**H1 (available Chronos-3)**: for S01 and S02 separately, C3_base zero-shot relative to the VALID-selected strongest traditional baseline on SEALED has relative Brier Skill >=5% and paired trajectory-bootstrap 95% CI lower >0. Exact C3-mini H1 is HOLD. H1 is not supported if either primary system fails.
**H2**: HOLD (Chronos-2 weights/fine-tune unavailable; EE02 not executed).
**H3**: HOLD (fine-tuned cross-system transfer not executed; S03 zero-shot is exploratory only).
No claim of real-market or financial benefit. Any result with insufficient events, missing weights, or failed interface is reported as HOLD/INSUFFICIENT, not success.

## 5. Execution, compute and provenance

Actual first-version execution commands (run in `research/reho_extreme_events/`):
`python -m pytest -q`; `python scripts/preflight.py --config configs/ee_v01.yaml`; `python scripts/simulate.py --config configs/ee_v01.yaml`; `python scripts/verify_simulation.py --config configs/ee_v01.yaml`; `python scripts/freeze_protocol.py --config configs/ee_v01.yaml`; `python scripts/run_baselines.py --config configs/ee_v01.yaml`; `python scripts/run_chronos.py --config configs/ee_v01.yaml --mode zero-shot`; `python scripts/run_chronos.py --config configs/ee_v01.yaml --mode finetune` (expected HOLD); `python scripts/evaluate.py --config configs/ee_v01.yaml --split sealed`; `python scripts/verify_results.py --config configs/ee_v01.yaml`; `python scripts/export_workbook.py --config configs/ee_v01.yaml`; MATLAB R2023b `reproduce_all`; `python scripts/build_paper.py --config configs/ee_v01.yaml`.

All stages record UTC, command, git SHA, config/model hashes, wall time, peak RSS, exit code, logs and artifacts. CPU-only data/baselines; Chronos inference in the isolated cached model environment on `kairos-r1` (A10G, 23 GB; no service restart, no preemption, within budget; exact command/receipt in RUN_MANIFEST). E01/E02/E03 are untouched. #1562/#1563 remain open. Fine-tuning, Chronos-2 and C3-mini remain HOLD.
