# ADR-013: Target language ownership and runtime migration boundary

- **Status:** Accepted as target architecture (owner decision, 2026-12-18)
- **Scope:** Emergenzix product/runtime architecture; not an implementation claim
- **Supersedes:** No earlier language-ownership decision

## Context

The owner has set the target language boundaries:

- **Go:** the main backbone for runtime services.
- **TypeScript:** interaction and visualization.
- **Python:** research, machine learning, and experiments.
- **Rust:** only after a measured performance or security need is demonstrated.

AI reduces implementation effort, but it does not remove the costs of
multi-language interfaces, state consistency, deployment, observability,
incident response, security review, and reconciliation. The repository currently
implements a Python/FastAPI product API and a Next.js/React client; Go and Rust
are not active runtimes. This ADR must not be cited as evidence that they are
implemented.

The existing legacy live system remains the authority for the current WDC/STXX
positions and protective stops. The product architecture and the legacy live
system must not become two independent risk authorities during migration.

## Decision

### Language ownership

1. **Go is the target backbone language for authoritative runtime services.**
   It owns real-time Binance market-data ingestion, scheduling/workers,
   task state, risk state, and eventually the order gateway and reconciliation.
   Go services must use explicit, versioned contracts and append-only audit
   records. The target is one authoritative writer for position, risk, and
   order state.

2. **TypeScript owns interaction and visualization.**
   It presents research results, manages reviewed strategy configuration, and
   observes system status. It must not be the sole enforcement point for
   authorization, risk limits, stop placement, or order permission, and it must
   never receive exchange private credentials.

3. **Python owns research, machine learning, and experiments.**
   It runs statistical-arbitrage research, backtests, model training, hypothesis
   validation, and report generation. Research outputs are versioned artifacts
   and evidence. Python research code must not hold live exchange private
   credentials or submit live orders directly.

4. **Rust is not introduced at this time.**
   It may be introduced only after a benchmark demonstrates a concrete
   performance bottleneck, or after a documented memory-safety/security need,
   and only with a separate ADR and acceptance criteria. It must not become a
   default requirement merely because a future path might be fast.

### Migration and authority rules

- No big-bang rewrite. The existing Python/FastAPI and TypeScript systems remain
  in service until a Go slice passes the applicable parity, safety, and
  operational checks.
- Go starts with read-only market data, health, scheduling/shadow state, and
  read-only risk-state replication. It does not receive live order authority by
  this ADR.
- During migration there must be exactly one authoritative risk/order writer.
  The legacy live system remains authoritative for current live positions and
  stops; Go runs shadow/reconciliation only. A cutover requires a separate
  reviewed decision, reconciliation evidence, and rollback procedure.
- Research, UI state, a backtest, a strategy score, or AI output never grants
  order permission. Every order still requires the trusted runtime's
  deterministic risk checks, idempotency, reconciliation, and audit logging.
- Unknown execution mode, stale data, inconsistent balances, or uncertain order
  state must fail closed.
- Cross-language contracts must be versioned and tested. Schemas, event
  identities, idempotency keys, and producer/consumer version compatibility are
  part of the interface, not an afterthought.
- Rust replacement of any hot path requires a before/after benchmark, a
  memory/thread-safety assessment, and an explicit fallback/rollback plan.

### First implementation sequence (planned, not implemented)

1. Record the language ownership decision and architecture references.
2. Build a Go read-only market-data/health slice with parity checks against the
   current data path.
3. Run Go as a shadow of the Python runtime for task and risk-state observation.
4. Define and test the single-authority cutover boundary for risk state and
   execution; keep live positions under the legacy authority until then.
5. Introduce separate repositories or modules and CI only where ownership is
   clear; avoid a second scheduler or a second risk store.
6. Re-evaluate Rust only after profiling identifies a specific bottleneck.

## Consequences

### Positive

- Real-time concurrency and long-running services have a clear Go home.
- Research remains in the ecosystem with the strongest statistical and ML tools.
- The UI remains a fast iteration surface without becoming a risk authority.
- Rust is kept as an evidence-driven optimization rather than an upfront cost.

### Costs and risks

- More languages increase build, deployment, contract, observability, and
  incident-response complexity.
- A Go migration can create duplicate risk state or duplicate scheduling if the
  cutover is not controlled.
- The existing Python implementation must be treated as a migration source, not
  silently copied or replaced.
- This ADR does not enable LIVE trading, does not migrate current positions, and
  does not authorize any order placement change.

## Verification / acceptance for this ADR

This ADR is documentation-only. Acceptance means the repository records the
decision accurately and the architecture document links it. It must not claim
that Go or Rust services exist.

## Follow-up

- [ ] Link this decision in `docs/ARCHITECTURE.md`.
- [ ] Produce a migration inventory of Python runtime paths that would move to
      Go.
- [ ] Define the read-only Go market-data slice and its acceptance tests.
- [ ] Define the one-writer risk-state cutover, reconciliation, and rollback
      protocol.
- [ ] Add a benchmark protocol for any future Rust proposal.
