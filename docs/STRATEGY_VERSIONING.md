# State64 Ladder — Strategy Naming and Version Registry

**Status:** registry established 2026-12-30 UTC. No production code, approval, leverage or risk setting is changed by this document.

## 1. Canonical identity

| Field | Value |
|---|---|
| Canonical English name | **State64 Ladder** |
| Canonical Chinese name | **State64 阶梯策略** |
| Strategy ID | `state64_ladder` |
| Short code | `S64L` |
| Family | State64 trend/consensus ladder |
| Current installed baseline | **v0.1.0** |
| Current lifecycle | `LIVE` (service installed) |
| Current authority | `HOLD_APPROVAL_EXPIRED` (no new entries) |
| Current validation | `SYNTHETIC_ONLY`; real BTC evidence HOLD |
| Next research candidate | **v0.2.0-rc.1** (A1 reference ledger; not deployed) |

`state64_ladder` preserves the existing repository/strategy identifier. The human-readable canonical name is **State64 Ladder**; do not rename historical files or experiment IDs.

## 2. Boundary between strategy and research models

The trading strategy is the decision, risk and execution system. **Reho / Jiangliu and Chronos are research models outside the strategy**, used to study state representation, transitions, persistence, hypothesis invalidation and probabilistic paths.

- They do not get their own live order, approval or risk budget.
- A research model may propose a feature or signal, but it does not change the strategy version until it is validated and accepted through the owner gate.
- If a research feature becomes part of the strategy, it enters as a new strategy version (usually MINOR or MAJOR), with its own frozen evidence.
- A research experiment ID (A0/A1/B/C/D/E, SN50, SN8) is not a strategy version.
- The current A1 corrected ledger is a **research candidate**, not a production ledger.

## 3. Version number rules

Use semantic versioning for the strategy itself: `vMAJOR.MINOR.PATCH`, optionally `-rc.N` for candidates.

- **MAJOR:** changes the economic thesis, state semantics, instrument behavior, risk model or position/exit architecture so results are not directly comparable; or an incompatible data/execution contract.
- **MINOR:** a validated, compatible behavior change: new asset/plan, new entry/exit rule, feature addition, risk-control change, or adoption of a research signal.
- **PATCH:** implementation-only fix that preserves the intended strategy semantics (logging, exact arithmetic, deterministic replay, observability). A fix that changes trades, risk, exits or sizing is **not** merely a patch; it is MINOR or MAJOR.
- **`-rc.N`:** candidate frozen for review; not live authority; may be rejected or withdrawn.
- Once a version is recorded, its definition and evidence are immutable. Do not edit old versions; create a new version that supersedes it.
- A retry, seed change, parameter grid, model run or experiment ID does not itself create a new strategy version.

## 4. Required version record

Each version is stored as JSON under `research/strategy_versions/state64_ladder/`:

- `strategy_id`, canonical names, short code, version, parent;
- lifecycle and authority status (LIVE / HOLD / PAPER / RESEARCH / CANDIDATE / RETIRED);
- source file hashes, config hash, baseline ZIP hash;
- exact changed rules and risk-model changes;
- data/evidence provenance (KTB/KHS/paper/owner approval);
- validation result and known limitations;
- approval reference, expiry and rollback target;
- source of truth / experiment links.

The registry is complete only when the record exists and the version is listed in `registry.json`.

## 5. Promotion and rollback

`RESEARCH → CANDIDATE → VALIDATED → PAPER → LIVE_ELIGIBLE → LIVE` still requires the existing gates:

1. frozen data/PIT and rights clearance;
2. KTB independent replay/recalculation;
3. KHS and KTB same-hash checks where required;
4. cost, execution, capital-survival and gap/UNKNOWN tests;
5. owner approval and expiry;
6. paper/shadow evidence where applicable;
7. explicit rollback version.

No automatic promotion, no automatic merge, no live change by AI, and no change to approval/leverage/risk limits without owner action. `HOLD` overrides a positive backtest. A strategy that breaches capital-survival constraints is not promoted even if headline return is higher.

## 6. Change procedure

1. Open a focused research/code change against one strategy version.
2. Freeze inputs and write the new version record as `CANDIDATE`.
3. Run KTB/KHS, cost and survival tests; keep negative results.
4. Review against the baseline version and document the decision.
5. Owner gate for PAPER/LIVE; update `registry.json` and the approval record.
6. Deploy only the approved version; keep the previous version and rollback reference.
7. Monitor; retire or create a new version if evidence degrades.

## 7. Current registry

- `v0.1.0`: installed State64 Ladder baseline (A0 original ledger; approval expired; HOLD).
- `v0.2.0-rc.1`: research candidate with A1 reference ledger (not deployed; synthetic KTB/H01/H02 evidence only).
- No real BTC-F01–F04 or real economic validation is claimed for either version.

See `research/strategy_versions/state64_ladder/registry.json` for the machine-readable record.
