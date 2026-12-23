# T250 · Daily Operations and Maintenance

Status: recurring operations templates, 2026-12-23. T250 complements T158
night operations. It is read-only by default and does not install timers.

## Cadence (Asia/Shanghai)

| Time | Card | Role | Scope |
|---|---|---|---|
| 08:10 | T250.1 | OPS-STEWARD | host/service health, model endpoints, CPU/mem/disk |
| 08:20 | T250.2 | OPS-STEWARD | board/queue/lease/process state |
| 08:30 | T250.3 | VERIFIER | cache/manifest/evidence/backup integrity |
| 08:40 | T250.4 | OPS-STEWARD | model/GPU/CPU capacity and A10 model-only readiness |
| 08:50 | T250.5 | VERIFIER | T5.1 paper forward and live read-only isolation |
| 09:00 | T250.6 | OPS-STEWARD | failure feedback and repair-queue triage |
| 09:10 | T250.7 | DATA-REPORTER | research budget and task-card hygiene |
| 09:20 | T250.8 | OPS-STEWARD | owner handoff, change gate and escalation |

## Boundaries

- Read-only by default: no code/board edit, service restart/stop, timer
  installation, live key/account access, orders, external notification,
  automatic merge or self-dispatch.
- A scheduled card does not prove a timer is installed or a workload is running.
- Missing/stale/partial input is UNKNOWN/UNREVIEWED, not healthy.
- Maintenance mutations need a separate approved card, owner gate and KTB
  verification; no silent cleanup or kill.
- Live isolation is part of every shift: research hosts must never read live
  keys or change live services.
