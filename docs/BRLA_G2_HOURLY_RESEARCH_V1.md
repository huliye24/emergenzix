# BRLA-G2 hourly TRAIN research v1

**Status:** implemented and first cloud candidate verified on 2026-11-12. This is an
hourly, bounded PAPER research sweep, not continuous live trading or model
promotion.

## Operating boundary

- The Ningxia CPU node owns the timer, frozen-input checks, artifact copies,
  independent report audit, and research leaderboard.
- The GPU node runs one PPO candidate at a time against the frozen TRAIN batch.
- There are 24 planned candidates: three behavior-anchor recipes, two fixed
  seeds, and four TRAIN path-group holdout folds. Each uses 10,000 steps.
- The service invokes one pending candidate each hour. It remains scheduled
  after the 24 candidates finish, but will not retrain the same frozen batch.
  A new immutable TRAIN batch and reviewed plan are required for another sweep.
- DEVELOPMENT and sealed-test data are not loaded. A TRAIN holdout result is
  research evidence only. It cannot grant position, order, or LIVE permission.
- A failed training run, missing artifact, hash mismatch, or failed CPU report
  audit leaves an incomplete candidate and blocks later candidates for review.

## First verified candidate

`r0-s2026111207-f0` used seed `2026111207`, anchor interval `1000`, five
anchor epochs, entry-order-gap threshold `-0.15`, and TRAIN holdout fold `0`.
The CPU verified the downloaded model and report against GPU SHA-256 hashes,
checked 18 fit and six disjoint holdout paths, and wrote the receipt. Holdout
mean return was `+1.3305%`, maximum drawdown `8.9393%`, probe episode coverage
`100%`, and exposure fraction `14.6296%`. The trainer reported
`READY_FOR_FURTHER_PAPER_VALIDATION`; this single seed/fold does not establish
robustness or authorize promotion.

## Inspect and operate

CPU systemd units:

```text
emergenzix-brla-g2-hourly-research.timer
emergenzix-brla-g2-hourly-research.service
```

CPU artifacts are under
`/home/ubuntu/emergenzix-training-runs/20261112-brla-g2-hourly-controller-v1/runs`.
`leaderboard.json` lists completed candidates. Each candidate directory holds
the frozen candidate parameters, GPU training log, copied model and report,
and the CPU receipt. `comparison_eligible` requires at least 50% probe episode
coverage and 5% exposure; a zero-trade return is not treated as an eligible
winner. Ranking is confined to this TRAIN experiment.

The timer can be inspected with `systemctl list-timers` and the latest run with
`journalctl -u emergenzix-brla-g2-hourly-research.service`. The GPU training
outputs are under
`/home/ubuntu/emergenzix-training-runs/20261112-brla-g2-hourly-research-v1`.

**Remaining limit:** this v1 searches a fixed, bounded recipe grid. It does
not generate new hypotheses or fresh TRAIN batches, and does not automatically
advance any model to DEVELOPMENT, PAPER execution, TESTNET, or LIVE.
