# T259 · Engineering Features and Labels Pipeline

Status: task batch, 2026-12-23. Concrete engineering implementation over the
available BTC/ETH snapshots; no new idea-only cards.

## Inputs available now

```text
BTC 1h/4h/1d raw-looking OHLCV (A10)
BTC/ETH 4h/d1 state64 cache
missing: ETH 1h/15m, funding, OI, trades, orderbook
```

## Cards

```text
T259.1 feature catalog and definitions           ready
T259.2 BTC/ETH basic features                    backlog
T259.3 label / forward-return construction       backlog
T259.4 feature/label version and manifest        backlog
T259.5 PIT/embargo/leakage audit                 backlog
T259.6 KHS/KRA/Paper feature parity              backlog
T259.7 incremental build/cache/missing handling  backlog
T259.8 owner feature-readiness scorecard         blocked
```

## Rules

- Every feature records known-time, window, units, symbol, source and missing
  policy. No future bar, hidden revision or cross-symbol contamination.
- Labels and blind/test windows cannot overlap; embargo is explicit.
- Missing data remains missing; no synthetic funding/OI/orderbook.
- KHS/KRA/Paper parity differences are HOLD/audit, not silent rounding.
