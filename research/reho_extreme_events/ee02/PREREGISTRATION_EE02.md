# EE02 — Temporal Representation and Probabilistic Calibration (pre-registration)

**Study:** Reho Extreme Events, EE02. **Seed base:** `20270202`. **Freeze order:** written before any EE02-1 model fitting, calibration or sealed evaluation; EE02-0 is a separate reproduction protocol. This document is frozen with `ee02/freeze_manifest.json` before EE02-1 runs.

## 0. Questions and scope

EE01 found two different failure/success modes: S01 Chronos-3-base lost to phase-space kNN B3, while S02 Chronos improved Brier relative to B2 but its log loss was worse than the selected logistic baseline. EE02 separates (i) event discrimination from (ii) probability calibration and (iii) predictability limits, under exactly matched histories, horizons, thresholds and evaluation samples.

Primary systems: S01 Lorenz-63 and S02 forced Duffing. S03 Lorenz-96 is an independent cross-system target only: no representation, head, threshold or calibrator is fitted on S03 labels. No real market data, trading signal, live order or production deployment is used. No real-market profitability claim is made.

## 1. New independent data (not EE01 sealed)

Use the EE01 equations, solvers, observables and burn-in rules with a **new** base seed `20270202` and new seed streams `SeedSequence([20270202, system_code, split_code, trajectory_index])`:

- S01 Lorenz-63: sigma=10, rho=28, beta=8/3, dt=0.01, burn-in 2000, 4096 observations after burn-in, observable z.
- S02 forced Duffing: delta=0.2, alpha=-1, beta=1, gamma=0.3, omega=1.2, dt=0.01, burn-in 5000, 4096 observations, observable |x|.
- S03 Lorenz-96: N=40, F=8, dt=0.01, burn-in 5000, 4096 observations, primary observable mean_i x_i^2; local x_1 stored.

S01/S02 split (trajectory-level, no overlap across sets): TRAIN 96, TUNE 48, CALIBRATION 48, SEALED 64 (256 per system). S03: 128 independent SEALED trajectories only. S01/S02 thresholds u95 and u99 are the TRAIN clean-observation quantiles; scale is TRAIN standard deviation. S03 uses the frozen EE01 isolated-reference threshold u99 = 23.219380025098264 and scale 1.8838371830979734 (no S03 target labels; the deployment caveat is that a pre-existing reference set is required). No EE01 SEALED data are used for EE02 fitting, calibration, threshold selection or model selection; EE01 SEALED is only used by EE02-0 reproduction. No post-SEALED sample-size expansion is allowed: if a system has fewer than 30 distinct sealed q99 extreme processes or valid paired coverage <90% for a primary comparison, that result is UNKNOWN.

Mechanism perturbations (one-factor; sealed-only extra trajectories, 64 per severity; thresholds fixed to nominal TRAIN q99 so the event means exceeding the nominal physical threshold):
- S01: mild rho=26, severe rho=30 (sigma=10, beta=8/3 unchanged).
- S02: mild gamma=0.33, severe gamma=0.36 (delta=0.2, alpha=-1, beta=1, omega=1.2 unchanged).
- S03: nominal only (no target fitting); mechanism shifts are not estimated for S03.

Observation noise (one-factor on nominal sealed trajectories): 0, 0.25 and 0.50 times the TRAIN observation standard deviation, using deterministic independent noise streams; thresholds and scales stay nominal. Calibrators are **not** refitted on shifted observations; this is a frozen-calibrator stress test. The primary matrix is clean nominal; noise and mechanism are single-factor layers, not a full factorial grid.

## 2. Primary and secondary settings

Primary: L=64, h=16, clean (noise=0), nominal mechanism, u99. All non-overlapping future windows start at `L + k*h`; context is `y[start-L:start]`, future is `y[start:start+h]`; origin is `start-1`; exclude current `y[start-1] > u`; labels must be matured. Primary event `E=1[max(future)>u]`. Extreme processes merge exceedances separated by fewer than 16 steps.

