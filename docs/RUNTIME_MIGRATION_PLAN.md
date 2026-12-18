# Runtime Migration Implementation Plan

- **Status:** Proposed execution plan; no runtime migration started
- **Date:** 2026-12-18
- **Inputs:** [RUNTIME_BOUNDARY_INVENTORY.md](RUNTIME_BOUNDARY_INVENTORY.md),
  [ADR-013](adr/ADR-013-language-ownership.md),
  [ADR-014](adr/ADR-014-engineering-system-principles.md)
- **Target:** Go runtime backbone, TypeScript interaction, Python research,
  Rust only after measured need

This plan is intentionally sequenced to preserve the current live positions and
hard stops while moving authority out of ad hoc Python scripts. It is a plan,
not a claim that the target system exists.

## 1. Objective and non-goals

### Objective

Create one bounded runtime system with:

- one authoritative writer for position, risk, order, and ledger state;
- versioned, language-neutral contracts;
- deterministic, replayable execution state machines;
- idempotency, reconciliation, fail-closed behavior, and audit;
- Python research separated from live execution;
- TypeScript as an observation/interaction layer only;
- a Go read-only market-data service as the first real Go slice.

### Non-goals for the first migration

- Do not rewrite research code in Go.
- Do not move model training into the runtime.
- Do not introduce Rust before profiling.
- Do not change WDC/STXX hard stops or current positions during the inventory or
  read-only slices.
- Do not run Go and Python as simultaneous live order authorities.
- Do not enable new live entry/add behavior as part of the migration.
- Do not replace the product API or UI in one step.

## 2. Current baseline

The inventory found:

- product API `main.py` is PAPER-only;
- live order-capable modules exist outside the API;
- live writers include `ai_entry`, `ai_action_bridge`, `ai_monitor_executor`,
  `ai_profit_take`, `manager_levels`, WDC/STXX partial-stop scripts, and legacy
  `tmp` scripts;
- `ai_monitor_executor` and `ai_action_bridge` both write the same
  `trailing-state.json`;
- there is no central event log, single risk store, or cross-writer
  reconciliation;
- live state files have no versioned schema;
- unit tests exist for mocked modules, but multi-writer and crash/replay
  coverage is missing;
- current WDC/STXX partial-stop executors are running and must not be disturbed.

## 3. Target architecture

```text
                 Python research / ML / experiments
                 ---------------------------------
                 backtests, state studies, models, reports
                              |
                              v
                 versioned research artifacts
                              |
                              v
TypeScript UI  <----------  Go runtime APIs  <----------  Binance public data
     |                          |
     |                          +--> market data service (read-only)
     |                          +--> scheduler / lease owner
     |                          +--> single risk + order state machine
     |                          +--> execution adapter
     |                          +--> ledger + audit event log
     |                          +--> reconciliation + health
     |
     +--> dashboards, strategy review, observation; no risk authority
```

### Authority rules

```text
Exchange position / order state = external truth
Go runtime state               = single local authority after cutover
Python research                = read-only producer of versioned artifacts
TypeScript                     = read-only projection and user interaction
Legacy Python live system      = current authority until explicit cutover
```

## 4. Workstreams

| Workstream | Owner language | Output |
|---|---|---|
| W1 Runtime market data | Go | Read-only Binance USD-M market data service |
| W2 Runtime contracts | Go + schemas | Versioned event/API/state schemas |
| W3 Scheduler and risk read model | Go | Task leases, risk snapshot, reconciliation |
| W4 Order/risk authority | Go | Single-writer order state machine and adapter |
| W5 Research platform | Python | Versioned artifacts, models, backtests, reports |
| W6 Product UI/observability | TypeScript | Research display, strategy review, runtime status |
| W7 Safety and migration | Ops + all | Baselines, rollback, cutover gates, retirement |

## 5. Phase plan

### Phase 0: Safety baseline and freeze

**Goal:** establish a controlled starting point without disturbing live positions.

**Duration:** 1–2 working days.

