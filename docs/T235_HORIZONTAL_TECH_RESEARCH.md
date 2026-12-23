# T235 · Horizontal Technical Research

Status: task batch, 2026-12-23. Cross-system technical research for KSL/KRA/KIL/KTB/Paper.
Each card is an offline, no-dependency micro task with synthetic fixtures and
fake clocks. It is not a live-trading feature and does not authorize production
changes.

## Themes

```text
T235.1 time and causality
T235.2 evidence lineage and hash chain
T235.3 deterministic replay and environment fingerprint
T235.4 numerical, price and risk boundaries
T235.5 concurrency, idempotency and late receipts
T235.6 cross-host resource and compute budgets
T235.7 failure taxonomy and recovery semantics
T235.8 secret and redaction boundary
```

## Rules

- Define one shared contract per theme and test it across synthetic system
  boundaries, not only inside one feature.
- Make hidden assumptions explicit: time source, precision, ordering, retries,
  ownership, budget and failure state.
- Every negative case must fail closed; no future data, double effect, fake
  success, secret leakage or live authority.
- Card entry is not execution; auto-claim and KTB permissions still apply.
- No live keys, live accounts, order placement, service changes or automatic
  merge/deploy.
