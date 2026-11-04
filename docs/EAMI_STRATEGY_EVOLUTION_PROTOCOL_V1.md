# EAMI Strategy Population & Evolution Protocol v1

## Objective

EAMI maintains a population of diverse, immutable strategy genomes rather than repeatedly tuning one strategy. Every member retains its ancestry, random seed, action space, mutation origin and intended market regimes. Every successful, failed and inconclusive evaluation remains available to later generations.

## Evidence model

1. **Strategy version** — the human- or machine-readable immutable strategy definition.
2. **Population member** — one genome linked to exactly one strategy version, with parent IDs, generation and mutation provenance.
3. **Simulation run** — immutable execution evidence with artifacts, parameters and report.
4. **Population evaluation** — links a member to a strategy-pinned simulation and stores training window, out-of-sample results, novelty and risk metrics.
5. **Stage event** — append-only transition through `EXPLORER`, `CHALLENGER`, `CHAMPION` and `RETIRED`.

Root members must be generation zero. A child must name registered parents in the same population and use exactly `max(parent generation) + 1`. Failed and inconclusive evaluations are first-class evidence and are never deleted.

## Promotion boundary

- Registration starts a member at `EXPLORER`.
- `CHALLENGER` and `CHAMPION` require a reviewed `SUCCESS` evaluation for that exact member.
- A simulation that does not pin the member's exact strategy version cannot be evaluation evidence.
- A `CHAMPION` may be demoted to `CHALLENGER` when later evidence weakens.
- `RETIRED` is terminal; retirement preserves all ancestry and evidence.
- No stage grants PAPER, TESTNET or LIVE order permission.

Promotion is intentionally not automatic in v1. Later selectors may recommend weights or candidates, but a separate risk and review process remains authoritative.

## Diversity and randomness

Randomness must be recorded, not hidden. Candidate generation should vary seeds, genomes, historical windows, execution costs and market regimes. Novelty must be measured alongside returns so the population does not collapse into many correlated copies of one strategy.

The initial root member is [`eami_pyramiding_root_v1.json`](../research/populations/eami_pyramiding_root_v1.json). It is a starting genome, not a preferred or profitable strategy.

The versioned base hypothesis library is defined in
[`EAMI_BASE_STRATEGY_CATALOG_V1.md`](EAMI_BASE_STRATEGY_CATALOG_V1.md). Catalog
registration records definitions only; it does not claim executable coverage or
create population roots.

## CLI

The research-memory CLI adds:

```bash
python -m emergenzix_api.research_memory_cli --root PATH register-member --file MEMBER.json
python -m emergenzix_api.research_memory_cli --root PATH register-catalog --file CATALOG.json
python -m emergenzix_api.research_memory_cli --root PATH record-evaluation --file EVALUATION.json
python -m emergenzix_api.research_memory_cli --root PATH transition-member --file TRANSITION.json
python -m emergenzix_api.research_memory_cli --root PATH list-members
python -m emergenzix_api.research_memory_cli --root PATH verify
```

FinRL candidate generation and automatic result ingestion are the next integration layer; this protocol is the immutable boundary they must write through.
