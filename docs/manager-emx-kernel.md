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
  - TP1 1R / TP2 2R / TP4 4R partial exits (1/3 initial, 1/3 initial, 50% remaining);
  - TP1 moves stop to breakeven; TP2 tightens stop to TP1 (locks 1R) and activates trailing;
  - trailing stop uses 2.5x ATR4h only after TP2 and only tightens;
  - pyramid add: same-direction signal while a position is open; requires +1R from last add/entry,
    at least 24h since last add, profit, stop not breached, batches < 5, each add 2% equity risk
    (halved by REDUCE/HALF_RISK), total hard-stop risk <= 15%, aggregate tail-gap cap and
    leverage cap; add fills next bar open; weighted average cost is event-updated;
  - fixed event order within a bar: pending fill -> hard stop -> TP1/TP2/TP4 -> mark -> trailing update -> signal/add;
  - fees recorded on entries, partial exits, adds and stops;
  - mark-to-market every bar;
  - kill switch blocks new signals;
  - all state is derived from events and can be reconstructed on restart.
  - `pyramid.py` accepts `r_reference_stop` so R is based on the initial risk reference,
    not a stop that has already been tightened to breakeven/TP1.
- Reuses the reviewed pure risk contracts (`RiskKernel`) but never reads/writes legacy
  paper-account JSON, day scripts, model endpoint or exchange.

## Invariants proved by tests

`backend/tests/test_emx_kernel.py` 8/8:

1. Same bars + same signals -> identical ledger hash and state;
2. Restart from ledger reconstructs identical state;
3. Model EXIT blocks entry; no `ENTRY_FILLED` event;
4. Kill switch prevents new signals;
5. Tampering with ledger is detected;
6. Risk decision carries tail-gap-capped notional; fees are in state;
7. TP1/TP2, trailing stop, stop exit and replay are event-sourced and consistent;
8. pyramid add uses current bar price, 24h/+1R cadence, aggregate caps and event-sourced average cost/replay.

## Data adapter / BACKTEST-PAPER equivalence (slice 4)

- `backend/emx_kernel/data.py`: frozen `Bar` with OHLC/ATR validation; JSONL readers for bars and
  signals; duplicate/invalid input fails closed.
- `backend/emx_kernel/replay.py`: `replay` / `replay_files` with `BACKTEST` and `PAPER` modes.
  Mode is adapter metadata, **not an event payload**; the same bars + signals must produce the
  same event stream and final ledger hash.
- CLI: `scripts/emx_kernel_replay.py --bars ... --signals ... --out-dir ...` runs both modes and
  writes `equivalence.json`; exit code 2 if hashes differ.
- Tests: `test_emx_data_replay.py` 3/3: BACKTEST/PAPER hash equality, Bar validation, duplicate
  signals rejected.

## Day17 seeded continuation (migration boundary)

- Created `ACCOUNT_SEED` event handling in `PaperEngine` (empty ledger only);
- Migrated day16 close state into a new kernel ledger:
  - equity 1519.78, HWM 1707.21, realized -15.81, unrealized 40.17;
  - SHORT 0.011 BTC, avg 56142.8, stop 56142.8, TP1/TP2 done, trailing active,
    extreme 52058.1, batches 1, consecutive losses 2;
- Ran real BTCUSDT day17 bars (2026-12-03 12:00 -> 2026-12-04 12:00 UTC) through the
  new kernel; no new v4 setup; trailing stop tightened to 54766.38 and closed the
  remaining 0.011 BTC;
- Final new-kernel state: equity 1494.33, realized -1.09, flat;
- Ledger hash: `9f92e808350fc7f633badc07bc92bd0388ce37e4929e7f0bfe43c963d3df4333`;
- Old legacy account remains frozen at day16; new ledger is the authoritative continuation.

## 15m scalp adapter (slice 5)

- `backend/emx_kernel/scalp15.py`: separate event-sourced `Scalp15Engine` for the 15m module.
- Rules enforced:
  - only `Module.SCALP_15M` signals (4h direction is supplied by the signal/adapter);
  - 5 batches, each 2% equity risk, total hard-stop risk cap 10%;
  - initial stop = signal stop distance (1.5x ATR15); stop only tightens;
  - pyramid add at +1R..+4R levels, one add per bar; tail/leverage caps included;
  - +4R closes 50%, stop to entry;
  - 2.5x ATR15 trailing;
  - 96-bar time stop; 4h trend flip exit;
  - optional model entry brake (EXIT/HIGH_RISK block; REDUCE halves risk; HOLD/ENTER cannot authorize);
  - all fills/TP/adds/stops/marks are events with replay.
- Tests: `backend/tests/test_scalp15.py` 5/5.
- Real historical 15m runner added: `scripts/emx_kernel_15m_step.py`.
  - fetches 4h/15m/5m data;
  - computes 4h trend, 15m EMA200/Donchian20, 3x5m confirmation;
  - skips the day if any 4h V4 A/B setup exists (4h priority);
  - writes 15m bars, signals, event ledger, summary;
  - no model call, no legacy account, no live orders.
  - validation: 2026-12-05 12:00→12-06 12:00 (no 4h A/B) produced 3 short signals,
    events 114, final equity 1535.02, realized -34.75 (separate 15m paper sub-account);
    2026-12-09 12:00→12-10 12:00 produced 0 signals / 96 bars.
- Next: unify 4h + 15m capital/portfolio accounting and model advisory into the new kernel;
  ​portfolio-level risk cap must cover both modules before live.

## Explicit first-slice limits

- only entry + hard stop + mark + kill switch; no TP/pyramid/trailing/model watcher yet;
- no real market data adapter yet;
- no service supervisor, alert delivery or live execution;
- single-process writer (next step: lock/atomic event append and daemonization);
- does not replace legacy day simulation until accepted.

## Next steps

1. add TP1/TP2/trailing/pyramid as event-sourced transitions using the same reducer (done slice 2/3);
2. add a deterministic bar/data adapter and replay test against historical data (done slice 4);
3. add supervisor + heartbeat + fail-closed data freshness checks;
4. expose `BACKTEST` and `PAPER` over the same engine; done for synthetic/deterministic replay;
   live remains separate and disabled;
5. add actual historical data/signal adapter and a real-data equivalence run.
