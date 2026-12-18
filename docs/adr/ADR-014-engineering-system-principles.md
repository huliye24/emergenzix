# ADR-014: Engineering-system invariants for an AI-era trading platform

- **Status:** Accepted as engineering doctrine (owner decision, 2026-12-18)
- **Scope:** Emergenzix runtime and research boundaries; documentation-only
- **Relates to:** ADR-003 (domain boundaries), ADR-012 (strategy gates),
  ADR-013 (language ownership)

## Context

Emergenzix must not become a collection of ad-hoc Python scripts that mutate
live positions, risk state, or strategy evidence. Research scripts are valid
experiments; they are not a runtime architecture.

Historically, programming-language choice was often optimized for human
writeability under bounded attention. AI reduces the cost of producing code, but
it does not reduce the cost of wrong state, ambiguous contracts, unsafe
migrations, unverifiable behavior, or operational incidents. In an AI-heavy
codebase the scarce resource shifts from typing code toward specifying,
constraining, verifying, and evolving the system.

This ADR states the engineering invariants that implementation and review must
respect. It does not claim that all invariants are implemented today.

## Decision

### 1. Separate the runtime from the research factory

```text
Python research / experiments
        |
        v
versioned research artifacts, models, reports, candidate configurations
        |
        v
review and promotion gates
        |
        v
Go runtime backbone: market data -> task/risk state -> execution -> ledger
        |
        v
TypeScript projections, interaction, and observability
```

- Python may contain research scripts, notebooks, training jobs, and offline
  analysis. They must not be the authoritative live order path.
- Runtime behavior must live in explicit services or modules with contracts,
  tests, observability, and ownership.
- No research script may write directly to production positions, risk limits,
  or exchange order state.
- No UI component may be the sole enforcement of risk or authorization.

### 2. One authority per state

Each mutable state has exactly one authoritative writer:

- market-data snapshots;
- task/lease state;
- position and risk state;
- order state;
- ledger and accounting state;
- strategy promotion state.

Read models may be replicated. Authoritative writes may not be duplicated across
Go, Python, TypeScript, the legacy live system, or a migration shadow.

### 3. Versioned, language-neutral contracts at every boundary

- Every cross-language boundary has an explicit versioned schema (for example,
  JSON Schema, Protobuf, or an equivalent documented contract).
- Events have stable identities, timestamps, producer version, correlation IDs,
  and idempotency keys.
- Consumers must reject unknown or incompatible versions rather than guessing.
- Go, Python, TypeScript, and any future Rust module communicate through
  contracts and stable artifacts, not through implicit shared memory, private
  database tables, or undocumented file layouts.

### 4. Verifiability over implementation convenience

Runtime logic must be inspectable and reproducible:

- deterministic risk and order state machines;
- append-only audit/event records;
- replay from recorded inputs;
- duplicate, timeout, partial-fill, unknown-order-state, stale-data, and
  reconciliation tests;
- property-based or exhaustive tests for bounded risk rules where feasible;
- fault injection and recovery tests;
- explicit clock, random-seed, and environment injection;
- fail-closed behavior for unknown modes, stale data, inconsistent balances, and
  uncertain execution outcomes.

A passing happy-path test is not sufficient for a trading-critical component.

### 5. Replaceability is a tested property

External systems and major internal components sit behind ports/adapters:

- exchange market data and execution adapters;
- storage and event-log adapters;
- strategy evaluation engines;
- notification channels;
- research-artifact readers;
- UI projections.

Adapters must pass a shared conformance suite. Replacing an adapter must not
require editing risk logic, UI logic, or research code. Language choice is an
implementation detail behind the contract.

### 6. Evolvability over cleverness

- Prefer small, replaceable components over a monolith whose behavior cannot be
  isolated.
- Prefer explicit state machines over scattered conditionals.
- Prefer event schemas and migrations over silent field changes.
- Prefer a strangler migration over a big-bang rewrite.
- Every architecture or stack change requires an ADR.
- A migration requires parity tests, reconciliation evidence, and a rollback
  path before cutover.
- Rust or another specialization is introduced only after measured evidence of a
  performance or safety bottleneck; it does not become a default.

### 7. AI generates candidates; verification promotes them

AI may write code, tests, migrations, analysis, and proposals. It does not grant
authority to:

- increase risk limits;
- bypass validation;
- submit live orders;
- promote a strategy;
- modify hard stops;
- change production state outside the reviewed runtime path.

All AI-generated changes remain subject to review, tests, provenance, and
fail-closed checks. Documentation, backtests, model scores, and research labels
remain evidence, not execution permission.

## Anti-patterns explicitly rejected

- A new standalone Python script that directly changes positions or risk state.
- Multiple schedulers or multiple risk stores with no single writer.
- Research notebooks or UI state acting as the source of truth for production.
- Copying research data into the runtime database without provenance.
- Adding a second language or service before its contract and owner exist.
- Storing secrets in the UI, research code, logs, or repository files.
- Claiming an architecture property is implemented because an ADR says it
  should be.
- Using AI as a justification for skipping reconciliation, audit, or tests.

## Consequences

- Research velocity remains high, but promotion into runtime requires contracts
  and evidence.
- Go migration proceeds incrementally through read-only and shadow slices, not a
  big-bang rewrite.
- The legacy live system remains the risk authority until a reviewed cutover.
- Duplicate risk/order writers are treated as incidents, not parallel paths.
- The codebase becomes somewhat more structured and less script-like by design.
- Some quick experiments will remain scripts; that is acceptable because they
  are not presented as the product runtime.

## Acceptance for this ADR

This is a documentation-only decision. Acceptance means the repository records
the doctrine accurately and architecture references link it. It does not claim
that the runtime has already achieved these properties.
