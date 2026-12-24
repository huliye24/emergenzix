# T322 · Bull/Trend Regime Challenger Batch

Status: challenger batch, 2026-12-24. A bull-market hypothesis is a research
question, not a live promotion reason.

## Why this batch

Recent Paper data (about 3 days, not a full 7-day forward, 100 feed errors)
showed negative trend/momentum baselines. If a bull regime is approaching, the
right response is a **causal regime challenger**, not unlocking live or
lowering the promotion gate.

## Required research flow

```text
causal BTC/ETH bull/trend regime definition
  -> 3-5 trend / breakout / momentum / second-wave challengers
  -> KHS historical OOS, cost, regime-stratified evidence
  -> Paper 7-day shadow/forward (paper-only)
  -> KOS proposal against the current 2 active slots
  -> owner gate (manual, versioned)
  -> at most one active-slot replacement proposal
```

## Regime contract

Regime labels may use only data visible at the decision time. Thresholds and
the calendar are frozen before evaluation. Missing/stale bars are `UNKNOWN`,
not automatically a trend. BTC and ETH regimes may differ and must not be
silently mixed. The historical dataset cutoff is distinct from the later Paper
observation window.

## Safety boundaries

- No live key/account/order/service mutation in this batch.
- Live remains paused; the two existing active slots are not changed.
- No auto promotion, auto approval, auto merge or live switch.
- No candidate is live-ready merely because it is trend-following or because
  the owner expects a bull market.
- Failed arms and negative results are retained; no cherry-picked regime window
  or repeated test-set selection.
- `active <= 2` remains a hard library invariant (T321).
- An external coherent bundle can only reach manual review; structural tests
  never prove profitability or runtime readiness.

## Cards

```text
T322.1  causal bull/trend regime contract and frozen calendar   ready
T322.2  3-5 trend/breakout/momentum challenger batch            backlog -> T322.1
T322.3  KHS historical OOS, costs and regime stratification     backlog -> T322.1,T322.2
T322.4  Paper 7-day shadow/forward                              backlog -> T322.3
T322.5  KOS regime-conditional selection + 2-slot proposal      backlog -> T322.4
T322.6  owner gate, capacity and rollback                       backlog -> T322.5
T322.7  weekly public-safe data feedback to GitHub              backlog -> T322.4
T322.8  reject, archive and stop conditions                     backlog -> T322.5,T322.6
```
