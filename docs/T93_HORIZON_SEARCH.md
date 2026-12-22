# T93 · 周期搜索、逐笔/订单簿与分币种周期选择

Status: architecture proposal, 2026-12-22. Only for offline historical research and Kairos observation.
Related: T92 fixed 15m/5m timing, T87 strategy library/game master, T91 BTC/ETH policy handoff,
T90 position/exit reconciliation, T5.4 live readiness, ADR-016, ADR-020.

## Why this exists

T92 evaluates a specific four-level timing stack: daily direction, 4h candidate, 15m filter and
5m entry/exit. That is a useful fixed hypothesis, not proof that 15m/5m is the right horizon for BTC
or ETH. Different symbols, volatility regimes and order-book conditions can favour different entry
and exit horizons. A rule that wins at 15m can lose after 1m costs, or only work when depth and
latency are available.

The platform therefore needs a **bounded, preregistered horizon search** over:

```text
entry horizon: 1m, 5m, 15m, 1h, 4h, 1d, tick, orderbook
exit horizon:  1m, 5m, 15m, 1h, 4h, 1d, tick, orderbook
filter/parent: daily/4h/15m fixed candidates
```

Entry and exit horizons are independent. A 15m filter may pair with a 5m entry and 1m exit; a
tick/order-book exit must not be claimed unless tick/L2 data, sequence and queue evidence exist.

## Authority split

```text
AI Game Master (offline research only)
  proposes the horizon grid, hypotheses, evidence IDs, trial budget,
  multiple-comparison correction and falsifiers
  cannot read sealed/live/account/private-rival data
  cannot write execution state or authorize live

Selection Engine (deterministic historical/paper)
  runs paired horizon candidates on identical market environment
  returns per-symbol selected horizon bundle or HOLD with reasons
  never auto-promotes or changes live

Runtime Selector (deterministic, frozen policy hash)
  consumes only the approved selected horizon/policy
  no LLM on the decision path; no order authority without T5.4/owner
```

## Same-environment paired arena

For both BTC and ETH separately, the comparison freezes:

```text
same symbol and UTC opportunity windows
same bar/tick/order-book manifest and data cutoff
same initial capital, risk envelope, max tranches and fees
same funding/cost model, latency distribution and quote rules
same external opportunity IDs and no-trade denominator
different entry/exit horizon candidates and their allowed execution costs
```

Candidates are paired by opportunity ID; no symbol shares cash, risk or evidence with the other.
A/A replay and candidate-order permutation must reproduce identical decisions. A candidate that
only wins by using future bars, a different data version, missing no-trade rows, unrealistic close
fills or optimistic tick/L2 assumptions is rejected.

## Data and clock contract

```text
UTC half-open intervals [open, end)
bar millisecond close fields normalized to end=close_ms+1
known_at = max(period_end, source_visible, local_received)
late final versions must not rewrite already-issued decisions
tick/orderbook require sequence, depth, queue and partial-fill evidence
missing/unknown data -> HOLD/UNAVAILABLE/INCOMPLETE, never interpolated as fact
```

Each horizon has a distinct execution model:

```text
bar horizons: signal close -> next marketable quote after decision latency
1m/5m/15m: spread, fees, funding and slippage stress
tick: event clock, latency, queue position and partial fill
orderbook: sequence/depth, book gaps, queue position and cancel/fill evidence
```

No fill at the trigger bar close price. A tick/order-book claim requires the corresponding data
and evidence; otherwise the result is incomplete, not a winner.

## Search and selection

1. **Preregister** the candidate grid per symbol, trial cap, search budget, training windows,
   validation/holdout blocks and multiple-comparison correction.
2. **Propose** the grid and hypotheses through T93.4 (AI offline); freeze the proposal hash.
3. **Run** all candidates on paired identical environments (T93.2/T93.6); retain failures.
4. **Select** only with net-of-cost improvement, worst-regime floor, drawdown/tail, turnover,
   latency/cost sensitivity, sample sufficiency and disjoint validation (T93.5).
5. **Abstain** when data is incomplete, evidence is weak or no horizon beats the incumbent.
6. **Audit** leakage, multiple comparisons and missing tick/L2 (T93.7).
7. **Hand off** evidence only to owner review (T93.8); no automatic live switch.

Mean return alone never wins. One lucky block, one regime, one symbol or a very small trade count
cannot justify a horizon. Holdout cannot be repeatedly tuned. The selected bundle is per symbol:
BTC and ETH may choose different entry/exit horizons; no cross-symbol inheritance.

## Task map

```text
T93.1 horizon registry and causal clock
T93.2 paired multi-horizon arena
T93.3 1m/tick/orderbook execution cost model
T93.4 AI Game Master offline horizon proposal
T93.5 BTC/ETH per-symbol horizon selection and robustness
T93.6 historical multi-horizon ablation
T93.7 KTB audit for pseudo-improvement/leakage
T93.8 evidence handoff and owner gate (blocked)
```

No live key, order, service change, automatic promotion or automatic live switch is permitted.
