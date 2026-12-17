# Forward 4h Paper Loop

## Purpose

Run the new EMX kernel forward on paper using the forward event ledger and the
existing forward watcher's model reviews. It never calls exchange order endpoints.

## Sequence at each closed 4h boundary

1. Fetch closed 4h + 15m Binance data.
2. Generate the causal v4 4h setup.
3. Read the latest `FORWARD_DEEP_REVIEW` from the watcher log:
   - NORMAL -> no brake;
   - REDUCE -> halve new entry/add risk;
   - BLOCK or missing/invalid -> block new entries/adds (fail closed).
4. Process the closed bar in PaperEngine (hard stop, TP, trailing, mark).
5. If a pending signal/add exists, fill it at the next bar open (boundary close)
   using `PaperEngine.fill_pending_open`.
6. Append to `emx-forward-loop.jsonl`; no legacy account, no live order.

## Runtime

- Ledger: `data/research/emx-forward-ledger.jsonl` (flat 1550.78 at start)
- Watch log: `data/research/emx-forward-watch.jsonl`
- Loop log: `data/research/emx-forward-loop.jsonl`
- State: `data/research/emx-forward-loop-state.json`
- Current process: `emx_kernel_forward_loop.py` PID 1279474
- Watcher: `emx_kernel_watch.py` PID 1278521
- Next run: next 4h UTC boundary stored in state (`next_due_ts`).

## Scope / limits

- 4h forward only; 15m forward loop not yet connected.
- Review gate uses the latest watcher review, not a candidate-specific review.
- Model cannot authorize/increase risk; deterministic risk kernel still gates size
  and tail/leverage.
- Historical day24 replay remains paused; old loops and old watcher are stopped.
- No live orders.
