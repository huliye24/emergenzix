# T100 · KSL v1.0 First Production Release

Status: architecture proposal, 2026-12-22. T100 is the release-acceptance layer
that joins T93-T99 into a versioned KSL v1.0 candidate. It does not authorize
automatic live trading.

## Why T100 exists

T97 proves one live candidate path, T98 adds production operations, and T99
prepares multi-candidate portfolio rollout. T100 answers the release question:
what exact KSL version, evidence, owner approval and rollback package is ready
for owner acceptance?

```text
T93 horizon search
  -> T94 game/historical/paper closed loop
  -> T95 owner-approved live graduation
  -> T96 isolated four-host runtime
  -> T97 first live pilot
  -> T98 production operations
  -> T99 multi-candidate portfolio rollout
  -> T100 KSL v1.0 scope/preflight/release/signoff
```

## Release invariants

- one exact KSL version and per-symbol candidate set;
- Game, Historical, Paper and live-review evidence hashes present;
- T96 runtime isolation and T98 owner/fleet/budget controls satisfied;
- T97/T99 pilot or portfolio evidence, incidents and rollback proof;
- T5.4 live readiness gate satisfied before any production action;
- exact owner ticket with scope, expiry and revocation;
- manual rollout only; no research code reads live keys or modifies
  `emx-state64-live.service`.

T100 must not turn a successful backtest or game sweep into live authority.
A missing gate yields `HOLD` or `blocked`, not a production release.

## Release phases

```text
T100.1 scope and baseline freeze
T100.2 cross-system preflight
T100.3 release manifest and owner ticket
T100.4 manual production rollout runbook (blocked)
T100.5 redacted production evidence and reconciliation (blocked)
T100.6 final KTB audit
T100.7 post-release acceptance and feedback
T100.8 owner final signoff (blocked)
```

## Task map

```text
T100.1 scope/baseline freeze (ready)
T100.2 cross-system preflight
T100.3 release manifest + owner ticket
T100.4 manual production rollout runbook (blocked)
T100.5 production evidence/reconciliation (blocked)
T100.6 final KTB audit
T100.7 post-release acceptance/feedback
T100.8 owner final signoff (blocked)
```
