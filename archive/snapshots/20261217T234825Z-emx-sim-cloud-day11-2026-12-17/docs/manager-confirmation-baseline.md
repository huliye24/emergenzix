# One-Parameter Taker-Flow Confirmation — 2026-12-17

## Experiment

Add a single confirmation sensor to radar candidates: taker buy share from the
official 4h kline.

- threshold θ = **0.05** (pre-registered for this diagnostic);
- LONG confirmed if taker buy share >= 0.55;
- SHORT confirmed if taker buy share <= 0.45;
- candidate outcome: next 4h open, +2R target, stop-first if both, 180-bar
  horizon, 7 bps per side, funding not yet included;
- 2020-2024 is an already-used development period (not a fresh holdout).

## Results

| Symbol | All candidates EER | Confirmed candidates | Confirmed EER |
|---|---:|---:|---:|
| BTC | +0.0799R (n=36, CI includes 0) | 0 | no sample |
| ETH | −0.2707R (n=39, CI below 0) | 2 (both +2R) | +1.955R (n=2) |

## Verdict

**Inconclusive; not a pass.**

- BTC threshold filters out all candidates;
- ETH only two confirmed candidates; both winners but no statistical meaning;
- the threshold is too strict for this 4h taker-flow sensor, but we must not
  lower it based on this same sample;
- no claim of edge, no engine, no execution, no live.

## Next discipline

- keep θ fixed on this sample;
- a future confirmation test requires fresh forward data and a pre-registered
  threshold/feature, not another historical tune;
- do not add a second sensor to rescue the result.

No LongTrendEngine, no 15m/5m execution, no model authority, no live orders.
