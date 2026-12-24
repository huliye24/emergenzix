# T320 · First Reproducible Crypto Alpha Pilot

Status: pilot batch, 2026-12-24. T318 implements paper methods; T319 digests
them; T320 runs a bounded, reproducible BTC/ETH pilot. No live authority.

## Pilot ladder

```text
T320.1  freeze data, features, labels, split and costs        ready
T320.2  deterministic formulaic-alpha runtime                 backlog -> T320.1
T320.3  synergy set vs single/IC-only baselines               backlog -> T320.2
T320.4  logical program/diversity baseline                    backlog -> T320.2
T320.5  synthetic pretraining proxy + isolation check          backlog -> T320.2
T320.6  cost/OOS/multiple-testing scorecard                   backlog -> T320.3,T320.4,T320.5
T320.7  KRA/KTB/Paper candidate admission                     backlog -> T320.6
T320.8  continue/stop decision + negative-result archive      backlog -> T320.7
```

## Data boundary

- BTC/ETH 1h/4h/1d only from the approved frozen KHS manifest; missing
  funding/OI/taker/orderbook is explicitly `UNKNOWN`.
- Labels and features must be point-in-time; no future bars, no post-hoc
  window changes and no cross-symbol mixing.
- Costs 0.05% per side and 0.02% slippage unless the frozen pilot manifest
  states a different approved cost; gross-only claims fail acceptance.
- Synthetic pretraining data must not contain real future windows and must
  be separated from real validation/test data.

## Decisions

The pilot ends in one of:

```text
continue | narrow | stop | archive
```

Every outcome preserves negative arms, seeds, compute budget, stop/kill rules
and next experiment. No pilot result automatically becomes live or Paper
admitted; KRA/KTB/Paper gates remain explicit.