**Actions:**

1. Record code revision, PID list, running commands, state-file paths, and
   current exchange positions/stops.
2. Confirm WDC hard stop 295.5 and STXX hard stop 485.0 remain exchange-side and
   unchanged.
3. Freeze new ad hoc live execution scripts; all new work must go through this
   migration plan.
4. Back up runtime state/audit files; do not commit secrets.
5. Record which scripts are currently active, which are dormant, and which are
   legacy one-offs.
6. Freeze the list of live-capable modules as the migration scope.

**Acceptance:**

- [ ] Current processes and live-capable modules are recorded.
- [ ] Current positions and protective stops are verified read-only.
- [ ] No position/stop/order change occurred.
- [ ] Backup and rollback locations are recorded without credentials.
- [ ] A migration owner is named for each workstream.

**Rollback:** no runtime change; rollback not applicable.

### Phase 1: Contracts and repository boundaries

**Goal:** define interfaces before adding Go code.

**Duration:** 3–5 working days.

**Actions:**

1. Write ADR-015 for runtime contracts, event model, and order state machine.
2. Create versioned JSON Schemas (or OpenAPI 3.1 plus JSON Schema) for:
   - `marketdata.v1`;
   - `position-snapshot.v1`;
   - `risk-state.v1`;
   - `order-intent.v1`;
   - `order-event.v1`;
   - `execution-receipt.v1`;
   - research artifact metadata.
3. Define the order state machine:

```text
INTENT -> VALIDATED -> SUBMITTED -> ACK/REJECTED/UNKNOWN
       -> PARTIAL/FILLED/CANCELED
       -> RECONCILED
```

4. Define fail-closed rules for stale data, unknown mode, unknown order state,
   inconsistent balance, and failed stop verification.
5. Create `contracts/` as the single schema location.
6. Create `runtime/` for Go services; keep `backend/` Python research intact.
7. Prohibit research modules from importing live order modules; add a check.
8. Decide the audit event identity and idempotency-key policy.

**Acceptance:**

- [ ] Schemas are reviewable and have explicit version fields.
- [ ] State machine has tests for every terminal and unknown path.
- [ ] Python and future Go both have contract tests against the same schema.
- [ ] No production order path is moved in this phase.
- [ ] ADR-015 is accepted before implementation proceeds.

**Rollback:** schemas are additive; no runtime change.

### Phase 2: First Go slice — read-only market data

**Goal:** prove Go can own a real runtime boundary without private credentials.

**Service name:** `emx-marketdata`.

**Duration:** 1–2 weeks.

**Scope:**

- Binance USD-M public `GET /fapi/v1/klines`;
- symbols: `BTCUSDT`, `ETHUSDT`, `WDCUSDT`, `STXXUSDT`;
- intervals: `15m`, `1h`, `4h`, `1d`;
- only closed bars where `close_time < now`;
- no private key, no account, no position, no order endpoint.

**Micro-tasks:**

1. **P2.1** Create Go module and CI job; no third-party dependency required for
   the first HTTP/JSON slice.
2. **P2.2** Implement public Binance client with explicit retry/timeout policy.
3. **P2.3** Implement kline parser with field validation, UTC timestamps, and
   formation-bar exclusion.
4. **P2.4** Implement canonical snapshot with schema version, source identity,
   completeness, gap list, freshness, and content hash.
5. **P2.5** Implement append-only raw snapshot persistence and restart-safe
   deduplication.
6. **P2.6** Implement `/healthz`, `/readyz`, and `/v1/snapshot` read endpoints.
7. **P2.7** Implement readiness failure for stale, duplicate, out-of-order, and
   malformed data.
8. **P2.8** Add fixture HTTP tests and clock-injection tests.
9. **P2.9** Add Python parity harness comparing Go snapshots with the existing
   Python Binance fetch path.
10. **P2.10** Run a 30-day read-only shadow; no Python or live execution process
    is modified.

**Acceptance:**

