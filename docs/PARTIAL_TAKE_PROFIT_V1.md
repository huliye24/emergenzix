# Partial Take-Profit on Trend Pullbacks — v1

Owner rule (2026-12-16): "如果出现趋势回调，而我们账面有盈余，那么可以适度平仓一部分，
积累小胜，因为现在做长线很难，只能一步一步去积累。"

Status: **live on the node**, runs every 5 minutes in `run_ai_monitor.sh` (after the
rule executor, before manager levels), independent of the GPU brain.

## Rule

For each open position (BTC/ETH/AMD):

1. **Must have unrealized profit**: profit% of entry ≥ `min_profit_pct` (default **1.0%**).
2. **Must be a pullback**: price retraced ≥ `pullback_pct` (default **0.4%**) from the best
   favorable price seen while the position was open (long: peak − mark; short: mark − trough).
3. **Progress requirement**: after a partial take, another take needs a new favorable extreme
   at least `progress_step_pct` (default **0.5%**) beyond the previous take's extreme — so the
   same pullback never slices the position on consecutive 5-minute runs.
4. **Size**: market reduceOnly order for `reduce_fraction` (default **25%**) of the current
   position, rounded down to the lot step; if that rounds below one step, take one step
   (e.g. BTC 0.003 → 0.001 = 33%) as long as at least one step remains.
5. Never opens risk, never changes/protective orders (reduceOnly stop larger than the
   remaining position is safe; the rule executor resizes it on the next cycle). No daily /
   cooldown quota.
6. Execution verifies the position after the fill, writes audit
   `data/ai-monitor/latest/profit-take-audit-YYYY-MM.jsonl`, updates state
   `profit-take-state.json`, summary `profit-take-action.json`, and sends a Telegram
   "💰 部分止盈（趋势回调）" message with qty, profit%, pullback%, remaining.

## Config

`data/user-notes/profit-take-config.json` (example: `ops/profit_take_config.example.json`):

```json
{
  "enabled": true,
  "symbols": ["BTCUSDT", "ETHUSDT", "AMDUSDT"],
  "min_profit_pct": 1.0,
  "pullback_pct": 0.4,
  "progress_step_pct": 0.5,
  "reduce_fraction": 0.25
}
```

State is keyed per symbol and resets automatically when entry/side changes.
Account is currently flat, so the first live run is a no-op.

## Tests

`backend/tests/test_ai_profit_take.py` — 8 tests: long trigger, no-pullback hold,
profit-below-threshold hold, repeat-progress gate, short mirror, tiny BTC position
one-step take, live execution + audit + state with fake adapter, disabled no-op.
