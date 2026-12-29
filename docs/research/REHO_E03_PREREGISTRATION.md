# Reho E03 v0.1 — State Identifiability and Boundaries of Conditional Scenario Generation

Frozen protocol, 2026-12-29 (seed base 20261231). Synthetic-only; CPU-only; no real market data, no GPU, no Chronos training, no trading account, no live/order interfaces, no change to E01/E02 evidence, schedules or PR gates. This protocol is written before any E03 official data generation or fitting. An engineering pilot with a non-official seed (777) was used only to test code paths and was not used for any reported E03 result; the official seed 20261231 is not used until this protocol is frozen.

## 0. Questions and primary hypotheses

- **H1**: as state persistence weakens and observation noise increases, the conditional scenario advantage of the Reho-style filtered HMM disappears systematically. H1 is answered by the experiment-1 grid and two pre-defined direct contrasts.
- **H2**: a causal mechanism diagnostic can separately identify transition-dynamics change, observation-noise change and state-information loss, while reserving UNKNOWN when evidence is insufficient.
- **H3**: selective adaptation/abstention is safer than continuous adaptation and still improves structural-change paths while protecting stable systems.

Negative results are retained. The goal is a validity boundary map, not forcing a model win.

## 1. Experiment 1 — state identifiability grid

### 1.1 Data generating process

Two latent states `S_t in {-1,+1}`, initial state uniform. Symmetric switch probability `P(S_t != S_{t-1}) = p`. Observation `y_t = mu * S_t + epsilon_t`, `epsilon_t ~ N(0, sigma^2)`; `mu = 0.8`. Here `y` is the state-dependent increment and future joint paths are cumulative sums of future `y`, standardized by each group's TRAIN standard deviation. Prefixes give horizons 4, 16 and 32; 16 is primary.

Grid: `p in {0.025,0.05,0.10,0.20,0.50}` (expected persistence `1/p in {40,20,10,5,2}`) x `sigma in {0.5,1,2,3,5}` = 25 groups. Three independent negative controls: `mu=0, sigma=1, p in {0.025,0.20,0.50}`. Total 28 groups.

Each group has 40 independent trajectories of 320 steps: TRAIN 16, VALID 8, SEALED 16. Total trajectories 28*40=1120; observations 28*40*320=358,400. Each trajectory has origins `63,95,127,159,191,223,255,287`; origin is the last observed time index; the 64-step context is `y[origin-63:origin+1]`, the future is `y[origin+1:origin+1+h]`. Each origin uses 64 joint scenarios of length 32; 4/16/32 are prefixes of the same paths. Sealed paired prediction origins: 28*16*8=3584.

Seeds: base 20261231. Trajectory streams use `SeedSequence([20261231, 1, split, group_index, local_index])`, split 0/1/2 = TRAIN/VALID/SEALED, local index within split. Scenario streams use `SeedSequence([20261231, 1, 900, group_index, trajectory_index, origin_index, code])` with codes A=1, B=2, C/D=3 (paired), REF=5. No E01/E02 sealed data are used. True labels/parameters never enter fitting or filtering.

### 1.2 Arms

- **A — IID random walk**: pooled TRAIN increment mean and sample variance; 32 i.i.d. Gaussian increments, cumulated and standardized.
- **B — empirical paths**: all contiguous 32-step windows of the 16 TRAIN trajectories; 64 windows sampled uniformly with replacement, cumulated and standardized.
- **C — TRAIN unsupervised HMM + causal filtering**: two-state tied-variance HMM fitted on TRAIN observations only; 4 deterministic initializations `(p_stay, mean_sep) = (0.5,0.5),(0.5,1.0),(0.9,1.0),(0.98,1.0)`, maximum 300 EM iterations, tolerance 1e-8, one transition pseudo-count per cell, state labels ordered by mean, highest TRAIN log-likelihood retained. Filter starts from the fitted stationary distribution and conditions on the 64-step context; scenarios sample the current-state posterior and then fitted transitions/emissions for 32 steps.
- **D — same HMM without current-history conditioning**: identical C parameters and scenario mechanism, but current-state distribution is the fitted stationary distribution; C and D use the same RNG stream (paired).
- **REF — mathematical reference**: true current state, true transition and emission parameters; same scenario routine; excluded from all rankings and decisions.

