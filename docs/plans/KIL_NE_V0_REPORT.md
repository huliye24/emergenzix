# KIL-NE v0 — Delivery and Verification Report

**Task:** KIL-NE v0 (Kairos Intelligence Layer – NeuroEvolution)  
**Base:** `agent/ksl-20261224` @ `bc48f84387fba7ab75b017f4ac0d1ab6871cb58b`, tree `34982e3cade9c528e5860f4855c0fecad8ac9b0c`  
**Code branch:** `research/kil-ne-v0`  
**Code commit:** `7b1c7514c372a7f6f7891424cd50de439dadf76e`, tree `e1c214129f0173cae8ea85fb2015a90431e0b0f0`  
**Initial independent KTB:** `KILNE-V0-20261226T065746Z-e5dd9de6` passed.

## Implemented modules (isolated `platform/core/strategy/kilne`, Go 1.22 stdlib only)

- **NE01** Typed genome: immutable genome ID/parents/generation/schema, typed DAG nodes/edges, finite bounded weights/biases, fixed direction/confidence/abstain outputs, canonical SHA-256, cycle/unknown/feature/structure rejection.
- **NE02** Graph evaluator: deterministic forward pass over caller-supplied frozen snapshots; strict `KnownAt <= DecisionTime` (not label end); missing features → ABSTAIN; future/NaN/Inf rejected; no scripts/network/clock.
- **NE03** Typed operators: deterministic weight/bias/activation/feature/add-remove activation/edge mutations, simplification, bounded homologous crossover; parent immutable; invalid/duplicate/no-op rejected.
- **NE04** GPT-OSS mutation protocol: strict `kil-ne-mutation.v0` JSON schema, only typed operations, parent hash/identity/budget/type validation; full audit (raw/canonical proposal SHA, model version, prompt SHA, sampling, accept/reject reason, applied count).
- **NE05** Trial registry & fitness: deterministic TrialID binding genome/data/split/cost/baseline/seed/tree/evaluator; all results including failures/rejected/invalid retained; multi-objective fitness; hard risk/sample/cost/nonfinite/complexity gates before ranking; split firewall rejects `SnapshotAvailable > DecisionTime` even when before label end.
- **NE06** Selection: Pareto non-dominated ranks, MAP-Elites behavior buckets (market state/holding/turnover), deterministic tie-breaks and archive update/eviction records; only own evaluated result can select; failures never selected.
- **NE07** Generation engine: register-before-evaluate, dedup, budget stop, parallel evaluation with serial deterministic commit, full per-generation checkpoint with trials/archive/rejections/prev-hash, resume equivalence, missing/tampered receipt detection.
- **NE08** Node contracts: typed KHS/KRA/Paper/KTB requests/receipts binding genome/trial/data/cost/cutoff/tree/evaluator; failure classes; mismatch/missing → HOLD; explicit reject → REJECT; KTB independence enforced; Paper offline account contract only (no live/backfill/deploy/account creation).
- **Synthetic experiment**: 4 known mechanisms (trend/range/regime switch/cost shock), 3 equal-budget arms, 32 candidates × 10 generations × 8 seeds = 7,680 evaluations, sealed test evaluated only after selection, full lineage checkpoints (24 files).

## Verification evidence

KTB commands (all exit code 0, Linux A10/KTB):

```text
cd platform/core && go test -count=1 ./strategy/kilne
cd platform/core && go test -count=1 ./...
cd platform/core && go vet ./...
cd platform/core && go build ./...
cd platform/core && go test -race -count=1 ./strategy/kilne
```

Race output: `ok .../platform/core/strategy/kilne 3.226s` (see KTB feedback).  
Local Windows full tests only failed pre-existing KTB environment/path tests (`fork/exec ... go` / `sh` not found); KIL-NE and architecture tests passed; the Linux KTB full test passed all packages.

## Three-arm synthetic experiment

Config: `32 candidates/generation × 10 generations × 8 seeds (101–108)`, 4 mechanisms × 120 steps each, equal evaluation budget; `C` uses a deterministic **test double** for structured mutation (no real GPT-OSS network call/token claim).

Report: `reports/KILNE_V0_REPORT_FINAL.json` (evidence SHA-256 `ebc3f6e4c8161aeb933656efb749decfafdd8404330e6a9d3088595a00d9a2c9`).

| Arm | Trials | Evaluated | Rejected | Feasible ratio | Mean net delta | Mean archive coverage | Sealed mean net | GPT calls / accepted |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| A random search | 2,560 | 2,282 | 278 | 0.8914 | 0.181396 | 2.500 | 0.190984 | 0 / 0 |
| B typed neuroevolution | 2,560 | 2,295 | 265 | 0.8965 | 0.098248 | 4.250 | 0.148673 | 0 / 0 |
| C typed NE + structured test-double | 2,560 | 2,543 | 17 | 0.9934 | 0.072162 | 4.000 | 0.067671 | 2,304 / 2,304 |

Comparison: C vs A mean net `-0.109234`, sealed net `-0.123313`, feasible `+0.101953`, archive coverage `+1.500`; C vs B mean net `-0.026086`, sealed net `-0.081002`, feasible `+0.096875`, archive coverage `-0.250`.

**Honest conclusion:** in this synthetic experiment the structured test-double arm increased feasibility but did **not** show higher average net or sealed net than A/B, and did not dominate archive coverage. No claim of GPT-OSS superiority, real alpha, or live readiness. The result is retained as-is; no post-hoc tuning to force C to win.

## Acceptance mapping

1. Same frozen input/genome/seed → same result/hash: covered by deterministic genome/evaluation/trial/engine/experiment tests.
2. Invalid types/cycles/future data/NaN/Inf/budget/unknown mutation/duplicate receipt rejected: NE01/NE02/NE04/NE05/NE07 tests.
3. Parent immutable; children inherit no performance/KTB/Paper/Live qualification: NE03/NE04/NE06 tests and genome/candidate design.
4. Resume equals complete; parallel equals serial: NE07 tests; experiment/checkpoint engine uses same path.
5. Real data absent → synthetic/UNKNOWN only, no real alpha claim: experiment report explicitly says synthetic test double, GPT network/tokens 0.
6. Focused tests + full test/vet/build + race: KTB passed on Linux; race specifically on `strategy/kilne`.
7. Exact base/head/tree, changed files, exit codes, race output, experiment report, independent KTB receipt: see this report and KTB receipt.

## Known limitations / holds

- GPT-OSS is a deterministic test double in the synthetic experiment; no real GPT-OSS call was made or token/time inference measured. Real KHS/KRA/Paper integrations remain contract-only and HOLD.
- KHS/KRA/Paper real data/nodes were not executed by KIL-NE v0; no real historical or forward evidence is claimed.
- KIL-NE v0 is research-only; no live account, order, deployment, risk-parameter, main-branch or existing-whitelist change.
- `split_firewall` audit defect was not copied; a stricter firewall lives in `kilne`.
- Shared `architecture.Rules` got one isolated package rule (`strategy/kilne`, no core imports); no shared strategy registry/task whitelist changed.
