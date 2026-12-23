# T251 · Weekly and Monthly Operations

Status: recurring operations templates, 2026-12-23. T251 complements T158
(night) and T250 (daily). All cards are scheduled, read-only/tabletop and do
not install timers or modify hosts/live.

## Cadence (Asia/Shanghai)

| When | Card | Role | Scope |
|---|---|---|---|
| Sunday 10:00 | T251.1 | VERIFIER | backup restore drill to temp |
| Sunday 10:30 | T251.2 | OPS-STEWARD | retention/log/disk inventory and deletion proposals |
| Sunday 11:00 | T251.3 | OPS-STEWARD | model/GPU capacity and version review |
| Sunday 11:30 | T251.4 | OPS-STEWARD | patch/dependency/config drift read-only review |
| Sunday 14:00 | T251.5 | DATA-REPORTER | scheduler/task-board health review |
| Sunday 14:30 | T251.6 | VERIFIER | KTB/KRA/KIL/Paper isolation and authority audit |
| 1st 15:00 | T251.7 | OPS-STEWARD | cost/quota/host-capacity planning |
| 1st 15:30 | T251.8 | VERIFIER | monthly incident tabletop and owner handoff |

## Boundaries

- Read-only/tabletop by default; no service control, live access, orders,
  timer installation, code/board mutation, cleanup or automatic deployment.
- Restore drills use temporary directories and synthetic/approved copies only.
- Cleanup, patch, migration or restart is always a separate approved card with
  owner gate and KTB verification.
- Scheduled does not prove an installed timer or running service; missing data
  is UNKNOWN/UNREVIEWED.
