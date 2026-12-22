# T97 · First Live Pilot

Status: architecture proposal, 2026-12-22. This is the controlled first step from
T94 research evidence and T95 owner-approved release into one minimal live canary.
It does not authorize automatic live trading.


Naming: this document is part of **KSL (Kairos Strategy Loop)**; the Arena CPU subsystem is **KRA (Kairos Research Arena)**. See [KSL naming](KSL_NAMING.md).

## Gate

Before any live canary, all must be true:

```text
T5.4 live readiness gate satisfied
T94 game + historical + Kairos paper evidence complete
T95 manifest/owner ticket/shadow/rollback complete
T93 per-symbol horizon evidence complete for the chosen symbol
T96 Arena/KTB/Kairos runtime isolation verified
owner explicit instruction for this exact version, symbol and expiry
system flat and reconciled; single writer; kill switch tested
```

No aggregate score, backtest result or model output substitutes for these gates.

## Scope

Start with one candidate, one symbol, one version, minimal size and a time box.
BTC and ETH remain separate decisions; evidence for one symbol never authorizes
the other. The first pilot is a **live canary**, not a fleet rollout.

```text
Phase 0  T97.1 live readiness gap audit
Phase 1  T97.2 freeze candidate + exact owner ticket
Phase 2  T97.3 shadow/rehearsal on Arena/Kairos; no live orders
Phase 3  T97.4 manual live canary runbook (owner only)
Phase 4  T97.5 read-only redacted canary evidence/reconciliation
Phase 5  T97.6 keep-paper / retire / request-research decision
Phase 6  T97.7 KTB audit + T97.8 owner final signoff
```

## What the system may do

```text
generate candidates and evidence
compare game/historical/paper outcomes
prepare a runbook and owner decision package
read owner-authorized redacted live facts
request research/retirement
```

## What no task may do

```text
read live keys or account credentials in research
modify emx-state64-live.service from research code
place/cancel orders automatically
switch production version without the exact owner ticket
treat paper/game evidence as live authorization
use sealed/live/private-rival data in training
copy one symbol's evidence to another
```

## Success and failure

Success is not only net profit. The pilot must show after-cost net result,
drawdown/tail, opportunity denominator, execution quality, latency, reconciliation,
no double writer, no unknown fill and a tested rollback. Too few trades, one
regime, unresolved risk or missing evidence ends in `retire` or `request_research`,
not promotion.

Every outcome, including failure and negative results, returns to T94 as immutable
evidence. The next candidate is proposed offline; the incumbent live version is
never silently mutated.

## Task map

```text
T97.1 live readiness gap audit (ready)
T97.2 first live candidate freeze + owner ticket
T97.3 shadow/rehearsal
T97.4 manual live canary runbook (blocked)
T97.5 read-only canary evidence (blocked)
T97.6 keep/retire/research decision
T97.7 first pilot KTB audit
T97.8 first live owner signoff (blocked)
```
