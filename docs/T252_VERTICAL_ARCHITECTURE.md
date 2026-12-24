# T252 · Vertical Architecture Progression

Status: architecture task chain, 2026-12-23.

## Vertical chain

```text
Source/Historical data plane
  -> KRA game evidence -> KSL/KOS research candidate
  -> KTB independent verification receipt
  -> Kairos Paper forward admission
  -> Paper/incident evidence -> KIL improvement request
  -> KIL repair -> KOS selection -> next research candidate
  -> owner review package -> manual live gate (blocked)
```

## Boundary

- A candidate never jumps from KRA/game or backtest directly to live.
- KTB verification binds the exact tree/version/files/tests; green on one
  host is not acceptance.
- Paper admission is paper-only and does not inherit live positions or keys.
- KIL feedback keeps denominators, failures and fingerprints; fixes return to
  KOS research, not to live.
- The owner gate is manual, version-scoped and read-only in this chain;
  T5.4 live-readiness and T100.8 remain blocked.
- No automatic merge, promotion, deployment or live order.

## Unified source update (2026-12-23)

Manual (`source_kind=manual`, including read-only live snapshots) and AI-generated
(`source_kind=ai_generated`) strategies enter the same KRA family, tournament,
historical validation and Kairos Paper loop. Preserve each immutable original
definition and evolution record; score source-blind; retain failed arms. Live
remains paused/no live order authority. Seed:
`/data/kairos-lab/arena/inputs/kra_live_strategy_snapshot_20261223.json`.
See [KRA_SOURCE_UNIFICATION.md](KRA_SOURCE_UNIFICATION.md). No new task cards.