- [ ] 100% bar parity with the Python reference for the defined universe/window.
- [ ] No forming bar appears in a canonical snapshot.
- [ ] Duplicate/gap/stale/malformed/out-of-order tests fail closed.
- [ ] Restart does not duplicate a completed snapshot.
- [ ] Go binary contains no private credentials or order endpoints.
- [ ] The existing WDC/STXX executors remain in control of live positions.
- [ ] Read-only service can be rolled back by stopping the Go process; no live
  impact.

**Rollback:** stop Go service; Python remains unchanged.

### Phase 3: Go scheduler, event log, and risk read model

**Goal:** make tasks and risk observation single-owner before any order
authority migration.

**Duration:** 1–2 weeks.

**Actions:**

1. Implement Go task scheduler with leases, idempotent task IDs, heartbeat, and
   crash recovery.
2. Implement one append-only runtime event log.
3. Implement risk/position snapshot projection from exchange reads and the event
   log.
4. Implement read-only reconciliation against existing Python/legacy state.
5. Define `risk-state.v1` and `position-snapshot.v1` write endpoints.
6. Add input validation and reject any unknown schema version.
7. Add conflict detection when more than one producer attempts to write the
   same risk state.
8. Run Go and Python in shadow and compare:
   - position quantity;
   - entry price;
   - open protective stops;
   - pending add orders;
   - risk counters;
   - stop distance;
   - audit sequence.

**Acceptance:**

- [ ] One scheduler lease can own a task at a time.
- [ ] Event log can replay to the same position/risk snapshot.
- [ ] Shadow differences are either zero or explicitly explained.
- [ ] No Go order method exists in this phase.
- [ ] Python live writers remain the only order authorities.

**Rollback:** disable Go scheduler/shadow; no order authority moved.

### Phase 4: Single-writer risk/order authority

**Goal:** remove duplicate writers and move execution to one Go authority.

**Duration:** 2–4 weeks, symbol-by-symbol.

**Precondition:** Phase 3 parity and reconciliation evidence is accepted.

**Order of migration (lowest risk first):**

1. Read-only exchange positions/stops;
2. protective stop management;
3. reduce-only partial-stop ladders (one symbol first);
4. partial profit-taking;
5. manager price-level close;
6. AI action bridge reductions/stop moves;
7. new entries and add/pyramid actions last.

**Mandatory design:**

- one risk/order state machine;
- one authoritative writer per symbol;
- deterministic `newClientOrderId` / `clientAlgoId` on all order paths;
- an order-intent record written before submission;
- unknown response handling: do not retry blindly; reconcile exchange first;
- stable audit event IDs;
- one risk store; no more `trailing-state.json` split writes;
- old Python modules must be disabled or reduced to read-only before Go is
  enabled for that symbol;
- existing hard stops are verified before any cutover;
- no averaging down; stops only tighten; pyramid only on profit; risk limits
  remain server-side;
- model/AI remains advisory, never the order authority.

**Per-symbol cutover procedure:**

1. Freeze that symbol's Python writers.
2. Verify exchange position and protective stop.
3. Start Go in read/shadow mode for that symbol.
4. Reconcile three consecutive snapshots with zero unexplained difference.
5. Enable Go for the specific action class and symbol.
6. Disable the corresponding Python action path.
7. Monitor at least one full decision cycle.
8. If any invariant fails: disable Go new orders; leave exchange-side hard stops
   intact; restore the prior reviewed authority only through the documented
   rollback procedure.

**Acceptance:**

- [ ] Exactly one writer can mutate a symbol.
- [ ] No duplicate orders under timeout/retry tests.
- [ ] Stop placement precedes/repairs position coverage according to policy.
- [ ] Unknown order state fails closed and reconciles.
- [ ] Replay from event log reproduces positions and order decisions.
- [ ] Legacy Python live scripts are not merely "not running"—their authority
  is retired or read-only.
- [ ] Current WDC/STXX hard stops remain unchanged.

**Rollback:** stop Go authority for the symbol; restore reviewed legacy
authority; no dual-write; exchange hard stops remain.

