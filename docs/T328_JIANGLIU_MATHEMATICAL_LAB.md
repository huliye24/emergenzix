# T328 — Jiangliu Mathematical Laboratory

## Purpose

Build a mathematical foundation for Jiangliu before expanding experiment code or changing the trading engine.

**MATLAB theory and simulation → Python independent experiments → Go engineering implementation.**

This is a separation of responsibilities, not a claim that a result becomes true merely because it is expressed as an equation or implemented in MATLAB. Every market hypothesis remains falsifiable.

## 1. Three-layer development contract

| Layer | Primary responsibility | Required output | Promotion gate |
|---|---|---|---|
| MATLAB | Define and simulate mathematical models | Equations, symbol table, assumptions, sensitivity analysis, synthetic fixtures | Mathematical and numerical verification |
| Python | Independently reproduce and test hypotheses on frozen historical data | Experiment manifests, result tables, uncertainty, OOS and negative-control reports | Empirical research review |
| Go | Implement reviewed models in the trading system | Deterministic components, parity tests, benchmarks, audit metadata | Engineering and risk review |

### MATLAB — theory layer

Use MATLAB to formalize variables, units, time scales and episode definitions; derive candidate equations and state-space representations; simulate controlled synthetic markets; compare candidate estimators and model families; test numerical stability, parameter sensitivity and identifiability; and export reference vectors for independent reproduction.

MATLAB is not the historical evidence layer and does not itself establish market alpha.

### Python — experiment layer

Use Python to independently reproduce MATLAB reference vectors; execute frozen, point-in-time historical experiments; compare symmetric and asymmetric hypotheses against simple baselines; perform matched sampling, bootstrap uncertainty, negative controls and walk-forward tests; and measure predictive value, net economic outcomes, capital survival and robustness separately.

Python results are conditional on data, assumptions, costs and evaluation design. Never tune on sealed OOS data.

### Go — engineering layer

Use Go to implement only models that pass the MATLAB and Python gates; preserve units, timing semantics, missing-data behavior and equation definitions; provide deterministic tests against MATLAB and Python fixtures; integrate with existing Jiangliu state, risk, ledger and execution boundaries; and measure latency, memory, throughput and operational failure behavior.

Go implementation must not silently alter the mathematical model. No automatic promotion to live trading.

## 2. Core mathematical measurement contract

Let P(t) be a positive market price and define log-price:

\[
x(t)=\ln P(t)
\]

For observations separated by elapsed time Δt:

\[
r_t=x_t-x_{t-\Delta t}
\]

\[
v_t=\frac{r_t}{\Delta t}
\]

\[
a_t=\frac{v_t-v_{t-\Delta t}}{\Delta t}
\]

The default is log-price velocity, not raw price change per second. Units must be explicit. For irregular observations, Δt must be the actual elapsed interval, not an assumed constant bar interval.

These finite differences are baseline definitions only. Real-time features require causal estimators and must be evaluated for noise amplification, lag, jumps, missing observations and microstructure effects.

## 3. Market time is not one clock

Jiangliu must distinguish:

1. Clock time: elapsed wall-clock time.
2. Event time: number or intensity of market events.
3. Volume time: accumulated traded volume.
4. Volatility time: accumulated realized variance or another preregistered volatility clock.

The same price move can have different duration in each clock. Results must not mix clocks or present one as a universal market time.

## 4. Bull/Bear asymmetry is a hypothesis, not an axiom

The initial hypothesis is that matched upward and downward episodes may differ in:
- duration to reach a fixed absolute log-return;
- signed velocity and acceleration distributions;
- pullback/rebound structure;
- liquidity deterioration and recovery;
- time to confirmation and available reaction time.

Null hypothesis H0: after matching, the specified Bull and Bear dynamics are equivalent within a preregistered tolerance.

Alternative H1: one or more preregistered dimensions show a stable directional difference.

The model must allow four outcomes: asymmetry supported, symmetry not rejected, asymmetry in the opposite direction, or inconclusive. Never hard-code "down moves are always faster".

Matching should account for absolute move size, volatility state, instrument, sampling context and liquidity conditions. Report matching quality and discarded observations. Treat overlapping episodes, autocorrelation, multiple testing and regime changes explicitly.

## 5. Candidate mathematical research families

### 5.1 Episode duration and first-passage time

For a preregistered absolute move threshold h, estimate the time required for an episode to reach +h or -h. Preserve censoring for episodes that do not reach the threshold before the observation window ends.

Questions:
- Are Bull and Bear duration distributions different after matching?
- Does the result survive changes in h and episode segmentation?
- Does the answer change across clock, event, volume and volatility time?

### 5.2 Causal velocity and acceleration

Compare raw finite differences, causal rolling regression slopes, one-sided local polynomial estimators and robust causal filters.

