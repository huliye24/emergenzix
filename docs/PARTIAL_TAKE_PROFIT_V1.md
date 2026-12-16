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

## Whale-exit rule (owner rule, 2026-12-16)

"如果庄家开始平仓，那么我们也要开始平仓，当然我们会比他们慢一点。"

On every 5-minute run the module reads the latest 15m trace (`open_interest`,
`top_position_long_short_ratio`, `top_account_long_short_ratio`, lookback 8 bars = 2h):

* evidence 1: top-trader **position** long/short ratio moves against our side
  (long: falls ≥ 0.5%; short: rises ≥ 0.5%);
* evidence 2: top-trader **account** long/short ratio moves against our side
  (long: falls ≥ 2%; short: rises ≥ 2%);
* evidence 3: OI falls ≥ 0.3% over the window (positions closing);
* at least **2 evidences** are required; with unrealized profit ≥ **0.3%** a
  partial take of `whale_reduce_fraction` (default 25%) is executed, at most
  once per new closed 15m trace bar — so we follow the big players one step at
  a time instead of dumping the whole position at once. Pullback-based takes
  remain active independently.

Calibration probe at 2026-12-16 13:45 UTC: 2h top-position ratio moves were
BTC +1.1%, ETH −0.5%, AMD −13.6%; top-account ratio moves up to −6.9%; OI moves
−0.2%..+0.9% — hence the "at least 2 evidences" requirement.

## Config

`data/user-notes/profit-take-config.json` (example: `ops/profit_take_config.example.json`):

```json
{
  "enabled": true,
  "symbols": ["BTCUSDT", "ETHUSDT", "AMDUSDT"],
  "min_profit_pct": 1.0,
  "pullback_pct": 0.4,
  "progress_step_pct": 0.5,
  "reduce_fraction": 0.25,
  "whale_lookback_bars": 8,
  "whale_top_position_change_pct": 0.5,
  "whale_top_account_change_pct": 2.0,
  "whale_oi_change_pct": 0.3,
  "whale_min_profit_pct": 0.3,
  "whale_reduce_fraction": 0.25,
  "whale_min_evidences": 2
}
```

State is keyed per symbol and resets automatically when entry/side changes.

## Tests

`backend/tests/test_ai_profit_take.py` — 10 tests: long trigger, no-pullback hold,
profit-below-threshold hold, repeat-progress gate, short mirror, tiny BTC position
one-step take, live execution + audit + state with fake adapter, disabled no-op,
whale-exit evidence detector (needs 2 evidences), whale-exit partial take without
pullback and once-per-bar gating. Live dry-run at 13:50 UTC on the open BTC short:
profit 0.12%, pullback 0.07%, one whale evidence (top positions reducing our side),
OI +0.25% → hold.
