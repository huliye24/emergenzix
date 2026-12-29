# Reho E01 · Conditional Dynamical Scenario Experiment — sealed results

Date: 2026-12-29. Status: **synthetic-only, CPU-only, pre-registered v1.0**.  
Preregistration SHA-256: `8ee86970c93756598e48b48b386178bd5a5e4e8afc1fcb6649454e362879c36b`.  
Code commit: `1abe0e5e5b2f9a49a8c08d48a97a1dd45fd5b31f` (`research/historical/reho_e01.py`, tests `test_reho_e01.py`).  
Dataset digest: `e4aecc0f5d8eeaa81f37dbf0bfea14aa03a8db3ff6b736e0a40364d8a37e8af3`.  
Frozen model digest: `e3c1f3af98c762f190e070a1511d2b887b8597fd640225698b7c23285fb0975b`.  
Freeze manifest: `374552400c1a870cfeeaf18f23e9b74c417fc4ec46af24d5a92008241137f238`.  
Results file SHA-256: `0c1909c06a85f2487a91a1634e90b433f8ca9d0dcd1b6358da0e0d39c13e0a0e`.

## Design executed as pre-registered

- Six synthetic worlds: E01-A (slow/low), E01-B (slow/high), E01-C (fast/low), E01-D (fast/high), NEG-NP (no persistence), NEG-NSI (no state information).
- 32 independent 256-step trajectories per world; 16 train / 8 validation / 8 sealed test; no re-splitting.
- 12 origins per trajectory (`t=64,80,...,240`); context 64 past increments; 64 scenarios x 16 future steps.
- A: Gaussian random-walk baseline fitted on training increments.
- B: empirical 16-step path baseline sampled from training trajectory windows.
- C: unsupervised 2-state tied-variance Gaussian HMM; Baum-Welch on training observations only; six fixed initializations; highest training log-likelihood retained; causal forward filter uses only the 64-step context; scenarios follow fitted transition/emission.
- Reference: true current state and true mechanism; numerical check only, excluded from ranking.
- Path Energy Score uses the Euclidean norm over relative cumulative future paths with the unbiased pair term. 90% intervals are empirical 5th-95th percentiles across 64 scenarios. State-transition Brier is for “at least one switch in the next h steps”, averaged over h=1..16.

## Sealed-test results

| World | ES A | ES B | ES C | ES REF | C vs B gain | C wins | failure any | failure (<5%) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| E01-A | 23.6627 | 19.9864 | 13.6362 | 13.5958 | **+31.77%** | **8/8** | 0.0% | 0.0% |
| E01-B | 29.4713 | 28.9917 | 26.1202 | 23.2274 | +9.90% | 7/8 | 12.5% | 50.0% |
| E01-C | 15.0000 | 14.2826 | 14.1999 | 13.6744 | +0.58% | 4/8 | 50.0% | 87.5% |
| E01-D | 22.7589 | 23.4118 | 22.8662 | 22.6084 | +2.33% | 6/8 | 25.0% | 75.0% |
| NEG-NP | 9.5799 | 9.7150 | 9.7107 | 9.7173 | +0.04% | 6/8 | 25.0% | 87.5% |
| NEG-NSI | 7.1978 | 7.1028 | 7.1764 | 7.1424 | -1.04% | 2/8 | 75.0% | 100.0% |

Primary hypothesis (E01-A: gain >= 5% and wins >= 6/8): **PASS**.  
Negative controls: neither meets the stable false-advantage rule (NEG-NP gain +0.04%; NEG-NSI gain -1.04%).

Coverage/width and Brier:

| World | C coverage | C width | B coverage | B width | C Brier | REF Brier |
|---|---:|---:|---:|---:|---:|---:|
| E01-A | 85.74% | 16.363 | 83.92% | 19.506 | 0.1772 | 0.1717 |
| E01-B | 85.68% | 30.588 | 85.29% | 33.005 | 0.1480 | 0.1437 |
| E01-C | 86.46% | 16.519 | 88.41% | 16.896 | 0.1793 | 0.1791 |
| E01-D | 88.74% | 28.354 | 87.76% | 28.464 | 0.1970 | 0.1855 |
| NEG-NP | 85.55% | 11.298 | 86.46% | 11.502 | 0.0457 | 0.0462 |
| NEG-NSI | 86.78% | 8.614 | 85.03% | 8.367 | 0.7767 | 0.1265 |

## Validation to sealed

| World | Validation gain | Validation wins | Sealed gain | Sealed wins |
|---|---:|---:|---:|---:|
| E01-A | 30.81% | 8/8 | 31.77% | 8/8 |
| E01-B | 5.16% | 5/8 | 9.90% | 7/8 |
| E01-C | 5.00% | 6/8 | 0.58% | 4/8 |
| E01-D | -1.01% | 4/8 | 2.33% | 6/8 |
| NEG-NP | -0.08% | 3/8 | +0.04% | 6/8 |
| NEG-NSI | -1.47% | 3/8 | -1.04% | 2/8 |

## Interpretation and negative evidence

- E01-A supports conditional state-aware scenario generation when switching is slow and noise is low: the HMM fitted from observations approaches the oracle-state reference and improves all 8 sealed trajectories.
- The advantage is fragile under fast switching (E01-C: +0.58%, 4/8 wins) and high noise (E01-B: 50% of trajectories below the 5% target; E01-D: 75% below).
- E01-C validation looked positive (+5.00%, 6/8) but did not replicate in sealed test; E01-D changed sign on the point estimate. Single validation runs must not be used as final evidence.
- NEG-NP wins 6/8 trajectories despite +0.04% mean gain; win count alone is misleading.
- NEG-NSI exposes severe miscalibration: C fits two small-mean states (about ±0.25) to zero-mean noise and gets transition Brier 0.7767 versus 0.1265 for the reference. E01-D EM reaches the 500-iteration cap and estimates asymmetric transitions.
- Synthetic-only, one mechanism family, one dataset seed family; no real market data, no GPU training, no external replication. Real data and wave/Chronos work remain HOLD.

## Compute and deviations

Local Windows CPU, single Python process, Python 3.12.14, NumPy 2.3.5, no GPU.  
Completed vectorized run: develop 187.248 s + sealed test 5.031 s = 192.279 s wall (registered budget 300 s).  
An earlier non-vectorized EM implementation exceeded the budget during develop before validation/freeze; it was stopped and the same Baum-Welch mathematics was vectorized. No sealed data were opened and no metric/parameter/seed/split changed. Seven focused unit tests pass.

## Artifacts

- Preregistration: `docs/research/REHO_E01_PREREGISTRATION.md` (commit `8ae8b0c5`).
- Code/tests: `research/historical/reho_e01.py`, `research/historical/test_reho_e01.py`.
- Local delivery: Excel workbook, four MATLAB figures, working paper PDF and Chinese work report under the E01 research workspace; raw run JSON and per-origin CSV files are retained.
