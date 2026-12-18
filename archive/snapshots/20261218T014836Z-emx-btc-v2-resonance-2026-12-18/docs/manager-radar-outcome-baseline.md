# Radar Candidate Outcome Baseline — 2026-12-17

## What was measured

For each 1D/4h radar candidate (1D/4h trend + 4h Donchian breakout), research
outcome labels:

- entry = next 4h open after the signal;
- initial stop = candidate stop_distance;
- target = +2R;
- if stop and target are both inside one bar, stop is counted first (conservative);
- horizon = 180 × 4h bars (30 days);
- costs = 7 bps per side; funding is not yet included in this first labeler;
- no orders, no execution engine.

## Results (2020-01-01 to 2024-12-31, development diagnostic)

| Metric | BTC | ETH |
|---|---:|---:|
| Candidates | 36 | 39 |
| Wins at +2R | 13 | 10 |
| Precision@2R | 36.1% | 25.6% |
| EER (net R per candidate) | **+0.0799R** | **−0.2707R** |
| 95% bootstrap CI | **[−0.1896, +0.3165]** | **[−0.6641, −0.0372]** |
| Total R | +2.88 | −10.56 |
| Avg win R | +1.96 | +1.96 |
| Avg loss R | −0.98 | −1.04 |
| Avg hold (4h bars) | 24.1 | 18.1 |
| Stops / timeouts | 21 / 2 | 29 / 0 |

## Verdict

**Baseline not passed:**

- BTC is slightly positive but the 95% CI includes zero;
- ETH is negative with a CI entirely below zero;
- only 36/39 candidates in five years, so the sample is small;
- this is a diagnostic baseline on already-used 2020-2024 data, not a fresh
  holdout;
- no evidence that adding a confirmation threshold will rescue the radar, and
  the threshold must not be tuned on this same sample.

## Next

Do not add a second filter to this baseline. A genuine H3 confirmation
hypothesis must use a fresh, untouched dataset (forward data from the current
derivatives collector) and a pre-registered single threshold. Until enough
forward data exists, the radar baseline is negative/inconclusive.

No LongTrendEngine, no 15m/5m execution, no model authority, no live.
