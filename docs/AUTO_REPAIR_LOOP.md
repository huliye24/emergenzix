# Bounded Automatic Repair Loop

Status: implemented 2026-12-24. This is an operations improvement, not a new
task card.

## Flow

```text
needs_fix (safe, go_runtime, dependencies done)
  -> classify current failure artifact
  -> claim with separate claim id
  -> GPT-OSS workloop --max-attempts 1 --ktb-tests
  -> accepted: reported
  -> failed: retry (repair ledger)
  -> 2 repair failures: quarantined for owner
```

## Script

```text
ops/orchestration/auto_repair.py
```

State and reports:

```text
/data/kairos-lab/emx-work/repairs/state.json
/data/kairos-lab/emx-work/reports/repair/<task>.json
```

Safety filters:

- Only `needs_fix`, `kind=micro`, `program=go_runtime`.
- Dependencies must be done/reviewed/reported.
- Exclude live/owner/promotion tasks and frozen owner/live cards.
- Original attempt fields are not reset; repair has its own max 2 budget.
- KTB verification remains mandatory in workloop.
- Never marks done, never merges, never promotes live.
- Runs through the same `ktb-duty.lock` as normal claims; if busy it exits 0
  and the timer retries at the next window (never reports a false failure).
- After 2 repair failures the task is quarantined and no longer auto-selected.

## Systemd

```text
emx-local-repair.service
emx-local-repair.timer
```

Timer is bounded: after boot and after each inactive period, one repair attempt
only. It is read-only with respect to live and does not touch Paper/KRA/KTB
campaigns.
