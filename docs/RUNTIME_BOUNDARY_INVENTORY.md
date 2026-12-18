# Runtime Boundary Inventory

- **Status:** Completed inventory; migration not started
- **Date:** 2026-12-18
- **Scope:** first-party Python in `scripts/`, `backend/emergenzix_api/`,
  `backend/emx_kernel/`, `backend/tests/`, `ops/`, and `tmp/`
- **Excluded:** `vendor/`, `archive/`, `backend/build/`, `.venv/`, generated caches
- **Decision context:** [ADR-013](adr/ADR-013-language-ownership.md),
  [ADR-014](adr/ADR-014-engineering-system-principles.md)

This document is an inventory and migration boundary. It does not authorize a
live order change, a strategy promotion, or a cutover of risk authority.

## 0. Executive findings

1. The product API in `backend/emergenzix_api/main.py` is PAPER-only and exposes
   no live-order route. **However, the repository also contains live-order
   Python modules and shell entrypoints outside that API.**
2. There are multiple independent live order writers:

   ```text
   ai_entry.py
   ai_action_bridge.py
   ai_monitor_executor.py
   ai_profit_take.py
   manager_levels.py
   scripts/emx_wdc_partial_stop.py
   scripts/emx_stxx_partial_stop.py
   tmp/* legacy one-off order scripts
   ```

3. There is **no single runtime authority** for live positions, protective
   stops, risk counters, or order intent. The exchange is currently the source
   of position truth, while each Python component maintains its own local
   JSON state and guard counters.
4. `ai_monitor_executor.py` and `ai_action_bridge.py` both read and write the
   same `data/ai-monitor/latest/trailing-state.json`. This is a direct
   multi-writer file, not a shared read model.
5. Research code is mixed into the same backend package as live code. The
   language boundary exists in ADR-013, but the file/module boundary is not yet
   enforced.
6. The first Go slice should be **read-only public Binance USD-M market data**,
   with no private key and no order methods. Risk/order authority must remain
   with the current system until a separately reviewed cutover.

## 1. Inventory method

A repeatable scan is in `scripts/emx_runtime_inventory.py`; results are in
`outputs/emx-runtime-inventory/inventory.csv` and `summary.json`.

| First-party area | Python files |
|---|---:|
| `scripts/` | 88 |
| `backend/emergenzix_api/` | 271 |
| `backend/emx_kernel/` | 24 |
| `backend/tests/` | 289 |
| `ops/` | 118 |
| `tmp/` | 276 |
| **Total** | **1,066** |

The automatic flags are a starting point, not a risk approval. For example,
`binance_algo_orders.py` is an adapter and `emx_runtime_inventory.py` matches
order-pattern text but cannot place orders. Every live-order entry below was
checked manually.

## 2. Which Python is research-only?

Research/offline code should stay Python. It includes:

- **Market-state and vessel research:** `scripts/emx_state64_v3_daily.py`,
  `emx_longtrend_*.py`, `emx_vessel_registry*.py`, `emx_us_*`,
  `emx_uk_*`, `emx_futures_bazi.py`, `emx_crypto_bazi_profile.py`,
  `emx_jiazi_stability_profiles.py`.
- **Backtests, simulation, model training, experiments:** `scripts/v3_backtest_30d*.py`,
  `backend/emx_kernel/` (24 research modules), and the research modules under
  `backend/emergenzix_api/` such as `backtesting.py`, `state64*.py`,
  `eami_*.py`, `brla_*.py`, `qlib_*.py`, `evolution*.py`, `walk_forward*.py`.
- **Research/ops loops:** most files under `ops/` (e.g. `run_brla_*`,
  `run_market_trace_*`, `run_tsmom_*`, `train_*`, `backtest_*`). The exceptions
  are the live entrypoints listed in section 3.
- **Tests:** `backend/tests/` (289 files).
- **Temporary exploratory code:** `tmp/` (276 files). It is not runtime source;
  live-looking files there are migration/quarantine material, not a supported
  product path.

Research code may write reports, datasets, and artifacts. It must not write
live position/risk/order state or hold live exchange credentials.

## 3. Which paths touch position, risk, order, or ledger?

### 3.1 Live order-capable modules

