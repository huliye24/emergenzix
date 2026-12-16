# AI Trend-Following Entry — v1 (implemented, **disabled** pending owner confirmation)

Owner directive (2026-12-16): open only in the direction of the trend; the
trigger comes from market signals + the GPU brain's judgment; the system can
execute the details while the owner is away.

Status: **enabled on the node 2026-12-16 05:30 UTC (owner confirmation "开的，打开"),
`enabled: true` in `data/user-notes/entry-config.json`.** The wrapper runs
`ai_entry` every 5 minutes after the brain. The first live cycle after enabling
produced `no_open_action` for BTC/ETH/AMD (brain emitted reduce actions, account
flat), so no entry was placed; entry stays armed and will execute only when the
brain emits `open` and the trend score/risk guards pass.

## Config

`data/user-notes/entry-config.json` (copy in `ops/entry_config.example.json`):

```json
{
  "enabled": false,
  "symbols": ["BTCUSDT", "ETHUSDT", "AMDUSDT"],
  "risk_pct_per_trade": 0.01,
  "max_gross_leverage": 3.0,
  "min_stop_pct": 0.005,
  "max_stop_pct": 0.08,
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
3. **Stop**: brain must supply `stop_suggestion` on the correct side of the
   fresh mark; distance must be between 0.5% and 8%.
4. **Risk sizing**: fixed fractional — risk = wallet × 1%; qty floored to lot
   step; rejected if below min notional (BTC 50 / ETH 20 / AMD 5) or if gross
   notional would exceed wallet × 3 or 3× available. On this ~61 USDT account
   BTC entries will often be rejected by the min-notional / risk-budget check
   (a 0.002 BTC stop is ≈89 USDT notional and a 3-4% stop risks ~3 USDT); ETH
   and AMD can usually size inside 1% risk.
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
