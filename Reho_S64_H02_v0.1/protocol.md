# Reho S64-H02 v0.1 Protocol

**Date:** 2026-12-30 UTC. **Base:** #1582 fixed commit `fab6e7ef` (ancestor verified). H02 reuses H01 synthetic worlds and public research materials; no real BTC data, no exchange/account, no live executor, no production/approval/leverage/risk change.

## 0. Four CPU preflight receipts (must pass before SN50/SN8)

1. **Version reuse:** `fab6e7ef` is an ancestor; SN8 V2 (`sn8_performance.go`, `sn8_challenge.go`) and SN50 V2 (`sn50_score.go`, `sn50_comparison.go`) SHA256 recorded.
2. **SN8 clock:** Go V2 tests pass; UTC day-open required; risk samples max 180s; missing day-open and >180s gaps return incomplete; daily/4h decision cycles do not replace risk observations.
3. **Chronos marginal vs joint:** (98,98)/(102,102) and (98,102)/(102,98) have identical time-point marginals but joint below-99 probabilities 50% and 100%; C/D require joint path evidence, not marginal quantiles.
4. **SN50 mask=0:** reads no State64; same action with changed ledger is distinguished from corrected decision change; masks 1/2/4 = State64/consensus divergence/funding flow.

Receipts: `independent_verification/preflight_receipts/`.

## 1. Units and clocks

- Decision clock: BTC daily / ETH 4h State64 semantics separately; State64 integer labels not merged.
- SN8 risk clock: actual UTC day-open net equity and <=180s risk observations; no interpolation/forward fill; absent fine-grained trajectory => incomplete.
- SN50: 8 masks 0..7, feature bits 1/2/4; prediction metric version H02-SN50-v1, horizon 1 next valid state, daily/4h; negative controls time shuffle, delayed feature, label permutation.
- Reho/Chronos architecture dimension is independent of SN50 feature masks; C/D HOLD (E08/E09 active; no H02 GPU authorization); B proxy is H01-RehoStateFilter, not official E08/JL.

## 2. Phases

- **H02-0:** A0/A1 ledger, long/short, trailing, partial, gap, fill failure, duplicate; BTC daily and ETH 4h semantics separately verified.
- **H02-1:** TRAIN fit, CAL temperature calibration, VALID select mask, SEALED final; feature increments vs mask 0; no re-fit on SEALED.
- **H02-2:** SN8 synthetic risk ledger; UTC day-open, 180s sampling, daily/initial loss, max drawdown, tail, risk touches, fees/slippage/fill failure, survival/coverage. Since H01 final metrics are aggregate, SN8 paths are synthetic reconstruction; real complete survival HOLD.
- **H02-3:** separate SN50/SN8/economic evidence; no unvalidated composite; keep negative controls; choose candidate on VALID only.
- **H02-4:** reuse H01 final sealed 64 worlds for A0/A1/B/E; C/D HOLD; no real historical BTC; no promotion.

## 3. Gates

C (Chronos) and D (Reho+Chronos) remain HOLD. Real BTC-F01..F04 remain HOLD under D01-A/D01-D. No new trading system; no access to exchange/account; no live change.
