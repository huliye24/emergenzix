# Deep Engineering Program — Emergenzix / Kairos Platform

Status: Charter for cloud implementation  
Language: Go core (Python only for offline research; TS later for control plane)  
Safety boundary: Research/paper only. No live orders, no live keys, no CPU live host changes.

## 0. North Star

Implement a trading platform that is not merely "working once" but remains
correct under long-running operation, changing market conditions, partial
failures, crashes, replay, code evolution and adversarial model mistakes.

The definition of success is:

```text
A risk/strategy/accounting decision is
  - mathematically defined,
  - formally specified where practical,
  - tested against properties and edge cases,
  - reproducible from immutable inputs,
  - auditable after the fact,
  - safe when the system cannot know the truth.
```

This is a **program**, not a single monolithic coding prompt. It is executed in
small work packages with explicit gates. A model may write a package, but it may
never approve, merge, deploy or bypass the gate.

## 1. Current baseline

Already present in `/data/kairos-lab/emx-platform/platform`:

```text
core/domain
core/risk
core/ledger
core/strategy
core/feature/state64
core/historical           single-symbol replay, synthetic tests
core/strategy/state64ladder  pure signal module, reviewed and tested
platform/docker/Dockerfile
```

Validated workflow:

```text
Codex + GLM           authoring
Devstral              independent review
Docker isolated env   test execution
Architect             review, adjudication, merge, commit
```

Current safety state:

```text
Live new entries: paused
Live/paper services: not modified by this program
No LLM order authority
No live credentials on research nodes
```

## 2. Five engineering axes

### 2.1 Architecture integrity

- One domain model, one risk kernel, one ledger, one execution contract.
- Clear dependency direction: domain is lowest; exchange adapters are outer.
- No duplicate risk formulas in historical, paper, live, game or UI.
- No package may import live adapters, exchange SDKs, credentials or UI code
  except the explicitly designated adapter package.
- Contracts are versioned and documented before implementation.
- Architecture rules are enforced by automated import/dependency tests, not
  only by review opinions.

### 2.2 Mathematics and theory

- Document every money/position/risk equation and its units.
- No implicit rounding. Monetary values and quantities use an explicit
  fixed-point/decimal policy or stated error bounds; no silent float drift.
- Define invariants for risk, leverage, stops, equity, PnL, average entry,
  fees, funding and cumulative loss.
- Define boundary behavior: entry == stop, zero ATR, stale price, gap fill,
  partial close, position flip, zero qty, max tranches, repeated fills.
- Maintain a reference model and differential tests against the production
  implementation.
- Strategy rules are hypotheses, not beliefs; every rule has a falsifiable
  test and a documented failure mode.

### 2.3 Formal verification

Use the lightest tool that proves the important invariant, and say exactly
what was proven and under which bounds.

Required:

- **TLA+ / TLC** for the risk approval and order-lifecycle state machine:
  no order without approval, no risk over budget, no more tranches than
  allowed, no invalid stop direction, no unbounded position after a crash,
  no reduce without a position, no unknown order treated as success.
- **Go property tests** for arithmetic and state transitions:
  risk budget, tranche count, equity floor, idempotent fills, no averaging
  down, stop direction, account conservation.
- **Fuzzing** for decimal/quantity/price/fill boundaries.
- A traceability matrix `invariant -> formal spec -> property test -> code`.
- A formal artifact is not accepted unless its tool run and output are recorded.
- TLA+ proves the model, not the implementation; the implementation must still
  have tests and review.

### 2.4 Long-term maintainability

- ADRs for every boundary or contract change.
- No giant files; explicit interfaces; package-level README and invariants.
- Versioned contracts; compatible migrations; deprecation notes.
- Tests as executable documentation; deterministic runs; no hidden global state.
- No accidental dependencies, no vendored secrets, no unexplained config.
- Complexity and file-size limits enforced in CI where practical.
- A new engineer must be able to answer: what owns this state, what can mutate
  it, what is the failure mode, how is it tested, how is it recovered?

### 2.5 Safety and reliability

- Fail closed on unknown/stale/inconsistent state.
- Idempotent event handling and order IDs.
- Append-only audit log; reconciliation against exchange/account state.
- Crash recovery: persisted state, restart verification, no double order.
- Kill switch and approval expiry are server-side, not UI-only.
- No API/secret in logs, tests, git or Docker build layers.
- Paper/live separation: no research process can place live orders.
- No model (LLM/R1/GLM/Devstral) can authorize an order.

