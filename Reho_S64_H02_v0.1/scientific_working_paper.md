# Learning Market Dynamics under Capital Survival Constraints: Integrating Temporal Foundation Models with State-Aware Trading Research

**《资本生存约束下的市场动力学学习：时序基础模型与状态感知交易研究的融合》**

**Reho S64-H02 v0.1 — 2026-12-30 UTC**

## Abstract

H02 asks whether the State64 family—A0 original, A1 corrected risk ledger, B Reho-state proxy, C Chronos, D Reho+Chronos, E phase-space kNN baseline—earns information, survives capital constraints, and produces reproducible post-cost incremental economic value. This version reuses the fixed #1582 commit `fab6e7ef` (SN8 V2 / SN50 V2) and H01 synthetic worlds. Four CPU preflight receipts pass: version reuse, SN8 decision/risk clocks, Chronos marginal-vs-joint paths, and SN50 mask=0/action-ledger separation. Real BTC data remain HOLD under D01-A; C/D remain HOLD because E08/E09 are active and no H02 GPU authorization exists; the Reho E08 checkpoint and Jiangliu JL 0.2 simulator are not State64 H02 checkpoints.

Results are synthetic and negative/mixed. SN50 eight-mask training selected mask 3 on VALID, but SEALED did not confirm a feature increment; mask 0 is retained. SN8 synthetic ledgers exercise UTC day-open and <=180s sampling; missing day-open and >180s gaps return incomplete, and real fine-grained trajectories are absent, so complete real SN8 survival is HOLD. H01 final sealed synthetic results remain mixed: B vs A1 Brier improves but economic/tail/trend gains are small or absent; E has better probability scores but worse net wealth. No joint C/D result exists. The answer to the three final questions is: **more information—not independently established; capital survival—synthetic/incomplete and HOLD; net post-cost incremental value—NOT_SUPPORTED.** No promotion, no live whitelist.

## 1. Protocol and four preflight receipts

The protocol is `protocol.md`. Before SN50/SN8 training:

1. **Version reuse:** `fab6e7ef` is an ancestor of the working commit; SN8 V2 (`platform/core/paper/sn8_challenge.go`, `platform/core/risk/sn8_performance.go`) and SN50 V2 (`platform/core/historical/sn50_score.go`, `platform/core/ktb/sn50_comparison.go`) hashes recorded. Receipt `01_version_reuse.json`.
2. **Separate clocks:** Go V2 tests pass; SN8 consumes actual UTC day-open equity and risk snapshots with max 180s; a 181s+ gap returns incomplete; missing day-open returns incomplete; daily/4h decision clocks never replace risk observations. Receipt `02_sn8_clocks.json`.
3. **Marginal vs joint:** (98,98)/(102,102) and (98,102)/(102,98) have identical per-time marginals, but joint below-99 probabilities are 50% and 100%. Chronos marginal quantiles are not joint paths; joint evaluation requires joint path evidence. Receipt `03_chronos_marginal_vs_joint.json`.
4. **SN50 mask=0:** mask 0 reads no State64; mask 1 reads State64; masks 1/2/4 are State64/consensus divergence/funding flow. A same-action ledger change is separated from a corrected decision change. Receipt `04_sn50_mask0_decision.json`.

## 2. H02-0 risk ledger

A0 counts `abs(entry-current_stop)` as open risk even when the protective stop crosses entry; A1 separates remaining risk `max(0, sign*(entry-stop))` and locked profit `max(0, sign*(stop-entry))`. The 9-row long/short/trailing/partial/gap/fill-failure/duplicate fixture has maximum A0-A1 difference 1.0 USDT; KTB recomputes 9/9 rows. BTC daily and ETH 4h State64 semantics are separately verified and not merged (H01 ledger/semantics; H02 ledger-audit). No live code, approval, leverage or production change.

## 3. H02-1 SN50 feature learning

Eight masks 0..7 (bits 1 State64, 2 consensus divergence, 4 funding flow) are fit on H01 pilot TRAIN, temperature-calibrated on CAL, selected on VALID, and evaluated on H01 final SEALED (64 worlds). Predictions target the next valid latent state; horizon 1 bar; decision clock daily/4h; 5 bps/edge assumption.

| mask | sealed Brier daily | sealed Brier 4h | sealed ECE daily | sealed ECE 4h | State64 read |
|---:|---:|---:|---:|---:|---:|
| 0 | 0.6370 | 0.6383 | 0.0035 | 0.0025 | 0 |
| 1 | 0.6360 | 0.6604 | 0.0272 | 0.1070 | 1 |
| 2 | 0.6402 | 0.6403 | 0.0318 | 0.0185 | 0 |
| 3 | 0.6368 | 0.6604 | 0.0254 | 0.1076 | 1 |
| 4 | 0.6374 | 0.6383 | 0.0143 | 0.0025 | 0 |
| 5 | 0.6362 | 0.6604 | 0.0268 | 0.1064 | 1 |
| 6 | 0.6404 | 0.6403 | 0.0342 | 0.0208 | 0 |
| 7 | 0.6370 | 0.6604 | 0.0260 | 0.1071 | 1 |

VALID selected mask 3; SEALED does not confirm it (4h worsens, daily ~flat). Negative controls (time shuffle, delayed feature, label permutation) have similar Brier/logloss; no robust feature increment. **Mask 0 is retained as the simpler reference**; no State64/divergence/flow mask is promoted. Eight-mask heatmap: `figures/H02_Figure_01_sn50_mask_increment_heatmap.png`.

## 4. H02-2 SN8 capital survival

SN8 V2 clock runs on synthetic 2-day UTC paths with 60-second risk observations and UTC day-open equity; missing day-open and a 240-second gap return incomplete. Synthetic survival rates: A0/A1 25.0%, B 26.6%, E 0.0%; incomplete 31–41%; eliminated 36–61%. E has lowest synthetic survival and highest drawdown. Cost stress 0–20 bps is small on the synthetic paths and does not change the conclusion. **These are reconstructed synthetic risk ledgers from H01 final aggregate metrics, not actual H01 fine-grained trajectories.** Real SN8 complete survival is HOLD; no interpolation or forward-fill was used. Figures `H02_Figure_05`–`07`.

## 5. H02-3/H02-4 separate evidence and sealed decision

Three evidence panels remain separate:

- **Prediction (SN50):** no robust feature increment; mask 0 retained.
- **Risk (SN8):** synthetic only; real complete survival HOLD; missing day-open/gap incomplete.
- **Economic (H01 final sealed synthetic):** B vs A1 Brier 1.1331 vs 1.2498; net wealth 1.0160 vs 1.0066 (small positive, tail slightly worse); E Brier 0.6039 but net wealth 0.7743. No joint C/D; no real-cost economic increment. No single composite score is used; no promotion.

**Decision:** `NO_PROMOTION`; retain simpler A1/E references; C/D HOLD; real BTC HOLD_D01_A. Future work requires an authorized H02 GPU allocation and official Reho/JL/Chronos checkpoints, real fine-grained SN8 risk trajectories, and D01-A/D01-D rights + same-hash verification. No real BTC-F01–F04.

## Data Availability, Ethics, Funding, Conflicts, AI Disclosure

Data Availability: synthetic worlds and audit metadata only; real BTC data not licensed; source/config not public. Ethics: no human subjects, no exchange/account/order/live operations. Funding: no external funding. Conflicts: none known. AI Disclosure: AI assisted code audit, synthetic experiments and writing; all computations are reproducible from the scripts and manifests.
