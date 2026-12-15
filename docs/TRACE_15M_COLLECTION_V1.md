# 15-Minute Market-Trace Collection for BTC/ETH — v1

Status: **deployed on the Ningxia CPU node, running on a 15-minute timer.
Research only: no order path, no promotion.**

This is step 1 of the trace / web backtest work: collect the observable inputs
that the repository's market-trace and web models use, into an independent store.

## 1. What is collected (per 15m bar, per symbol)

| Field group | Fields |
|---|---|
| Perp candle | `open/high/low/close/volume/quote_volume` |
| Perp taker flow | `perp_taker_buy_quote`, `perp_taker_sell_quote`, `perp_taker_buy_share` |
| Spot candle | `spot_open/high/low/close/volume/quote_volume` |
| Spot taker flow | `spot_taker_buy_quote`, `spot_taker_sell_quote`, `spot_taker_buy_share` |
| Open interest | `open_interest`, `open_interest_value`, `oi_change_pct` |
| Long/short ratios | `global_long_short_ratio`, `top_account_long_short_ratio`, `top_position_long_short_ratio` |
| Funding | `funding_rate`, `funding_time`, `funding_mark_price` (last settle inside the bar) |
| Derived | `return_pct`, `spot_turnover_ratio` (vs prior 6 bars), `perp_turnover_ratio`, `trace_regime`, `event_kinds`, `strength_score` |
| Provenance | `open_ms`, `close_ms`, `available_ms`, `collected_at`, `complete` |

`trace_regime` / `event_kinds` / `strength_score` are the exact rules from
`ops/analyze_market_trace_cycles.py` (turnover ≥ 1.8×, |ΔOI| ≥ 0.5%, spot taker
buy share ≥ 0.55 / ≤ 0.45, synchronous spot+OI bonus), so the data feeds that
analysis directly. A bar is written only when perp candle and open interest are
present; `complete` is true when spot and all three ratio sources are present.

## 2. Where it lives

```text
/home/ubuntu/iron-horizon/data/trace-15m/
  BTCUSDT/bars-YYYY-MM.jsonl
  ETHUSDT/bars-YYYY-MM.jsonl
  state/seen-<SYMBOL>.json     dedupe index by bar open time
  state/run-<timestamp>.json   per-run source status and counts
```

The 4h kline cache under `outputs/four-hour-roll-v1/data/` (and the node's
`data/klines/`) is not touched.

## 3. Sources and retention

| Source | Endpoint | Notes |
|---|---|---|
| Spot 15m klines | `api.binance.com/api/v3/klines` | taker buy quote volume is field 10 |
| Perp 15m klines | `fapi.binance.com/fapi/v1/klines` | same layout |
| Open interest 15m | `/futures/data/openInterestHist` | history ~30 days, 500 rows/page, returns latest rows in window → page backwards |
| Long/short ratios 15m | `globalLongShortAccountRatio`, `topLongShortAccountRatio`, `topLongShortPositionRatio` | same window/limit behaviour |
| Funding | `/fapi/v1/fundingRate` | attached to the bar whose end contains the settle time |

Binance rejects `openInterestHist` with `startTime` older than 30 days
(`-1130`), so the collector caps backfill at **29 days**. History before that
must come from the node's own collectors.

## 4. Deployment

- `systemd`: `iron-horizon-trace-15m.service` (oneshot, `--hours 24 --proxy`)
  and `iron-horizon-trace-15m.timer` (`OnCalendar=*:0/15`, `Persistent=true`).
- Proxy: `http://127.0.0.1:7890` (the node's mihomo).
- First run backfilled **29 days**:
  - BTCUSDT 2,784 bars, 2,784 `complete` (2,284 new + 500 duplicates)
  - ETHUSDT 2,784 bars, 2,784 `complete` (2,284 new + 500 duplicates)
  - store ≈ 6.9 MB across two monthly files per symbol (Nov + Dec 2026).
- Regime mix over the backfill (BTC): HIGH_TURNOVER_MIXED 138, SPOT_SELL_IMPULSE 91,
  SPOT_BUY_IMPULSE 69, LEVERAGED_RISE 9, BEARISH_BUILD 9, LONG_LIQUIDATION 6,
  DELEVERAGING_RISE 4.
- `tests/test_trace_15m_collector.py` — 7 tests pass locally and on the node
  (kline buy/sell split, source join, OI requirement, enrichment rules, store
  dedupe, failed-source handling, CLI fail-closed).

## 5. What already exists on the node / in S3

- Node: `/var/lib/emergenzix/derivatives-15m` (service
  `emergenzix-derivatives-collector.service`, active) already stores BTC-only
  15m microstructure evidence since early November: WS trade flow (active buy/sell),
  liquidations, depth, OI, ratios, taker ratio, premium/funding rate. It does not
  include spot taker flow and does not cover ETH.
- S3 bucket `emergenzix-research-382309211832-cn-northwest-1-an` exists with
  `market-data/v3/{bronze,silver,gold,manifests,catalogs}`, `experiments/`,
  `runs/`. `market-data/v3` currently holds `provider=yahoo_chart` and
  `provider=dukascopy_bid` candles only — no derivative/trace objects existed
  there before this work.

## 6. S3 sync (added 2026-12-15)

The trace store is synced to the research bucket under its own prefix:

```text
s3://emergenzix-research-382309211832-cn-northwest-1-an/trace-15m/
```

- `ops/sync_trace_to_s3.sh` runs `aws s3 sync` with `--only-show-errors`.
- `ops/systemd/iron-horizon-trace-s3.service` + `.timer`: oneshot every 15
  minutes at `*:5/15` (5 minutes after each collection tick), `Persistent=true`.
- One-off run verified: 9 objects (`BTCUSDT/bars-2026-11.jsonl`,
  `BTCUSDT/bars-2026-12.jsonl`, `ETHUSDT/...`, `state/seen-*.json`,
  `state/run-*.json`), service `Result=success`, `ExecMainStatus=0`.

## 7. Next

1. Use the 29-day history that now exists to run a first trace/web backtest on
   BTC/ETH (small sample, in-sample: treat as mechanism check, not evidence of
   edge).
2. Port the web state machine (`UP_ATTACK → BREAKOUT → ACCEPTED_SUPPORT`) onto
   these bars and gate D+ adds / stops with it.
