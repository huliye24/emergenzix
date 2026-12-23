# T258 · Engineering Data Acquisition and Materialization

Status: task batch, 2026-12-23. Engineering data, with explicit gap handling.

## Current basis

```text
BTC 1h/4h/1d present on A10 (2019-09-08..2026-12-19)
BTC/ETH 4h/1d present in state64 cache (2022-01-01..2026-12-20)
ETH 1h/15m, funding, OI, trades, orderbook missing
```

## Task cards

```text
T258.1 offline market-data adapter contract           ready
T258.2 ETH 1h/15m gap ingestion or BLOCKED            backlog
T258.3 funding/OI/trades/orderbook schema             backlog
T258.4 idempotent backfill/checkpoint                 backlog
T258.5 cross-source reconciliation                    backlog
T258.6 dataset build/cache and manifest               backlog
T258.7 source priority and conflict handling          backlog
T258.8 owner data acquisition/backfill runbook        blocked
```

## Rules

- Missing real snapshot must be recorded as BLOCKED/gap; never synthesize data.
- Raw exchange export > resampled > derived outputs; conflicts are HOLD/audit.
- No network in library code, no live key/account access, no fabricated
  funding/OI/trade/orderbook, no silent source switch.
- Owner-approved acquisition/backfill is a separate runbook and gate.
