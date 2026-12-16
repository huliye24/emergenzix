# AI Action Bridge + Direction Guard — v1

Status: **deployed on the node; runs every 5 minutes after the GPU brain.**
Implements the two steps the owner approved: (1) let the brain's allowed actions
reach the guarded executor, then (2) enforce a direction-consistency guard.

## Flow

```text
5-min brain run:
  ai_watch_officer (GPU Qwen2.5-7B) -> brain-report.json
  ai_action_bridge --notify
      move_stop  -> ai_monitor_executor planner/executor (ratchet, min move,
                    min gap, cooldown 20m, 8/day, single protective stop)
      cancel_add -> cancel non-reduceOnly add orders, guarded
      reduce / close -> guarded live execution (strong reversal escalates to close)
      open -> needs_manager (NOT executed)
  telegram_notify --mode brain
```

## Automatically allowed

| Action | Symbols | Guards |
|---|---|---|
| `move_stop` | trace-covered BTC/ETH | brain stance `hold`/`add`; monitor stance `hold`/`add_allowed`; `stop_suggestion` present; goes through `plan_trailing_action` + `execute_plan` (tighter only, ≥0.25% move, ≥0.5% from mark, 20m cooldown, 8 moves/day, one protective stop, place→verify→cancel→reconcile, rollback) |
| `cancel_add` | trace-covered BTC/ETH | brain explicitly emits `cancel_add`; brain stance `reduce`/`exit`/`reduce_or_exit`; **direction guard** proves the position's side is losing evidence (price crossed the latest accepted web node against the position, or 24h flow and momentum both against, or the rule monitor stance is `reduce_or_exit`); only same-side `STOP_MARKET reduceOnly=false` add orders are cancelled; protective stops untouched; fresh open-order check, cancel, reconcile, audit |

## Live reduce / close (owner authorized 2026-12-16)

Per the owner's explicit "直接实盘" instruction, `reduce` and `close` on
trace-covered BTC/ETH positions are now live too, behind the same direction
guard:

* requires an explicit `reduce`/`close` action from the brain, brain stance
  `reduce`/`exit`/`reduce_or_exit`, and direction-guard evidence against the
  position (web node reclaim, 24h flow + momentum against, or rule monitor
  `reduce_or_exit`);
* `reduce` uses the brain's fraction (default 0.5, clamped 0.1..1.0) and
  `close` uses 1.0; executed as a MARKET reduceOnly order (`/fapi/v1/order`),
  never touching the protective stop;
* 30-minute cooldown and max 4 reduce actions per day per symbol apply to
  `reduce` slices only;
* **strong-reversal escalation (owner approved 2026-12-16):** if the brain asks
  for `reduce` but the direction guard sees a strong reversal — price reclaimed
  the web node against the position **and** (24h flow or momentum against, or
  monitor stance `reduce_or_exit`) — the action is executed as a full `close`
  (fraction 1.0) in one shot, bypassing the cooldown and daily cap;
* an explicit brain `close` is executed at fraction 1.0 and also bypasses the
  reduce cooldown/daily cap; ordinary `reduce` stays at the brain fraction
  (default 0.5, clamped 0.1..1.0);
* position reconciled after the fill, append-only audit, Telegram
  "GPU 大脑自动动作" message;
* `open` (new risk) is still never automatic: written to `needs_manager`, and
  the 3x gross-leverage rule blocks new positions anyway (account ~4.6x).

## Not executed (manager only)

- `open` -> written to `needs_manager` in `data/ai-monitor/latest/brain-action.json`
  and surfaced in the Telegram digest as "需经理决定".
- Brain actions on non-trace symbols are advisory only
  (`non_trace_symbol_advisory_only`); BTC/ETH/AMD are trace-covered now (AMD
  via perp-only trace since 2026-12-16).

## Direction guard (item 2)

`ai_action_bridge.direction_evidence` and the system prompt carry the rule
learned from the 7B model's mistake:

* For a **short**: a breakdown below support is a **continuation** signal
  (hold / allow add), not a reason to reduce or cancel adds.
* Cancel/reduce/exit for a short needs: price reclaiming the web resistance,
  or 24h flow **and** momentum turning positive, or the rule monitor saying
  `reduce_or_exit`.
* Mirror for a long.
* If the guard disagrees with the brain, the action is blocked and the reason
  is recorded (`blocked` in `brain-action.json`) and included in the audit.

Prompt (`ai_watch_officer.SYSTEM_PROMPT`) now states the same direction rules
so the model is less likely to make the side mistake in the first place.

## State, audit, notification

- Shares `data/ai-monitor/latest/trailing-state.json` with the rule executor
  (cooldown / daily cap apply across both).
- Audit: `data/ai-monitor/latest/brain-actions-audit-YYYY-MM.jsonl`.
- Summary: `data/ai-monitor/latest/brain-action.json`.
- `--notify`: sends a Telegram message only when the bridge actually executed
  something ("GPU 大脑自动动作").
- Wrapper `run_ai_watch_officer.sh` runs officer → bridge → brain notifier with
  `|| true`, so a bridge error never blocks the monitor.

## Current dry-run state (2026-12-16 ~00:50 UTC)

- BTCUSDT: `move_stop_skipped: not_tighter` (brain stop suggestion 46,254.98
  equals the current 46,255.0 stop); no cancel requested.
- AMDUSDT: `non_trace_symbol_advisory_only`; brain `reduce` stays a
  needs-manager item.
- Nothing executed in the dry run; the timetable will execute move_stop or
  cancel_add when the brain's signal actually changes and all guards pass.

## Tests

`backend/tests/test_ai_action_bridge.py` — 13 tests: cancel_add blocked when flow
still supports the short, allowed on web reclaim, allowed when flow+momentum
flip, requires reduce/exit stance, move_stop through the guarded planner,
reduce/close/open + AMD advisory only, cancel execution removes only add orders
and reconciles, dry-run summary, reduce gating, explicit close full fraction,
strong-reversal escalation to one-shot close bypassing caps, explicit close
bypassing cooldown/cap, reduce/close execution with reconcile. Related
bridge + watch officer tests: 19 pass locally and on the node.

## Limits

- Model quality: 7B model's scenario reasoning is shallow and previously made a
  direction error; the guard blocks the dangerous case but do not treat the
  brain as an oracle. A larger model (Qwen3-8B/27B GGUF) is available on the
  GPU box for later comparison.
- `cancel_add` evidence uses the current 24h flow/momentum, monitor stance and
  web node; it is a first-pass rule, not tuned.
- `open` is never automatic; reduce/close are automatic only behind the
  direction guard, and a close needs explicit brain action or strong-reversal
  evidence.
- 2026-12-16 live episode: the model canceled all add orders at 10:42 UTC+8 and
  reduced BTC once (+0.1125 realized, net +0.0901) and AMD four times at 50%
  slices (-1.8896 realized, net -1.9674 with fees; combined model net -1.8773).
  The 50%+30m rule left the remainder exposed while price rose, which is what
  the strong-reversal escalation above fixes.