| Path | Capability | Credentials / side effect |
|---|---|---|
| `backend/emergenzix_api/ai_entry.py` | Opens market position and places protective STOP_MARKET; flattens if stop fails | `BinanceAlgoClient`; writes `entry-state.json`, monthly entry audit |
| `backend/emergenzix_api/ai_action_bridge.py` | Moves/tightens stop, cancels add orders, reduces/closes position | `BinanceAlgoClient`; reads/writes `trailing-state.json` |
| `backend/emergenzix_api/ai_monitor_executor.py` | Replaces that one protective stop (tighten or resize) | `BinanceAlgoClient`; reads/writes `trailing-state.json` |
| `backend/emergenzix_api/ai_profit_take.py` | Partial profit-take reduce-only market order | `BinanceAlgoClient`; writes `profit-take-state.json` |
| `backend/emergenzix_api/manager_levels.py` | Price-level close, cancel adds, stop-coverage top-up | `BinanceAlgoClient`; writes `manager-levels-state.json` |
| `scripts/emx_wdc_partial_stop.py` | WDC 4h partial-stop reduction ladder; verifies hard stop 295.5 and reduce-only | `BinanceAlgoClient`; writes `emx-wdc-partial-stop-state.json`; **currently running** |
| `scripts/emx_stxx_partial_stop.py` | STXX 4h partial-stop reduction ladder; verifies hard stop 485.0 and reduce-only | `BinanceAlgoClient`; writes `emx-stxx-partial-stop-state.json`; **currently running** |

The exchange adapter is
`backend/emergenzix_api/binance_algo_orders.py`; it holds HMAC signing and
`POST /fapi/v1/order` and `POST /fapi/v1/algoOrder` capabilities. It must not
become a general-purpose order API for research code.

### 3.2 Read-only observability/watch paths

These read private account/position data or produce advisory state, but do not
place orders:

- `scripts/emx_live_model_watch.py` (current process)
- `scripts/run_v3_executor.py` (shadow execution plan only; docstring explicitly
  says `NEVER orders`)
- `scripts/emx_v3_model_bridge.py` (reconciliation/model context; no order call
  in the scanned file)
- `backend/emergenzix_api/binance_account.py` (signed GET only)
- `backend/emergenzix_api/ai_position_monitor.py` and
  `ai_watch_officer.py` (monitor/advisory generation)

### 3.3 Paper ledger

The product API exposes paper orders through
`backend/emergenzix_api/main.py` and the `paper_*` modules/database. Its
`/api/v1/paper/orders` route has idempotency and PAPER risk checks. It is a
separate ledger from exchange live positions and must not be mixed with them.

### 3.4 Legacy/one-off order scripts

`tmp/` contains ad hoc order scripts such as:

- `tmp/execute_wdc_stxx_now.py`
- `tmp/execute_wdc_stxx_entry.py`
- `tmp/close_countertrend_amd.py`
- `tmp/wdc_stxx_stop_watcher.py`
- `tmp/binance_btc_stop.py`, `tmp/binance_btc_turtle_adds.py`,
  `tmp/binance_amd_turtle_adds.py`, `tmp/binance_short_btc.py`

These are evidence of the pre-system state, not approved runtime entrypoints.
They should be quarantined or moved to an archived migration directory after
their historical records are preserved.

## 4. Which state has multiple writers?

### 4.1 Exchange live position and stop state

**Multiple writers:** the seven live modules in section 3.1 each independently
read the exchange, decide an action, and post orders. No component owns a
single serialized risk/order state machine. Two components can race on the same
symbol or stop.

Examples:

- an entry, a profit-take, a manager level close, and the WDC/STXX ladders all
  target the same exchange position;
- `ai_monitor_executor` and `ai_action_bridge` can both replace/reduce the same
  protective stop;
- `ai_entry` opens a position without a deterministic `newClientOrderId`, while
  the partial-stop scripts use deterministic client IDs;
- the legacy `tmp` scripts can still target the same symbols if an operator runs
  them.

### 4.2 Local runtime state files

Current files observed under `/home/ubuntu/iron-horizon/data/ai-monitor/latest/`:

```text
ai-monitor-report.json
brain-action.json
entry-action.json
entry-state.json
manager-levels-action.json
manager-levels-state.json
profit-take-action.json
profit-take-state.json
trailing-action.json
trailing-state.json
```

Additional state:

