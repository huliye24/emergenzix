# T102 · KSL Daily Operations

Status: operations cadence, 2026-12-22. After the main development phase, KSL
continues through small scheduled read-only duty shifts. T102 complements the
existing T89.1–T89.7 daily duties; it does not replace them.

## Daily cadence (Asia/Shanghai)

| Time | Card | Role | Scope |
|---|---|---|---|
| 08:20 | T102.1 | DATA-REPORTER | KRA game sweep/evidence/process health |
| 08:35 | T102.2 | OPS-STEWARD | KIL Improver/Verifier queue and separation (after T101) |
| 08:45 | T102.3 | KTB-RUNNER | KTB fixed baseline, heavy lease, evidence |
| 08:55 | T102.4 | DATA-REPORTER | Kairos Paper ↔ KRA evidence cross-check |
| 09:05 | T102.5 | OPS-STEWARD | KSL ledger, owner queue, fleet/version state |
| 09:15 | T102.6 | OPS-STEWARD | KRA/KIL/KTB/A10 disk, process, lease, backup |
| 09:25 | T102.7 | OPS-STEWARD | incident triage and handoff |
| Sunday 09:40 | T102.8 | VERIFIER | weekly owner operating scorecard |

Existing T89.1–T89.7 retain their cadence and responsibilities.

## Duty rules

- Read-only. A duty shift never edits product code, board, KSL ledger or live
  configuration and never dispatches work automatically.
- Missing/stale/partial input is `UNREVIEWED`/`UNKNOWN`; an empty shift is not a
  successful empty report.
- Separate cumulative, daily delta, observed, expected and unverified values.
- Game, Historical, Paper and live are never merged into one score.
- No live keys, production logs/secrets, external notifications, orders or
  service control.
- Findings become incident/research drafts for ARCH/KIL/owner; no self-approval.

## KIL relationship

T102.2 observes KIL, it does not run or approve KIL changes. KIL itself uses the
T101 micro-change contract and T101.6 independent Verifier; the two roles must
be different actors. KIL's automatic loop remains research-only until T101,
T96.7/T96.8 and the owner gate are complete.

## Boundaries

```text
KRA/KIL/KTB duty  -> read-only receipts
finding           -> incident / research draft
owner             -> decision
live              -> separate T5.4/T95/T100/T97 owner gate
```

No task in T102 is an order path. The cards define recurring operation templates;
timers/agents must be installed under the existing duty scheduler, and T102.2
stays backlog until T101.4–T101.6 are complete.
