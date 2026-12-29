# Reho · R01 and R02 offline evidence

29 December 2026. Refs #1546, #1547 and #1553. **Synthetic only. Real financial validation remains HOLD.**

## R02 · Can the filter tell which state is active now?

[Locked design](REHO_R02.md) at 458a951. Five CPU shards evaluated 320 new
trajectories per condition. The sixth CPU (KTB) used an independent scalar
algorithm to reconstruct every label and posterior at 143,360 scored steps.
Maximum probability difference was 6.56e-15 or less. A separate A10G used
batched float64 CUDA and matched the CPU aggregate direction accuracy,
four-state accuracy and Brier score within 1e-9. No rows were discarded.

| Environment | Method | Direction accuracy | Direction Brier ↓ | Direction switches per step |
|---|---|---:|---:|---:|
| Nominal | 16-step sign | 79.58% | 0.20421 | 5.02% |
| Nominal | Current observation alone | 69.67% | 0.20534 | 40.90% |
| Nominal | Online HMM | 84.85% | 0.10811 | 6.98% |
| Faster switching + higher noise | 16-step sign | 59.93% | 0.40070 | 9.52% |
| Faster switching + higher noise | Current observation alone | 63.66% | 0.23512 | 46.61% |
| Faster switching + higher noise | Online HMM | 64.90% | 0.23575 | 13.26% |

The paired gain over the 16-step rule was **5.27 percentage points**
(95% path bootstrap interval 4.79 to 5.73) and **4.97 points** under stress
(4.51 to 5.44). Both meet the preregistered criterion for current direction.
The threshold produces a hard decision, so its Brier score is its error rate.

Joint direction and noise-state accuracy dropped from 79.36% to 45.64%.
Under stress the HMM gained 1.23 points of direction accuracy over the
memoryless method but its Brier score was slightly worse. The simulation
changes switching and noise together. It does not identify which caused the
drop. Supervised training saw synthetic labels, and model and generator
share a Gaussian Markov structure. These are favorable conditions.
Current-state estimates say nothing directly about next-period returns.

## Chronos-2 · engineering feasibility

The other A10G used the registered local checkpoint and completed eight
full-parameter updates on 32 separate trajectories. All 170 named parameter
tensors changed. The original checkpoint stayed byte-identical.

| Run | Observation |
|---|---|
| Default mixed precision | Reload failed the 1e-5 tolerance. Instrumented repeat measured 0.68149567 maximum difference despite matching saved tensors. |
| Explicit FP32 with BF16, FP16 and TF32 disabled | 12.05 s, 2.49 GiB peak PyTorch reserved memory, zero reload error. A fresh process also reproduced all 576 forecasts exactly. |

The precision change fixed this check. The individual cause was not isolated.
No thresholds, seeds or data splits were changed. KTB independently scored
16 paths × 12 horizons × 3 quantiles. Mean pinball loss was 2.024989 before
and 2.013983 after. The same engineering holdout was reused for debugging.
Do not use that difference as evidence of generalization or superiority.
KTB did not rerun GPU training. Tested stack was chronos-forecasting 3.0.0,
torch 2.15.0, transformers 5.22.1 and accelerate 1.15.0.

**Decision** — Chronos-2 qualifies as a candidate trainable backbone.
Keep Chronos-3 frozen as a separate reference. A future A/B/C/D comparison
requires the same initialization for all four arms, a licensed held-out
financial benchmark and validated wave trajectories.

## R01 · earlier baseline

[S1 protocol](REHO_R01_PILOT.md) at e7221e9, implementation 0b00b16.
On 128 unseen synthetic trajectories, endpoint loss at step 12 increased
from 2.9276 (16 steps) to 2.9395 (4/16/64 steps). The 95% paired interval
for the loss difference was [-0.0468, +0.0680]. The expansion criterion
failed. Historical quantiles scored 2.9219 and frozen Chronos-3 scored
2.7002. These numbers cannot be ranked against the S2 training check,
which uses different paths, contexts and horizons.

## Reproduction

Use an isolated directory with the scripts from research/historical on
Python 3.12. Run S2 in a new directory each time. The state filter and
scalar validation need only the standard library. R01 tests also need NumPy.

~~~bash
python -B -m unittest test_reho_r01 test_reho_r02
for i in 0 1 2 3 4; do python -B reho_r02.py "$i" || exit 1; done
python -B reho_r02_verify.py > summary.json
~~~

Only in a reserved offline GPU slot with the existing lab mutex and time
budgets enforced, run the CUDA check and the fit check separately.
Set CHECKPOINT to the verified local directory named by its full revision.

~~~bash
python -B reho_r02_cuda.py
HF_HUB_OFFLINE=1 TRANSFORMERS_OFFLINE=1 python -B reho_r02_fit.py "$CHECKPOINT"
python -B reho_r02_verify.py --fit
~~~

No private runtime logs, raw market data, trained weights or account
identifiers are published. Evidence is held in separate run manifests.
No automatic write to RDAP/KIL, promotion, serving or trading is claimed.

## Dot follow-up

Track #1547 and #1553 against this evidence. Before any new experiment,
register fresh trajectories and a 2 × 2 test separating switching speed
from noise amplitude. Report direction, four-state recovery, calibration,
and error around actual transitions separately. Keep the S2 test set
closed to tuning. Retain failed replications and leave real data on HOLD
until source rights and actual availability are established.