### Phase 5: Python research factory and artifact contracts

**Goal:** preserve research speed while removing live authority from Python.

**Duration:** 1–2 weeks, parallel with later phases.

**Actions:**

1. Define artifact metadata: strategy version, dataset ID, time window, code
   commit, seed, metrics, limitations, review state.
2. Separate research from runtime packages/directories.
3. Add a check that research code cannot import live order modules or read live
   secrets.
4. Model/training jobs are read-only consumers of data and producers of
   versioned artifacts.
5. Research output reaches runtime only through a review/promotion gate.
6. Backtests/state studies remain Python; no Go rewrite.
7. Remove or quarantine ad hoc `tmp` order scripts after preserving evidence.

**Acceptance:**

- [ ] Research jobs run without exchange private credentials.
- [ ] Every promoted artifact has provenance and version.
- [ ] Python research cannot place live orders.
- [ ] Existing research conclusions remain reproducible.

### Phase 6: TypeScript interaction and observability

**Goal:** make the runtime inspectable without making UI a risk authority.

**Duration:** 1–2 weeks, parallel.

**Actions:**

1. Go runtime exposes versioned read APIs and event/SSE streams.
2. TypeScript shows:
   - position/risk snapshot;
   - open orders/protective stops;
   - order state and reconciliation;
   - stale/fail-closed status;
   - research artifacts and strategy review.
3. UI actions submit intent to Go APIs; Go enforces authorization and risk.
4. Remove any risk logic from UI; UI displays reasons returned by runtime.
5. Show `PAPER`, `SHADOW`, `TESTNET`, `LIVE` separately with no implicit mode
   fallback.

**Acceptance:**

- [ ] UI cannot bypass Go risk checks.
- [ ] No exchange private credentials in client bundles.
- [ ] Displayed state matches runtime snapshots exactly.
- [ ] Stale/unknown state is visibly blocked.

### Phase 7: Optional Rust and broader markets

**Rust:** only after profiling identifies a concrete hot path; separate ADR and
benchmark required.

**Broader markets:** add futures/UK/US datasets as research assets first; only
then decide whether a runtime market-data adapter is needed. Do not expand
market coverage ahead of runtime correctness.

## 6. Detailed micro-task backlog

| ID | Task | Deliverable | Acceptance |
|---|---|---|---|
| P0-1 | Baseline register | Version/PID/process/state map | Reviewed, no secrets |
| P0-2 | Live writer freeze | List of order-capable files and owners | No new live scripts |
| P0-3 | Live state backup | Encrypted/controlled state backup | Restore tested |
| P0-4 | Rollback runbook | Stop/restore authority procedure | Dry-run reviewed |
| P1-1 | ADR-015 contracts | Contract/state-machine decision | Accepted before Go code |
| P1-2 | Market data schema | `marketdata.v1` schema | Validation tests |
| P1-3 | Order state schemas | Intent/event/receipt schemas | Unknown-state tests |
| P1-4 | Research boundary check | Import/credential gate | CI rejects violation |
| P2-1 | Go module | Buildable service skeleton | `go test ./...` |
| P2-2 | Binance public client | Fetch/parse/retry | Fixture tests |
| P2-3 | Bar completion | Closed-only filter | Clock-boundary tests |
| P2-4 | Snapshot model | Versioned canonical bar | Schema test |
| P2-5 | Append-only store | Restart-safe persistence | Dedup test |
| P2-6 | Read API/health | Read endpoints | DTO tests |
| P2-7 | Readiness failures | Stale/gap/malformed blocks | Fault tests |
| P2-8 | Python parity | Go vs Python bar comparison | 100% parity |
| P2-9 | Shadow deployment | 30-day read-only run | No live authority change |
| P3-1 | Task scheduler | Lease/heartbeat/recovery | Concurrent claim test |
| P3-2 | Event log | Append/replay API | Replay test |
| P3-3 | Risk projection | Risk/position snapshot | Exchange parity |
| P3-4 | Reconciliation | Cross-system diff report | Zero unexplained diff |
| P4-1 | Order state machine | Single writer states | Full transition tests |
| P4-2 | Idempotency | Deterministic order IDs | Retry/duplicate tests |
| P4-3 | Stop management | Go stop executor | Continuous protection test |
| P4-4 | Partial-stop ladder | Per-symbol migration | One symbol at a time |
| P4-5 | Reduce/profit-take | Reduce-only actions | Reconcile tests |
| P4-6 | Entry/add | Last migration step | Owner approval required |
| P4-7 | Retire old writers | Read-only/disabled legacy paths | No dual authority |
| P5-1 | Research artifact contract | Provenance metadata | Pipeline test |
| P5-2 | No-live-key check | Python boundary check | CI test |
| P5-3 | Legacy script quarantine | Archived `tmp` order scripts | No runtime imports |
| P6-1 | Runtime read API | Go API for UI | Snapshot parity |
| P6-2 | Risk/order dashboard | TS view | No risk authority |
| P6-3 | Mode/health visibility | PAPER/SHADOW/LIVE statuses | No implicit fallback |
| P7-1 | Rust benchmark gate | Profile + ADR | Only if justified |

