# Consensus Phase Engine

Updated 2026-12-20.

## Purpose

The phase engine is a transparent, causal classifier that maps a State64
snapshot plus its surrounding trend/flow context into a consensus lifecycle
phase. It is a research model, not an oracle and not order authority.

## Phases

```text
DISAGREEMENT
SEED
EARLY
VALIDATION
REINFORCEMENT
FRAGILE
DIVERGENCE
UNWIND
```

## Rules

- Side is defined by State64 1d/4h trend alignment.
- Directional momentum/flow are used for the current side (a short uses falling
  price and sell-side flow as confirmation).
- Consensus rises with momentum, volume, takers and lower volatility.
- Fragility rises with fading momentum/flow, high volatility and weak volume.
- Phases are computed only from the current closed bar and previous phase; no
  future bars are used.

Entry/exit gate used in the first experiment:

```text
probe: EARLY or VALIDATION
add:   VALIDATION or REINFORCEMENT
exit:  FRAGILE or DIVERGENCE or UNWIND
```

This first phase rule is heuristic and must be validated by historical replay,
out-of-sample tests and agent simulation before it can be promoted.

## Historical results

Baseline (no phase gate, with loss cap and State64 invalidation exit):

```text
run 20261220T061613Z
trades 7, wins 0, final 50.60u, halted 2022-09-09
```

Phase-gated:

```text
run 20261220T061929Z
events 10884
trades 211
wins 61 / losses 150
win_rate 28.91%
profit_factor 0.812
final_equity 50.64u
halted 2024-02-13
```

Neither passes the historical gate. The phase engine is therefore a research
instrument, not a promotion.
