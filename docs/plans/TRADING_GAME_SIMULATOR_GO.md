# Trading Game Simulator (Go) — Architecture Decision

Updated 2026-12-20.

## Decision

The multi-player consensus game simulator is a **separate Go system**, not part
of the historical simulation engine, paper engine or live executor.

```text
Kairos Trading Game Simulator (Go)
  synthetic, multi-agent, reflexive market game
  research of game rules and player behavior
  no real orders; no paper state; no live state

Kairos Historical Lab
  real historical price replay
  strategy validation gate

Kairos Paper
  forward public-data simulation

Emergenzix Live
  real-money execution
```

## Why independent

- **Different input**: game simulator uses synthetic scenarios, player
  populations and seeds; historical lab uses immutable real market history.
- **Different question**: game simulator asks how consensus and reflexivity
  emerge from player rules; historical lab asks whether a strategy survives a
  real historical path.
- **Different output**: game simulator produces scenario/player diagnostics;
  historical lab produces strategy trades, equity and promotion evidence.
- **Different failure modes**: a game model can demonstrate a mechanism without
  proving a tradable edge; a historical replay can prove an edge without
  explaining why it exists.

A game result never promotes a strategy. The promotion path remains:

```text
Idea
  -> Historical Simulation (real data gate)
  -> Paper forward simulation
  -> Live owner approval
```

The game simulator may generate hypotheses, agent rules and phase definitions
that are then tested in the historical lab.

## Go design

Directory:

```text
research/game/
  go.mod
  cmd/game-sim/main.go
  engine/
    world.go
    market.go
    orderbook.go
    matching.go
    risk.go
    metrics.go
  agents/
    agent.go
    smart_money.go
    trend.go
    late_entrant.go
    mean_reversion.go
    liquidity.go
    our_agent.go
  scenario/
    config.go
    presets.go
  runs/                  # immutable JSON outputs
```

The Go engine should be:

- deterministic for a given seed;
- cash and position constrained;
- leverage/margin/maintenance aware;
- market-depth and slippage aware;
- free of exchange API keys and order submission;
- independent of `research/paper` and CPU live code;
- tested with unit tests for accounting, margin, settlement and invariants.

## Relationship to Python prototypes

The Python `consensus_game*.py` files remain as failed research records only.
They are not the production game simulator. The Go engine replaces them.

## Guardrails

- No real exchange orders.
- No live/paper state writes.
- No LLM order authority.
- No automatic promotion from game results.
- No tuning a scenario merely to reproduce a preferred narrative.
- Stress-test player composition, liquidity, fees, leverage and shocks.
