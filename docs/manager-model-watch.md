# Model Watch / Position Watch (A10-constrained, advisory only)

## Why this exists

Day9 restart stop was a deterministic hard stop at 60,765.58. The 7B model was **not continuously watching**; it was only called at setup/checkpoints. This module closes that gap without giving the model execution authority.

## Two layers

1. **Risk-engine watch (deterministic, every poll)**
   - polls mark price;
   - if price crosses the active stop: logs `STOP_BREACH_ALERT` immediately;
   - if price is within `--near-pct` (default 1%) of stop: logs `NEAR_STOP_ALERT`;
   - hard stop remains the final authority; watcher never overrides it.

2. **Model watch (guarded, 24/7 while a position exists)**
   - only when a position exists;
   - max **96 calls/day/symbol** (one per 15m ceiling);
   - model check every **15 minutes**; near stop every **5 minutes**;
   - prompt/output limits from `model_guard` (≤1200 chars, ≤128 tokens, sequential);
   - model can output HOLD/REDUCE/EXIT/HIGH_RISK; risk warning is logged as `MODEL_RISK_ALERT`;
   - **paper-only asymmetric risk brake** (default on; `--no-paper-risk-brake` disables):
     - EXIT / RISK_EXIT_STOP with confidence ≥0.70 → close remaining paper position;
     - REDUCE with confidence ≥0.70 → close 50% once per position;
     - HIGH_RISK / RISK_BLOCK_NEW_ADDS → block new adds only;
     - model can never open/add/increase risk; live accounts are never modified by this watcher;
   - hard stop remains independent and final; watcher cannot widen/override it.

## Run

```bash
# one check
.venv/bin/python scripts/run_model_watch.py --once

# loop (node)
nohup .venv/bin/python scripts/run_model_watch.py --interval 60 \
  --model-interval 900 --near-model-interval 300 \
  > data/research/model-watch.out 2>&1 &
echo $! > data/research/model-watch.pid
```

Paths:

- account: `data/research/paper-account-btc-v4-restart-1117.json`
- log: `data/research/model-watch.jsonl`
- state: `data/research/model-watch-state.json`
- PID: `data/research/model-watch.pid`

Stop: `kill $(cat data/research/model-watch.pid)`.

## A10 impact

- one watcher process; one model call at a time;
- max 96 watch calls/day/symbol (15m default, 5m near stop) plus existing 4h/15m budgets;
- flat/no position: no model calls, only price polling (24/7 process stays alive);
- failures fail closed: no order, no stop bypass; alert/logging continues.

## Status

- Implemented: `scripts/run_model_watch.py`; `model_guard.py` supports `watch` budget; `model_brake.py` asymmetric paper risk brake; tests 6/6 + model_brake 5/5.
- Paper-only risk reduction; no live order authority.
