# EE03-A — Robust Temporal Representation, Cross-System Transfer and Selective Inference (pre-registration)

**Study:** Reho EE03-A. **Seed base:** `20270303`. **New independent data.** EE01/EE02 evidence is untouched. This protocol is frozen before any EE03-A model fitting, calibration, selection or sealed evaluation.

## 0. Resource and HOLD statement

The two A10 GPUs are physically idle, but `kairos-r1` currently runs the E08/E09 CPU drivers (their logs show CPU job windows; no GPU compute processes are present). EE03-A has no explicit new approved GPU window. The EE02 release contains no raw Chronos embedding cache (only R4 heads and probabilities). We therefore **do not extract new Chronos embeddings** and do not preempt E08/E09/JL_CUDA. R2 (Chronos-native probability), R3 (frozen Chronos embedding + head) and chronos-based R5 are **HOLD/UNKNOWN**; no substitute is fabricated. R5 is executed only as target-domain Platt recalibration of the R4 robust representation (`R5-R4`). The experiment remains a real CPU test of H1–H3 via R0, R1, R4 and R5-R4.

## 1. Systems, new worlds and fixed labels

Use the EE01/EE02 equations, RK4 integration, observables and observation lengths with a new seed base `20270303`:

- S01 Lorenz-63: sigma=10, rho=28, beta=8/3, dt=0.01, burn-in 2000, 4096 observations, observable z.
- S02 forced Duffing: delta=0.2, alpha=-1, beta=1, gamma=0.3, omega=1.2, dt=0.01, burn-in 5000, 4096 observations, observable |x|.
- S03 Lorenz-96: N=40, F=8, dt=0.01, burn-in 5000, 4096 observations, observable mean energy.

S01/S02: 96 TRAIN, 48 TUNE, 48 CALIBRATION, 128 SEALED per system. S03: 128 independent TARGET-DEV trajectories and 128 SEALED trajectories. S03 threshold is the fixed EE02/EE01 physical reference `u99=23.219380025098264`, scale `1.8838371830979734`; no S03 sealed labels are used for threshold or fitting. S03 TARGET-DEV labels are used only by R5 few-shot calibration; zero-shot R0/R1/R4 use no target labels.

Primary L=64, h=16. Origins are all non-overlapping future windows `start = L + k*h` while `start+h <= 4096`; context is `y[start-L:start]`, future `y[start:start+h]`, origin is `start-1`. Primary eligibility uses the **clean true reference** current observation `y[start-1] <= u` and the clean true future maximum `max(future)>u`; it is fixed once and is not recomputed under noise. The model never receives the clean current state or clean future. Observable-admission (noisy current `<=u`) is a secondary diagnostic and is not mixed with primary event labels. Event process counts merge exceedances separated by fewer than 16 steps; no sealed sample-size expansion is allowed.

## 2. Noise and mechanism conditions

History-only noise on nominal trajectories: N0=0, N1=0.05σ, N2=0.10σ, N3=0.25σ, N4=0.50σ, where σ is the clean TRAIN observation standard deviation. Noise is injected only into history contexts; future true trajectories, thresholds, origins and labels are unchanged. All N0–N4 use the same fixed origins and labels; no noise-dependent reselection. Training augmentation (R4 only) applies history noise to TRAIN contexts, never to future labels.

Mechanism layers (secondary): S01 mild rho=26, severe rho=30; S02 mild gamma=0.33, severe gamma=0.36; 128 SEALED trajectories per severity; clean history; fixed nominal TRAIN q99 threshold and labels computed from the changed future. These are reported separately from the primary noise test.

## 3. Models (CPU)

- R0: clean TRAIN event frequency, constant probability.
- R1: EE02-style phase-space kNN, lags 0/4/8, k=50, trained on clean TRAIN; raw probability.
- R2: Chronos-native probability — **HOLD** (no approved GPU window; no embedding cache).
- R3: frozen Chronos embedding + L2 head — **HOLD**.
- R4: noise-augmented, scale-normalized, delay-coordinate representation + same-specification L2 logistic head: context lags 0,1,2,4,8,16 and rolling mean/std over 4/16 steps, divided by the context standard deviation (scale normalization); TRAIN features augmented with N0–N4 history noise (same clean labels); L2 logistic C=1.0. No sealed labels, hidden state or future values.
- R5-R4: source R4 head plus target-domain Platt recalibration using target-dev labels; nested deterministic **balanced** label budgets of 16, 64 and 256 total labels (half event-positive/half non-event when available), sampled from S03 TARGET-DEV with seed 20270304. No S03 sealed labels; R2/R3/R5-Chronos are HOLD.

