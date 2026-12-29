# Reho Research Program 2027 | 江流模型年度科研纲领

**Temporal Intelligence — Synthetic Dynamics Pretraining for Financial Market Dynamics**

**Start with Chronos. Evolve toward Reho.**

Owner decision: 2026-12-29. This is the primary research program for 2027, not a report of completed experiments.

## Mission and hypothesis

Emergenzix Research prioritizes temporal intelligence and time-series foundation models. Amazon Chronos is the primary technical reference and candidate initial checkpoint. Reho Model (江流模型) is our experimental research model.

Can physically grounded nonlinear wave simulations, including rogue-wave dynamics, improve the transfer of temporal representations and probabilistic forecasts to real financial markets, particularly when real training data are scarce? This is falsifiable: wave data are not assumed to be equivalent to finance, and financial markets are not assumed to obey ocean-wave equations.

## Four canonical experimental arms

| Arm | Initialization | Additional training |
| --- | --- | --- |
| Reho-A | Original pinned Chronos checkpoint | None |
| Reho-B | Same checkpoint | Real financial data |
| Reho-C | Same checkpoint | Synthetic wave data |
| Reho-D | Same checkpoint | Synthetic wave continued pretraining, then real financial adaptation |

All four arms use the same locked, real financial out-of-sample benchmark. These are experimental arms, not four independent product lines. Exact Chronos version, checkpoint hash, license, supported training API, data rights and resource feasibility must be verified before implementation.

## Primary comparison and controls

- Primary: D vs B, testing incremental value of wave pretraining.
- Secondary: B vs A (financial adaptation), C vs A (zero-shot transfer), D vs C (financial adaptation after synthetic training), D vs A (overall pipeline).
- Keep the real-data exposure matched between B and D; add a compute-matched finance-only control and generic stochastic synthetic pretraining control to separate extra training budget from wave-specific effects. Compare random walk, historical quantiles and suitable statistical baselines.
- Pre-register primary target, horizon, scoring rule, minimum meaningful improvement, uncertainty method, seeds and resource budget. Use chronological splits, purge overlapping forecast windows, fit transformations only on training data, and never tune on the final test set.
- Use CRPS or quantile loss and calibration as primary probabilistic evidence; report point/directional errors and rare-event precision/recall as secondary evidence. Use dependence-aware uncertainty estimates and report negative transfer. No profit claim follows from forecast skill.
- Evaluate multiple financial training-data fractions at fixed test sets to test data efficiency; distinguish raw time points from independent trajectories.

## Wave simulation and data assets

Inventory the owner's existing rogue-wave simulation methods before selecting a solver. Candidate families include linear random-phase waves and nonlinear wave models (e.g. NLS where appropriate). Verify numerical convergence, applicable assumptions, conservation diagnostics where relevant, and parameter coverage. Split by independent trajectories, seeds and parameter families before windowing; record solver version, initial conditions, sampling, units, transforms, provenance and hashes. Include non-wave stochastic controls and realistic noise/observation perturbations. Do not select generators using held-out financial results.

Use RDAP/KIL for versioned manifests and reproducible evidence; preserve raw assets and historical identifiers. Validate data rights and checkpoint redistribution rights. Retain failed experiments.

## Proposed 2027 milestones

| Quarter | Research deliverable |
| --- | --- |
| Q1 | Chronos readiness, wave-solver verification, dataset contract, locked benchmark, Reho-A |
| Q2 | Synthetic and financial dataset releases; Reho-B and Reho-C pilot experiments |
| Q3 | Reho-D, matched-budget controls, ablations, data-efficiency and extreme-event experiments |
| Q4 | Independent replication, final held-out evaluation, research report, dataset/weight manifests and permitted releases |

Milestones are conditional on evidence, compute availability and authorization; do not assume training success or schedule completion.

## Organization and compute

Dot is the intended primary research executor; verify actual access. GPT-OSS dispatch remains paused. Two A10 GPUs and six CPU nodes are existing candidate resources, subject to availability. Benchmark simulation generation and training separately; use one GPU per independent job initially, with bounded budgets and measured throughput/VRAM/RAM/storage. No new spending or long unattended jobs without authorization.

## Research assets and acceptance

Reho Theory, Reho Dataset, Reho Weights, Reho Benchmark, Reho Papers. Success is a reproducible scientific answer, including a null or negative result, not trading profit, parameter count or issue throughput.

Existing tracks R01–R07 (#1546–#1552) support this program: representation, state estimation, trends, transitions, probability, transfer and predictability limits. Dot readiness: #1553. Reuse rather than duplicate prior experiments.

See [Research Charter](RESEARCH_CHARTER.md), [Dot handoff](DOT_RESEARCH_HANDOFF.md), [RDAP](RDAP_SPEC.md), and upstream [Chronos](https://github.com/amazon-science/chronos-forecasting).

Offline research only. No deployment, live orders, risk changes, service restarts or restricted data publication are authorized by this program.
