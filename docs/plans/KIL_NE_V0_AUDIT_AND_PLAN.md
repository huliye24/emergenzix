# KIL-NE v0 — Reuse Audit and Phased Implementation Plan

**Base:** `agent/ksl-20261224` @ `bc48f84387fba7ab75b017f4ac0d1ab6871cb58b`, tree `34982e3cade9c528e5860f4855c0fecad8ac9b0c`  
**Branch:** `research/kil-ne-v0` (isolated worktree)  
**Scope:** pure-Go offline KIL-NE v0; no main, live, account, deployment or shared whitelist/registry changes.

## 1. Actual reuse audit (committed code only; stubs not trusted)

| File | Observed implementation | Reusable part | Defect / boundary | Decision |
|---|---|---|---|---|
| `platform/core/strategy/evolution_189_root.go` | Explicit stub; validates parent/child research motivation and restricted metric fields | Child-parent isolation / non-inheritance concept | Stub; no genome, generation, hashing, structure or runtime | Do **not** import; implement genome lineage/non-inheritance in `kilne` |
| `platform/core/strategy/motif_search.go` | Deterministic single-transition table mutation, empty-table reject | Deterministic seed/generation/attempt mutation idea; sorted tie handling | Transition table only; no typed DAG/weights/budget/dedup | Concept only; implement typed operators |
| `platform/core/strategy/trial_ledger.go` | In-memory proposal/attempt budget ledger with idempotent UID checks and gap detection | Idempotent budget/accounting semantics | `eventKind` unexported (external `Replay` cannot construct events); no genome/data/split/cost/tree binding or persistence | Do **not** import; build `TrialRegistry` with stronger binding and serializable records |
| `platform/core/strategy/split_firewall.go` | Checks label windows, duplicates and `SnapshotAvailable <= LabelWindow.End` | Split uniqueness/overlap concept | **M0 defect:** allows a snapshot to become available after `DecisionTime` as long as before label end; `DecisionTime` is not used for availability. This permits lookahead. | Do **not** reuse; implement strict `SnapshotAvailable <= DecisionTime` gate and regression test |
| `platform/core/strategy/loop_contract.go` | Basic loop contract validation and stage vocabulary | Stage/result vocabulary, duplicate parent/evidence rejection | `StageApprovedLive` is declared but rejected by `validate`; `DataCutoff` not checked against observations; no per-node binding | Concept only; NE08 uses typed request/receipt binding |
| `platform/core/strategy/ksl_negative_archive.go` | In-memory append-only negative archive by ID@version | Outcome taxonomy and retention of failures | In-memory; one record per ID/version; no trial/result/lineage persistence | Concept only; trial registry/archive preserve all failures |
| `platform/core/ktb/kil_trial_key.go` | Deterministic sorted JSON key over run/fixture/args/concurrency/seed/test | Canonical key/hash idea | No genome SHA, data hash, split, cost/risk version, tested tree/evaluator binding | Do **not** rely on it for NE05 binding; define stronger `TrialBinding` hash |

### Decision-time data rule

KIL-NE evaluation must enforce:

```text
feature/observation KnownAt/SnapshotAvailable <= DecisionTime
```

not merely `<= LabelWindow.End`. A snapshot available after the decision but
before the label ends is future data and must be rejected. Missing or
unavailable features produce explicit `UNKNOWN/ABSTAIN`, never fabricated zeros
or future-filled values.

### Dependency/package boundary

- New isolated package: `platform/core/strategy/kilne`.
- Go 1.22 stdlib only; no network, `os/exec`, exchange SDK, live/paper/runtime
  imports or arbitrary code loading.
- No changes to shared strategy registration tables, task whitelist, main,
  live services, risk parameters, account/credentials or deployment.
- Existing `strategy` package is not modified; contracts are deliberately
  implemented in `kilne` because the audited implementations are stubs,
  in-memory-only, or fail the stricter decision-time/identity requirements.

## 2. Phased implementation plan

1. **NE01 Typed Genome** — immutable schema, typed DAG nodes/edges, bounded
   structure/weights, fixed outputs (direction/confidence/abstain), feature
   requirements, canonical serialization + SHA-256, cycle/unknown/nonfinite/
   structure-limit rejection. Tests first.
2. **NE02 Graph Evaluator** — deterministic forward evaluation over
   caller-supplied frozen feature snapshots; strict `KnownAt <= DecisionTime`;
   explicit missing/UNKNOWN/ABSTAIN; finite checks; no scripts/network.
3. **NE03 NeuroEvolution Operators** — deterministic weight/bias/activation/
   feature/structural mutations, simplification, bounded homologous crossover,
   parent preservation, dedup/invalid rejection; v0 feed-forward only.
4. **NE04 GPT-OSS Mutation Protocol** — strict `kil-ne-mutation.v0` JSON decoder,
   allowed operations/fields, parent hash/budget/identity validation, audit
   record including model/prompt/raw proposal hash and accept/reject reason.
5. **NE05 Experiment Registration & Fitness** — binding trial IDs, search/
   rolling/sealed split firewall (decision-time correctness), all-attempt
   registration including failures/empty, multi-objective fitness vector,
   hard risk/sample/cost/nonfinite gates before ranking, sealed-test isolation.
6. **NE06 Selection & Diversity** — Pareto non-dominated sorting/ranks,
   MAP-Elites behavior buckets, deterministic tie-break/evictions, negative/
   failed retention; children inherit no results/qualification.
7. **NE07 Generation Engine** — deterministic/replayable multi-generation loop,
   register-before-evaluate, dedup, budget, parallel-vs-serial equivalence,
   checkpoint/resume, duplicate/missing receipt verification, failure closure.
8. **NE08 Feedback & Node Contracts** — typed KHS/KRA/Paper/KTB request/receipt
   bindings (genome/trial/data/cost/cutoff/tree), failure classification,
   HOLD on version mismatch/missing receipt, offline Paper account contract
   only, KTB independent and immutable to KIL.

### Acceptance gates

- Same frozen input/genome/seed → identical result/evidence hash.
- Invalid types, cycles, future data, NaN/Inf, budget excess, unknown mutations
  and duplicate receipts rejected.
- Parent genomes immutable; children inherit no performance/qualification.
- Resume equals uninterrupted run; parallel selection equals serial.
- Synthetic/UNKNOWN when real evidence absent; no real-alpha claim.
- `go test -count=1 ./...`, `go vet ./...`, `go build ./...`, applicable
  `go test -race ./strategy/kilne`.
- Three-arm synthetic experiment (random search / typed neuroevolution /
  typed neuroevolution + structured mutation test double), equal budget
  32 candidates × 10 generations × 8 seeds, with full report/lineage.
- Exact base/head/tree, changed files, exit codes, race report, experiment
  report and independent KTB receipt; KTB/unit tests are not strategy validation.

## 3. Status

- [x] Reuse audit
- [x] NE01–NE08 (isolated `strategy/kilne`, pure stdlib)
- [x] Three-arm synthetic experiment (32×10×8, evidence `ebc3f6e4…`)
- [x] Full checks + independent KTB (Linux; race passed)
- [x] Delivery report: `docs/plans/KIL_NE_V0_REPORT.md`
- [ ] Real KHS/KRA/Paper node integration — HOLD, contract-only in v0; no real evidence claimed
