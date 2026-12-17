# EMX Cloud Simulation Environment

The authoritative simulation root is on the cloud CPU host:

```text
/home/ubuntu/emx-sim/
  code/       committed EMX code snapshot
  config/     PAPER-only simulation config
  state/      current ledger + last_run metadata
  out/        per-day bars, signals, summaries, analyst reports
```

Boundary:

- PAPER only; `live_enabled=false`, `exchange_orders=false`,
  `withdrawal_enabled=false`;
- no exchange API keys, no withdrawal capability, no order path;
- code is deployed from a committed git snapshot;
- tests and historical simulations run on the cloud host, not locally.

Run cloud tests from the simulation code snapshot, then run a day with
`scripts/emx_sim_cloud.py --sim-root /home/ubuntu/emx-sim --day N`.
