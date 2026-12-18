# Emergenzix Architecture

The initial product and migration decision is recorded in [ADR-001](adr/ADR-001-product-baseline-and-migration.md). The architecture remains provisional outside that first vertical slice; production and multi-user decisions require further review.

The ten-domain product model and the GitHub-to-cloud runtime boundary are
recorded in [ADR-003](adr/ADR-003-quant-platform-domain-and-cloud-runtime.md).
The versioned S3 market-data lake and canonical multi-timeframe rules are
recorded in [ADR-004](adr/ADR-004-market-data-lake.md).
The product dashboard shell source and adaptation boundary are recorded in
[ADR-007](adr/ADR-007-dashboard-shell-source.md).
The single-strategy, 30-day PAPER learning loop and temporary product freeze are
recorded in [ADR-008](adr/ADR-008-first-strategy-learning-loop.md).
The public, file-first, read-only help-center entry is recorded in
[ADR-009](adr/ADR-009-file-first-help-center.md).
The scalable strategy/experiment/run/artifact catalog and cloud-storage boundary
are recorded in [ADR-010](adr/ADR-010-experiment-asset-catalog.md).
The target language ownership and runtime migration boundary is recorded in
[ADR-013](adr/ADR-013-language-ownership.md): Go is the target backbone for
authoritative runtime services, TypeScript for interaction/visualization, Python
for research/ML/experiments, and Rust only after a measured performance or
security need. This is a target decision, not an implementation claim: the
current runtime remains Python/FastAPI plus Next.js/React, and the legacy live
system remains the authority for existing WDC/STXX positions until a separately
reviewed cutover.

The engineering-system invariants for an AI-era codebase are recorded in
[ADR-014](adr/ADR-014-engineering-system-principles.md): research scripts are
allowed, but the runtime must be a bounded, contract-driven, replayable,
fail-closed system with one authoritative writer per state. These are target
invariants, not a claim that every property is implemented.

The current Python runtime/risk/order boundary inventory is recorded in
[RUNTIME_BOUNDARY_INVENTORY.md](RUNTIME_BOUNDARY_INVENTORY.md). It identifies
multiple live order writers, shared state-file writers, missing versioned
contracts, and the read-only Go market-data slice that should be implemented
first. It is an inventory, not a migration completion claim.

The phased migration plan is recorded in
[RUNTIME_MIGRATION_PLAN.md](RUNTIME_MIGRATION_PLAN.md). The first implementation
step is a read-only Go market-data service; risk/order authority migration is
deferred until contracts, shadow reconciliation, and cutover gates pass.

## 0. Active architecture slice

The current architecture target is one evidence-producing loop, not the full
planned platform:

```text
immutable BTCUSDT 4h completed candle
                |
                v
immutable Turtle 20/10 strategy version
                |
                v
idempotent PAPER decision and simulated execution
                |
                v
reconciled cash / position / equity / risk / failures
                |
                v
backtest-deviation report and 30-day evaluation gate
```

The Hong Kong node is the only authoritative runtime for this slice. The
Ningxia CPU node supplies immutable data and offline evaluation; the GPU node is
on-demand research capacity and must not run a separate product lineage. This
deployment assignment does not weaken the GitHub-to-cloud provenance boundary
in ADR-003.

## 1. Current implementation

The first implementation uses Python 3.11+ and FastAPI for the product API, with SQLite for local and single-process development persistence.

Implemented on the initial backend branch:

- Strategy definitions and listing
- A deterministic long-only SMA-crossover backtest (temporary compatibility baseline)
- Public spot OHLCV retrieval through CCXT for an explicit exchange allowlist
- Backtest result JSON that records data source, exchange, symbol, and timeframe
- Date-driven BTC range backtests that select from a versioned SMA and Donchian candidate registry using only pre-test validation candles, then score the requested holdout period and a fixed fee/slippage sensitivity matrix
- Immutable date-range run records tied to content-addressed Binance 4h datasets, with SHA-256 integrity checks and JSON/Markdown/CSV exports
- Freqtrade source pinned as a Git submodule; its engine is not yet wired into the backtest API
- Persisted backtest metrics, assumptions, equity curve, and closed trades
- Paper account, simulated positions, and paper-order history
- Server-side paper-order notional limit, cash check, and prohibition of short selling
- Health endpoint that reports PAPER mode and explicitly reports live trading as disabled

