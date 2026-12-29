# T326 · Jiangliu Recurring Experiment Battery｜江流固定实验组

## Research purpose

T326 is the **empirical experiment layer** of the Quant Model First lifecycle. It is not itself the Jiangliu mathematical model, and its existing experiment modules are not proof that a market law or profitable strategy has been discovered.

Jiangliu needs a fixed laboratory, not an endless stream of new indicators and code. The same experiments must run repeatedly on frozen, mature data, under stable baselines and costs, so that each cycle reveals whether a preregistered model hypothesis is supported, falsified or still inconclusive.

The research order is: define the question and measurement contract → formalize the mathematical hypothesis → freeze data and protocol → run independent experiments → compare and diagnose → record evidence → revise the model only when justified.

**Freeze → Run → Compare → Diagnose → Record → Repeat.**

The target is better quantitative models, not a larger software surface. Every new experiment must identify the model question it tests, the immutable evidence it produces and the existing infrastructure it reuses. See [Quant Model First Doctrine](QUANT_MODEL_FIRST_DOCTRINE.md) and [T328 mathematical laboratory program](https://github.com/huliye24/emergenzix/issues/1488).

## Existing experiment modules

| Module | Existing issues | Current capability | Reuse boundary |
|---|---|---|---|
| SN8 Vanta | #1129, #1132 | Challenge evaluation, equity-path risk metrics | Capital survival and risk diagnostics; not a market alpha test |
| SN50 Synth | #1133 | Synthetic path error and feature-mask score comparison | Forecast scoring and feature ablation; not economic profitability proof |
| SN10 Sturdy | #1131, #1134 | Segmented budget allocation and allocation replay | Capital allocation and turnover-cost experiments; must repair ignored costs and missing weight drift first |

Existing code:
- `platform/core/paper/sn8_challenge.go`
- `platform/core/risk/sn8_performance.go`
- `platform/core/historical/sn50_score.go`
- `platform/core/ktb/sn50_comparison.go`
- `platform/core/strategy/sn10_sturdy_allocate.go`
- `platform/core/historical/sn10_sturdy_replay.go`

These are reusable building blocks, not already-complete research experiments. In particular:
- SN8 requires explicit day-open equity and sampling-gap integrity.
- SN50 must distinguish lower-is-better error metrics from higher-is-better skill metrics and require complete paired feature masks.
- SN10 currently ignores `sideCostBps` in replay, does not model drifting weights, and its allocator grants at most one segment per pool despite the multi-segment contract.

## Fixed experiment battery

### E01 · SN8 — Capital survival and equity-path integrity
Question: Can a strategy remain solvent through the complete trend path and its drawdowns?

Outputs: compounded net equity, max observed drawdown, daily loss, initial loss, tail loss, margin/survival breaches, sample coverage and data gaps.

### E02 · SN50 — Forecast quality and incremental information
Question: Do Jiangliu's features improve prediction beyond a frozen naive/baseline model?

Outputs: direction/state skill, horizon-specific errors, calibration where probabilities exist, paired feature-mask deltas, coverage, uncertainty and negative-control results.

### E03 · SN10 — Allocation and turnover friction
Question: Does a candidate allocation improve terminal net wealth after realistic rebalance costs while preserving cash and risk constraints?

Outputs: allocation, weight drift, turnover, transaction cost, gross/net returns, equity path, terminal wealth and matched equal-weight/cash baselines.

### E04 · Jiangliu Bull/Bear asymmetry
Question: Are upward and downward market episodes different in duration, speed, acceleration, liquidity deterioration and available reaction time?

This experiment depends on the T328 measurement and mathematical contract. Test a preregistered symmetric null against matched asymmetric alternatives. Do not assume the hypothesis is true, and do not implement an asymmetric rule merely because the narrative sounds plausible.

### E05 · Trend persistence versus noise-reactive exit
Question: Does holding through ordinary pullbacks capture more of the major trend than reacting to short-term noise?

Use matched entries, identical risk envelopes, identical costs and sealed OOS windows. Measure terminal wealth and trend capture alongside survival.

### E06 · Negative controls and feature ablations
Question: Is an apparent signal real, incremental and available at decision time?

Use time-shuffled/lagged features, label permutations, sign/placebo controls and frozen ablations. Keep failed and null outcomes.

### E07 · Research feedback diagnosis
Question: Does each repeated cycle improve the quality of our knowledge and financial evidence?

Report separate predictive, economic, survival, robustness and research-quality outcomes. Do not collapse them into one opaque score.

## Cadence

Use existing RHEO/KIL/KTB schedules; do not create a new scheduler.

- **Daily lightweight run:** data/state integrity, SN8 risk metrics and settlement of predictions whose outcome horizons have matured.
- **Weekly full battery:** SN8/SN50/SN10, Bull/Bear asymmetry, trend persistence and negative controls on frozen walk-forward windows.
- **Monthly robustness review:** cross-asset, cross-regime, cross-year and longer-horizon results.

An immature forecast remains PENDING. A missing, late, stale or unauthorized input is UNKNOWN/HOLD, never zero.

## Reproducibility contract

Every run binds:
- experiment and hypothesis version;
- data snapshot/hash and point-in-time cutoff;
- market, instrument, timeframe and evaluation horizon;
- code/engine/strategy revision;
- feature set, parameters and seed;
- baseline arms and cost model;
- sample split, preregistered metrics and stopping rule;
- source rights, coverage, attempt ID and result digest.

Same frozen inputs produce the same logical experiment key. A retry gets a new attempt ID but is not counted as a new independent sample.

Reuse `HistRequestV1`, `HistExperimentKey`, KRA-EX paired matrix gate, KTB no-overlap queue, KHS and existing RHEO/KIL loop (#1138). Reuse NEMT's existing preregistered batteries and reports under [Non-Equilibrium-Market-Theory](https://github.com/huliye24/Non-Equilibrium-Market-Theory/tree/main/experiments); do not assume old reports are fresh reruns or proven market laws.

## Feedback classification

Keep the outcome vector:
1. Predictive — directional/state skill, calibration, horizon error, incremental value.
2. Economic — terminal net wealth, compounding, costs, turnover, trend capture.
3. Survival — drawdown, tail loss, ruin/liquidation and margin buffer.
4. Robustness — consistency across assets, regimes, years and walk-forward windows.
5. Research quality — reproducibility, preregistration compliance, evidence coverage, retained negative results and repeated-failure rate.

Overall research state:
- **ADVANCING:** preregistered OOS improvement in a decision-relevant dimension, reproducible across required windows, with no survival/data integrity breach.
- **REGRESSING:** material OOS deterioration, risk breach, leakage or failed reproducibility.
- **FLAT:** no material incremental change against frozen baselines.
- **INCONCLUSIVE:** insufficient matured sample or uncertainty too wide.
- **HOLD:** invalid, stale, incomplete or unauthorized evidence.

A better forecast is not automatically profitable. Higher historical return with worse survival is not improvement. A cycle that discovers no new evidence may correctly conclude WAIT.

## Child task map

| Task | Issue | Purpose |
|---|---:|---|
| T326.1 | #1471 | Frozen experiment manifest and reproducible run identity |
| T326.2 | #1472 | SN8 challenge and equity-path audit |
| T326.3 | #1473 | SN50 forecast scoring and paired feature increment |
| T326.4 | #1474 | SN10 allocation and turnover-friction repair |
| T326.5 | #1475 | Bull/Bear asymmetry and market-time experiment |
| T326.6 | #1476 | Trend persistence versus noise-reactive exit |
| T326.7 | #1477 | Recurring battery runner and feedback diagnosis |

## Safety and scope

Offline historical research and authorized Paper research only. No live order, credential, wallet, balance, service, deployment or risk-limit access. No auto-promotion, auto-merge or automatic strategy change.

T326 is separate from the 52-card sprint, JLM #1438–#1449, T324 #1455–#1463 and T325 #1464–#1469. Child issues are staged until the live task board and dependency gate are independently verified.


## Position-management research expansion

The recurring experiment battery is extended by [T327 — Jiangliu Position Management Laboratory](T327_JIANGLIU_POSITION_MANAGEMENT_LAB.md). T326 supplies experiment identity, SN8/SN50/SN10, scheduling and feedback discipline; T327 studies the position lifecycle (sizing, adds, reductions, stops, profit realization and runners). Reuse the existing T326/KTB/KIL infrastructure; do not create a duplicate scheduler or experiment registry.