## 7. Verification matrix

| Property | P2 | P3 | P4 | Required evidence |
|---|---|---|---|---|
| Completed bars only | Yes | Yes | Yes | Clock tests |
| Schema versioning | Yes | Yes | Yes | Contract tests |
| Idempotency | Read-only | Task leases | All orders | Duplicate/retry tests |
| Reconciliation | Read-only parity | Shadow diff | Per action | Exchange vs runtime diff |
| Replay | Snapshots | Event log | Order log | Deterministic replay |
| Fail closed | Readiness | Risk snapshot | Execution | Fault injection |
| One writer | No orders | Risk read model | Yes | Concurrent writer test |
| No AI authority | N/A | N/A | Yes | Permission test |
| No secret leakage | Public only | Public only | Signed server-side | Secret scan |

## 8. Cutover gates

### Gate G0 — Safe baseline

- inventory accepted;
- live positions/stops verified;
- rollback runbook accepted;
- no live changes.

### Gate G1 — Go read-only market data

- 100% parity;
- closed-bar/freshness/failure tests pass;
- no private keys/order methods.

### Gate G2 — Risk state shadow

- event replay works;
- zero unexplained risk/position differences;
- one scheduler lease.

### Gate G3 — Order state machine

- unknown/retry/duplicate/partial fill cases tested;
- reconciliation and fail-closed proven;
- one writer enforced.

### Gate G4 — First live cutover (read/reduce-only, one symbol)

- legacy writer disabled;
- exchange hard stops verified;
- Go authority enabled only for the named action;
- rollback tested;
- no dual writer.

### Gate G5 — Entry/add migration

- only after owner approval;
- model research remains advisory;
- server-side risk limits, no averaging down, stops only tighten, pyramid only
  on profit;
- full audit/reconciliation.

## 9. Migration ordering rules

1. **Read-only before write.**
2. **Stop management before entry/add.**
3. **One symbol and one action class at a time.**
4. **No dual writer, not even temporarily.**
5. **Exchange hard stops remain intact during all transitions.**
6. **Legacy authority is not declared retired until its successor passes
   replay/reconciliation and rollback tests.**
7. **Do not migrate research code to Go.**
8. **Do not add Rust until a measured bottleneck exists.**

## 10. Immediate next actions

1. Write ADR-015 for contracts/state machine.
2. Create `contracts/` schemas and `runtime/marketdata` module.
3. Implement the read-only Go market-data slice and Python parity harness.
4. Run the read-only slice in shadow for 30 days.
5. While shadow runs, build the risk read model and resolve the
   `trailing-state.json` multi-writer conflict.
6. Only then begin the first reduce-only symbol cutover.

No action in this plan authorizes changing WDC/STXX positions, hard stops, or
the running partial-stop processes.
