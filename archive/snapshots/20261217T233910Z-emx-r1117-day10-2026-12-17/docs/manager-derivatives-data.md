# Binance Derivatives / Order-Flow Data Layer

## Purpose

A public official-data sensor layer for the LongTrend radar. This is data
infrastructure, not a trading strategy and not a source of orders.

## Snapshot fields

- premiumIndex: markPrice, indexPrice, lastFundingRate, nextFundingTime, time,
  interestRate;
- openInterest: openInterest, time, notional estimate;
- basis and basis_pct (mark - index);
- global/top-account/top-position long-short ratios (5m period, latest);
- taker buy/sell ratio (5m);
- depth snapshot (default top 100 bids/asks), spread, bid/ask notional,
  imbalance;
- last 5m kline (OHLCV, quote volume, taker-buy base/quote, close time);
- source, timestamp, errors, forward_only_metrics flag.

## Availability limits

- K-lines, funding history: generally longer history;
- OI and long/short ratio history: limited endpoint windows, period-dependent;
- depth and order book: current snapshot only; **forward collection required**;
- aggTrades / microstructure history: limited; not included in this first
  snapshot layer;
- missing endpoints are recorded in `errors`; data is never synthesized.

## Storage

- Append-only hash-chained ledger:
  `data/research/emx-derivatives-ledger.jsonl`
- Event kinds: `DERIVATIVE_SNAPSHOT`, `DERIVATIVE_BACKFILL`,
  `DERIVATIVE_COLLECT_ERROR`.
- Collector: `scripts/emx_derivatives_collect.py`
- Interval: 300 seconds.
- No orders, no model, no account access.

## Usage

```bash
python scripts/emx_derivatives_collect.py \
  --symbols BTCUSDT,ETHUSDT,WDCUSDT,STXXUSDT \
  --ledger data/research/emx-derivatives-ledger.jsonl \
  --interval 300
```

`--once` collects one snapshot; `--backfill` attempts official endpoint history
and records only what the API returns.

## Caveats

Public data is available to institutions too; owning the data is not an edge.
Feature construction, availability-time correctness, normalization, and OOS
incremental value remain to be tested. This layer currently collects data only;
it is not connected to H1/H2 or any execution engine.
