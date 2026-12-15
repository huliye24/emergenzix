# AI Position Monitor — v1

Status: **read-only monitor deployed on the Ningxia node, timer every 5 minutes.
It never places, changes or cancels orders.**

The user's all-short book (BTC short from 44,925.2 with a 3×ATR stop at
47,960.8 and two Turtle add orders at 43,656 / 40,797; AMD short with three
laddered stops) needed more than static stops. This monitor runs every 5
minutes and turns the latest fund flow, web structure and news intel into a
per-position stance and proposed actions.

## Pipeline (each run)

```text
refresh (read-only + public):
  /fapi/v2/account, /fapi/v2/positionRisk, /fapi/v1/openAlgoOrders
  /fapi/v1/klines 4h BTCUSDT/ETHUSDT
  -> data/ai-monitor/account.json, data/klines-live/*.json

monitor (pure files -> report):
  15m trace store + 4h klines + events + account snapshot
  -> market_command analysis (intel, 24h/72h flow, momentum, regime, levels, web)
  -> per-position ledger (locked profit, open risk, stop coverage)
  -> stance + actions + proposed dynamic stop
  -> data/ai-monitor/latest/ai-monitor-report.{md,json}
  -> append data/ai-monitor/latest/decisions-YYYY-MM.jsonl
```

## Decision rules

* **Position support score** = `side * (0.45*flow24 + 0.20*flow72 + 0.25*momentum + 0.10*intel)`.
* **Invalidated** when price crosses the latest accepted web node, or both flow
  and momentum turn against the position, or intel and flow are both against.
  -> stance `reduce_or_exit`, pending add orders get `cancel_add`.
* **Add allowed** only when support score >= 0.25, locked profit > open risk and
  a fresh accepted web node exists (the repository's D+ rule); otherwise `hold`.
* **Dynamic stop proposal** = latest accepted web node ± V4h buffer, ratchet
  only, shown as an action but **not executed** by this monitor.
* **Ledger**: locked profit / open risk / stop coverage from the position entry
  and the protective stop orders; coverage < 0.9 or > 1.1 raises an action.
* **Equities (AMD etc.)** have no trace/flow coverage: intel-only stance, with
  a warning when strong news intel is against the position.

## Node deployment

- `ops/ai_monitor_refresh.py` and `ops/run_ai_monitor.sh` copied to
  `/home/ubuntu/iron-horizon/`; calendar at `config/iron_horizon_calendar.json`.
- `iron-horizon-ai-monitor.timer`: `OnCalendar=*:0/5`, `Persistent=true`;
  service is a oneshot with `ProtectSystem=strict`, `ProtectHome=read-only`,
  write access only under `/home/ubuntu/iron-horizon/data`.
- 33 tests pass on the node (8 monitor + 7 market command + 7 web + 11 engine).

## Snapshot 2026-12-15 23:43 UTC

Account: wallet 63.71 USDT, available 31.99 USDT, gross notional 296.18 USDT
(**4.65×** — fails the 3× cap; MU position is closed, positions are BTC short
and AMD short only).

| | BTCUSDT | AMDUSDT |
|---|---|---|
| Position | short 0.002 @ 44,925.2 | short 0.50 @ 418.8454 |
| Flow 24h / 72h | −0.273 / −0.253 | — (no trace coverage) |
| Momentum | −0.290 | — |
| Regime | down | — |
| Intel | −0.006 (18 items, weak) | +0.825 (31 items, against the short) |
| Support score | **0.2467** | — |
| Ledger | L 0.0 / O 6.0712, coverage 1.0 | L 0.0 / O 26.7573, coverage 1.02 |
| Stance | **hold** | **reduce_or_exit** |
| Proposed stop | **46,703.01** (web 45,151.6 × (1+3.436%)) | — |
| Actions | move_stop (medium); keep both add orders (low) | reduce (high); no flow confirmation |

The BTC proposed stop is tighter than the existing 47,960.8 stop; the monitor
suggests it as a ratchet action only. Both Turtle add orders remain aligned
with the flow and are kept.

## Limits

- "AI" here is a deterministic analytical engine (flow/intel/web scoring and
  rules), not an LLM call. Adding an LLM review step requires an API key.
- No stock trace/flow data yet, so AMD/MU stances are intel-only.
- Decisions are proposals; the monitor is read-only. Auto-execution of
  `move_stop` / `cancel_add` would need a separate approval and a guarded
  executor (idempotency, reconciliation, audit log).
- 15m trace refreshes every 15 minutes; the 5-minute loop only sees new trace
  data after the collector runs.
- Risk thresholds (3× gross cap, 0.9–1.1 coverage band, intel 0.35 warning) are
  first-pass choices and not tuned.

## Next

1. Wire alerts (email/webhook) for `priority=high` actions.
2. Decide whether the monitor may auto-apply the ratchet `move_stop` (guarded,
   audit-logged) or stay proposal-only.
3. Add stock flow/positioning data for AMD/MU; optionally an LLM review of the
   report when an API key exists.
