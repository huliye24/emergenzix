# Engineering Sequence and Dependency Order

Status: Binding execution order  
Scope: Go platform deep engineering program  
Related: [Deep Engineering Program](DEEP_ENGINEERING_PROGRAM.md), [Three-Model Work Loop](THREE_MODEL_WORK_LOOP.md)

## 1. Rule

We do not jump between unrelated tasks. Work proceeds along the dependency
graph. A task may start only when all predecessor tasks are accepted and
merged.

Default mode: **one critical-path task at a time**.

A second independent lane is allowed only when:

```text
it touches a disjoint file/package set
it has no shared contract dependency
it has its own reviewer and architect gate
it does not delay the critical path
```

No agent may open a third parallel workstream without architect approval.

## 2. Current position

```text
DONE  W0  architecture dependency contract (merged: c028a85)
NEXT  W1a risk mathematical specification + property tests
```

W1 is not complete. W1a, W1b and W1c are separate gates. Do not start W1b
before W1a is accepted.

## 3. Ordered work breakdown

### Wave 0 — architecture and contract

#### W0 — architecture gate (DONE)

```text
owner: Cloud DeepSeek V4 Pro
output: docs/architecture/*, platform/core/architecture/*
gate: import contract, Devstral review, Docker
commit: c028a85
```

### Wave 1 — risk correctness

#### W1a — risk mathematical specification + property tests

Depends: W0

```text
owner: A (Cloud DeepSeek V4 Pro)
implementer: B (GLM-4.7-Flash + Codex)
reviewer: C (Devstral)
architect: Docker + diff + acceptance
```

Deliver:

```text
docs/specs/RISK_KERNEL.md
platform/core/risk/properties_test.go
```

Acceptance:

```text
risk invariants defined with units/rounding
property tests cover invalid inputs, budget, leverage,
max tranches, loss floor, no averaging down
go test ./... and go vet ./... pass
Devstral review PASS
Docker pass
```

#### W1b — RiskKernel TLA+ model and TLC check

Depends: W1a

```text
owner: A (Cloud DeepSeek V4 Pro)
bridge/tests: B (GLM-4.7-Flash + Codex)
reviewer: C (Devstral)
architect: TLC run + traceability
```

Deliver:

```text
platform/specs/RiskKernel.tla
platform/specs/RiskKernel.cfg
TLC output under bounds
```

Acceptance:

```text
TLC completes without invariant violation
documented bounds/counterexample
mapping from TLA invariant to Go property test
Devstral review PASS
```

#### W1c — risk traceability and CI gate

Depends: W1a, W1b

```text
owner: B (GLM-4.7-Flash + Codex)
audit: A (Cloud DeepSeek V4 Pro)
reviewer: C (Devstral)
architect: Docker + CI
```

Deliver:

```text
traceability matrix invariant -> spec -> test -> code
CI/check script for property tests and TLC
```

Acceptance:

```text
every documented invariant has an evidence link
no unverified invariant claim
CI reproduces the formal/property results
```

### Wave 2 — accounting correctness

#### W2a — monetary precision and rounding policy

Depends: W1a (risk definitions must be fixed first)

Deliver:

```text
docs/specs/PRECISION.md
decision: fixed-point/decimal policy, not implicit float64 for money
rounding/fee/quantity boundary definitions
```

Acceptance:

```text
policy is explicit, implementable and testable
no ambiguous rounding
```

#### W2b — ledger reference model and property tests

Depends: W2a, W1c

Deliver:

```text
platform/core/ledger/reference tests/properties
average entry, partial close, flip, fee, duplicate order id
```

Acceptance:

```text
production ledger matches reference model
account conservation invariants pass
no unexplained floating drift
```

#### W2c — ledger fuzz and race tests

Depends: W2b

Deliver:

```text
bounded fuzz tests
go test -race
```

Acceptance:

```text
fuzz/race pass
failures preserved and reproducible
```