Secondary one-factor settings, all using the same threshold/label contract:
- windows: L=32 and L=128 at h=16;
- horizons: h=4 and h=64 at L=64;
- noise: 0.25 and 0.50 at L=64, h=16 (nominal S01/S02 sealed; shifted observations; calibrators/thresholds frozen);
- mechanism: mild and severe at L=64, h=16, clean (nominal S01/S02 sealed; calibrators/thresholds frozen);
- S03: primary L=64, h=16, clean nominal only; cross-system H3. No S03 sensitivity grid is fitted.

The full primary matrix is 4 representation arms (R4 if valid) × 3 calibrators × 2 primary systems; secondary one-factor layers are reported separately. No full L×h×noise×mechanism combinatorial search is performed.

## 3. Representation arms (fitted only on TRAIN/calibration as specified)

R0 — historical TRAIN u99 event frequency constant probability (empirical distribution). Fitted on TRAIN; no features.
R1 — EE01 B3 phase-space kNN, **must be retained**: delay embedding `[y(t), y(t-4), y(t-8)]`, k=50, TRAIN TRAIN-origin labels, local neighbor event frequency. Same neighbor-search budget as R2; thresholds/cutoffs selected on TUNE.
R2 — multi-scale delay/time-series representation + kNN: lags `[0,1,2,4,8,16]`, trailing means and standard deviations over windows 4 and 16, standardized on TRAIN, k=50; fitted on the same TRAIN trajectories and origins as R1; no hidden state or future values.
R3 — frozen Chronos-3-base native extreme-event probability: official `predict_quantiles(..., aggregation="max")` with the EE01 max-quantile CDF rule, quantile levels 0.01..0.99 plus 0.995/0.999, context L, horizon h, `cross_learning=False`, batch 64, no fine-tuning.
R4 — frozen Chronos-3-base embedding + same-specification probability head: official `embed()` `[REG]` token embedding (index -2 of the returned patch+REG+forecast sequence; 1024-dimensional, context L), standardized on TRAIN, L2 logistic regression head C=1.0, trained on the same TRAIN trajectory/origin labels and label budget as R1/R2. No Chronos weights are updated. If the official embed interface or weights fail, R4 is HOLD, not fabricated or replaced.
All arms retain raw probabilities and calibrated probabilities with unique keys `(system, setting, trajectory, start, arm, calibration)`; no arm is dropped for bad results.

## 4. Calibration arms (fit on CALIBRATION only)

C0 — raw probability.
C1 — regularized Platt logistic calibration: L2 logistic regression on `logit(clip(p,1e-6,1-1e-6))`, C=1.0, fit on CALIBRATION labels.
C2 — monotone isotonic calibration (`IsotonicRegression(out_of_bounds="clip")`), fit on CALIBRATION labels.
For every arm/setting, if the calibration split has fewer than 30 event-positive eligible origins or fewer than 500 eligible origins, C1/C2 are HOLD/UNKNOWN for that cell. For nominal primary and secondary L/h settings, calibration uses the corresponding nominal CALIBRATION split. For noise/mechanism shifts, calibrators are frozen from the nominal setting (no shifted labels). For S03, source system calibrators are frozen; no target calibration labels are used. Threshold selection and calibration are separate: TUNE chooses an alarm cutoff, CALIBRATION fits C1/C2; SEALED is never used for either.

## 5. Evaluation and metrics

Eligible origins, labels and denominators are fixed before outcomes. For each system, arm and calibrator:
- Discrimination: Average Precision (AP); event-positive origin recall; fixed false-alarm recall using a **TUNE-selected** cutoff (maximize TUNE recall subject to TUNE FPR≤0.05, ties by the largest cutoff; apply once to SEALED; report actual SEALED FPR and threshold); process-level recall as a secondary diagnostic (a sealed extreme process is detected if any alarm origin overlaps its process); no SEALED threshold search.
- Probability quality: Brier, Brier Skill Score relative to R0/B0, Log Loss (clip 1e-12), 10-bin reliability with counts, weighted ECE (using the same bins), calibration intercept and slope (logistic calibration of y on logit(p), reported for diagnostics), 95%/99% tail pinball and q05-q95 interval coverage/width for R3 (where the max-quantile interface supports them), overconfident error counts (false positives with p≥0.90 plus false negatives with p≤0.10), fixed cutoff/denominator reporting.
- Timing/uncertainty: event lead time `min{j: y(t+j)>u}` for event-positive origins; risk-coverage curves by confidence `|p-0.5|`; at fixed coverage 0.80 report accepted Brier risk, abstention rate and missed-event fraction.
- H4 primary arm: R3-C1 at 0.80 coverage; report all arms as secondary. Risk reduction is Brier on accepted ≤0.95 × Brier on all (pre-registered); report missed-event cost; no significance claim without paired bootstrap.

