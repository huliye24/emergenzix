# T254 · Vertical Architecture 3: Strategy Lifecycle and Research Loop

Status: architecture task chain, 2026-12-23.

## Chain

```text
KSL strategy family/version lineage
  -> KRA adaptive tournament -> research candidate
  -> long validation/soak with explicit node/resource authorization
  -> Kairos Paper 7-day forward lifecycle
  -> KIL daily improvement -> knowledge/negative-result reuse
  -> owner promotion dossier and version freeze (blocked)
  -> lifecycle runbook and scorecard (blocked)
```

## Boundaries

- Parent performance/risk conclusions are not inherited by child strategies.
- Long validation/soak is a separate card with node/resource budget and owner
  authorization; it is not a micro task or automatic claim.
- Paper forward is paper-only; 7-day/real-time campaigns are managed and
  checkpointed, not silently restarted.
- KIL fixes return to research/KOS, with failed arms and negative results
  retained.
- Owner promotion/live remains manual and blocked by T5.4/T100.8; no automatic
  merge, cutover or live order.

## Unified source update (2026-12-23)

Manual (`source_kind=manual`, including read-only live snapshots) and AI-generated
(`source_kind=ai_generated`) strategies enter the same KRA family, tournament,
historical validation and Kairos Paper loop. Preserve each immutable original
definition and evolution record; score source-blind; retain failed arms. Live
remains paused/no live order authority. Seed:
`/data/kairos-lab/arena/inputs/kra_live_strategy_snapshot_20261223.json`.
See [KRA_SOURCE_UNIFICATION.md](KRA_SOURCE_UNIFICATION.md). No new task cards.
