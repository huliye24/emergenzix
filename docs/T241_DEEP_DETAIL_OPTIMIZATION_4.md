# T241 · Deep Detail Optimization 4

Status: task batch, 2026-12-23. Fourth set of bounded, measured,
semantics-preserving micro-optimizations.

```text
baseline ns/op, B/op, allocs/op
bounded one-component change
deterministic equivalence + guard metric
rollback plan
no API/semantic/live change
```

No real-time long test, live key/account/order, service change, network or
automatic deployment.

## Cards

```text
T241.1 canonical buffer pooling
T241.2 historical bars/decisions preallocation
T241.3 KTB batch directory/manifest read
T241.4 Paper order/reject log allocation
T241.5 Risk config invariants precomputation
T241.6 small evidence/claim map preallocation
T241.7 numeric text parsing hot path
T241.8 seed result encoding reuse
```
