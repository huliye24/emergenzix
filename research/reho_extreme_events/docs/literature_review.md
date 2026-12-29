# Literature review — Reho Extreme Events v0.1 (EE00)

Scope: time-series foundation models, extreme-event prediction in nonlinear dynamical systems, probabilistic scoring, and predictability limits. This is a working-paper review, not a systematic review; citations below are real primary/official sources, not fabricated. The implementation/experiments use synthetic data only.

## 1. Time-series foundation models and Chronos

Chronos is a family of pretrained time-series forecasting models that tokenize scalar time-series values and produce probabilistic forecasts, including zero-shot use without task-specific training (Ansari et al., 2024, arXiv:2403.07815). The user-provided Chronos-3 API documentation describes an official aggregation interface supporting `sum`, `max` and `min`; this matters for extreme-event work because the probability of the maximum over a future window is not the product or average of per-step marginal exceedance probabilities (Amazon Science, Chronos-3 API pipeline documentation, accessed 2026-12-29).

Three methodological points follow directly:
1. A forecast of the future maximum should be produced by an explicit max-aggregation distribution, or by full joint paths if available; independent marginal quantiles are insufficient.
2. Quantile grids are finite. A threshold beyond the highest supported quantile is a bound, not an identified probability; we therefore store probability bounds and never hide extrapolation.
3. Chronos-3 zero-shot is not fine-tuning: the Chronos-3 pipeline documentation states that fine-tuning is not supported. We therefore do not construct a fake Chronos-3 fine-tune arm. Chronos-2 fine-tuning is a separate model/API path and is recorded HOLD in this first execution block when weights are unavailable.

## 2. Extreme events in nonlinear dynamics

Lorenz's deterministic nonperiodic flow established sensitive dependence and the butterfly effect in a low-dimensional chaotic system (Lorenz, 1963, J. Atmos. Sci. 20:130–141, DOI 10.1175/1520-0469(1963)020<0130:DNF>2.0.CO;2). Lorenz-96 is a high-dimensional chaotic testbed with local interactions and cyclic boundaries (Lorenz, 1996, "Predictability: a problem partly solved", Proc. ECMWF Seminar on Predictability). The forced Duffing oscillator is a classic nonlinear oscillator with potential-well structure and forcing-induced transitions; its dynamics depend on parameters and must be checked, not assumed (Guckenheimer & Holmes, 1983; Kovacic & Brennan, 2011).

Extreme events are often assessed through return periods, tail statistics and precursors, but predictability depends on whether the event has a low-dimensional unstable direction or is dominated by chaotic unpredictability (Farazmand & Sapsis, 2019, "Extreme events: Mechanisms and prediction", Applied Mechanics Reviews, arXiv:1803.06277). This motivates the EEv0.1 design: report event prevalence and extreme-process counts, use train/reference-only thresholds, compare multiple baselines, and treat failure/unidentifiability as a result rather than selecting favorable parameters.

## 3. Probabilistic verification for rare events

The Brier score is a strictly proper score for binary probability forecasts (Brier, 1950, Monthly Weather Review 78:1–3). Long-run skill relative to a reference forecast is captured by the Brier Skill Score; because base rates for extreme events are low, Brier, Log Loss, PR-AUC, recall at fixed false-positive budgets and reliability are reported together rather than a single number. Pinball loss assesses tail quantiles (Gneiting & Raftery, 2007, JASA 102:359–378). For trajectory-dependent data, uncertainty is computed by trajectory-clustered bootstrap, not by resampling overlapping windows as if independent.

## 4. Baselines and isolation

The study includes constant-frequency, AR(1)/block-bootstrap, causal-feature logistic and phase-space kNN baselines. The kNN phase-space baseline uses delay coordinates to test whether local recurrence explains extreme events without a foundation model. Strongest traditional baseline selection uses VALID only; SEALED is used once. S03 is never part of fine-tuning and is a separate cross-system test. The first version compares only available, verifiable models; Chronos-2, Chronos-3-mini and fine-tuned Chronos-2 arms are HOLD where weights/interfaces are not available.

## 5. References (as used in this project)

- Ansari, A. F., et al. Chronos: Learning the Language of Time Series. arXiv:2403.07815, 2024. https://arxiv.org/abs/2403.07815
- Amazon Science. Chronos-3 API pipeline documentation. https://amazon-science.github.io/chronos-forecasting/3.0/chronos-3/api-pipeline/ (accessed 2026-12-29).
- Farazmand, M., & Sapsis, T. P. Extreme events: Mechanisms and prediction. Applied Mechanics Reviews, 71(5), 2019. arXiv:1803.06277. https://arxiv.org/abs/1803.06277
- Lorenz, E. N. Deterministic Nonperiodic Flow. Journal of the Atmospheric Sciences, 20(2):130–141, 1963. https://doi.org/10.1175/1520-0469(1963)020<0130:DNF>2.0.CO;2
- Lorenz, E. N. Predictability: a problem partly solved. Proc. ECMWF Seminar on Predictability, 1996.
- Guckenheimer, J., & Holmes, P. Nonlinear Oscillations, Dynamical Systems, and Bifurcations of Vector Fields. Springer, 1983.
- Kovacic, I., & Brennan, M. J. The Duffing Equation: Nonlinear Oscillators and Their Behaviour. Wiley, 2011.
- Brier, G. W. Verification of forecasts expressed in terms of probability. Monthly Weather Review, 78(1):1–3, 1950.
- Gneiting, T., & Raftery, A. E. Strictly proper scoring rules, prediction, and estimation. Journal of the American Statistical Association, 102(477):359–378, 2007. https://doi.org/10.1198/016214506000001437

Offline environment note: the Chronos-3 and Chronos-2 libraries/weights were checked locally on the authorized nodes; external network was unavailable during the first block. Exact model availability, revision/mtime and HOLD reasons are in `MODEL_MANIFEST.json`/`RUN_MANIFEST.json`.