```text
data/research/emx-wdc-partial-stop-state.json
data/research/emx-stxx-partial-stop-state.json
data/research/emx-live-model-watch-state.json
data/research/emx-forward-loop-state.json
data/research/wave-filter-notify-state.json
```

**Confirmed multi-writer file:** `data/ai-monitor/latest/trailing-state.json`.

- `ai_monitor_executor.py` loads it from `--state-file` and writes it at end of
  its run (`ai_monitor_executor.py:358-398`).
- `ai_action_bridge.py` loads and writes the same path as
  `base / "latest" / "trailing-state.json"` (`ai_action_bridge.py:344-408`).
- The two shell workflows run these as separate processes.

Other state files are single-writer today but form an uncontrolled chain of
unversioned JSON files. They are not a unified risk database.

### 4.3 Paper ledger

Paper state is SQLite-backed through the product API. It is a separate writer
from the exchange live system. It must remain clearly marked as PAPER and must
not be used to justify live actions.

### 4.4 Research outputs

Research outputs under `outputs/`, `data/research/`, and `data/trace-15m/` are
produced by many scripts. They are evidence, not live risk authority. Some live
readers consume them as inputs (`wave-filter-latest.json`); those are read-only
dependencies, not order state.

## 5. Which interfaces lack versioned contracts?

- **Cross-language contracts:** none exist yet between Go, Python, TypeScript,
  or Rust. ADR-013 defines the target boundary; the first Go slice needs its
  own schema/version.
- **Live state files:** `entry-state.json`, `trailing-state.json`,
  `profit-take-state.json`, `manager-levels-state.json`, partial-stop state
  files, and their audit JSONL files have no documented `schema_version`,
  writer identity, or consumer compatibility policy.
- **Live RPC/CLI boundary:** Python modules are invoked directly by shell
  entrypoints (`ops/run_ai_monitor.sh`, `ops/run_ai_watch_officer.sh`), with
  implicit assumptions about report files, state-file paths, and execution
  flags.
- **Exchange adapter boundary:** `BinanceAlgoClient` methods return raw
  `(status_code, body)` tuples; there is no typed, versioned exchange response
  contract and no shared reconciliation event schema.
- **Product HTTP API:** the `/api/v1/...` paths exist, but live modules are not
  registered in `main.py`; one must not treat the existence of API v1 paths as
  a complete system contract. Pydantic models cover several endpoints but are
  not a versioned cross-language contract for live state.
- **Research artifacts:** profiles, state summaries, derivatives ledgers, and
  paper reports are JSON/JSONL with local conventions rather than enforced
  schemas.

## 6. Which behaviors lack replay, reconciliation, idempotency, and fail-closed tests?

### Existing unit coverage

Unit tests exist for the core live planners/executors:

```text
backend/tests/test_ai_entry.py
backend/tests/test_ai_action_bridge.py
backend/tests/test_ai_monitor_executor.py
backend/tests/test_ai_profit_take.py
backend/tests/test_manager_levels.py
backend/tests/test_wdc_partial_stop.py
backend/tests/test_stxx_partial_stop.py
backend/tests/test_v3_executor.py
```

They cover mocked planning/execution and several failure paths. They are not
live-exchange integration tests and do not prove multi-process safety.

### Missing or incomplete acceptance coverage

| Behavior | Current gap |
|---|---|
| **Replay** | No single append-only event log from which all live position/risk decisions can be replayed. Each module writes its own audit file. |
| **Reconciliation** | No cross-module reconciliation of position, protective stop, add orders, local counters, and audit results after every order. The exchange is reread ad hoc; local state can drift. |
| **Idempotency** | `ai_entry`, `ai_action_bridge`, `ai_profit_take`, and `manager_levels` do not consistently pass deterministic client order IDs. Retry after timeout/unknown response can duplicate an order. |
| **Multi-writer safety** | No lock, lease, single-writer enforcement, or conflict detection for `trailing-state.json` or exchange position mutation. |
| **Unknown order state** | Some paths check HTTP status and reread positions, but there is no shared state machine for `SUBMITTED -> ACK/UNKNOWN -> PARTIAL/FILLED/REJECTED -> RECONCILED` across all writers. |
| **Stale data / clock** | Individual modules check parts of freshness; no common runtime guarantee that every execution path blocks on stale account/market data. |
| **Crash/restart** | No failure-injection suite across the shell entrypoints or with concurrent processes. |
| **Cross-language contract tests** | No Go/Python contract suite exists. |
| **Live exchange tests** | Real-money order placement is not (and must not be) routine test coverage; TESTNET/live acceptance remains separate. |

