# KRA Strategy Sources: Manual + AI-Generated

Status: existing-card scope update, 2026-12-23. No new task cards.

## Unified source model

Every KRA strategy family/candidate must carry:

```text
source_kind: manual | ai_generated
origin: live_read_only_snapshot | hand_authored | kra_ai_candidate | ...
original_definition: immutable original snapshot
evolution: ordered parent/version/reason records
family_id / version / generation
status: research only
```

Both source kinds enter the same:

```text
KRA family freeze -> tournament -> historical validation -> Kairos Paper loop
```

Scoring, seeds, opponents, costs, denied/negative arms, and retirement rules are source-blind. Manual/live origin never grants live authority; AI origin never grants promotion authority.

## Existing theory/strategy catalog

```text
/data/kairos-lab/arena/inputs/kra_existing_theory_strategy_catalog_20261223.json
```

8 theories and 17 strategies (10 Paper baselines, 3 Paper system/shadow, 4 live origins); original definitions and evolution are preserved; live remains paused.

## Live strategy seed

Read-only seed:

```text
/data/kairos-lab/arena/inputs/kra_live_strategy_snapshot_20261223.json
```

Seed contents:

```text
live_state64_ladder_btc_eth   BTCUSDT/ETHUSDT; State64 ladder generation 2
live_wdc_reduce_only          WDCUSDT; legacy reduce-only executor
live_stxx_reduce_only         STXXUSDT; legacy reduce-only executor
legacy_ai_entry_btc_eth_amd   BTC/ETH/AMD; disabled/superseded original
```

The legacy AI entry evolves into State64 ladder; original strategies and the evolution record are preserved. Live is paused: State64 is halted and WDC/STXX live executors are disabled. The snapshot contains no live key or order authority.

## Existing cards updated

```text
T232.1-T232.8  family freeze, neighborhood, plateau, mechanism, specialist, cross, nursery, challenge
T254.1-T254.4  lineage, KRA tournament, long validation, Paper forward lifecycle
T252.1-T252.4  data plane, KRA->KSL intake, KTB verification, Paper admission
```

T232.1-T232.6, T252.1, T254.1 are unfrozen as ready with normal dependency/claim rules. Dependent cards remain backlog; owner/live cards remain blocked. GPT-OSS implements and KTB verifies; no new cards, no live changes.
