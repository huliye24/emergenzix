# TSMOM GPU evolution campaign

Status: implemented runner; A10G campaign evidence is recorded per run.

`tsmom-generation-2` is a bounded research campaign for descendants of
`tsmom-range-vol15-540`. The A10G evaluates 32 candidates per generation on
nine generated development regimes, trains a CUDA MLP surrogate over the
observed parameter-to-fitness mapping, and uses that surrogate to propose the
next generation. It stops after five generations.

The five objectives are median return, P05 return, maximum drawdown, turnover,
and regime coverage. Selection is multi-objective: candidate archives retain
the raw vector and the non-dominated set. No single weighted score is treated
as evidence of validity.

Each candidate package records its parent ID, generation, parameters, seed,
fitness vector, runner/config hashes, CUDA environment, and a content-derived
candidate ID. Rejected candidates remain in the generation archive. The final output is only an
`AWAITING_CPU_BLIND_VALIDATION` queue containing frozen Pareto candidates.

## Boundary

- GPU development paths are generated inside the campaign and are not the CPU
  hidden validation paths.
- The GPU host never receives hidden CPU seeds or datasets.
- The runner refuses to fall back to CPU.
- Candidate packages deny order permission and automatic promotion.
- Passing a later CPU blind test still does not authorize PAPER, TESTNET, or
  LIVE execution.

## Run

```bash
python ops/run_gpu_evolution_campaign.py \
  --config ops/campaigns/tsmom-generation-2.yaml \
  --output /home/ubuntu/emergenzix-evolution/runs/<run-id>
```

Inspect `state.json` for progress. Completed runs contain immutable generation
archives, individual final candidate packages, and
`cpu-blind-validation-queue.json`. CPU validation is a separate, explicit
operation and is deliberately not launched by this runner.