This is the first vertical slice, not a claim of production readiness.

## 2. Logical components

```text
NEMT Research
  theory / datasets / MATLAB / GPU / evaluation evidence
                    |
        reviewed, versioned research artifacts
                    v
Emergenzix Product
  Next.js / React client
          |
     FastAPI API
          |
   +------+--------------------+
   |                           |
strategy/backtest/paper DB   CCXT public OHLCV
   |                           |
paper-only ledger          public exchange data

Separate upstream source (not yet wired into the API):
  vendor/freqtrade -> future isolated backtest / dry-run adapter

No exchange order execution or LIVE endpoint is enabled.
```

This is a logical diagram; planned components are not necessarily implemented.

## 3. Product API

The responsive Next.js/React dashboard consumes the FastAPI API through server-side rewrites. The API validates requests and exposes strategy, backtest, and paper-account workflows. Its interactive OpenAPI documentation is available at `/docs` when the service is running.

The public web entry serves read-only documentation without a visitor-code gate. The API remains private to the Compose network and must not be exposed directly to the public internet. The separate research-operator session authorizes only the narrow immutable research mutations listed in ADR-006; all other state-changing network deployment requires separately reviewed backend authentication, authorization, secret management, and operations controls.

## 4. Domain boundaries

- **Market data:** public OHLCV retrieval is available through CCXT. The response records source/exchange/symbol/timeframe, timestamps are UTC, and malformed candles are discarded. Validated OHLCV payloads can be registered as immutable content-addressed datasets; canonical SHA-256 IDs identify the exact source metadata and candle sequence. Backtests can consume an immutable dataset ID and persist its SHA-256 fingerprint and range in result provenance. A read-only dataset quality endpoint reports aligned interval gaps, irregular spacing, coverage when spacing is consistent, and a freshness heuristic. Public OHLCV responses use a bounded, process-local TTL cache (30 seconds and 256 entries by default); the key includes exchange, normalized symbol, timeframe, and limit. Only successful responses are cached, and TTL zero disables caching. This cache is not persistent or shared across processes. Broader completeness checks remain planned. Dataset source metadata is caller-declared at registration and is not an independent authenticity attestation.
- **Strategy:** immutable parameter snapshots in `strategy_versions`, monotonically increasing version numbers, canonical parameter JSON, and SHA-256 fingerprints. New backtests pin the selected version ID; historical backtests are not retroactively assigned a version when their original parameters are unknowable. The first strategy type is SMA crossover.
- **Evaluation:** reproducible backtest configuration, costs, metrics, and limitations. The date-range BTC workflow fetches verified Binance 4h archives, requires gap-free training and test intervals, ranks a versioned registry of SMA and Donchian candidates on the pre-test validation slice, freezes the chosen strategy and parameters, and reports the separate test interval. The CLI can write JSON, Markdown, summary/candidate/equity/trade CSV files. These reports are research evidence only; candidate selection does not promote a strategy to paper execution. Strategy comparisons evaluate 2–10 immutable versions against one registered content-addressed dataset and shared cash/fee/slippage settings. Chronological validation pins one version, scores the in-sample prefix separately from a later holdout, uses pre-split candles only as indicator warm-up for holdout signals, and persists both metric sets with dataset/version provenance. Holdout results must not be fed back into parameter selection.
- **Portfolio and orders:** paper-only account, positions, and simulated filled orders.
- **Risk:** server-side notional limits, available-cash checks, and prohibition of short selling in the first paper workflow.
- **Execution:** no exchange execution is implemented. CCXT is used only for public market-data requests; no private endpoint or order-submission method is called.
- **Upstream engine:** Freqtrade is pinned under `vendor/freqtrade`; it is an isolated source dependency only and is not yet the active backtest engine.
- **Audit:** saved backtests and paper-order records exist; a general audit-event subsystem is still planned.

