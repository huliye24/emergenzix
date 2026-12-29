# KIL-DAP v0 DA01: Data First Doctrine

Status: v0 governance document, 2026-12-27. This is a doctrine and task-admission
rule, not a claim that existing assets are complete or profitable. It does not
delete or replace older modules.

## 1. Doctrine

1. **Research output is data, not only code.** Every experiment, decision,
   failure, correction and backtest should leave an immutable, traceable asset
   (or a declared infrastructure reason why it cannot yet be captured).
2. **Existing protocols are the substrate.** Reuse RDAP (Research Data Asset
   Protocol), KHAP (KIL archive/retention), DNE (failure/correction nutrition),
   KDR (refinement/ledger) and the existing KRA/KTB evidence formats. Do not
   build a second catalogue, ingestion service or scheduler.
3. **Unknown is a first-class value.** Missing rights, provenance, cost,
   timestamps or validation are `UNKNOWN`/`HOLD`, never zero and never silently
   replaced with a plausible value.
4. **Real, simulated and synthetic are distinct.** A synthetic fixture never
   becomes a real observation. Claimed evidence needs an independent receipt.
5. **Safety is a gate, not a slogan.** No live credentials, orders, private
   account data, sealed OOS data or unapproved redistribution enter the public
   repository.
6. **No retroactive alpha claims.** A successfully produced asset is not proof
   of profit, causal effect or market value.

## 1.1 Relationship to Quant Model First

Data First defines the research substrate; it does not mean that data collection or pipeline growth is the final objective. Emergenzix's primary research output is a better, independently validated quantitative model.

- Data is the reusable evidence asset.
- Mathematical/statistical models express falsifiable explanations of market behavior.
- Experiments determine whether those explanations survive independent testing.
- AI assists research and bounded implementation; it is not itself proof of a market model.
- Software is accepted when it enables a named data/model/evidence asset or is necessary to operate a validated model.

The canonical research sequence and MATLAB → Python → Go promotion gates are defined in [Quant Model First Doctrine](QUANT_MODEL_FIRST_DOCTRINE.md). This doctrine does not authorize duplicate data infrastructure, speculative model features or automatic trading promotion.

## 2. Existing module map (reuse points)

| Layer | Existing artifact | Reuse rule |
|---|---|---|
| Data identity/rights | RDAP v0.1 docs (`docs/RDAP_V01.md`, `docs/RDAP_SPEC.md`) | Asset/version/hash/rights references; no second protocol |
| Archive/retention | KHAP (`docs/KHAP_SPEC.md`, archive policy) | Storage tiers, lifecycle, keys, restore drills |
| Failure/correction | DNE DN09–DN22 | Negative, correction and metacognition records |
| Refinement | KDR / KIL DATA refinement docs | Quality disposition and lineage |
| Market contract | `docs/KIL_MARKET_DATA_CONTRACT.md` | Time semantics and no-silent-fill rules |
| Source boundary | `docs/KIL_DATA_SOURCE_REGISTRY.md`, `docs/DATA_RIGHTS_POLICY.md` | Rights and allowed use |
| Evidence | KTB reports, KRA verification records | Independent receipt and reproducibility |

The mapping is descriptive: missing implementations remain open work, not
implicitly available because a document names them.

## 3. Task admission rule

A new research task is admitted only when its card states at least one of:

- **Asset output**: the exact immutable asset/data record produced, its owner,
  version, hash/time semantics and acceptance checks; or
- **Necessary infrastructure**: the smallest substrate needed by a named asset
  output, with an explicit reason why existing RDAP/KHAP/DNE/KDR modules cannot
  be used directly.

Tasks that only add another dashboard, duplicate catalogue, sensor framework or
unbounded feature loop are rejected unless they directly unblock an asset
output. P0 precedes P1; P2 requires the relevant data acceptance to exist.

## 4. Task template

```text
ID / priority / owner / program:

Objective:
  Which asset or necessary infrastructure is produced?

Inputs and boundary:
  Caller-supplied frozen synthetic/redacted inputs; protocol reused; prohibited
  data, credentials, live access and tuning sources.

Acceptance:
  - exact output identity/version/hash/time semantics
  - unknown/invalid/failure handling
  - independent reference and adversarial tests
  - whitelist files, gofmt, test/vet/build/KTB evidence

Evidence and status:
  base/head/tree/archive digests; commands and actual exit codes; HOLD reasons
```

## 5. Governance

- Public repo contains code, specs and sanitized/synthetic samples only.
- Real data, credentials, strategy parameters and private labels require
  separate owner authorization and a verified rights receipt.
- No live order authority, deployment, promotion, merge or close is granted by
  this doctrine or by an AI output.
