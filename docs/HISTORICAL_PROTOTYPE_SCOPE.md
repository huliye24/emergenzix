# Historical Simulator Prototype Scope and Acceptance Gate

Status: T42.1 scope document. This document does not change any task status, add implementation code or claim live permission.

## Prototype boundary

The v1.0 historical prototype covers offline, deterministic replay of synthetic or approved historical bars, the existing Go historical engine, isolated multi-strategy experiment runs, and evidence handoff for BTC league/open-population research. It is a research tool, not a production trading service.

The prototype is explicitly separate from live execution. It may produce `eligible_for_paper_review` evidence only. It must not access live keys, accounts, production services, exchange order paths or the existing `emx-state64-live.service`, and it cannot automatically promote or switch a strategy.

Deferred beyond the prototype: production execution/adapters, live order placement, production-grade HA/DR, real-money risk operations, advanced derivatives pricing, and any automatic live promotion. Those belong to later v1.1/v2 review and owner authorization.

## Work-stream classification

```text
Prototype core gate:
  T1.1, T1.2, T3.1, T3.2, T19, T42.1
  T1.3 is deferred_v1_1 (negative OOS; not a prototype success)

Separate research tracks (not baseline gate):
  T31-T39: BTC selection, league and open-population evidence
  T43/T44: core market language and reflexivity
  T45/T46/T47: routing, historical multi-strategy and evidence handoff

Blocked / needs-fix items:
  blocked or needs_fix tasks keep their original evidence and do not silently
  become prototype-complete; missing code, unmerged worktrees or
  builder-reported artifacts are not proof.
```

Task status is read from the authoritative board. This document does not mutate it. `reported`, `reviewed` and `backlog` are not equivalent to `done`; missing upstream evidence remains a blocker.

## Minimum prototype acceptance

1. Deterministic baseline replay on a documented synthetic/approved fixture; repeated runs produce the same event and ledger digests.
2. The Go historical engine compiles, `go test -count=1 ./...` and `go vet ./...` pass in KTB; generated artifacts contain run/input/commit hashes.
3. Isolation checks prove no cross-symbol, cross-strategy or cross-run state bleed.
4. At least one reproducible multi-strategy historical run emits per-bar decisions, HOLD/failure reasons and after-cost ledger summaries.
5. Evidence handoff names exact strategy versions, data cutoff, cost model, failed arms, limitations and missing items.
6. Offline-only safety: no live key, account, order, production deployment or automatic promotion.

## Current evidence gaps

- Baseline historical replay exists; it is not a closed-loop dual-asset or live-ready strategy result.
- Dual-asset research is not closed loop.
- BTC league and open-population chains are not closed loop.
- T1.3 is `deferred_v1_1` with negative OOS; no positive OOS or profit claim is permitted.
- T3.2/T37/T38 and live-readiness work remain blocked or reviewed by their own gates; they cannot be counted as completed merely because documents exist.

## Gate decision

Prototype progress may be reported by explicit evidence IDs and test results. No task may be marked done solely from a report, task count, design document or synthetic score. No live or automatic trading authority is granted by this scope.
