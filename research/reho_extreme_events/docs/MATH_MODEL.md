# Mathematical model and evaluation contract — EE00/EE01

## Dynamical systems

| System | Equations | Parameters | Observable |
|---|---|---|---|
| S01 | `x'=sigma(y-x)`, `y'=x(rho-z)-y`, `z'=xy-beta z` | sigma=10, rho=28, beta=8/3 | `y_obs=z` |
| S02 | `x'=v`, `v'=-delta v-alpha x-beta x^3+gamma cos(omega t)` | delta=0.2, alpha=-1, beta=1, gamma=0.3, omega=1.2 | `y_obs=|x|` |
| S03 | `x_i'=(x_{i+1}-x_{i-2})x_{i-1}-x_i+F`, cyclic, N=40 | F=8 | `mean_i x_i^2`, local `x_1` stored |

All systems use RK4 at dt=0.01, burn-in 2000 steps for S01 and 5000 for S02/S03, then 4096 observations. Step-halving and short-window reference checks are in `data/frozen/simulation_verification.json`; Lyapunov estimates are diagnostic, not a presupposition. (S02's estimate is weakly positive ~0.024 in this run, so it is not described as strongly chaotic.)

## Extreme event and threshold

`M(t,h) = max_{j=1..h} y(t+j)`, `E(t,h) = 1[M(t,h) > u]`. Upper thresholds `u` are training split quantiles (`u95`, `u99`) for S01/S02 and isolated reference quantiles for S03; primary `u99`. Scales are standard deviations of the same clean source. S03 uses 32 reference trajectories; S01/S02 use 64 training trajectories. The sealed test is never used to choose thresholds or scales.

## Origins, labels, and event processes

Main evaluation (`L=256,h=16,noise=0`) uses all non-overlapping future windows `start = L + k*h` while `start+h<=4096`; context `H_t=y[start-L:start]`; future `y[start:start+h]`; origin is `start-1`. A sample is eligible only if `y[start-1] <= u` (pre-warning condition) and its future is complete. Labels are matured future maxima. Future windows do not overlap. Extreme processes for adequacy are supra-threshold runs; exceedances separated by less than `gap=16` steps are merged into one process. The event-count-only expansion rule can add 32 sealed trajectories up to 64; it never uses model performance. Actual counts: S01 32 trajectories/272 processes/250 primary events; S02 64/98/93; S03 64/73/67. All denominators and failures are retained.

## Scores

For binary event labels `Y` and predicted probabilities `P`:
- Brier `BS = mean((P-Y)^2)`;
- relative Brier skill vs a reference `BSS_ref = 1 - BS_model/BS_ref`;
- log loss with clipping `1e-12`;
- PR-AUC (average precision, ties conservative);
- recall at 5% FPR budget (`FPR=fp/(fp+tn)`), using accepted score threshold;
- trajectory-clustered 95% CI, 1000 resamples, seed 20270201.

Upper tail calibration uses 95%/99% future-maximum pinball loss and interval coverage/width. Chronos-3-available uses the official `aggregation="max"` quantiles; crossing probability comes from the quantile CDF grid with explicit bounds outside the grid. Primary evaluation is clean; noise/horizon/context variants are exploratory in EE01 and future EE05.

## Leakage and HOLD rules

No future value, future label, sealed statistic, or sealed threshold enters a fitted model. Baseline fitting uses TRAIN (or S03 REFERENCE) only. Strongest traditional baseline is selected on VALID only; SEALED is evaluated once. S03 is not used for training. Chronos-2, Chronos-3-mini, Chronos-2 fine-tuning and frozen-head training are HOLD in the first version because required weights/interface/budget are unavailable; no substitute is presented as an exact match. C3-base is reported as an available official Chronos-3 checkpoint separately.
