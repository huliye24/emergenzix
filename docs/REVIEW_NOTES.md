# First batch review notes

Date: 2026-12-21

## T1.4 — Archive historical failure evidence

Verdict: **review passed**

- Added `docs/research/failure_evidence.md`.
- Updated `docs/plans/HISTORICAL_SIMULATION_PLATFORM.md` with evidence references.
- Docs-only change; no live or runtime impact.

## T0.3 — KTB queue, artifact manifest and heartbeat

Verdict: **needs fix**

- `research/ktb/queue.py` is explicitly an in-memory stub; not a durable KTB
  queue and does not enforce no-overlap or deadlines.
- `ops/orchestration/heartbeat.py` writes one JSON file but has no lifecycle,
  stale detection or integration with workloop.
- Acceptance requiring durable queue/checkpoint/no-overlap/heartbeat is not met.

## T0.4 — Repair WeChat alert or add fallback notification

Verdict: **needs fix**

- `ops/notifications/alert.go` only logs/prints; it does not send through a real
  channel and cannot prove delivery.
- Acceptance requiring a real delivery test and visible failure is not met.
- Package is outside `platform/core`; no automated Go test covers it.
- No live credentials or live endpoints were touched.

## T1.2 — Historical data cache, manifest and hash

Verdict: **needs fix**

- `ops/ktb/cache.go` has hash/manifest functionality but no tests.
- `cacheDir` derives from `runtime.Caller` source path, which is not a stable
  runtime configuration.
- Uses deprecated `ioutil`; no atomic write; no integration with KTB worker.
- Acceptance requiring reproducible/offline cache workflow is only partly met.

## Rule

`ACCEPTED` from workloop means the automated builder/test/diff gate passed, not
that the task is architecturally accepted. Final decisions remain with ARCH.
