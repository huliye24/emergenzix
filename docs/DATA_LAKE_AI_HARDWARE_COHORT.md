# AI Hardware Equity Cohort — Data Lake Intake

Status: **M1 implemented and verified**. M2 and M3 are planned, not implemented.

## Why the cohort is split across two providers

The requested names (AMD, MU, WDC, STX, AMAT, SHAZ, CAT) trade on US venues. Binance
also lists *tokenized* versions of most of them as `xxxB`/USDT spot pairs
(`AMDBUSDT`, `MUBUSDT`, `WDCBUSDT`, `STXBUSDT`, `AMATBUSDT`, `SHAZBUSDT`).

The tokenized pairs are **not** used as the research price series, for three measured
reasons:

1. **Short history.** Tokenized pairs return 72–183 daily bars (3–6 months). Yahoo
   returns 1281 bars (5 years) for six of the seven names.
2. **Persistent basis.** Token price vs underlying close is not a fixed peg. Measured
   on 2026-12-10: MU +7.8%, SHAZ +6.4%, WDC +2.4%, AMD +1.3%, STX +1.1%, AMAT +0.02%.
   Modelling the token as the stock would fold basis noise into returns.
3. **24x7 trading.** Tokenized pairs print 15-minute bars around the clock with a
   2–4x volume peak in the US session (14:00–21:00 UTC), so a 15-minute series mixes
   real equity liquidity with thin overnight prints. Measured zero-volume share of
   15-minute bars over ten days: 0.6% for `AMDBUSDT`.

`CAT` is not listed on Binance at all; it is served from the same Yahoo provider as the
rest of the cohort.

## What this change adds

- `backend/emergenzix_api/data/cross_asset_ai_hardware_v1.json` — seven Yahoo daily
  instruments (`asset_class=equity`, `instrument_type=common_stock`).
- `load_catalog` now validates against a catalog-declared `instrument_count`
  (defaulting to 100 for the existing catalogs) instead of a hard-coded 100.
- `Instrument.history_start` plus `minimum_coverage_rows` let an instrument that
  listed inside the requested window be gated on the history it could actually have,
  rather than failing the gate or silently accepting a truncated response.

Provider preservation is unchanged: neither cohort fills the other's missing bars, and
every manifest still carries `research_only: true`, `promotion_permission: none`, and
`cross_provider_imputation: false`.

## Verification performed

`python -m pytest backend/tests/test_cross_asset_daily_lake.py` → 12 passed.

End-to-end run of the CLI on the AWS research node with
`--catalog cross_asset_ai_hardware_v1.json --start 2021-10-30 --end 2026-12-10`:

| Instrument | Status | Rows | First bar | Notes |
|---|---|---|---|---|
| AMD | exported | 1282 | 2021-11-01 | |
| MU | exported | 1282 | 2021-11-01 | |
| WDC | exported | 1282 | 2021-11-01 | |
| STX | exported | 1282 | 2021-11-01 | |
| AMAT | exported | 1282 | 2021-11-01 | |
| CAT | exported | 1282 | 2021-11-01 | not listed on Binance |
| SHAZ | exported | 205 | 2026-02-18 | gate 147 rows, declared listing date |

SHAZ bars open at `14:30:00Z`, which is the 09:30 ET equity open.

## Known limits

- SHAZ has ~10 months of history. It should not be pooled with five-year names in a
  cross-sectional panel without a shorter common window.
- Yahoo is a research reference feed, not an execution venue. No bar here grants any
  order or promotion permission.
- The `*B` tokenized pairs are not ingested yet (M2), so basis and off-session
  liquidity cannot be studied from this lake until that lands.
