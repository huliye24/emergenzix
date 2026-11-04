# Strategy and Simulation Research Memory

Emergenzix keeps strategy knowledge and simulation evidence separately from model artifacts. A model may be replaced; the exact strategy definition and every retained simulation result remain traceable.

## Stored evidence

- Immutable strategy ID, semantic version, canonical JSON and SHA-256 fingerprint
- Simulation engine/version, run kind, parameters, dataset reference and random seed
- Optional pinned strategy version and its fingerprint
- Initial cash, status, metrics and explanatory notes
- External artifact paths, sizes and SHA-256 fingerprints
- A generated Chinese Markdown report and append-only SQLite record

The ledger installs SQLite triggers that reject updates and deletes. Reusing a strategy version or run ID with different evidence is rejected. `verify` recalculates strategy, report and external artifact hashes.

Every source-controlled strategy version also has a deterministic Chinese Markdown manual. The format, generator, local path, and cloud checksum boundary are documented in [Strategy Markdown Library](STRATEGY_MARKDOWN_LIBRARY.md).

The first strategy knowledge file is [`eami_pyramiding_v1.json`](../research/strategies/eami_pyramiding_v1.json). It distinguishes implemented baseline rules from actions that are still planned for learning.

## CLI

Run from `backend` with a persistent directory outside the source checkout:

```bash
python -m emergenzix_api.research_memory_cli --root /var/lib/emergenzix/research-memory init
python -m emergenzix_api.research_memory_cli --root /var/lib/emergenzix/research-memory register-strategy --file ../research/strategies/eami_pyramiding_v1.json
python -m emergenzix_api.research_memory_cli --root /var/lib/emergenzix/research-memory list-strategies
python -m emergenzix_api.research_memory_cli --root /var/lib/emergenzix/research-memory list-simulations
python -m emergenzix_api.research_memory_cli --root /var/lib/emergenzix/research-memory verify
```

`record-simulation` requires at least one retained artifact. Use `--strategy-id` and `--strategy-version` together only when the run actually evaluated that exact strategy. Engine deployment checks must remain unbound rather than being mislabeled as strategy performance.

This subsystem records research evidence only. It does not promote strategies or grant PAPER, TESTNET, or LIVE order permission.
