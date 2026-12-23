# T257 · Engineering Data Foundation

Status: task batch, 2026-12-23. Engineering data, not just research ideas.

## Audited data holdings

```text
A10 /data/kairos-lab/data/btc-second-wave:
  BTCUSDT 1h  63,806 bars  (2019-09-08 .. 2026-12-19 UTC)
  BTCUSDT 4h  15,952 bars
  BTCUSDT 1d   2,660 bars
  ~13 MB JSON; BTC only; raw-looking OHLCV

A10 /data/kairos-lab/emx-work/data/state64-cache.json:
  BTCUSDT 4h 10,884, 1d 1,814
  ETHUSDT 4h 10,884, 1d 1,814
  2022-01-01 .. 2026-12-20; ~5.2 MB; both symbols, 4h/1d only

KTB /data: no market dataset files observed
KRA/KIL: not SSH-reachable from this workstation in the audit; docs describe
  KRA game evidence, not a raw market archive
```

## Missing / caveats

```text
ETH 1h/1m/15m raw history not present in the audited A10 snapshot
funding, open interest, trades, orderbook/tick absent
BTC first bar looks like a placeholder (flat 10000, tiny volume) -> verify
derived outputs/models are not substitutes for raw data
KRA game evidence is not market history
```

## Task cards

```text
T257.1 source/snapshot inventory        ready
T257.2 raw OHLCV offline importer       ready
T257.3 completeness/quality checks      ready
T257.4 resampling and PIT boundaries    backlog
T257.5 funding/OI/trade/book gaps       ready
T257.6 immutable dataset version/manifest backlog
T257.7 split/embargo/leakage audit      backlog
T257.8 data readiness owner scorecard   blocked
```

No card may fabricate missing fields, silently repair data, use future data or
claim derived reports equal raw data. No network/live.
