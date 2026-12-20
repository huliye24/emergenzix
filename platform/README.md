# Emergenzix / Kairos Platform (Go)

Phase T1: core domain and risk contracts.

```text
platform/
  go.work
  core/
    domain/     shared types: side, decision, tranche, risk decision, order intent
    risk/       single risk kernel: 71u capital, 20u risk, 5u tranches,
                4 tranches, 20u cumulative loss cap, BTC 20x / ETH 15x
    ledger/     cash/position/avg-entry/realized-PnL/fees/idempotent fills;
                independent tranche book with unique IDs and open risk
    feature/
      state64/  causal six-bit State64 (4h/1d, EMA200 slope, momentum,
                volume, taker flow, ATR); closed-bar only
    historical/ single-symbol replay using State64 + unified risk + ledger;
                independent stops, state exit, fees, slippage, loss cap
    strategy/   Strategy interface and versioned registry
```

Run tests:

```bash
cd platform/core
go test ./...
go vet ./...
```

Boundaries:

- No exchange API keys in this module.
- No order submission in this module.
- No LLM order authority.
- Strategies propose decisions; the risk kernel approves or rejects; an
  execution adapter later translates approved decisions into paper/live orders.
- Historical, paper and live must use the same risk package.

Current phase:

```text
T1: Go workspace + domain + risk + strategy skeleton  (done)
T2: ledger + tranche invariants                        (done)
T3: State64 feature module                             (done)
T4: Go historical replay core                          (done: single-symbol, synthetic tests)
    real historical data adapter / BTC+ETH shared gate (next)
```