C is fitted separately for every grid/negative group using only that group's TRAIN. The true p/sigma/labels are never supplied to C. No winner selection on SEALED.

### 1.3 Metrics and grid decisions

Primary metric: 16-step Energy Score on the joint cumulative standardized path, lower is better, using the unbiased off-diagonal pair term:
`mean_m ||x_m-y|| - sum_{m != n} ||x_m-x_n|| / (2*M*(M-1))`, `M=64`.

Also recorded: 4/16/32 ES, empirical 90% pointwise coverage and width, current-state probability Brier score, state-probability calibration bins, and Brier scores for two separate future events at each horizon: (i) at least one state switch and (ii) endpoint state different. C/D/REF predictions use posterior current state and fitted/true transition matrix; A/B have no state prediction.

Per grid/negative group and horizon, relative gain is `1 - mean(ES_C)/mean(ES_B)`; wins are counts of sealed trajectories where mean ES_C16 < mean ES_B16. Paired trajectory bootstrap uses 10,000 resamples with fixed seed `20261231 + 10000 + 100*grid_index + horizon`; C-vs-D paired bootstrap uses `20261231 + 20000 + grid_index`.

For each of the 25 grid cells (not negative controls), at horizon 16:
- **SUPPORTED**: mean C-vs-B gain >= 5%, at least 12/16 sealed trajectories improve, and bootstrap 95% CI lower bound > 0.
- **BELOW_PRACTICAL**: bootstrap 95% CI upper bound < 5%.
- **UNCERTAIN**: otherwise.
Cells are described independently; no multiple-comparison-adjusted population claim. Negative controls are never counted as model successes; any negative control satisfying the numeric SUPPORTED rule is flagged as a false-advantage caution. Heatmaps use 4/16/32 ES gains and preserve discontinuities/counterexamples.

**H1 direct contrasts** (pre-defined, 16-step ES):
- fixed `sigma=1`: `p=0.025` vs `p=0.20`;
- fixed `p=0.025`: `sigma=1` vs `sigma=3`.

For each contrast, `delta = gain(base) - gain(stressed)`, with 10,000 independent-cell trajectory bootstrap resamples (seed `20261231+30001` for fast contrast, `+30002` for noise contrast). H1 decision:
- `H1_base_supported`: the `(p=0.025, sigma=1)` cell is SUPPORTED.
- `H1_systematic_decline_supported`: base supported, both delta point estimates > 0 and both 95% CI lower bounds > 0.
- `H1_practical_disappearance_supported`: systematic decline plus both stressed cells (`p=0.20,sigma=1` and `p=0.025,sigma=3`) are BELOW_PRACTICAL.
Both H1 outcomes are reported; partial/decline-only results are not described as complete disappearance.

## 2. Experiment 2 — separating transition, noise and information failure

### 2.1 New independent trajectories and injections

Stable reference: `p01=p10=0.025`, `mu=0.8`, `sigma=1`. Stable TRAIN: 24 worlds; stable VALID: 16 worlds; SEALED: eight groups x 16 fresh 320-step worlds (128 sealed trajectories, 40,960 sealed observations). No E01/E02 sealed data. Trajectory seeds `SeedSequence([20261231, 2, split, group_index, local_index])` (TRAIN split0 group0, VALID split1 group0, SEALED split2 groups 0..7). True change time, mechanism label and latent states never enter fitting, diagnostics or adaptation.

Injection at t=160 (zero-based; state at t=160 already follows the injected transition/emission mechanism), sustained unless stated:
- G0 stable: no change.
- G1 fast transition: `p01=p10=0.20`.
- G2 asymmetric transition: `p01=0.15, p10=0.01` (p01 is down->up; p10 is up->down).
- G3 sustained measurement noise: `sigma=3`.
- G4 transient noise: `sigma=5` for t=160..175 inclusive (16 steps), then back to `sigma=1`.
- G5 state information removed: `mu=0`.
- G6 combined: `p01=p10=0.20` and `sigma=3`.
- G7 heavy tail: standardized Student-t with 3 degrees of freedom (`t3/sqrt(3)`), `sigma=1`, for t>=160; Gaussian before.

Forecasts use a 96-step context, origins `95,111,127,143,159,175,191,207,223,239,255,271,287,303`, future horizon 16, 64 joint scenarios, cumulative standardized by the stable TRAIN scale. PRE origins <=143, CROSS=159, POST >=175. Each sealed origin is scored for all arms; abstention/fallback paths are still scored; selected-subset scoring is forbidden.

