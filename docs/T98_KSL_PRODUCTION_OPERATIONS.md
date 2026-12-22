# T98 · KSL Production Operations and Owner Control

Status: architecture proposal, 2026-12-22. T98 is the continuous-operations layer
after T97's first live pilot. It does not authorize automatic live changes.

## Purpose

KSL (Kairos Strategy Loop) needs one governed place to see and operate candidates,
evidence, owner decisions, live versions and feedback across KRA, KTB, Kairos
Paper and Emergenzix. T98 adds the ledger, owner queue, fleet registry and
portfolio budget; it never becomes an order authority.

```text
candidate -> game -> historical -> paper -> owner_review -> shadow -> live
                                      ^                         |
                                      |                         v
                               feedback <---- redacted facts
```

## Components

| Component | Responsibility | Forbidden |
|---|---|---|
| KSL ledger | append-only stage/evidence/owner history | auto approval, market orders |
| Owner queue | exact-digest read-only review queue | wildcard/digest-free approval |
| Fleet registry | per-symbol active/retired versions, ticket, expiry | two active writers |
| Feedback scheduler | bounded research requests from failures/drift | auto candidate promotion |
| Portfolio budget | shared-account risk/capacity reservations | double spend, cross-symbol bleed |
| Status view | read-only KRA/KTB/Paper/live evidence health | live control, secret display |
| Production audit | fail-closed bypass/duplication audit | live connection/order |

## State and authority

A transition is legal only when the actor, evidence hashes, exact version, symbol,
scope, expiry and reason are present. `live_eligible` is not set by an algorithm.
Owner decisions are explicit approve/reject/expire actions bound to an exact digest.
No queue item, dashboard or scheduler can place an order or mutate a live service.

## Continuous feedback

Paper/live failures and drift become immutable feedback requests with a budget,
training window and owner-visible reason. Duplicate or unbounded requests are
rejected. Feedback never automatically generates a tradable version; it returns
to the offline T94/T97 flow.

## Production boundaries

```text
KRA   generates game evidence only
KTB   tests and audits only
Paper forward evidence only
Live  owner-authorized version only
KSL   coordinates evidence/decisions; no automatic cutover
```

## Task map

```text
T98.1 KSL ledger and state machine (ready)
T98.2 owner decision queue
T98.3 strategy fleet registry
T98.4 continuous feedback scheduler
T98.5 portfolio risk and capacity budget
T98.6 owner read-only status view
T98.7 end-to-end anti-gaming/isolation audit
T98.8 production runbook and owner acceptance (blocked)
```