The partial-stop scripts do use deterministic client order IDs and verify the
hard stop, which is better than the AI modules, but they are still independent
writers against the same exchange state.

## 7. Current runtime snapshot

Observed live processes at inventory time:

```text
PID 1361398  scripts/emx_derivatives_collect.py       read-only collector
PID 1365682  scripts/emx_longtrend_forward.py          read-only forward recorder
PID 1379138  scripts/emx_wdc_partial_stop.py           live reduce-only ladder
PID 1379969  scripts/emx_stxx_partial_stop.py          live reduce-only ladder
PID 1407217  scripts/emx_live_model_watch.py           read-only model watcher
```

The `ops/run_ai_monitor.sh` and `ops/run_ai_watch_officer.sh` workflows are
live-capable entrypoints but were not in the process snapshot at that moment;
they must still be treated as live authority paths because their command lines
invoke `--execute`/live-capable modules.

## 8. Migration boundary: what goes to Go

### Move to Go first

1. **Public Binance USD-M market-data ingestion** (first slice, read-only).
2. **Task scheduling and lease ownership** once the read-only service is
   verified; one scheduler, not one per script.
3. **Unified risk/position snapshot and order state machine** after parity and
   reconciliation proof.
4. **Order gateway and exchange reconciliation** only after a separately
   reviewed cutover; never a second writer beside the legacy system.
5. **Runtime health, readiness, freshness, and audit event emission**.

### Keep in Python

- Research, backtests, statistical studies, model training, hypothesis
  validation, and report generation.
- Existing paper ledger simulation until a separate product decision.
- Research tooling that has no live side effect.

### Do not migrate / should be retired

- `tmp/*` live one-off scripts after archiving evidence.
- Ad hoc shell orchestration of independent order writers.
- Any second scheduler, second risk store, or second order-state store.

## 9. First Go slice: read-only market data

**Working name:** `emx-marketdata` (not yet implemented).

### Scope

- Source: Binance USD-M **public** klines:
  `GET /fapi/v1/klines`.
- Symbols for the first slice: `BTCUSDT`, `ETHUSDT`, `WDCUSDT`, `STXXUSDT`.
- Intervals: `15m`, `1h`, `4h`, `1d`.
- Only **completed** bars (`close_time < now`) enter the canonical snapshot.
- No private key, no signed account endpoint, no position endpoint, and no order
  endpoint in the first slice.

### Interface and output

- Versioned JSON schema, e.g. `schema_version: "marketdata.v1"`.
- Fields: exchange, symbol, interval, open/close time, OHLCV, source, fetched_at,
  first/last complete bar, gap list, freshness, and content hash.
- Readiness endpoint fails when source data is stale or invalid.
- Append-only raw snapshot/event records for replay and later reconciliation.
- No live credentials and no order methods compiled into this service.

### Acceptance criteria

1. Exact bar parity with a Python reference fetch for the four symbols across
   the chosen intervals.
2. Formation-bar exclusion is proven by tests using a clock boundary.
3. Duplicate, gap, stale, malformed, and out-of-order bars fail closed to the
   service readiness state.
4. Restart resumes without duplicating a completed snapshot.
5. No live order/position/private-account code path exists in the Go service.
6. Python watchers and WDC/STXX executors remain unchanged during this slice.

### Deferred until after the slice

- Go risk authority.
- Go order placement.
- Go scheduler replacing Python loops.
- Any migration of live positions or hard stops.
- Any TESTNET/LIVE cutover.

## 10. Immediate next actions

1. Preserve this inventory as the migration baseline.
2. Implement `emx-marketdata` read-only slice with contract tests and Python
   parity.
3. Write the exchange adapter contract and reconciliation event schema before
   any Go order code.
4. Decide one writer per state; remove `ai_monitor_executor` / `ai_action_bridge`
   shared-writer race before any cutover.
5. Quarantine legacy `tmp` order scripts and retire ad hoc live shell loops
   after preserving their recorded evidence.
6. Do not change current WDC/STXX positions, stops, or running partial-stop
   processes as part of this inventory.