Evaluate bias, variance, lag, jump sensitivity and false acceleration under changing volatility. Centered filters and future-confirmed turning points are prohibited in decision-time features.

### 5.3 Liquidity and state transitions

Candidate observable variables:
- bid-ask spread;
- visible depth at defined price bands;
- depth imbalance;
- order-flow imbalance;
- realized volatility;
- price impact and liquidity resiliency.

A candidate state vector may be written as:

\[
z_t=[v_t,a_t,\sigma_t,spread_t,depth_t,OFI_t,resiliency_t]
\]

This is a research representation, not a final feature list. Variables need consistent units, point-in-time availability and normalization. Visible order-book depth is not guaranteed executable liquidity.

Compare interpretable candidate models such as threshold transitions, state-space models and Markov-switching models. Do not infer causality from contemporaneous correlation.

### 5.4 Trend persistence and path dependence

Define and measure trend episode and invalidation, pullback depth and duration, maximum favorable/adverse excursion (MFE/MAE), trend capture, time-under-water, drawdown, tail loss and liquidation/survival constraints.

Compare paths with similar endpoints but different path shapes. Test whether tolerating ordinary pullbacks captures more of a major trend, while keeping capital survival as an independent constraint. "Hold longer" is not automatically better if drawdown, leverage or liquidation risk becomes unacceptable.

## 6. Required MATLAB model artifacts

Each model must provide:
- a versioned .m implementation;
- a symbol table with units and valid domains;
- explicit assumptions and hypotheses;
- deterministic synthetic fixtures with known behavior;
- tests for boundaries, missing values and extreme inputs;
- parameter sensitivity and numerical stability analysis;
- a model limitations section;
- reference vectors exported as CSV/JSON, with schema and version metadata.

Check the available MATLAB release and license before implementation. Use base MATLAB where possible. Optional toolboxes require a demonstrated need and a license availability check. Do not purchase a license as part of this work. Simulink is not a prerequisite.

## 7. Python empirical evidence contract

Every experiment binds:
- hypothesis and model version;
- data snapshot/hash and point-in-time cutoff;
- instrument, sampling clock and evaluation horizon;
- source revision, parameters and random seed;
- train/validation/sealed OOS split;
- matched baseline and transaction-cost model;
- preregistered metrics and stopping rule;
- sample count, coverage, missingness and result digest.

Report five separate evidence dimensions:
1. Predictive quality.
2. Economic outcome after costs.
3. Capital survival and tail risk.
4. Robustness across assets, years and regimes.
5. Research quality and reproducibility.

Keep null, failed, negative, missing and inconclusive outcomes. Do not compress all dimensions into one opaque score.

## 8. Go promotion contract

A model is eligible for Go implementation only after:
1. MATLAB synthetic tests pass.
2. Python independently reproduces MATLAB reference vectors within preregistered tolerances.
3. Historical evidence passes the preregistered validation design.
4. A research reviewer documents the model's limits and failure cases.
5. Engineering and risk reviewers approve the integration boundary.

Start with one small model, not a rewrite of the whole Jiangliu engine. Use feature flags and Paper-only validation. Live permissions, deployment and strategy promotion remain separate approvals.

## 9. Task map and dependency chain

| Task | GitHub issue | Scheduler ID | Depends on |
|---|---:|---|---|
| T328.1 Measurement contract | #1489 | T900.1489 | — |
| T328.2 Bull/Bear time asymmetry | #1490 | T900.1490 | T900.1489 |
| T328.3 Causal velocity/acceleration | #1491 | T900.1491 | T900.1489 |
| T328.4 Liquidity/state transitions | #1492 | T900.1492 | T900.1489, T900.1491 |
| T328.5 Trend persistence/path dependence | #1493 | T900.1493 | T900.1490, T900.1491 |
| T328.6 MATLAB verification harness | #1494 | T900.1494 | T900.1490–T900.1493 |
| T329.1 Python replication/validation | #1495 | T900.1495 | T900.1494 |
| T330.1 Go parity/promotion gate | #1496 | T900.1496 | T900.1495 |

All child tasks are staged. Issue creation does not mean a task has been claimed, executed or passed. Queue intake must map the exact T900.<issue-number> identifier and enforce dependencies.

## 10. Reuse and safety

- Reuse T326's experiment manifest, recurring battery and feedback discipline.
- Reuse T327's position-management research contracts and offline primitives only after their PR/code is independently validated and merged.
- Consume validated JLM event/state definitions from #1438–#1449; do not create a competing event taxonomy.
- Reuse KTB/KIL/RHEO orchestration and existing data storage; do not build duplicate schedulers, registries or data lakes.
- Keep this work separate from the existing 52-card sprint.

Offline research and authorized Paper-only validation. No exchange credentials, live accounts, orders, wallet operations, deployment, service restarts, live risk changes, automatic strategy promotion, auto-merge or automatic issue closure.
