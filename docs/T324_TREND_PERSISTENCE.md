# T324 · Trend Persistence｜趋势持续性计划

Parent research program: [Issue #1455](https://github.com/huliye24/emergenzix/issues/1455)

**Core principle: Trend First, Noise Last｜趋势优先，噪声靠后。**

## 1. Research thesis

The system should not optimize for reacting to every price fluctuation. It should identify the durable drivers of a major trend, distinguish ordinary pullbacks from genuine thesis invalidation, and capture as much of the trend's net financial contribution as is compatible with capital survival.

The target is not the most frequent correct prediction, the smoothest equity curve, or the highest win rate. The target is the greatest sustainable terminal net wealth under explicit constraints that prevent ruin, liquidation, unbounded leverage, and untradeable capacity.

This is a falsifiable research program. It does not assume that every trend persists, that all drawdowns are harmless, or that holding longer always improves outcomes.

## 2. Distinguish cause, structure and noise

"Bottom layer" means the causal foundation of a trend, not the smallest chart timeframe.

| Layer | Research question | Examples of evidence |
|---|---|---|
| Causal drivers | What durable force could sustain the trend? | Macro regime, policy, supply/demand, industry economics, capital allocation, network fundamentals |
| Transmission mechanism | How does the driver reach market participants? | Liquidity, positioning, funding, breadth, order flow, participant participation |
| Trend structure | Is the market persistently validating the thesis? | Multi-horizon direction, swing structure, continuation, breadth and participation |
| Local fluctuation | Is this movement decision-material or ordinary variation? | Intraday pullback, short-lived volume spike, isolated wick, local momentum cross |

Causal claims must not be inferred from price correlation alone. Every driver hypothesis needs observable proxies, availability timestamps, rival explanations, falsifiers and evidence provenance.

## 3. Trend First, Noise Last

### 3.1 Keep the data; simplify the decision surface

- Preserve raw data, source identity, missingness, rejected observations and negative evidence.
- Remove redundant or non-material features from the decision layer only after frozen ablation tests.
- A feature is not noise merely because its amplitude is small or it rarely changes the daily decision.
- Rare tail-risk evidence must not be discarded because it contributes little in ordinary periods.
- Materiality can be conditional: a feature may be redundant in a normal regime and essential during liquidity stress.

### 3.2 Use decision materiality, not visual excitement

A candidate feature should be evaluated by asking: if this evidence were absent, would the trend thesis, hold/observe/exit classification, or risk state materially change on a frozen sample?

Possible outcomes:

- MATERIAL — changes a decision or its confidence in a reproducible way.
- REDUNDANT — adds no decision-relevant information under the tested conditions.
- CONDITIONAL — useful only in a declared regime or tail condition.
- UNKNOWN — insufficient, stale or inconsistent evidence.

This is an audit, not an automatic feature-deletion mechanism.

## 4. Pullback is not invalidation

A trend can experience many pullbacks while its underlying driver remains intact. A local price reversal must not automatically invalidate a higher-horizon thesis.

The research state should distinguish:

1. CONTINUATION — driver and structure remain supportive.
2. ORDINARY_PULLBACK — price retraces, but no decisive thesis failure is observed.
3. STRESS — volatility, liquidity or positioning pressure increases; reassessment is required.
4. DRIVER_DETERIORATION — causal support weakens or competing evidence grows.
5. THESIS_INVALIDATED — pre-registered falsification conditions are met.
6. UNKNOWN — data quality, freshness or evidence coverage is inadequate.

No single candle, short-period indicator, or universal percentage retracement may independently decide thesis invalidation. The system must retain both supporting and contradicting evidence.

**Holding through a drawdown is conditional, not absolute.** The trend thesis may remain valid while capital survival constraints are breached. In that case, risk controls take precedence over the thesis.

## 5. Persistence and time structure

Measure the full trend episode, not only entry and exit prices:

- elapsed time from confirmation to invalidation or observation cutoff;
- bar count and actual wall-clock duration;
- maximum favorable excursion and maximum adverse excursion;
- deepest pullback and time-under-water;
- recovery time after pullbacks;
- episode termination reason;
- left/right censoring for trends that begin before the sample or remain open at its end.

Do not estimate a "best holding period" from completed episodes alone. Right-censored trends are still active observations, not failed or completed samples.

## 6. Financial objective: terminal wealth first

Primary outcome:

- terminal net equity after trading fees, slippage, funding, borrow, spread, market impact and capacity costs;
- compounded growth over the full evaluation window.

Secondary diagnostics and constraints:

- maximum drawdown and tail loss;
- probability/frequency of ruin or liquidation;
- exposure, leverage and margin buffer;
- turnover, fees and funding drag;
- time-under-water and recovery time;
- missed-trend opportunity cost;
- concentration of gains among the largest trend episodes;
- robustness across assets, timeframes and market regimes.

Sharpe, win rate, trade count and smoothness are diagnostics, not the objective function. They must not replace the financial outcome.

The optimization problem is constrained:

**Maximize terminal net wealth subject to pre-registered survival, drawdown, leverage, liquidity, capacity and operational constraints.**

Never maximize one historical terminal value by tuning on the sealed test set. The goal is not an unconstrained backtest peak; it is repeatable financial capture across unseen periods.

## 7. Benchmark design

Compare at least:

- Trend-persistence challenger: hold while the pre-registered thesis remains valid and the capital envelope remains intact.
- Noise-reactive baseline: a declared policy that reacts to short-horizon fluctuations.
- Simple hold baseline: buy-and-hold or direction-matched passive exposure where applicable.

All arms must share the same instruments, point-in-time data, initial capital, exposure/risk budget, fees, funding, slippage, execution assumptions and sample boundaries.

Use development, validation and sealed out-of-sample windows in time order. Freeze the primary objective, constraints, feature set, event definitions and stop rules before sealed evaluation. Retain failed arms and negative results.

## 8. Architecture and boundaries

- **Jiangliu JLM (#1438–#1449):** describes asymmetric Bull/Bear dynamics and market time. T324 consumes validated evidence; it does not duplicate JLM or assume its hypotheses are true.
- **T322 Bull/Trend Challenger:** studies trend/breakout candidates. T324 studies persistence and payoff capture after a trend thesis is formed.
- **T323 Consensus/Reflexivity:** studies consensus and divergence. A sentiment proxy alone cannot invalidate a trend.
- **T321 Strategy Library:** remains lifecycle governance. T324 does not change active slots or promotion gates.
- Existing exit watermark, confirmation-exit, frame-clock and payoff-concentration code are audit/reuse references. No existing behavior is assumed correct merely because a helper exists.

The T324 batch is offline research only. No live account, key, order, service, active-slot or risk-limit changes are permitted.

## 9. Task sequence

| Task | Focus | GitHub Issue | Queue ID |
|---|---|---:|---|
| T324.1 | Causal driver hierarchy and thesis contract | #1457 | T900.1457 |
| T324.2 | Decision materiality and noise ablation | #1458 | T900.1458 |
| T324.3 | Pullback versus thesis invalidation | #1459 | T900.1459 |
| T324.4 | Persistence duration and censored episodes | #1460 | T900.1460 |
| T324.5 | Terminal wealth and payoff concentration | #1461 | T900.1461 |
| T324.6 | Capital survival envelope | #1462 | T900.1462 |
| T324.7 | Financial benchmark and sealed OOS validation | #1463 | T900.1463 |

Dependency graph:

```text
T324.1
  ├── T324.2
  │     └── T324.3
  └───────────┘
T324.3 ── T324.4
T324.4 ── T324.5
T324.3 + T324.4 + T324.5 ── T324.6
T324.2 + T324.3 + T324.4 + T324.5 + T324.6 ── T324.7
```

## 10. Acceptance and promotion boundary

The batch is complete only when the causal/persistence contract, deterministic offline research primitives, task-specific tests and pre-registered evaluation protocol exist with inspectable evidence.

Synthetic tests prove implementation behavior, not market validity. Historical OOS supports or rejects the research hypothesis. Paper-forward evidence checks operational behavior. Any later strategy registration or promotion remains subject to the existing KHS/Paper/KOS and owner gates.
