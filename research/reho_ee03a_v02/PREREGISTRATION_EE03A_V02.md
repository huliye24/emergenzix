# EE03-A v0.2 — causal selective inference and prior-corrected few-shot calibration (pre-registration)

**Parent:** EE03-A v0.1, PR #1578, commit `d270523642f8c1c414dca20e326fbb06e13afca9`.  
**New seed:** `20270415`. New independent worlds only; v0.1 SEALED is historical evidence and is not used for v0.2 model selection, calibration fitting or thresholding.  
**Nature:** CPU-only; no new Chronos extraction, no new GPU jobs, no preemption of E08/E09/JL_CUDA. Synthetic data only.

## 0. v0.1 defects and red/green evidence

v0.1 contains three concrete implementation defects: (i) U1 used `conf=-|p-0.5|` and selected the lowest `conf`, i.e. the most confident rows; (ii) U2/U3 selected the lowest uncertainty and standardized/ranked within the whole SEALED set, using future rows and a global budget; (iii) R5 fit Platt calibration on a balanced sample (approximately 50% positives) without correcting to the target-domain extreme-event prevalence. Deterministic red tests reproduce all three against the legacy implementation; fixed tests pass. Red/green logs are retained under `repro/red_evidence.txt` and `repro/green_evidence.txt`. v0.1 files remain in `research/reho_ee03a/` and are not edited.

## 1. Data and common labels

New independent worlds use seed `20270415`: S01 Lorenz-63 and S02 Duffing each have 96 TRAIN / 48 TUNE / 48 CALIBRATION / 128 SEALED trajectories; S03 Lorenz-96 has 128 TARGET-DEV / 128 SEALED. Episodes are 4096 observations. Primary $L=64,h=16$; primary eligibility uses the clean reference $y_{start-1}\le u$ and fixed clean future label $1[\max(y_{start:start+16})>u]$. Thresholds are source TRAIN $q_{99}$; S03 uses the fixed EE01/EE02 physical threshold $u_{99}=23.219380025098264$ and scale 1.8838371830979734. History noise N0--N4 = 0, 0.05, 0.10, 0.25, 0.50 of clean TRAIN SD; noise changes history only, never futures, origins, thresholds or labels. Primary selection setting is N3 (0.25$\sigma$). S03 target prior is estimated from TARGET-DEV labels only; SEALED labels are never used to fit a calibrator, select a source, or choose a threshold.

## 2. Experiment A: causal selective inference

R0/R1/R4 are the frozen v0.1 architecture family, retrained/calibrated only on new development data; R2/R3/R5-Chronos remain HOLD. R4-C1 is the base probability; R0-C1 is the abstention fallback; R1-C1 is the independent phase-space reviewer. For each system and noise condition, all prediction opportunities are processed in chronological order (start time, then trajectory id) with a causal counter capping review/selection at 20% of the system's prediction opportunities in that condition. TUNE is used for score normalization (OOD/stability means and standard deviations) and for the 80th-percentile selection thresholds; SEALED is never used to fit normalization or thresholds.

- **V0 historical:** v0.1 bug (lowest `-|p-0.5|`, global ranking, fallback R0).
- **V1:** no abstention, R4-C1 on every row.
- **V2:** uncertainty $=-|p-0.5|$; select highest values causally; fallback R0-C1. This explicitly selects the most uncertain rows.
- **V3:** causal OOD distance and representation stability. Higher OOD, higher model disagreement and higher neighbor-label variance mean higher uncertainty; V3 uses $z(\mathrm{OOD})-z(\mathrm{stability})$ because using R1 disagreement on every row would require executing R1 on all rows and is not a 20% review. Normalization is TUNE-only. Fallback R0-C1.
- **V4:** V3's causal selection and 20% budget, reviewed by R1-C1; only selected rows execute R1 query; review cost is measured on selected rows (R1 fit excluded and separately noted). A fallback remains in the denominator; a review not completed by the prediction deadline would be UNKNOWN/missed and is never backfilled. In CPU execution latency is one step, so all selected reviews complete; this is recorded.
- **V5:** pre-registered random review with the same 20% budget and R1-C1 reviewer.

