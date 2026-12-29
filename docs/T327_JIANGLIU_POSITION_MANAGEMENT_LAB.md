# T327 · Jiangliu Position Management Laboratory｜江流仓位管理实验室

**Parent program:** [Issue #1478](https://github.com/huliye24/emergenzix/issues/1478)  
**Research boundary:** offline historical replay / KTB; no live keys, live orders, production changes or automatic promotion.

## 1. Purpose

Move Jiangliu from strategy construction into repeatable research on the complete position lifecycle:

1. initial position sizing;
2. adding to a validated trend;
3. reducing exposure;
4. stop placement and stop execution;
5. profit realization;
6. retaining a residual runner while a major trend persists;
7. combining these decisions under one portfolio risk budget.

The primary economic objective is sustainable terminal net wealth after all modeled costs, subject to pre-registered capital-survival, tail-loss, leverage, margin, liquidity and operational constraints. Win rate, Sharpe, smoothness and trade count are diagnostics, not substitutes for financial outcomes.

**Research loop: Freeze → Run → Compare → Diagnose → Record → Repeat.**

## 2. Seven experiment families

| Code | Name | Main question | Primary evidence |
|---|---|---|---|
| PM-01 | Position Sizing | How large should the initial position be? | Net terminal wealth, drawdown, tail loss, margin |
| PM-02 | Pyramiding | When does adding to a confirmed trend create positive marginal value? | Incremental PnL, aggregate risk, MFE/MAE, costs |
| PM-03 | Exposure Reduction | When does reducing exposure protect capital without cutting a valid trend too early? | Risk reduction, opportunity cost, terminal wealth |
| PM-04 | Stop Architecture | Where is thesis invalidation, and what is the executable loss? | Stop distance, gap loss, slippage, premature stop-outs |
| PM-05 | Profit Realization | When should gains be realized, and in what fraction? | MFE capture, giveback, net wealth, turnover |
| PM-06 | Runner Persistence | When should a residual position remain open to capture a major trend? | Trend capture, giveback, time-under-water, survival |
| PM-07 | Portfolio Risk & Interaction | Which validated components work together at portfolio level? | Terminal wealth, portfolio drawdown, tail risk, capacity |

## 3. Common baseline and comparison design

Every component experiment must use an explicit, frozen baseline:
- same market events and entry opportunities;
- same initial equity and contract specifications;
- same audited account/clearing ledger;
- same cost and execution model;
- same sample boundaries and data availability rules;
- no hidden change to another policy component.

Run two comparisons:

### Risk-matched
Hold the ex-ante portfolio risk budget and survival envelope constant. This isolates whether a decision policy is better, rather than merely larger.

### Capital-matched
Hold initial equity, universe, leverage ceiling and cost assumptions constant. This measures the realized financial consequence of the full policy.

Never compare a pyramiding arm with a no-add arm while allowing the former to take materially more unreported risk.

## 4. Experiment design by module

### PM-01 — Initial Position Sizing

Compare fixed notional, fixed fractional account-risk sizing, volatility-scaled sizing and portfolio risk-budget sizing. A candidate quantity must be derived from available equity, a point-in-time stop distance, contract multiplier, lot constraints and a cost reserve. Evaluate fractional Kelly only as a later diagnostic after probability calibration; do not use unconstrained Kelly as a default.

Required outputs: quantity, notional, planned stop risk, realized risk, equity, margin, leverage, volatility, portfolio exposure, costs, terminal net equity, max drawdown, tail loss and liquidation/survival events.

### PM-02 — Pyramiding / Add-on Positions

Compare no-add baseline, add after independent trend confirmation, add after pullback recovery plus renewed confirmation, and risk-budget-constrained volatility-unit adds.

Every add must record the evidence available at that timestamp and recompute aggregate portfolio risk, stop risk, margin and gap exposure. A price increase alone is not sufficient evidence.

Averaging down may appear only as a simulator-only negative-control arm with a hard aggregate-risk cap. It is not eligible for Paper/live promotion in this program.

### PM-03 — Exposure Reduction

Separate two causes:
- **Thesis-driven reduction:** structural deterioration, weakening driver evidence, loss of trend confirmation.
- **Portfolio-risk reduction:** concentration, correlation, liquidity stress, margin buffer or risk-budget pressure.

Compare no reduction, partial reduction and full exit under pre-registered triggers. Unrealized PnL alone must not be treated as a thesis signal.

### PM-04 — Stop Architecture

Compare fixed-percentage baseline, ATR/realized-volatility distance, point-in-time structural invalidation, time stop and trailing stop. Keep initial stop and trailing logic as separate policy components.

A stop level is not the same as an executable fill. Model trigger price, bid/ask, spread, latency, gaps, partial fills, slippage, fees and event ordering. Never use future-confirmed swing points or retrospectively move stops.

### PM-05 — Profit Realization

Compare no fixed take-profit baseline, fixed-R targets, staged partial exits, structure/channel exits and portfolio-risk-triggered partial realization. Keep price-target logic separate from risk-control reductions.

Measure net terminal wealth, MFE capture, realized-profit share, giveback, premature-exit opportunity cost, turnover and all costs.

### PM-06 — Runner Persistence

Compare fixed holding-period baseline, hold while the higher-horizon thesis remains valid, structure-based trailing exit, volatility-based trailing exit and partial realization plus a residual runner.

Distinguish ordinary pullback, stress, driver deterioration, thesis invalidation and unknown. Keep capital-survival constraints active. Open trend episodes at the evaluation boundary are right-censored, not completed winners or losers.

### PM-07 — Portfolio Risk and Policy Interaction

Combine only components that have passed their own research gates. Use staged or fractional-factorial experiments rather than an uncontrolled full Cartesian parameter search. Evaluate correlation, concentration, shared margin, liquidity, capacity and simultaneous positions. Apply a declared multiple-comparison policy and preserve every attempted configuration.

## 5. Required event-level data

Every run must retain:
- signal, decision, data-availability, order and fill timestamps;
- market, symbol, timeframe, direction and trend-episode ID;
- position quantity/notional/average price before and after each event;
- stop level, stop distance and aggregate portfolio risk before/after;
- add/reduce/exit reason and evidence snapshot;
- order intent, fill/partial fill/rejection, bid/ask, spread, latency and slippage;
- equity, realized/unrealized PnL, cash, margin, leverage and liquidation buffer;
- fees, funding, borrow, market impact and capacity assumptions;
- MFE, MAE, pullback depth, recovery time and time-under-water;
- code commit, protocol version, data manifest/hash, config hash, seed, environment, run ID and attempt ID.

Missing, stale or unavailable data must remain UNKNOWN/HOLD, not be imputed as a favorable value.

## 6. Evaluation vector

Do not collapse all outcomes into one opaque score.

1. **Economic:** terminal net equity, compounded growth, marginal add contribution, cost drag, turnover and trend capture.
2. **Survival:** maximum drawdown, tail loss, ruin/liquidation events, margin buffer and risk-envelope breaches.
3. **Execution:** realized versus planned stop loss, gap slippage, spread, partial fills and market impact.
4. **Behavioral:** MFE/MAE, premature exits, giveback, holding duration and time-under-water.
5. **Robustness:** cross-year, cross-asset, cross-regime and walk-forward consistency.
6. **Research quality:** reproducibility, preregistration compliance, evidence coverage, negative-result retention and independent verification.

A policy that breaches the survival envelope fails regardless of headline return.

## 7. Repetition without self-deception

A repeated run on identical frozen inputs is a reproducibility check, not a new independent market observation.

Use three distinct layers:
1. **Deterministic replay:** same code, data and config must reproduce the same event ledger and equity path.
2. **Robustness simulation:** seeded Monte Carlo, block bootstrap, parameter-neighborhood and execution-stress runs. Preserve seeds and distinguish simulated paths from independent market samples.
3. **Market evidence:** time-ordered walk-forward, sealed OOS, multiple assets/regimes and prospective Paper/shadow observations after offline gates pass.

Do not randomly shuffle individual bars as if market observations were independent. Use time blocks or trend episodes where appropriate. Do not repeatedly tune on sealed OOS data. Use preregistered primary outcomes and a declared multiple-testing correction.

## 8. Cadence

- **Daily incremental:** ingest new data; update event ledger, risk snapshots and mature forecast outcomes; update active trend episodes. Do not rerun all history every day.
- **Weekly batch:** run component experiments on newly matured windows; run deterministic regression and verifier checks.
- **Monthly review:** cross-asset, cross-regime, cross-year and sealed-OOS review; retire, retain or redesign research hypotheses.
- **AI research loop:** propose hypotheses, create isolated research branches, run development experiments, summarize failures and request independent verification. AI cannot rewrite a frozen protocol, delete negative results, approve its own work or promote a strategy.

Reuse T326's experiment manifest and recurring runner, SN8/SN50/SN10, the audited ledger, KTB, KHS and existing KIL/RHEO scheduling. Do not create a second scheduler, registry, data lake or approval gate.

## 9. Research stages

- **Exploration:** AI may propose hypotheses and candidate implementations on development data.
- **Validation:** freeze policy definitions and test on separate validation windows.
- **Confirmation:** freeze data hash, code, costs, metrics and stop rules before sealed OOS.
- **Monitoring:** track drift and degradation without retroactively changing the evidence.

## 10. Task sequence

| Task | Issue | Scheduler ID | Focus |
|---|---:|---|---|
| T327.1 | #1479 | T900.1479 | Common contract and benchmark ledger |
| T327.2 | #1480 | T900.1480 | Initial position sizing |
| T327.3 | #1481 | T900.1481 | Pyramiding and add-on positions |
| T327.4 | #1482 | T900.1482 | Exposure reduction |
| T327.5 | #1483 | T900.1483 | Stop placement and execution |
| T327.6 | #1484 | T900.1484 | Profit realization |
| T327.7 | #1485 | T900.1485 | Runner persistence |
| T327.8 | #1486 | T900.1486 | Policy interactions and portfolio validation |

All issues are staged. They are not intake-eligible until the live runtime board and dependency gate are independently verified. The existing 52-card sprint is unchanged.


## 11. Initial executable implementation status

The first implementation tranche lives in [`platform/core/positionlab`](../platform/core/positionlab/README.md).

Implemented:
- long/short position and per-tranche stop accounting;
- ENTRY, ADD, REDUCE, STOP_UPDATE, TAKE_PROFIT and EXIT event application;
- FIFO realized-PnL accounting and mark-to-market equity;
- point-in-time cutoff, event identity and timestamp validation;
- cost-aware candidate sizing for fixed notional, fixed risk, volatility scaling and portfolio risk budget;
- deterministic replay of declared events and marks;
- terminal return, maximum drawdown and worst-period-return metrics;
- unit tests for the core contracts.

Not yet implemented:
- historical market-bar ingestion and stop-trigger/fill simulation;
- exchange-specific contract, liquidation, funding and borrow models;
- full policy/experiment runners for PM02–PM07;
- T326 SN8/SN50/SN10 repairs or integration;
- recurring scheduler, KTB execution integration and any Paper/live adapter.

The replay only accounts for supplied events and marks. It does not infer executable fills from candle touches. The package tests are committed but have not been executed in this authoring session; run `cd platform/core && go test ./positionlab` before treating the tranche as verified.