### 2.6 Four operating principles

These apply to every work package and every model:

1. **Correctness First** — correctness outranks speed and output volume.
   A smaller correct change is accepted; a fast unsafe change is rejected.
2. **Modularity** — each module has a clear boundary, owned state and explicit
   contract. No hidden coupling, no duplicate formula, no cross-layer import.
3. **Reproducibility** — every research, backtest, formal run and test has a
   deterministic command, pinned inputs/manifest and inspectable output.
4. **Independent Verification** — the implementer may not be the final
   verifier. A separate reviewer must check the contract and evidence, and the
   architect must run the acceptance gate.

## 3. Mathematical contract (initial)

Let a tranche `i` have signed quantity `q_i`, entry `e_i`, stop `s_i`, side
`d_i in {+1,-1}`.

```text
stop risk_i     = |q_i| * |e_i - s_i|
open risk       = sum_i stop risk_i
equity          = cash + sum_i q_i * mark_i
net pnl         = equity - initial_capital
max notional_i  = capital * leverage(instrument)
```

Hard constraints:

```text
open risk <= 20 USDT
tranche count <= 4
equity floor = 71 - 20 = 51 USDT
BTC max leverage = 20x
ETH max leverage = 15x
per-tranche risk = 5 USDT
no adding to a losing tranche
each tranche owns an independent stop
```

For every fill, the ledger must preserve:

```text
avg_entry:
  add        -> weighted average
  partial close -> unchanged
  flip       -> new fill price
realized PnL = closed_qty * (exit - avg_entry) * sign(old_position)
```

Rounding policy, fee treatment, funding, gap-fill and unknown-order behavior
must be written down and tested before implementation changes.

## 4. Required outputs

### 4.1 Architecture

```text
docs/architecture/DEPENDENCY_RULES.md
docs/architecture/ADR-*.md
platform/core/**/README.md
architecture import tests
```

### 4.2 Formal

```text
docs/specs/RISK_KERNEL.md
docs/specs/LEDGER.md
docs/specs/ORDER_LIFECYCLE.md
platform/specs/RiskKernel.tla
platform/specs/OrderLifecycle.tla
TLC run logs and bounds
traceability matrix
```

### 4.3 Implementation

```text
platform/core/risk       formal invariants + property tests
platform/core/ledger     precision/accounting/reference model
platform/core/strategy   state64 ladder integration only through contracts
platform/core/historical real-data adapter + BTC/ETH shared risk
platform/core/execution  order intent/state machine (paper-safe)
platform/core/execution  reconciliation/idempotency tests
```

### 4.4 Verification and CI

```text
platform/docker/Dockerfile
scripts/ci/*.sh
go test ./...
go test -race ./...
go test -fuzz=... (bounded CI run)
TLC model check
gofmt/go vet
architecture import tests
secret scan
```

## 5. Work packages

Each work package has one writer and one acceptance result. Do not run two
writers on the same package.

### W0 — Architecture and dependency contract

Delivery:

```text
docs/architecture/DEPENDENCY_RULES.md
docs/architecture/ADR-001-boundaries.md
import-graph test (go list)
```

Acceptance:

```text
no forbidden imports
no cycles
one risk kernel / one ledger
research code cannot import live adapters
```

### W1 — Risk mathematics and formal model

Delivery:

```text
docs/specs/RISK_KERNEL.md
platform/specs/RiskKernel.tla
platform/core/risk properties_test.go
TLC output
```

Acceptance:

```text
all hard constraints are proven in TLA+ under stated bounds
Go property tests match the spec
invalid ATR/price/stop/leverage fail closed
no averaging down
```

### W2 — Ledger, decimal policy and reference model

Delivery:

```text
docs/specs/LEDGER.md
platform/core/ledger precision/reference tests
property/fuzz tests
```

Acceptance:

```text
cash/equity conservation
partial close keeps average
flip resets average
duplicate order id rejected
fees included exactly once
no float drift beyond documented tolerance
```

### W3 — State64 ladder integration

Delivery:

```text
State64ladder as the single strategy decision source
historical replay consumes the same decision contract
```

Acceptance:

```text
no duplicate ladder formula in historical
State64 ladder module tests unchanged
historical regression proves same or documented difference
```

### W4 — Real historical data and BTC/ETH shared risk

Delivery:

```text
immutable dataset manifest + checksums
no-lookahead tests
BTC/ETH shared risk portfolio replay
```

Acceptance:

