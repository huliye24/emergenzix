# AI Trend-Following Entry — v1 (implemented, **disabled** pending owner confirmation)

Owner directive (2026-12-16): open only in the direction of the trend; the
trigger comes from market signals + the GPU brain's judgment; the system can
execute the details while the owner is away.

Status: **enabled on the node 2026-12-16 05:30 UTC (owner confirmation "开的，打开"),
`enabled: true` in `data/user-notes/entry-config.json`.** The wrapper runs
`ai_entry` every 5 minutes after the brain.

## Main-trend gate (owner rule, 2026-12-16)

"主趋势是下跌行情，采用顺大势开仓；没有明确反转信号不做逆势交易；小上涨行情保持空仓。"

The entry planner now enforces:

* the **main trend** is `trace.regime` (multi-day, 7d/29d): `down` → only short
  entries allowed; `up` → only long entries allowed; `range`/unknown → no
  entries (stay flat);
* **momentum must agree with the main trend** at entry: in a downtrend with
  short-term momentum still positive (a bounce), short entries are blocked
  (`momentum not aligned ... wait for the pullback/bounce to end`); long
  entries are already blocked by the counter-trend gate → effectively flat
  during small up moves;
* if the manager-level rule latched `symbol:stay_flat` (e.g. AMD >504.91
  reversal), entries are blocked for that symbol as well;
* a long entry only becomes possible after the main trend turns `up`
  (explicit reversal signal) or the manager updates levels/notes.

First live cycle after enabling used the old 3/4 score and opened a
counter-trend AMD long 0.02 at 05:02 UTC, with a 407.17 protective stop. The
new gate was deployed and that position was closed at mark 431.72 (0.02, sell
reduceOnly) and the stop cancelled; account went back to flat 61.3123 USDT.
11 entry tests (17 with watch-officer tests) pass locally and on the node.

## Config

`data/user-notes/entry-config.json` (copy in `ops/entry_config.example.json`):

```json
{
  "enabled": false,
  "symbols": ["BTCUSDT", "ETHUSDT", "AMDUSDT"],
  "risk_pct_per_trade": 0.08,
  "max_gross_leverage": 10.0,
  "min_stop_pct": 0.035,
  "max_stop_pct": 0.12,
  "max_entries_per_day": 2,
  "cooldown_minutes": 60,
  "min_trend_score": 3,
  "max_entries_per_run": 1
}
```

Enabling is a one-line change (`"enabled": true`) plus confirmation from the
owner; nothing else needs deployment.

## Guards (server-side, not model-decided)

1. **Brain gate**: only when the brain explicitly emits `open`, its stance is
   not reduce/exit/reduce_or_exit. The model never chooses the side.
2. **Trend score (direction from data only)**: four checks per side —
   24h flow sign (±0.10), 72h flow sign (±0.10), momentum sign (±0.05),
   regime (`up`/`down`). The side with more checks wins; needs
   `min_trend_score` (3 of 4); ties / weak trends are blocked.
3. **Stop (wide-stop policy, owner rule 2026-12-16)**: the brain / structure
   must supply `stop_suggestion` on the correct side of the fresh mark; stops
   tighter than **min_stop_pct (3.5%)** are automatically widened to that
   minimum distance (like institutional stops, not hugging the entry); stops
   wider than **max_stop_pct (12%)** are rejected. The 15m-confirmation
   structural stop (invalidation ±0.1%) is also widened to the same floor.
   With 8% risk and the **10× gross cap** (owner raised it from 3× on
   2026-12-17), single entries sized at 8% risk fit within the cap for all
   allowed stops (notional = 8%/stop distance; 3.5% stop ≈ 2.29× equity,
   12% stop ≈ 0.67×). The 10× cap mainly leaves room for pyramiding adds or
   several concurrent positions; at 10× exchange leverage it can consume up
   to the full wallet as margin. BTC minimum notional still limits very wide
   stops at small accounts (0.001 BTC ~ $44).
4. **Risk sizing**: fixed fractional — risk = wallet × risk_pct_per_trade
   (owner raised this from 1% to **8%** on 2026-12-16, matching the
   "单笔止损总金额百分比" column of the uploaded stop-loss calculator); qty
   floored to lot step; rejected if below min notional (BTC 50 / ETH 20 /
   AMD 5) or if gross notional would exceed wallet × 10 or 10× available.
   (The code keeps a conservative 3× fallback if the config omits
   `max_gross_leverage`.) Up to 8% of equity is at risk per entry before
   stops; with unlimited entries/day the stop-based risk budget and gross cap
   are the remaining constraints.