## 5. NEMT integration

NEMT remains the source of truth for research experiments. Emergenzix should consume reviewed, versioned artifacts or a documented interface rather than importing raw research folders into the product runtime.

Every imported result should identify, where applicable:

- Research commit or artifact version
- Dataset/version and date range
- Experiment configuration and parameters
- Evaluation method and limitations
- Timestamp and provenance
- Review state and intended use

A result that lacks sufficient provenance must not be treated as production-ready evidence.

## 6. Operating modes

- **DEMO:** synthetic or isolated demonstration behavior; a dedicated market-data demo feed is not yet implemented.
- **PAPER:** the only execution mode in the current backend.
- **Shadow PAPER:** an isolated server worker may poll public completed candles for a human-selected backtest and pinned strategy version. Signals are delayed to the next candle open, decisions are append-only, and this path has no exchange-order adapter.
- **TESTNET:** not implemented.
- **LIVE:** no endpoint exists; real-money order placement is intentionally unavailable.

Unknown or inconsistent mode state must never silently activate a more permissive mode.

## 7. Data and storage

SQLite is the initial development database. Its single-process scope is intentional; evaluate PostgreSQL or another production database before concurrent multi-user deployment. Local database files and runtime data must remain out of version control.

Multi-year market data will use the immutable S3 bronze/silver/gold layout in
ADR-004. Fifteen-minute Binance spot data is the first canonical input;
1h/4h/1d/1w/1mo are deterministic UTC derivatives. SQLite retains catalog and
manifest references rather than becoming the intraday data lake. This layout is
accepted for implementation but is not yet populated by the product pipeline.

Never place credentials in source control or client bundles. Logs must be useful for debugging without exposing secrets.

## 8. Reliability and observability

Planned areas include structured redacted logs, request correlation IDs, idempotency, order-state reconciliation, rate-limit handling, operational alerts, and tested recovery behavior. These are not yet implemented by the first slice.

## 9. Decisions still required

1. Implement and verify a Freqtrade adapter in an isolated Python 3.12+ environment or container.
2. Whether to extend the responsive Next.js interface into an installable PWA.
3. Authentication and deployment model.
4. Production database and migration approach.
5. Dataset import format, immutable dataset identifiers, and research-artifact provenance.
6. Paper-account reset and idempotency semantics.
7. First exchange TESTNET adapter and acceptance boundary.
8. Whether LIVE trading should ever be enabled.

Each lasting architectural decision should be recorded in `docs/adr/` and linked from the roadmap.


## 10. Container and release pipeline

The first packaging target is a browser-based web application plus a separate FastAPI container, orchestrated by Docker Compose. The API is not published to the host; the web interface binds to localhost by default. SQLite uses the named emergenzix-data volume so the database is not tied to a disposable container. See [ADR-002](adr/ADR-002-container-and-release-pipeline.md) and [release operations](RELEASE.md).

GitHub Actions builds the API and web images on relevant changes. A version tag publishes both images to GitHub Container Registry and creates a GitHub Release. This workflow does not deploy to AWS. The viewer gate and secret-file pattern are defined by ADR-006; operator authentication, reverse proxy/TLS review, and AWS deployment credentials remain separate operational requirements.

GitHub is the source of truth for reviewed code, tests, migrations, and
deployment definitions. Cloud hosts run pinned artifacts and own runtime state;
they are not alternate source repositories. Credentials, databases, logs, and
generated reports must remain outside Git. Direct edits to application code on
a cloud host are not a supported deployment process.
