# H3 Pre-Registration: One OI Confirmation Threshold

## Status

Implemented, forward collection in progress. Not backtested; not validated.

## Hypothesis

For 1D/4h radar candidates, an additional **OI confirmation** increases the
post-cost expected R (EER) and +2R precision relative to the same radar without
confirmation.

## System boundary

Research radar only:

- 1D/4h trend + 4h Donchian breakout candidate;
- entry = next 4h open;
- initial stop = candidate stop distance;
- target = +2R; stop-first if both are inside one bar;
- horizon = 180 × 4h bars (30 days);
- 7 bps per side; funding is not included yet;
- no orders, no 15m/5m execution, no model authority, no live.

## Single parameter

- **θ = +0.5% OI change**;
- lookback is fixed at 3 snapshots = 15 minutes at the 5-minute collector
  cadence;
- no other parameter may be tuned in this experiment;
- snapshot must satisfy `snapshot.ts <= candidate.signal_ts`;
- fewer than 4 usable snapshots or a missing OI field => not confirmed;
- LONG and SHORT both require OI change >= +θ (new-position confirmation);
- no threshold retune on the same sample; if it fails, remove the sensor.

## Data

Source: `DERIVATIVE_SNAPSHOT` events from the forward Binance USD-M collector.
Depth, long-short ratios and basis are collected but not used in H3.

Historical OI is not long enough for a 2020-2024 reconstruction, so H3 must use
fresh forward data. The 2020-2024 radar outcome baseline and taker-flow
experiment are development diagnostics only.

## Acceptance / decision rule

Do not make a decision until there are at least 30 confirmed and 30
unconfirmed forward candidate outcomes (stratified counts; report insufficiency
otherwise). Then require:

1. confirmed EER > unconfirmed EER;
2. confirmed EER > 0 and 95% bootstrap CI lower bound > 0;
3. confirmed +2R precision > unconfirmed precision;
4. candidate frequency does not collapse to an unusable level;
5. no material degradation in worst loss / tail;
6. all data timestamps are available-time correct and complete.

Otherwise: discarding the OI sensor is the default; do not add another filter.

## Current check (2026-12-17)

Collector ledger already has 5 snapshots per symbol, enough for the 15-minute OI
calculation, but not enough forward candidate outcomes to validate anything.

No LongTrendEngine, no execution, no live.