5. **Frequency**: 60-minute cooldown, max 2 entries/day, max 1 entry per
   5-minute run. Only flat symbols (fresh position check).
6. **Execution**: market order (non-reduceOnly) → verify position → place
   protective `STOP_MARKET` (MARK_PRICE, reduceOnly, full filled qty) →
   verify stop coverage. If the stop cannot be placed, the position is
   immediately closed (fail closed). Audit + Telegram "📈 趋势开仓".

## Files / wiring

- `backend/emergenzix_api/ai_entry.py` — planner/executor/CLI
  (`--root --config --dry-run --no-notify`; defaults to `data/user-notes/entry-config.json`).
- Wrapper `run_ai_watch_officer.sh`: officer → bridge → **entry** → brain
  notifier (`|| true` on each).
- Audit `data/ai-monitor/latest/entry-audit-YYYY-MM.jsonl`, summary
  `entry-action.json`, state `entry-state.json` (entries/day, last entry).
- Brain prompt now allows `open` when flat + trend aligned; the side is still
  decided by the trend score in `ai_entry`.

## 15m confirmation gate (owner rule, 2026-12-16)

"2B 等结构 + 裸K + 痕迹 + 蛛网验证出现后，等 3 条 15 分钟 K 线跑完、趋势得到验证再开仓。"

For every config symbol the 5-minute run now fetches Binance 15m klines and uses
only **closed** bars (the forming bar is dropped):

1. **Signal bar (latest closed 15m bar)** must satisfy all of:
   * **structure**: 2B top (new high above the prior 10-bar swing high, then close
     back below it and bearish) or web-node rejection (touches resistance and
     closes below it) for shorts; mirror (2B bottom / support hold) for longs;
   * **naked K**: bearish engulfing / bearish pin / close below previous low for
     shorts (bullish mirror for longs);
   * **trace validation**: main trend regime must match the side, momentum must
     match the side, at least one of 24h/72h flow must match;
   * **web filter**: price still on the correct side of the latest accepted web
     node (below resistance for shorts, above support for longs).
2. A `pending` signal is stored in `entry-state.json` with the signal bar close
   time, invalidation (structure high/low), structure/naked-K kinds and whether
   the brain had already emitted `open`.
3. Every follow-up run counts **closed 15m bars after the signal bar**. After
   **3 bars (~45 minutes)** the pending is validated: main trend/momentum must
   still be aligned and none of the last three closes may cross the
   invalidation (`price closed above the 2B/structure high (invalidated)` for
   shorts). If invalidated the pending is dropped.
4. At confirmation the brain must have said `open` at some point since the
   signal (within the window; if still absent 3 bars after confirmation the
   pending is dropped). Then entry uses the structural stop
   (invalidation ±0.1%, rounded to tick) and all existing risk/size/leverage/
   min-notional/`stay_flat` gates. Any position already open cancels pending.
5. Summary states: `pending_created`, `pending_confirmation` (bars_seen),
   `pending_dropped`, `pending_awaiting_brain_open`, `blocked` (no signal),
   or the executed entry with `confirmation` details. Every executed entry
   Telegram line includes bars confirmed, structure and naked-K kinds.

Live smoke after deployment: no signal on the latest closed bar, so AMDUSDT is
blocked with `no 2B/naked-K + trace/web signal on the latest closed 15m bar`.
16 entry tests + 6 watch-officer tests = 22 pass locally and on the node.

## Tests

`backend/tests/test_ai_entry.py` — 8 tests: up-trend sizing/stop, down-trend
short, ambiguous/weak trend block, stance/stop-side/missing-stop blocks,
stop bounds/min-notional/leverage/cooldown/daily-cap blocks, execute with
verified stop, stop-failure immediate flatten (fail closed), disabled config
no-op. 14 tests pass with the watch-officer suite on local and node.

## Known limits

- Disabled until the owner confirms.
- `open` only; no automatic adding to an existing position (Turtle adds are
  still manual conditional orders or future work).
- 7B brain quality; direction comes from the deterministic trend score, the
  brain only supplies timing/stop.
