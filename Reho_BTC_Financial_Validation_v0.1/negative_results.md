# Negative results and blocked paths — BTC-F v0.1

This file records why no financial result exists. It is not a claim that Reho is profitable or unprofitable.

## Blocking results

1. **Data rights: HOLD_UNRESOLVED.** The candidate Binance-derived BTCUSDT 4h artifact has a matching SHA256 and usable audit-quality metadata, but no `data_sha256`-bound rights-clearance receipt. Public-archive provenance and documentation of a legal-public-data path are not current clearance. PR #1141 explicitly withheld source-derived artifacts pending source-specific rights review.
2. **Real-market replay license: HOLD.** #1140's 2026-12-28 review: “真实市场回放许可、原始实际可用时间、真实前瞻回放和费用/风险门未满足.”
3. **E0 real-data gate: OPEN.** #83's Go readiness contract exists and tests pass; the issue remains open pending actual real-data and SEALED_TEST audit.
4. **KHS real frozen-data gate: OPEN.** #955 remains open; no accepted empirical replay.
5. **Trend-persistence financial benchmark: HOLD.** #1463 remains open; its allowed benchmark module is absent on this base.
6. **Data continuity: PASS_WITH_DECLARED_GAPS.** 31 gaps >4h; max gap 60h; 11 rows have availability after close. Any future experiment must exclude gap-intersecting windows and cannot claim a continuous series.
7. **No F01 ledger.** The runner refused `freeze`, `run` and `verify` on HOLD. No model fit, threshold selection, sealed evaluation, fill ledger or wealth curve was produced.
8. **No financial figures.** The eight requested financial figure classes were not produced; the delivered MATLAB figures are explicitly preflight audit figures.

## Not failures of Reho

The absence of a financial result is an authorization and evidence-readiness failure, not evidence that Reho's state representation or hypothesis-failure module fails on BTC. No claim of effectiveness or harm is made.

## Next minimal improvement experiment

Acquire and record a rights clearance plus real-market replay license bound to one frozen dataset SHA. Then rerun preflight and, only if it passes, freeze and run F01 (cash, simple hold, frozen trend baseline) with KHS/KTB exact-ledger verification. F02–F04 remain blocked until F01 passes; B/C modules without valid #1145/#1143 calibration remain HOLD.

## Safety

No trading account, exchange credential, order, deployment, production service, E08/E09 or JL_CUDA resource was accessed or modified. The evidence ZIP excludes the raw restricted market artifact.