### 2.2 M0 / M1 / M2 definitions

- **M0 — frozen rolling NLL monitor**: stable two-state symmetric HMM fitted on stable TRAIN by 40 EM iterations; causal one-step predictive NLL; rolling mean of latest 16 NLL; eligible from t>=95; threshold = maximum over the 16 stable VALID worlds of each world's maximum rolling NLL after t>=95. M0 alerts if rolling NLL > threshold. For the M0-gated forecast arm, the causal gate at origin uses the flag at t=origin (last observed time); if not eligible the gate is false.
- **M1 — causal mechanism diagnostic**: at each origin, using only `y[origin-95:origin+1]` (96 observations):
  - fit the local two-state asymmetric tied-variance HMM initialized from the frozen stable HMM, exactly 10 EM iterations, transition pseudo-count 10 weighted by stable `p`, p01/p10 clipped [0.005,0.5], mu>=0, variance>=1e-8;
  - compute local transition features: `p_mean=(p01+p10)/2`, `asym=|p01-p10|`, local `mu_hat`, `sigma_hat`, residual excess kurtosis;
  - compute recent-32 descriptive features: sample mean, absolute mean, variance, lag-1 autocorrelation, raw excess kurtosis (only observations up to origin);
  - classify with deterministic rules and thresholds calibrated ONLY on the 16 stable VALID worlds x 14 origins (`VALID` stable global maximum for upper features, global minimum for lower features): `p_thr=max(p_mean)`, `asym_thr=max(asym)`, `var_w_thr=max(recent_var)`, `absmean_w_thr=min(recent_absmean)`, `kurt_w_thr=max(recent_kurt)`, plus local `sigma_thr`, `mu_thr`, `kurt_thr` stored for audit. A mechanism flag is set only when its feature is strictly beyond its frozen threshold:
    - `lost`: recent_absolute_mean < absmean_w_thr;
    - `heavy`: recent_kurt > kurt_w_thr;
    - `fast`: p_mean > p_thr;
    - `asym`: asym > asym_thr;
    - `noise`: recent_var > var_w_thr.
  - deterministic label priority: if `lost` with any other flag, or `heavy` with fast/asym/noise -> `UNKNOWN`; if asym+noise or fast+noise -> `COMBINED`; else asym -> `ASYM`; fast -> `FAST`; noise -> `NOISE`; lost -> `SIGNAL_LOSS`; heavy -> `HEAVY_TAIL`; otherwise `STABLE`. If local fit is nonfinite, base parameters are used, the row is marked FALLBACK, and a failure record is retained.
  - confidence is the maximum normalized positive feature exceedance; structural confidence is `max(0, (p_mean-p_thr)/p_thr, (asym-asym_thr)/asym_thr)`.
- **M2 — M1 + selective adaptation/abstention**: at each origin, if the M1 label is in `{FAST,ASYM,COMBINED}`, use the local asymmetric HMM fitted from the same context (posterior conditioned on context; 64 scenarios) and adapt; otherwise abstain and use the frozen stable-HMM forecast. All origins, including fallbacks, are scored. The always-adaptive comparison arm refits/uses the local HMM at every origin.

Reference arm for forecast contrasts is frozen stable HMM (`B_frozen`); always-adaptive (`C_always_adaptive`), M0-gated and M2-selective are compared. C and selective arms reuse the same paired adaptive RNG for the adaptive path at a given origin; fallback uses the frozen path.

### 2.3 M0/M1/M2 evaluation

- M0 alert summary per group: any alarm, pre-onset alarm, timely detection in t=160..191, late first alarm, miss, delay; all denominators retained.
- M1/M2 diagnostic scores at sealed trajectory level: post-majority label (over origins >=175; ties -> UNKNOWN), timely labels at origins 175 and 191 (the two post origins within 32 steps of the change), UNKNOWN rates, coverage, structural false-confident rates, confusion matrix.
- **H2** is supported iff:
  1. G1 has >=12/16 trajectories with timely correct label FAST (at origin 175 or 191, any occurrence);
  2. G2 has >=12/16 trajectories with timely correct label ASYM;
  3. G3 and G4 each have <=2/16 trajectories with any timely structural label (FAST/ASYM/COMBINED);
  4. G5 and G7 each have <=2/16 trajectories with any timely wrong-confident structural label.
  G5/G7 UNKNOWN rates, mechanism coverage and wrong-confident rates are reported regardless. All 16 trajectories per group remain in denominators.
