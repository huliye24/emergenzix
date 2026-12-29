# Reho R02 / S2 · Hidden direction and volatility

Pre-registration, 2026-12-29. Refs #1547, #1553. Offline synthetic data only.
This is a supervised simulation benchmark. Real market states are unobserved.

## Falsifiable question

Does an online four-state Gaussian hidden Markov filter recover the current
direction better than a causal sign threshold on the last 16 increments?
The second comparator resets the same emission model to a uniform prior
at each step. No smoothing, future observations or test labels enter inference.

* S2 uses Python Random, initial direction uniform, initial noise 1 or 3
  equiprobable. Flip direction and noise independently with probabilities
  0.025 and 0.02 per step. Increment = direction × 0.8 + Gaussian noise.
  Stress changes the probabilities to 0.12 and 0.06 and noise levels to
  1.5 and 4.5. Observations are available at their integer event step.
* Independent 256-step paths. Fit class means, population variances and
  transition counts (add one per cell, no transitions between paths) on
  256 nominal paths from seed 410000. Fixed design, no tuning split.
  Evaluate steps 32 through 255 (zero based) on 320 new paths per condition.
  Seeds 420000–420319 nominal and 430000–430319 stress. Five disjoint
  shards of 64 paths per condition. Never refit on stress or test.
* Uniform initial state. Sum causal posterior over positive direction.
  Threshold sign ties predict positive. Primary metric is paired nominal
  direction accuracy gain over the 16-step rule. Require at least 2 percentage
  points and a positive lower 95% percentile bound, resampling whole paths
  2,000 times with seed 4411. Stress is a separate robustness check subject
  to the same thresholds. Report posterior Brier score, switching frequency,
  four-state accuracy, and score differences vs the memoryless comparator.
  A hard sign decision is not a calibrated probability. Preserve negative results.
* KTB independently regenerates samples and recomputes filtered marginal
  probabilities and decisions via a separate scalar implementation. Reject
  incomplete shards, mismatched ground truth, or probability errors above 1e-9.
  No aggregation across dependent steps for uncertainty. CPU time cap 90 s
  per shard and 180 s for validation, single process each, no new services.

## Separate engineering check · Chronos-2

Check offline training feasibility only. Reference [model card](https://huggingface.co/amazon/chronos-2)
and [v3.0.0 fit implementation](https://github.com/amazon-science/chronos-forecasting/blob/v3.0.0/src/chronos/chronos2/pipeline.py).
Use local revision 29ec3766d36d6f73f0696f85560a422f50e8498c, Apache-2.0.
Verify weight SHA-256 ddcda3c7508bf2528087723e98a20707cc04b7f370ae275a9fd88078ddba4f42
and config SHA-256 ef1143bfdc9c0376d9a056eefca46cb4b1ec3d0ffacd541ff56feb40fb708031.

Run 8 full update steps, batch 4, LR 1e-5, seed 711, on levels formed by
cumulative sums of 32 nominal S2 paths from seed 450000. Use 128-step
contexts and 12-step forecasts. Compare the frozen and adapted forecasts
on 16 disjoint paths from 460000, first 128 points visible, steps 128–139
withheld. Score mean pinball loss at 0.1/0.5/0.9 across all 12 horizons.
No model selection or claim of improvement. Require finite training loss,
changed parameter tensors, unchanged source, finite ordered predictions,
saved weights identical after offline reload and forecast error at most 1e-5.
One idle GPU under the existing lock, 12 GiB allocator ceiling and 150 s
timeout. Stop on contention, missing permissions, missing assets or failure.
No external trackers, downloads, deployment, market feeds, or trading.

Collect source version, data identifiers, per-path metrics, durations and
hashes in private run manifests. Publish aggregate results only. The
financial benchmark remains HOLD pending rights and point-in-time evidence.
Do not infer forecast skill or wave transfer from the engineering check.
