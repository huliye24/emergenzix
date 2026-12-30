# Reho EE03-A v0.2 — causal selective inference and prior-corrected few-shot calibration

**Parent:** EE03-A v0.1 PR #1578, commit d270523642f8c1c414dca20e326fbb06e13afca9, preserved unchanged in the base branch. **New seed:** 20270415; CPU-only; no new GPU job and no preemption of E08/E09/JL_CUDA. All data synthetic.

## Results (new worlds)
- **H1 NOT SUPPORTED.** At N3, V4 missed fraction 0.244 (S01) / 0.868 (S02); random V5 is 0.239 / 0.804. V4 full-sample LogLoss is worse than V2/V3/V5 in S01 and worse than V2/V3 in S02. V0 historical selects the most confident rows (mean |p-0.5|=0.500).
- **H2 SUPPORTED (calibration only).** At 1024 labels, primary seed 20270415, C4 vs C1: Brier improvement 82.9% (S01) / 83.6% (S02), LogLoss 83.9% / 84.0%, bootstrap lower bounds >0, AP and recall unchanged. C1 mean probability 0.1406/0.1388 because the 1024-label balanced attempt has only 144 positives (pi_sample=0.140625); C4 mean 0.00451 against DEV target prevalence 0.004514. Source S01 is constant; AP remains 0.003881/0.004923 and SO1 probability SD ~8.7e-19: prior correction fixes calibration, not ranking.
- **H3 NOT SUPPORTED** because H1 fails.
- C2 natural sampling is UNKNOWN at 16/64 labels (0 positives); C3 is a secondary inverse-weighting check; C5 is a constant base-rate reference.
- A0 EE02 reproduction remains PASS; 4 vs 22 historical code list gap recorded. KTB receipt PASS.
- R2/R3/R5-Chronos remain HOLD; no fabricated Chronos results.

## Red/green
`repro/red_evidence.txt` reproduces U1 direction, global future leakage and balanced-prior failures (3 FAIL). `repro/green_evidence.txt` passes the fixed implementation; tests 4/4.

## Freeze
`PRE_RUN_MANIFEST.json` was written before new data generation and sealed inference. `POST_RUN_MANIFEST.json` is separate and includes results, hashes, KTB receipt and amendment notes; it is not a pre-freeze list. Two implementation fixes occurred during execution: a typo in evaluation unpacking, and missing trajectory/start keys in a generated TUNE intermediate (re-keyed deterministically from data). Predictions, calibration samples, thresholds and model fits were not changed. Both are disclosed in POST_RUN_MANIFEST.

## Deliverables
`paper/`, `report/`, `figures/` (8 MATLAB FIG/PDF/PNG), `outputs/EE03A_V02-20270415/` (PDFs, workbook, evidence ZIP), `results/` (predictions, selection, calibration, decisions), `data/frozen/`, `repro/`.
