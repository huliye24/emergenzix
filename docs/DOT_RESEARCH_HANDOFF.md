# Dot research handoff / 科研交接

Owner decision, 2026-12-29: GPT-OSS stopped; Dot is the intended primary agent for research tasks. This is a governance decision, not proof of technical integration.

## Work queue

Use open issues labeled research. New research issues must not receive gpt-oss or emx:queued solely for dispatch. Existing running/claimed tasks require reconciliation before reassignment. Do not restart old workers. Dot must verify its own access and coordinate with any other agent before editing. No credentials in issues.

Priority: R01 #1546 and R02 #1547 establish measurement and state baselines; R03 #1548 and R04 #1549 reuse historical trend and transition experiments; R05 #1550 establishes calibrated probabilistic forecasts; R06 #1551 follows frozen baselines; R07 #1552 consolidates predictability limits. These are research programs, not claims of completed experiments. Existing JLM studies remain reusable, not duplicate work.

## 2027 primary assignment

Prioritize [Reho Research Program 2027](REHO_RESEARCH_PROGRAM_2027.md): verify Chronos and wave simulation readiness, lock the benchmark, then execute A/B/C/D as evidence and authorization permit. Existing R01–R07 tasks support this program; do not create parallel redundant pipelines.

## Research loop

1. Inspect existing artifacts, literature, data provenance and current issue status.
2. Register a falsifiable hypothesis, baseline, data split, metrics and budget.
3. Run a bounded offline experiment only with authorized compute and permitted data.
4. Record actual results, negative findings, code/data versions and reproducible manifests in RDAP/KIL.
5. Independently verify and propose a model revision or rejection. Close issues only against stated acceptance criteria. Report blockers explicitly.

Dot is the primary intended executor; use Codex for implementation only when available and explicitly coordinated. ChatGPT can assist research design. Owner retains strategic and risk decisions.

## Compute allocation

Two A10 GPUs: prioritize small temporal/dynamical model training, probabilistic forecasts, batched numerical experiments and sensitivity analysis. Six CPU nodes: acquisition, validation, storage and baseline experiments subject to actual node availability. Benchmark CPU vs GPU first, record memory/runtime/cost, reserve capacity for existing services, and avoid unapproved long jobs or new spending. Do not assume hardware is idle merely because GPT-OSS stopped.

## Safety

Offline research / paper only. No live orders, deployment, risk-control changes, secret access, or service restarts are authorized by this document. Verify access and report blockers. No automated task completion is implied.
