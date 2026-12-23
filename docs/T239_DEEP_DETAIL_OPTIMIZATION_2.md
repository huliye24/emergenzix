# T239 · Deep Detail Optimization 2

Status: task batch, 2026-12-23. Second set of small, measured,
semantics-preserving micro-optimizations.

Requirements for every card:

```text
baseline ns/op, B/op, allocs/op
one bounded component change
deterministic equivalence test and guard metric
rollback plan
no API/semantic change
```

Excluded: real-time long tests, live key/account/order, service changes,
network, automatic deploy and merge.

## Cards

```text
T239.1 reject-path error allocation
T239.2 KTB streaming checksum/read
T239.3 event batch sort/merge
T239.4 KIL queue scheduling hot path
T239.5 Paper reject-path logging
T239.6 experiment result JSON encoding
T239.7 hot-path key/ID formatting
T239.8 risk request/config copying
```
