# Manager Level Rules — v1 (deterministic 24/7 execution)

Status: **live on the node**, checked every 5 minutes in the monitor wrapper.
Independent of the LLM: the GPU brain still analyses and can issue its guarded
actions, but the manager's explicit price levels are executed by a small
deterministic rule engine so a fast move is never missed while the manager is
away.

## Config

`/home/ubuntu/iron-horizon/data/user-notes/manager-levels.json` (copy tracked
as `ops/manager_levels.example.json`). Current rules (provisional, from the
manager chat 2026-12-16; replaced when the 20:00 Asia/Shanghai report arrives):

| symbol | condition | level | action |
|---|---|---|---|
| AMDUSDT | above | 504.91 | `close_and_cancel_adds` — market reduceOnly close the whole position, cancel non-reduceOnly add orders, latch `stay_flat` |
| AMDUSDT | below | 371.0 | `alert` — Telegram alert only, keep the short bias |

Supported actions: `close_and_cancel_adds`, `close`, `cancel_adds`, `alert`.
Each `(symbol, condition, level, action)` is latched once in
`data/ai-monitor/latest/manager-levels-state.json`; clear the state (or add a
new level) to re-arm. Reset happens whenever the manager gives new levels.

## Protection top-up

If a configured symbol's position qty exceeds its protective stop qty by more
than 10% (for example the two AMD Turtle adds fill: position becomes 1.00 while
the 448/466/505 ladder covers 0.51), the engine places a reduceOnly
`STOP_MARKET` for the gap at the farthest existing stop trigger (AMD: 0.49 @
505.0, MARK_PRICE). This keeps an unattended position protected without
touching the existing ladder, until the manager replaces it.

## Execution / audit / notification

- Runs in `run_ai_monitor.sh` after the rule executor and before the Telegram
  executor notification, with `|| true` so a failure never blocks monitoring.
- Uses the signed adapter (`binance_algo_orders.py`): market `reduceOnly`
  orders on `/fapi/v1/order`, conditional cancels via `/fapi/v1/algoOrder`,
  fresh mark/position/open-order reads before acting.
- Audit: `data/ai-monitor/latest/manager-levels-audit-YYYY-MM.jsonl`;
  summary: `data/ai-monitor/latest/manager-levels-action.json`.
- Telegram: `🎯 经理价位自动执行` message only when a rule actually fired
  (close/cancel/alert).
- Latching means repeated 5-minute runs do not re-fire.

## Dry-run snapshot 2026-12-16 01:28 UTC

AMDUSDT mark 411.67, position −0.50: no rule matched (504.91 / 371.0 not
reached), protective coverage 1.02 → no top-up. Nothing executed.

## Tests

`backend/tests/test_manager_levels.py` — 5 tests: condition matching, reversal
close+cancel adds+stay_flat+latch, crash alert only, coverage top-up 0.49@505
after adds fill, dry-run never executes or latches. Passed on the node.

## Limits

- AMD's three protective stop orders (448/466/505) still cannot be auto-trailed
  (the planner requires a single protective stop); they are only topped up when
  position size grows. Consolidating the ladder is still a manager decision.
- `open` is not automated; the reversal rule only closes and stays flat.
- Levels are latched once per rule; if a level is whipsawed the manager must
  update the rules JSON (or the daily note) to re-arm.
