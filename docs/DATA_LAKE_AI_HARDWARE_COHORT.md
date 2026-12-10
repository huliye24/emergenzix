# AI Hardware Equity Cohort — Data Lake Intake

Status: **M1, M2 and M3 implemented and verified on the AWS research node.**
Nothing here is promoted to a strategy, and no order permission is granted.

- M1 — seven-instrument Yahoo daily cohort (`cross_asset_daily_lake`)
- M2 — Binance tokenized-equity print capture, own root prefix (`binance_equity_token`)
- M3 — daily basis and intraday liquidity report (`ai_hardware_basis_report`)

## Why the cohort is split across two providers

The requested names (AMD, MU, WDC, STX, AMAT, SHAZ, CAT) trade on US venues. Binance
also lists *tokenized* versions of most of them as `xxxB`/USDT spot pairs
(`AMDBUSDT`, `MUBUSDT`, `WDCBUSDT`, `STXBUSDT`, `AMATBUSDT`, `SHAZBUSDT`).

The tokenized pairs are **not** used as the research price series, for three measured
reasons:

1. **Short history.** Tokenized pairs return 72–183 daily bars (3–6 months). Yahoo
   returns 1282 bars (5 years) for six of the seven names.
2. **Moving basis.** Token close vs underlying close is not a fixed peg — see the
   measured basis table below. Modelling the token as the stock folds basis noise
   into returns.
3. **24x7 trading.** Tokenized pairs print 15-minute bars around the clock with a
   2–4x volume peak in the US session (14:00–21:00 UTC), so a 15-minute series mixes
   real equity liquidity with thin overnight prints.

`CAT` is not listed on Binance at all; it is served from the same Yahoo provider as the
rest of the cohort.

## M1 — Yahoo daily cohort

- `backend/emergenzix_api/data/cross_asset_ai_hardware_v1.json` — seven Yahoo daily
  instruments (`asset_class=equity`, `instrument_type=common_stock`).
- `load_catalog` now validates against a catalog-declared `instrument_count`
  (defaulting to 100 for the existing catalogs) instead of a hard-coded 100.
- `Instrument.history_start` plus `minimum_coverage_rows` let an instrument that
  listed inside the requested window be gated on the history it could actually have,
  rather than failing the gate or silently accepting a truncated response.

## M2 — Binance tokenized-equity prints

`backend/emergenzix_api/binance_equity_token.py` captures the six `xxxB` pairs into
`market-data/tokenized-equity/v1`, a prefix disjoint from the daily lake, and refuses
to guess:

- the still-forming tail bar is dropped, never stored as closed
- bars must sit on the interval grid with no duplicates, no invalid OHLC, no negative
  volume, and no imputation
- `missing_24x7_slots` measures gaps against the 24x7 clock, not against row count
- every manifest carries `not_a_substitute_for` and a `basis_caveat` naming the
  underlying, plus `research_only: true`, `promotion_permission: none`, and
  `cross_provider_imputation: false`
- the US-session split is reported only for intraday intervals; on daily bars it is
  recorded as `not_applicable_for_daily_bars` rather than a misleading `0.0`

## M3 — basis and liquidity research

`backend/emergenzix_api/ai_hardware_basis_report.py` joins the two cohorts on calendar
date and reports the basis. A date present in only one provider is dropped, never
filled; fewer than five common closes fails closed instead of summarizing noise.

## Verified results (2026-12-10)

Basis, token close vs underlying close, common days only:

| Instrument | Token | Days | Window | Mean | Stdev | Min | Max | Return corr |
|---|---|---|---|---|---|---|---|---|
| AMD | `AMDBUSDT` | 119 | 2026-06-23 → 2026-12-09 | +0.04% | 1.61% | −8.65% | +6.60% | 0.897 |
| MU | `MUBUSDT` | 126 | 2026-06-11 → 2026-12-09 | +0.19% | 1.90% | −3.19% | +15.87% | 0.901 |
| WDC | `WDCBUSDT` | 110 | 2026-07-07 → 2026-12-09 | −0.17% | 1.85% | −11.59% | +5.04% | 0.889 |
| STX | `STXBUSDT` | 69 | 2026-09-02 → 2026-12-09 | −0.22% | 1.48% | −5.22% | +4.77% | 0.936 |
| AMAT | `AMATBUSDT` | 94 | 2026-07-29 → 2026-12-09 | +0.06% | 1.23% | −4.75% | +3.55% | 0.923 |
| SHAZ | `SHAZBUSDT` | 50 | 2026-09-30 → 2026-12-09 | +0.16% | 2.39% | −5.10% | +6.80% | 0.947 |

Intraday liquidity, 999 closed 15-minute bars, zero missing 24x7 slots:

| Instrument | Zero-volume share | US-session volume share |
|---|---|---|
| AMD | 0.60% | 37.70% |
| MU | 0.00% | 46.76% |
| WDC | 7.01% | 39.18% |
| STX | 12.41% | 28.76% |
| AMAT | 8.31% | 41.97% |
| SHAZ | 5.91% | 39.10% |

The mean basis is small, but the tails are not: the token traded 8–16% away from the
underlying close on individual days, and return correlation is 0.889–0.947 rather than
1.0. A token-only backtest therefore carries basis risk that a stock backtest does not.

Full generated report: [TOKENIZED_EQUITY_BASIS_2026_12_10.md](TOKENIZED_EQUITY_BASIS_2026_12_10.md).

## Verification performed

- `python -m pytest` on the three new/extended suites → 28 passed
  (`test_cross_asset_daily_lake.py` 12, `test_binance_equity_token.py` 10,
  `test_ai_hardware_basis_report.py` 6).
- M1 end-to-end on the AWS node: seven instruments exported, 1282 daily rows each and
  205 for SHAZ (gate 147, declared listing date 2026-02-18).
- M2 end-to-end: six pairs captured at 15m (999 rows each, zero missing 24x7 slots) and
  at 1d (170/182/156/99/134/71 rows).
- M3 end-to-end: six of six instruments reported, no failures.

## Known limits

- SHAZ has ~10 months of history. It should not be pooled with five-year names in a
  cross-sectional panel without a shorter common window.
- Yahoo is a research reference feed, not an execution venue. No bar here grants any
  order or promotion permission.
- The 14:30–21:00 UTC session window is fixed to US standard time; daylight saving is
  not modelled, so the session split is a coarse liquidity measure, not a session clock.
- Token objects are stored as JSON, not Parquet as in the daily lake. That is a
  deliberate simplification for this first intake and should be revisited if the
  cohort grows.
- The pipeline was executed out of a scratch checkout on the node
  (`/tmp/aihw`) to avoid touching the deployed service; the code is committed here but
  not yet deployed as a systemd unit.

