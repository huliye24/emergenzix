# T238 · Deep Detail Optimization

Status: task batch, 2026-12-23. Small, measurable, semantics-preserving
micro-optimizations after functional work is stable.

Each card requires:

```text
baseline benchmark: ns/op, B/op, allocs/op
bounded change in one component
deterministic equivalence tests
guard metric (correctness/latency/memory)
rollback plan
no API/semantic change
```

No real-time long test, no live key/account/order, no service change,
no network and no automatic deployment.

## Cards

```text
T238.1 evidence hash allocation/sort
T238.2 historical replay loop allocation
T238.3 KTB cache read/manifest I/O
T238.4 KIL queue lock granularity
T238.5 Paper decision ledger lock/copy
T238.6 KRA seed aggregation hash
T238.7 time/visibility conversion
T238.8 risk numeric evaluation allocation
```

Board entry is not permission to merge or deploy; KTB, equivalence and guard
metrics still apply.