At 5% FPR, a single threshold per system/strategy is selected on TUNE and applied once to SEALED. All raw, selected, post-review probabilities, flags, review counts, completion steps, costs and missed events are saved. U0--U3 v0.1 columns are preserved only as historical outputs; v0.2 decisions use V0--V5.

**H1 (primary, per S01/S02 at N3):** V4 must have a lower missed extreme-event fraction than each of V2, V3 and V5 at the TUNE 5%-FPR threshold; V4 full-sample Brier and LogLoss must be no worse than 1.05 times each comparator. H1 is supported only if both S01 and S02 pass. Trajectory-cluster paired bootstrap uses 2,000 resamples (seed 20270402).

## 3. Experiment B: target-domain prior correction

Target is S03; source probabilities are the frozen R4-C1 of each source (reported separately for S01 and S02). C0--C5 at calibration budgets 16, 64, 256, 1024, four independent sampling seeds `[20270415,20270416,20270417,20270418]`:

- **C0:** frozen source probability; no target calibration.
- **C1:** v0.1 balanced-sample Platt calibration.
- **C2:** natural-distribution random sample Platt calibration; UNKNOWN if fewer than two positives or two negatives.
- **C3:** balanced sample + inverse-sampling-probability weighted Platt regression.
- **C4:** balanced sample + prior logit-odds correction:
  $$\mathrm{logit}(p_{target})=\mathrm{logit}(p_{sample})+\mathrm{logit}(\pi_{target})-\mathrm{logit}(\pi_{sample}),$$
  with $\pi_{target}$ estimated only from TARGET-DEV labels and $\pi_{sample}$ the actual calibrated-sample positive fraction. This assumes class-conditional sampling; it is not a universal domain-shift solution.
- **C5:** simple target base-rate reference only (constant $\pi_{target}$).

For N=1024, positive events in 128 TARGET-DEV trajectories may be fewer than 512; the balanced attempt then uses all available positives and fills negatives, and the actual $\pi_{sample}$ and positive count are reported. No exact balance is claimed when impossible. Event-ranking (AP), probability variance and base-rate references are mandatory for every group. Thresholds are selected on TARGET-DEV at 5% FPR and applied once to SEALED.

**H2 (primary target S03):** at 1024 labels, primary seed 20270415, C4 must improve Brier and LogLoss by at least 5% relative to C1 with paired trajectory-bootstrap 95% lower bounds >0, while AP and recall at the DEV-selected 5%-FPR threshold are no worse than C1 by more than 0.02; the four-seed mean direction must be positive. H2 is supported only if both source S01 and source S02 pass. C3 is a secondary mechanism check; C0/C1/C2/C5 and all seeds are reported.

## 4. H3 and multiplicity

**H3:** selection H1 holds in both S01/S02 and prior correction H2 holds on target S03 for both sources; i.e. the two repaired mechanisms both replicate across the two source systems and the new target. Otherwise H3 is NOT SUPPORTED. H1/H2 each require both systems/sources; no post-hoc threshold, sample deletion, or arm substitution. R2/R3/R5-Chronos are HOLD and never called failed or successful. At least 30 distinct sealed event processes and 90% paired coverage are required; otherwise UNKNOWN. Results are saved with all failures and negative transfer.

## 5. Freeze discipline

`PRE_RUN_MANIFEST.json` is written before new data generation and sealed inference, covering data generation, models, calibration, prediction, selection, scoring, statistics and tests with exact SHA256. `POST_RUN_MANIFEST.json` is written after execution and records results, runtimes, evidence hashes and the KTB independent recomputation receipt. Results files are never included in the pre-run manifest. The old v0.1 code and outputs remain unchanged in the parent branch.
