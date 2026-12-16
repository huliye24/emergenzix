# AMD Trace + Live Monitoring — v1

Status: **AMD is now in the 15m trace collection, the 5-minute monitor, the GPU
brain and the guarded action bridge.** Manager note for 2026-12-16 is written
(provisional; the owner's full report tonight replaces it).

## What changed

- `trace_15m_collector` default symbols: BTCUSDT, ETHUSDT, **AMDUSDT**.
  AMD has no spot market (Binance spot returns -1121 Invalid symbol), so its
  bars carry perp 15m klines (taker buy/sell), OI, global/top long-short
  ratios and funding; spot fields stay null and `complete` is false. The AMD
  backfill of 29 days wrote 2,784 bars (2,784 with OI/ratios; 1 failed source
  = spot, expected).
- `ai_monitor_refresh`: fetches AMDUSDT 4h klines; the monitor wrapper passes
  `--symbols BTCUSDT,ETHUSDT,AMDUSDT`.
- `ai_monitor_executor` TICK / QTY_FORMAT and `ai_action_bridge`
  QUANTITY_STEP include AMDUSDT (tick 0.01, qty step 0.01).
- The bridge now treats AMD as trace-covered, so brain `reduce` / `close`
  and `cancel_add` pass through the same guards; `move_stop` is still skipped
  while AMD has three protective stop orders (the planner requires exactly one
  protective stop — the 448 / 466 / 505 ladder is untouched).
- Manager daily note `data/user-notes/daily-2026-12-16.md` (provisional):
  AMD short bias; break below 371 = major crash; break above 504.91 =
  reversal, stay flat; keep doing down-trend actions now. The brain read it
  (`user_notes_check`: partially confirmed, AMD key levels not broken yet).

## Current snapshot (2026-12-16 ~01:00 UTC, dry-run preview)

- AMD market from trace: regime **down**, flow24 +0.06 / flow72 −0.42,
  price 411.95, nearest resistance 418.19, support 410.97.
- Monitor AMD position: stance **hold**, support score −0.05, proposed stop
  428.23 (3 ladder stops existing).
- GPU brain: AMD **hold**, confidence 0.80, stop 428.23; actions copied from
  monitor: move_stop + cancel_add at 395.72 / 404.46; notes check: manager
  note partially confirmed, AMD key levels not broken.
- Bridge dry-run: move_stop skipped (`requires_exactly_one_protective_stop`);
  cancel_add blocked (`brain stance must be reduce/exit/reduce_or_exit`);
  both cancel_add items go to `needs_manager`. Nothing executed.
- Live bridge/executor for AMD therefore only acts when the brain stance turns
  reduce/exit/reduce_or_exit with direction evidence (reduce/close/cancel_add).
  The three manual stops and two add orders remain on Binance.

## Limits

- No spot taker flow for AMD (no Binance spot market); trace uses perp flow,
  OI, long/short ratios, funding. The flow score therefore leans on perp data.
- AMD's existing ladder of 3 protective stops cannot be auto-trailed by the
  current single-stop planner; if the owner wants auto-trailing on AMD, the
  ladder needs consolidation or a multi-stop planner.
- Manager report at 20:00 Asia/Shanghai will replace the provisional note.

## Tests

`test_trace_15m_collector.py` + `test_ai_action_bridge.py`: 18 tests pass on
the node after the AMD symbol change; 20 related tests passed earlier with the
live reduce/close bridge.