Paired inference: trajectory-level paired bootstrap with **2,000** resamples, fixed seed `20270301`; never resample adjacent overlapping windows as independent. S01 and S02 are reported separately; S03 is separate. Valid paired coverage must be ≥90% (exact key match) or the comparison is UNKNOWN. Event-process count must be ≥30 in sealed; otherwise UNKNOWN. No results are hidden because a hypothesis fails.

## 6. Hypotheses and multiple-comparison rules

**H1 representation.** Per primary system, compare R3-C1 and R4-C1 against R1-C1 (same calibration) on SEALED. A comparison passes if relative Brier skill `1 - BS_model/BS_R1 ≥ 5%`, paired 95% bootstrap CI lower >0, and AP does not degrade by more than 0.02 absolute. Two co-primary representation comparisons per system are Holm-adjusted (alpha=0.05; 2 tests); H1 is supported for a system if at least one adjusted comparison passes. If R4 is HOLD, only the pre-specified R3 comparison is tested and the R4 comparison is UNKNOWN. Report both systems; no averaging.

**H2 calibration.** Per primary system, primary family: R1 and R3, each C1 vs C0 and C2 vs C0 (4 tests); Holm-adjust across the 4. A test passes if (Brier or Log Loss) improves by ≥5% with paired 95% CI lower >0, the other metric degrades by no more than 5% relative, and event recall at the TUNE-selected cutoff does not decrease by more than 0.05 absolute. ECE/reliability are reported; H2 is supported for a system if at least one adjusted test passes. All other arm/calibrator cells are reported but do not define H2.

**H3 cross-system.** Freeze the source system (S01 or S02 separately) representation/head/calibrator/threshold and evaluate on S03 primary (threshold from EE01 reference; no S03 fitting). Primary transfer comparisons: source R3-C1 and source R4-C1 vs source R1 and source R0 on S03 Brier; H3 is supported for a source if the R3 or R4 transfer has ≥5% Brier improvement over R1 with a paired 95% CI lower >0 and also improves over R0; report negative transfer and both sources separately. All S03 target labels are used only for evaluation; no S03 threshold, head or calibrator is fitted.

**H4 selective judgment.** Primary R3-C1 at 0.80 coverage (accept highest |p-0.5|); H4 supported if accepted Brier risk is at least 5% lower than the all-sample Brier (point rule), with full abstention/missed-event reporting; paired bootstrap is reported as uncertainty, not as a hidden gate. All arms' risk-coverage curves are reported.

No hypothesis is changed after SEALED. Failed/UNKNOWN/HOLD arms remain in the workbook and figures.

## 7. Compute, freeze and outputs

CPU (local Windows) performs data simulation, R0-R2, R4 Logistic heads, calibration, statistics, workbook and paper. Chronos inference and embedding extraction use the existing offline cached environment on `kairos-r1` (A10G; no service restart; no preemption of other jobs; bounded batch 64 for inference and 128 for embeddings). GPU budget is capped at 3,600 s for the EE02 matrix; if a cell exceeds the budget it is marked NOT_RUN/UNKNOWN rather than silently replaced. Model provenance remains Chronos-3-base snapshot `b65dbfd2...`, weights SHA `ff8ec060...`, config SHA `1ddbfda3...`.

Freeze: this protocol plus `PREREGISTRATION_EE02-0.md`, EE01 commit `4afa1060`, config, code hashes and data/sample plan are in `ee02/freeze_manifest.json` before EE02-1 results. Outputs: `ee02/data/frozen/` (trajectories, labels, contexts), `ee02/results/` (raw/calibrated predictions with unique keys, metrics, bootstrap, H1-H4 decisions, HOLD/UNKNOWN), eight MATLAB figures, English paper v0.2, Chinese report v0.2, Excel workbook, README, ZIP and SHA256 manifest. EE01 PR #1571 is preserved and not merged automatically.
