# History Archive Policy

Every Emergenzix event must have an immutable historical archive. Do not rely on overwritten current files.

## Events that require a snapshot

- every simulated/paper day result;
- every live/paper order or position change;
- every rule/threshold/risk change;
- every backtest, filter test, ML baseline or model replay;
- every model call that influenced a recorded decision;
- every system/code/document release that changes trading behavior.

## Snapshot contents

`scripts/archive_history.py` creates:

- `archive/snapshots/<UTC timestamp>-<label>/`:
  - current paper account (`outputs/paper-account-btc-1117.json`);
  - all day artifacts (`outputs/day*.json`);
  - feedback reports/summaries and datasets;
  - current trading/rule documents (`docs/manager-*.md`, `docs/EMERGENZIX_TRADING_SYSTEM.md`);
  - relevant decision/risk modules (`decision_grammar.py`, `model_guard.py`, `module_gate.py`, `pyramid.py`, `v4_signal.py`, `feedback.py`, `wave_filter.py`, `duel_value_filter.py`);
  - `manifest.json`: event label, UTC time, git commit, per-file SHA256 and byte size, module status, current account summary.
- `archive/events.jsonl`: append-only event list with timestamp, label, commit, summary, snapshot directory, file list.

Safety: archive patterns are whitelisted; secrets/API keys are never copied; existing snapshots are never overwritten.

## Required command

Run immediately after each event:

```bash
python scripts/archive_history.py \
  --label "day-30-2026-12-17" \
  --summary "day30 result/actions and rule version"
```

Keep the event `label` and `summary` specific: date, day number, rule version, result, and any order/position change. The archive script is idempotent-safe and suffixes a snapshot if a name already exists.

## Historical status

- Current snapshot: `archive/snapshots/` after running `scripts/archive_history.py` for the latest state.
- Event index: `archive/events.jsonl`.
- Daily artifacts already in `outputs/day*.json`, `outputs/paper-account-btc-1117.json`, `outputs/feedback-*` are included in each snapshot.
- Git history is preserved by git itself; each manifest also records the current `HEAD` commit.

## Rule

**No event is complete until it has a snapshot and an event record.** If a file is too large for routine snapshotting, hash it and keep a reference, but day/state/rule/order records must be copied.
