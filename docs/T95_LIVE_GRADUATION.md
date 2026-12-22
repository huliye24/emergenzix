# T95 · Owner-approved Live Graduation

Status: architecture proposal, 2026-12-22. T95 is the release/owner-gate layer after T94.
It does not authorize automatic live trading or modify the running live service.


Naming: this document is part of **KSL (Kairos Strategy Loop)**; the Arena CPU subsystem is **KRA (Kairos Research Arena)**. See [KSL naming](KSL_NAMING.md).

## Relationship to T94

T94 closes the research loop and ends at `eligible_for_owner_review`. T95 asks the next question:
how does an owner-approved candidate become a controlled live release and then feed new failures back
into research?

```text
T94 candidate + game/historical/paper evidence
        ↓
T95.1 manifest + exact owner ticket
        ↓
T95.2 read-only shadow comparison
        ↓
T95.3 manual cutover runbook (owner signs)
        ↓
owner-approved live version (manual; current service untouched by task code)
        ↓
T95.4 redacted live evidence ingress
        ↓
T95.5 rollback/stop drill
        ↓
T95.6 feedback to next candidate
        ↓
T95.7 KTB audit / T95.8 owner review
```

## Release manifest

The immutable manifest contains:

```text
strategy_id, version, genome/rule digest
symbols, entry/exit horizons
risk envelope, max tranches, config version
evidence hashes: game, historical, paper, owner review
author/agent and build version
previous version and rollback digest
created_at and exact owner approval ticket
```

The owner ticket binds the **exact digest**, scope, expiry and revocation. Wildcards, stale digests,
expired tickets, missing evidence and automatic state transitions are rejected. `live_eligible` is
not a state an algorithm can set.

## Shadow and cutover

Shadow comparison uses identical read-only snapshots, risk/cost versions and latency for incumbent
and candidate. It records decisions, participation, direction, expected fills/exits and fees without
sending orders. First divergence, no-trade rows and unknown inputs are explicit.

Cutover is a **manual owner-signed runbook**, not a code action:

1. freeze old writer and new risk;
2. reconcile inventory, pending orders, risk reservations and protection;
3. verify exact manifest/ticket hash;
4. start one writer and decision cursor;
5. wait for the next complete visible bar;
6. canary/verify health and reconciliation;
7. rollback on mismatch, unknown fill, protection gap or owner stop.

No task in T95 may execute these live commands, modify `emx-state64-live.service`, read live keys or
place orders.

## Live evidence and feedback

Live facts must be redacted, owner-authorized, versioned and time-bounded. They enter research only
through T95.4 and T94.2/T94.3. The loop cannot retroactively rewrite decisions, use sealed data,
reuse a lifetime approval across versions, or auto-promote the next candidate.

Post-release feedback records failures, drift, missed opportunities and stop reasons. It produces a
bounded next research request; it never modifies the running version. Early stopping and rollback
remain manual/owner-controlled unless a separately reviewed safety interlock explicitly authorizes
a local risk stop; routine research code has no live control.

## Task map

```text
T95.1 manifest and owner ticket (ready)
T95.2 shadow comparison
T95.3 manual cutover runbook (blocked)
T95.4 redacted live evidence ingress (blocked)
T95.5 rollback/stop drill
T95.6 post-release feedback
T95.7 release/rollback KTB audit
T95.8 owner live graduation handoff (blocked)
```
