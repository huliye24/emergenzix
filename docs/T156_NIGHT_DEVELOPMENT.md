# T156 · Night Development

Status: task batch, 2026-12-22. T156 is a night-safe micro-development batch for
GPT-OSS/auto-claim. It is not a long-test or soak batch.

## Scope

Only offline, deterministic micro tasks that finish in a normal micro-task
window, use fake clocks and synthetic fixtures, and do not require a real-time
wall clock or an always-running process.

```text
night-safe micro development
  -> isolated worktree
  -> go test/vet + synthetic table tests
  -> KTB fixed baseline
  -> report
```

Excluded from T156 (must be separate long-test cards with explicit node and
resource permission):

```text
7-day forward paper timing
overnight soak
million-seed long sweep
real-time latency/clock validation
live canary / production monitoring
```

An accepted card is not proof that a node is running it. Board membership is
not execution; long tests need a scheduler, lease and resource authorization.

## Cards

```text
T156.1 KSL evidence hash canonical stability
T156.2 KSL owner approval expiry boundary
T156.3 KIL stale-owner late submission
T156.4 KRA seed shard boundary deduplication
T156.5 KRA price unit zero/negative edge
T156.6 KTB partial cache readback
T156.7 KIL benchmark noise/outlier guard
T156.8 KSL negative result archive
```

All have no dependencies and are night-safe. The auto-claimer may claim only the
micro tasks; the night window and resource limits are enforced by the scheduler,
not by the card text alone. No task authorizes live access, merge or deployment.