```text
dataset hash reproducible
future bars cannot affect past
risk budget shared across instruments
loss cap enforced
failed strategy remains failed; no parameter widening
```

### W5 — Paper-safe order lifecycle

Delivery:

```text
order state machine and idempotency
reconciliation and unknown-state fail-closed
paper adapter only (no live)
```

Acceptance:

```text
no order without risk approval
no duplicate on retry
unknown order blocks new orders
restart recovers or refuses safely
```

### W6 — Formal verification and CI hardening

Delivery:

```text
TLC model check
race tests
fuzz tests
Docker isolated suite
secret/import scans
```

Acceptance:

```text
all tests and formal runs recorded
Docker has no network at test runtime
no secrets in image/repo/logs
```

## 6. Multi-agent execution protocol

Current cloud setup:

```text
Codex + GLM             authoring
Devstral Small 2        independent review
Cloud Claude + DeepSeek high-quality fallback
Docker on old A10       isolated tests
Architect               acceptance and merge
```

Rules:

1. Every work package has one writer worktree.
2. Reviewer is separate from implementer; reviewer may not edit code.
3. Reviewer receives the explicit contract, not only "review this".
4. Tests run in Docker; no network, no live keys, no live state.
5. A model's "PASS" is evidence to inspect, not authority to merge.
6. On disagreement, architect records the dispute, contract rule and decision.
7. No work package may modify CPU live or `emx-*live*` services.
8. No model may be given live API keys.
9. No merge without architect-reviewed diff, tests and audit notes.

## 7. Gate criteria

A package is accepted only when all are true:

```text
[ ] scope respected (no unrelated files)
[ ] architecture import rules pass
[ ] mathematical spec covers changed behavior
[ ] formal model updated and TLC run recorded (if applicable)
[ ] unit/property/fuzz/integration tests pass
[ ] Docker isolated tests pass
[ ] independent review has a clean verdict
[ ] memory/time bounds recorded where relevant
[ ] no secrets, no live keys, no live state changes
[ ] rollback or disable path documented
[ ] architect review and commit recorded
```

A failed review refuses merge. A failed test refuses merge. A missing formal
run refuses the relevant claim. "It works on my machine" is not evidence.

## 8. Program waves

### Wave 0 — contract-first

Do not add features. Deliver W0 and W1 only:

```text
dependency architecture
risk formal spec
risk property tests
TLA+ model and TLC run
```

### Wave 1 — ledger precision

Deliver W2:

```text
decimal/fixed-point policy
reference model
property/fuzz tests
```

### Wave 2 — strategy integration

Deliver W3:

```text
single State64 ladder decision source
historical integration
```

### Wave 3 — real history and shared risk

Deliver W4:

```text
real data adapter
BTC/ETH portfolio gate
```

### Wave 4 — paper-safe execution

Deliver W5:

```text
order lifecycle
idempotency
reconciliation
```

### Wave 5 — CI/formal hardening

Deliver W6 and full audit.

## 9. Explicit non-goals

Do not do in this program:

```text
live order placement
live service deployment
exchange API keys on research nodes
UI/TS redesign
Rust rewrite
game simulator expansion
LLM trading authority
strategy promotion from backtest to live
changing risk limits to make a strategy pass
```

## 10. Prompt for the cloud implementation agent

Use this after the architect assigns a work package:

```text
You are implementing one work package of the Emergenzix/Kairos Deep Engineering
Program. Read docs/plans/DEEP_ENGINEERING_PROGRAM.md and the assigned work
package. Work only in your assigned worktree and package. Do not touch CPU
live, live keys, paper/live state, or any emx-*live* service.

Before coding: restate the contract, list invariants, and list tests you will
write. Implement the smallest change. Run gofmt, go test, go test -race,
go test -fuzz if applicable, and go vet. Do not commit. Report changed files,
commands, outputs and limitations.

The independent reviewer (Devstral) will review only the assigned diff and
contract. The architect will run Docker acceptance and decide merge.
```

## 11. Definition of done

The program is not done when code compiles. It is done when a future engineer
can verify, from the repository alone:

```text
what the system guarantees
which inputs/states are invalid
which formal invariants are proved and under which bounds
which tests/fuzzers guard each invariant
how state is persisted and recovered
how an unknown exchange result fails closed
how the program can be rolled back
```

## 12. First command

Start with Wave 0 only:

```text
W0 architecture/dependency contract docs + import test
W1 risk formal spec + TLA+ model + TLC run + Go property tests
```

Do not implement all work packages in one agent run.