- **H3** is evaluated for M2-selective forecasts on POST origins (>=175), plus the stable guard:
  1. G0: at most 1/16 trajectories has any M2 structural adaptation at any origin (wrong adaptation guard); and G0 all-origin M2 Energy Score degradation versus frozen is <=5%.
  2. G1, G2 and G6 each: M2 POST relative ES16 improvement versus frozen >=5%, and at least 12/16 sealed trajectories improve (per-trajectory mean POST ES). G6 is treated as a structural-change group because it combines fast dynamics and noise.
  H3 is supported iff all conditions hold. Always-adaptive C, M0-gated and other groups are reported; M2 vs always-adaptive stability/structure comparison is descriptive, not a substitute for H3 conditions.
- Risk-coverage: over all sealed POST origins, vary structural-confidence thresholds on a 21-point grid from 0 to the maximum positive structural confidence; acceptance requires a structural label with structural confidence >= threshold; coverage = accepted / all POST origins; risk = fraction of accepted with wrong structural diagnosis (G1 must be FAST, G2 must be ASYM, G6 must be COMBINED; any other group is wrong). Accepted=0 gives risk NA. All rows are retained.

## 3. Mathematics checks required for E03

Under a homogeneous Markov chain with current-state distribution `pi` and transition matrix `P`, with future steps `h`:
- probability of **at least one switch** in the next h transitions: `1 - sum_s pi_s (P_ss)^h`;
- probability that the **endpoint state differs** from the current state: `1 - sum_s pi_s (P^h)_ss`.

These are distinct and must never be interchanged. Unit tests must deterministically check zero-switch, one-switch and two-switch-return paths via brute-force enumeration and Brier scoring. E03 records both event Brier scores separately for C/D/REF at h=4/16/32; A/B have no state-based event probability. E01's at-least-one-switch formula remains valid for its own event; E03 does not reuse the endpoint formula as an at-least-one event.

## 4. Statistics, bootstrap and multiple-comparison stance

All intervals are descriptive trajectory-level resampling intervals with fixed seeds; 10,000 paired resamples for grid adds/deltas, 10,000 paired for forecast contrasts. No post-sealed subset selection, no metric/seed/split/threshold changes. All failures, missing or UNKNOWN values are retained in denominators. Grid/group intervals are not adjusted for multiplicity; no population-wide significance claim.

## 5. Execution protocol and resources

Official commands (run in a fresh isolated E03 directory with copies of the frozen scripts):
`python3 -m pytest -q test_e03.py`
`python3 run_e03.py preregister`
`python3 run_e03.py develop --seed 20261231`
`python3 run_e03.py freeze`
`python3 run_e03.py sealed-test`
`python3 verify_e03.py`
`python3 build_workbook.py`

Budget: single CPU, 2 GiB memory, 1800 s total; no GPU, no dependency installation, no network/training. If a stage exceeds budget or fails, record the failure receipt/log, do not bypass or fake; if the failure is before freeze, fix only implementation bugs and rerun develop; once `sealed-test` has begun it is evaluated once and not rerun. `seal` manifest records prereg, code, dataset, model, threshold and validation hashes. MATLAB is run separately in an authorized R2023b session; if unavailable mark MATLAB NOT RUN, never pass Python figures as MATLAB.

## 6. Deliverables

Raw synthetic CSV/JSON and dataset manifests; all scenario paths NPZ (validation/sealed for experiment 1, sealed for experiment 2); per-world/origin metrics; Excel workbook with parameter grid, trajectories/splits, validity boundary, model contrast, false alerts/misses, adaptation/abstention, calibration, math checks, failures and reproducibility; MATLAB figures: boundary heatmap (4/16/32), SNR curves, persistence curves, mechanism confusion matrix, risk-coverage, typical failure paths; working paper `State Identifiability and Boundaries of Conditional Scenario Generation: Reho E03`; daily work report; independent verification/recovery report and final hashes. E01 and E02 remain untouched. No trading strategy, return study, Chronos training, real-data claim or issue closure.
