# Reho EE03-A — robust temporal representation, cross-system transfer and selective inference

Independent synthetic study with new worlds (seed base 20270303). EE01 PR #1571 and EE02 PR #1575 are untouched. **All conclusions are synthetic; no real-market, live-order, deployment or financial claim.**

## Status

- **A0 PASS:** EE02 release ZIP SHA256 `3f119d73...`; 130 entries; SHA256SUMS all match; 5 EE02 tests pass; independent CPU recomputation reproduced all primary metrics and reconstructed labels (S01 rows 15,982; S02 15,968; S03 31,905). Historical gap: EE02 pre-freeze code list had 4 files vs 22 final code files.
- **A1 executed:** new S01/S02 96 TRAIN / 48 TUNE / 48 CALIBRATION / 128 SEALED; S03 128 DEV / 128 SEALED; primary L=64, h=16; noise levels N0/0.05/0.10/0.25/0.50 are history-only, with fixed clean future labels and origins; mechanism layers M_mild/M_severe are separate.
- **A2 executed (CPU):** R0, R1, R4; C1 Platt calibration; R5-R4 target Platt adaptation at 16/64/256 labels. **R2/R3/R5-Chronos are HOLD** because there is no explicit new approved GPU window and EE02 release contains no raw embedding cache; E08/E09/JL_CUDA were not preempted.
- **A3 executed (CPU):** U0–U3 with 20% review/abstention budget; all samples scored, fallbacks stay in denominator.

## Sealed decisions

- **H1 NOT SUPPORTED** — S01 N3 R4 vs R1 relative Brier skill 50.7% (95% CI 47.5–53.9%) but S02 AP difference −0.056 fails the pre-registered AP guard; S02 R4 collapses.
- **H2 NOT SUPPORTED** — S03 zero-shot R4 vs R1: S01 R4 probability collapses; S02 relative Brier skill −8.56%. Few-shot R5-R4 also fails (source scores are constant/too weak; target Platt yields uninformative 0.5).
- **H3 NOT SUPPORTED** — at N3 S01 U1 recall 0.890 vs U3 0.866; S02 U3 improves over U1 but not both systems. U2 often over-abstains. Full-sample Brier and review budget are reported.
- Mechanism layers: S01 R4 AP 0.641/0.934 (mild/severe) beats R1; S02 R4 fails (AP 0.017/0.021 vs R1 0.842/0.911). This is negative-transfer evidence, not hidden.

## Files

`PREREGISTRATION_EE03A.md`, `configs/ee03a_v01.yaml`, `data/frozen/`, `scripts/`, `results/`, `figures/`, `matlab/`, `paper/`, `report/`, `repro/`, `outputs/EE03A-20270303/`, and the evidence ZIP. `freeze_ee03a.json` records hashes. Large prediction files and ZIPs are local evidence artifacts; the PR carries code, frozen summaries, figures, workbook, paper/report and receipts.

## Reproduce

```bash
python repro/ee02_manifest.py
python repro/ee02_repro.py
python scripts/simulate_ee03a.py --config configs/ee03a_v01.yaml
python scripts/run_ee03a.py --config configs/ee03a_v01.yaml
python scripts/evaluate_ee03a.py
python scripts/analyze_ee03a.py
python scripts/build_ee03a_artifacts.py
```
