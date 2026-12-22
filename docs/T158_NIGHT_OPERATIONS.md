# T158 · Night Operations and Maintenance

Status: recurring operations templates, 2026-12-22. T158 is the night shift
complement to T102/T103. It is read-only and does not install timers by itself.

## Cadence (Asia/Shanghai)

| Time | Card | Role | Scope |
|---|---|---|---|
| 22:10 | T158.1 | DATA-REPORTER | KRA bounded night seed batch and shard dedup |
| 22:20 | T158.2 | OPS-STEWARD | KIL queue/Improver/Verifier health (after T101) |
| 22:30 | T158.3 | OPS-STEWARD | KRA/KIL disk, logs, worktree/evidence maintenance review |
| 22:40 | T158.4 | OPS-STEWARD | KRA/KIL/KTB heartbeat, lease and clock |
| 22:50 | T158.5 | OPS-STEWARD | night failure fingerprint triage |
| 23:00 | T158.6 | DATA-REPORTER | KRA shard day-close and aggregate hash |
| 23:10 | T158.7 | OPS-STEWARD | night incident handoff |
| 07:30 | T158.8 | VERIFIER | morning owner handoff and night scorecard |

## Boundaries

- Read-only; no product/board edit, service control, live key/account access,
  orders, external notification or automatic merge/dispatch.
- A bounded night batch is not a cross-night soak or real-time long test; those
  need separate long-test cards with node/resource authorization.
- A card being scheduled on the board does not mean a timer is installed or the
  workload is running. T158.2 remains backlog until T101.4-T101.6 exist.
- Missing/stale/partial input is UNKNOWN/UNREVIEWED; do not convert scheduled
  duty into a claim that a server is running.
