# EMX Kernel — New Object, First Seed

## Premise

The legacy Emergenzix research stack is frozen as a reference prototype. This is a separate
event-sourced kernel, not another patch to the daily scripts or paper-account JSON.

## Implemented first slice

`backend/emx_kernel/`:

- `ledger.py` — append-only JSONL event stream with canonical JSON and SHA-256 hash chain;
  startup verifies sequence, prev_hash and every event hash; tampering raises `LedgerError`.
- `engine.py` — deterministic paper engine driven by bars + `TradeSignal`:
  - entry only after `RiskKernel` allows it;
  - pending entry fills at next bar open;
  - gap-aware stop fill at max/min(bar open, stop);
  - fees recorded;
  - mark-to-market every bar;
  - kill switch blocks new signals;
  - all state is derived from events and can be reconstructed on restart.
- Reuses the reviewed pure risk contracts (`RiskKernel`) but never reads/writes legacy
  paper-account JSON, day scripts, model endpoint or exchange.

## Invariants proved by tests

`backend/tests/test_emx_kernel.py` 6/6:

1. Same bars + same signals -> identical ledger hash and state;
2. Restart from ledger reconstructs identical state;
3. Model EXIT blocks entry; no `ENTRY_FILLED` event;
4. Kill switch prevents new signals;
5. Tampering with ledger is detected;
6. Risk decision carries tail-gap-capped notional; fees are in state.

## Explicit first-slice limits

- only entry + hard stop + mark + kill switch; no TP/pyramid/trailing/model watcher yet;
- no real market data adapter yet;
- no service supervisor, alert delivery or live execution;
- single-process writer (next step: lock/atomic event append and daemonization);
- does not replace legacy day simulation until accepted.

## Next steps

1. add TP1/TP2/trailing/pyramid as event-sourced transitions using the same reducer;
2. add a deterministic bar/data adapter and replay test against historical data;
3. add supervisor + heartbeat + fail-closed data freshness checks;
4. expose `BACKTEST` and `PAPER` over the same engine; live remains separate and disabled.