Primary probabilities are Platt-calibrated C1 for R0/R1/R4 (fit on clean CALIBRATION; source calibrators frozen under noise and target transfer); C0 raw is reported as a diagnostic. R5 uses target Platt recalibration. Alarm cutoffs are selected on TUNE at 5% FPR and applied once to SEALED; no SEALED threshold search.

## 4. Hypotheses and primary comparisons

- **H1 (noise boundary).** At N3 (0.25σ), per S01/S02 separately, R4 calibrates relative to R1 with relative Brier skill ≥5%, paired trajectory-bootstrap 95% CI lower >0 and AP not worse than R1 by more than 0.02 absolute. H1 is supported only if both primary systems pass; N0–N4 degradation curves and the first failure boundary are reported. N4 is a required secondary boundary point.
- **H2 (mechanism invariance / cross-system).** For each source S01/S02, R4 zero-shot on S03 SEALED has relative Brier skill versus R1 ≥5%, paired 95% CI lower >0 and AP not worse by more than 0.02 absolute. H2 is supported for a source if this passes; both sources are reported separately. R5-R4 few-shot 16/64/256 labels is reported as a secondary learning curve; no target sealed labels are used. Negative transfer is reported, not hidden.
- **H3 (selective inference).** At N3 (primary noisy condition), same 20% prediction-opportunity budget: U0 no abstention; U1 lowest 20% |p_R4-C1−0.5| replaced by R0-C1; U2 lowest 20% by combined OOD distance, model disagreement (|R4−R1|) and R4-feature kNN stability replaced by R0-C1; U3 applies U2's 20% top-uncertainty review budget using R1 as the second phase-space reviewer, else R0-C1. All samples are scored (fallbacks remain in denominator). H3 is supported only if U3 reduces the missed extreme-event fraction at the TUNE-selected 5%-FPR cutoff versus both U1 and U2, and full-sample Brier is not worse than both, in both S01 and S02. U0/U1/U2 curves and review cost are reported; N0 is a secondary sensitivity point.
- R2/R3 and any Chronos-based R5 are HOLD/UNKNOWN; they are never treated as failed or successful predictors.

## 5. Metrics, inference and sample adequacy

Brier, Log Loss, Average Precision, recall at the TUNE-selected 5% FPR cutoff, actual FPR, event-process recall where available, reliability/ECE, calibration intercept/slope, overconfident error counts, lead time, full-sample denominator, abstention/review fraction, and review cost. Trajectory-cluster paired bootstrap: 2,000 resamples per comparison, seed 20270401. S01/S02 separate; S03 separate. Holm correction is applied within each hypothesis family (H1 across the two systems; H2 across the two sources; H3 across the two systems and U1/U2 review contrasts as pre-registered). A sealed system with fewer than 30 distinct q99 event processes or a primary pair coverage below 90% is UNKNOWN. No post-sealed sample expansion. All failed, negative, HOLD and UNKNOWN results remain in the records.

## 6. Freeze and outputs

Before EE03-A model fitting, `freeze_ee03a.json` freezes this protocol, the config, the A0 reproduction receipt, data thresholds/event tables, and code hashes. CPU only: local Windows for simulation, R0/R1/R4/R5, calibration and statistics; MATLAB R2023b on `moodify-cpu` for eight figures; no real market data, live orders, deployment or production changes. Outputs: `data/frozen/`, `results/` (predictions with unique keys, metrics, calibration, bootstrap, H decisions), 8 MATLAB FIG/PDF/PNG, Excel workbook, English paper and Chinese report, README and full evidence ZIP. A separate Draft PR is based on the EE02 branch; EE01 PR #1571 and EE02 PR #1575 remain untouched.