### Wave 3 — real history and shared risk

#### W3a — immutable historical data adapter

Depends: W0 (can be an approved independent lane after W1c)

Deliver:

```text
platform/core/marketdata/historical adapter
dataset manifest + checksums
no-lookahead data access tests
```

Acceptance:

```text
same data hash => same replay input
future bars cannot affect past state
gaps/missing data fail visibly
```

#### W3b — BTC/ETH shared-risk portfolio replay

Depends: W3a, W2b, W1a

Deliver:

```text
portfolio replay with shared 20u risk
independent stops
global cumulative loss cap
```

Acceptance:

```text
risk across BTC/ETH shared
no duplicate risk formula
failed strategy stays failed; no risk widening
```

### Wave 4 — strategy integration

#### W4 — State64 ladder single decision source

Depends: W1a, W2b, W3b

Deliver:

```text
strategy/state64ladder consumed by historical replay
remove duplicate ladder logic
```

Acceptance:

```text
one source of truth for ladder decisions
historical regression documented
tests/review/Docker pass
```

### Wave 5 — paper-safe execution

#### W5a — order lifecycle state machine

Depends: W1a, W2b

Deliver:

```text
Draft -> RiskApproved -> Submitted -> Acked -> Partial/Filled/Cancelled/Rejected/Unknown
idempotency and fail-closed transitions
```

Acceptance:

```text
no order without risk approval
unknown state blocks new orders
duplicate client order ids rejected
```

#### W5b — paper adapter and recovery

Depends: W5a

Deliver:

```text
paper adapter only
restart recovery and reconciliation
audit log
```

Acceptance:

```text
no double order after crash
reconciliation failure is visible
no live path enabled
```

### Wave 6 — hardening and integration

#### W6 — formal/CI/security hardening

Depends: W1c, W2c, W3b, W4, W5b

Deliver:

```text
Docker isolated full suite
race/fuzz/architecture gate
secret scan
reproducible run manifest
```

Acceptance:

```text
all gates recorded in one run
no network at test runtime
no secret in image/repo/log
```

### Wave 7 — paper forward gate

Depends: W6

Deliver:

```text
paper forward run under explicit approval
7-day soak
```

Acceptance:

```text
paper state matches replay contracts
no duplicate order
no unreconciled state
```

### Live

Out of scope until a later explicit owner decision. No live order placement in
this program.

## 4. Dependency DAG

```text
W0 (done)
 |
 v
W1a
 |
 v
W1b
 |
 v
W1c
 |
 v
W2a
 |
 v
W2b
 |
 v
W2c
 |
 +------> W3a (real data adapter)
 |            |
 +------> W3b (BTC/ETH shared risk)
 |            |
 v            v
W4 (strategy single source)
 |
 v
W5a
 |
 v
W5b
 |
 v
W6
 |
 v
W7 (paper forward)
 |
 X   live is not part of this program
```

`W3a` is the only optional independent lane: it may start after W1c if it does
not touch risk/ledger/strategy files.

## 5. Interface freeze rule

When a work package freezes an interface:

```text
risk semantic contract (W1a)
precision policy (W2a)
ladder decision contract (W4)
order lifecycle state machine (W5a)
```

downstream work may consume it but not change it. A change requires:

```text
new ADR
architect approval
new test evidence
affected downstream tasks reopened
```

No silent interface changes.

## 6. Stop conditions

Do not start the next task if any of these is true:

```text
previous task is not accepted/merged
formal or property test is red
Docker gate is red
review has unresolved FAIL findings
docs and implementation disagree
a risk limit would need to be widened to pass
```

Do not use "busywork" on a different feature to avoid a red gate.

## 7. Next task

Only this task starts now:

```text
W1a — RISK_KERNEL.md + Go property tests
```

Completion of W1a is the prerequisite for W1b. W1b is not started in the same
iteration unless W1a is accepted and merged.
