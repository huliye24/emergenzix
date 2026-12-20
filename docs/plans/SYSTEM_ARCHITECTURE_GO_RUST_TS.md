# Target System Architecture — Go + Rust + TypeScript

Updated 2026-12-20.

## Diagnosis

The repository contains many working components, but they are not yet one
system:

```text
Go:
  research/paper                 Kairos paper engine
  runtime/executor               WDC/STXX reduce-only live executor
Python:
  research/historical            historical replay + game prototypes
  backend/emergenzix_api         AI entry, State64 live entry, monitors
  scripts                        research/backtest/AI scripts
TypeScript:
  web/                           UI layer (not yet a unified control plane)
```

This is a **toolbox of prototypes**, not one coherent production system. The
correct response is not to delete research code, but to give every
responsibility one home and one contract.

## Recommended language split

| Layer | Language | Reason |
|---|---|---|
| Control plane / API | Go | single process model, strong concurrency, easy deployment, auditability |
| Strategy / risk / execution | Go | one deterministic risk kernel, shared by replay/paper/live |
| Historical replay | Go (initially) | same strategy/risk contracts as paper/live |
| Trading game simulator | Go | deterministic multi-agent scenarios, independent binary |
| UI / dashboards | TypeScript | fast iteration, read/write control plane via API only |
| Research / ML / R1 | Python | experiments, model research, offline artifacts |
| Hot path (optional) | Rust | only after profiling proves a bottleneck |

Rust is **not** required at the start. Add it only for a measured bottleneck in
market-data ingestion, order-book processing, matching or large-scale
simulation. Do not introduce a third runtime just to make the stack look
modern.

## Target modules

```text
services/
  api/            Go: control plane, strategy registry, experiment ledger
  risk/           Go: one risk kernel, margin/leverage/loss caps, approval
  execution/      Go: paper and live adapters, reconciliation, audit
  historical/     Go: real-history replay gate
  game/           Go: synthetic trading-game simulator
  data/           Go (or Rust later): market data adapters/cache
web/              TypeScript: dashboard/control UI, no order authority
research/         Python: R1/ML/backtest exploration, no direct execution
contracts/        shared JSON/Protobuf schemas and event definitions
docs/             decisions, runbooks and promotion gates
```

## One source of truth

All four execution modes must use the same risk and accounting definitions:

```text
Historical replay
Paper
Trading Game Simulator (own synthetic market, same risk API where applicable)
Live
```

They may have different data adapters, but they must not each reimplement
position sizing, stops, leverage caps, margin checks or loss limits.

The strategy contract should be explicit:

```text
strategy id + version
state/phase input
signal/decision output
risk request
execution intent
result and audit record
```

## Promotion path

```text
Idea
  -> Trading Game Simulator (optional: explore game mechanics/hypotheses)
  -> Historical Simulation (mandatory real-history gate)
  -> Paper (forward validation)
  -> Live (owner approval + risk kernel + reconciliation)
```

Game simulator output is not promotion evidence. Historical replay is the
mandatory gate for a new strategy/method.

## UI boundary

TypeScript UI is for:

- observing state;
- viewing strategies, runs and phases;
- triggering approved paper/live experiments;
- managing approvals and kill switches.

TypeScript must never be the sole enforcement point for risk, permissions or
order safety. Those checks live in Go, server-side.

## Immediate migration sequence

1. Keep Python live entries paused; do not add new live behavior to Python.
2. Move the State64 risk/sizing/stop logic into a Go risk kernel and reuse it
   in historical, paper and live.
3. Create the Go trading game simulator as an independent service; retire
   Python game v1-v4 to research history.
4. Move historical replay to the same Go strategy/risk contracts.
5. Add a TypeScript control/dashboard layer over the Go API.
6. Add Rust only for a measured hot path.

## What not to do

- Do not rewrite every Python script blindly.
- Do not run research agents or paper engines on the CPU live host.
- Do not let the UI or LLM become order authority.
- Do not give historical, game, paper and live separate risk formulas.
- Do not add Rust before a benchmark says it is needed.

The goal is one system with clear boundaries, not fewer languages at any cost.
