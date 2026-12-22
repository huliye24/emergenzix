# T103 · KSL Duty Activation

Status: architecture proposal, 2026-12-22. T103 turns the T102 daily duty cards
into a safe, auditable schedule. It does not install timers or modify live by
itself.

## Purpose

T102 defines the daily read-only cadence. T103 provides the runtime pieces:

```text
manifest/role/source allowlist
  -> read-only host probes
  -> append-only receipt
  -> missed-shift/heartbeat detection
  -> owner digest
  -> incident draft to KIL/ARCH
  -> KTB audit
  -> owner-approved timer activation
```

## Reused infrastructure

T103 adapts, and does not replace, T52/T56 duty contracts, T89 daily duty
timers and T96 runtime host roles. Existing T89.1–T89.7 remain active for the
old four-system duties; T102/T103 cover KRA/KIL/KSL operations.

## Safety rules

- Duty is read-only: no product edit, board edit, service change, order or
  external delivery.
- Report `UNREVIEWED`/`UNKNOWN` on missing, stale, partial or future data.
- Game, Historical, Paper and live are separate; no merged score.
- A finding becomes an incident/research draft; no auto-fix, auto-dispatch or
  auto-merge. No live key access.
- Activation is owner-approved and reversible; timers are a separate operational
  deployment, not part of a research card.

## Task map

```text
T103.1 T102 duty manifest and scheduler adapter
T103.2 KRA/KIL/KTB read-only probes
T103.3 receipt persistence and replay
T103.4 missed-shift and lease heartbeat detection
T103.5 KSL daily owner digest
T103.6 incident handoff to KIL/ARCH
T103.7 KSL duty KTB audit
T103.8 owner activation and timer rollout (blocked)
```
