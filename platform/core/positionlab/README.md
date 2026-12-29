# Jiangliu Position Lab — offline foundation

Package: `github.com/huliye24/emergenzix/platform/core/positionlab`

This package is the first executable foundation for T327. It is deliberately
offline and has no exchange client, order adapter, scheduler, live key or
strategy-promotion path.

## Implemented in this tranche

- Position and tranche types with long/short stop validation.
- Append-only event application for ENTRY, ADD, REDUCE, STOP_UPDATE,
  TAKE_PROFIT and EXIT.
- FIFO close accounting with per-tranche entry and stop retention.
- Point-in-time guard: event data cutoff cannot be later than the event time.
- Duplicate event and non-monotonic timestamp rejection.
- Cost-aware planned stop-risk sizing with four candidate arms:
  fixed notional, fixed risk, volatility scaled and portfolio risk budget.
- Mark-to-market equity, deterministic event/mark replay, equity metrics and
  a stable ledger digest.

## Explicitly not implemented yet

- Exchange-specific contract and liquidation rules.
- OHLC stop-trigger ordering, gap fills, latency, partial fills and market impact.
- Bull/bear conditional position policies.
- Entry/exit signal generation or market-data ingestion.
- Full PM02–PM07 experiment runners, walk-forward orchestration and Monte Carlo.
- T326 SN8/SN50/SN10 repairs or integration.
- Production, Paper or live order execution.

The replay consumes already-declared events and marks. It does not pretend
that a stop level is an executable fill or infer fills from candle extremes.

## Minimal sizing example

```go
input := positionlab.SizingInput{
    Equity: 10_000, EntryPrice: 100, StopPrice: 95,
    RiskFraction: 0.01, MaxLeverage: 2,
    FeeBps: 5, SlippageBps: 5,
}
candidate, err := positionlab.SizePosition(input, positionlab.SizeFixedRisk)
if err != nil {
    return err
}
_ = candidate // inspect quantity, notional and estimated stop risk
```

## Test

From `platform/core`:

```bash
go test ./positionlab
```

Tests are committed with the package. They must pass in the repository's
Go 1.22 environment before this tranche is considered verified.
