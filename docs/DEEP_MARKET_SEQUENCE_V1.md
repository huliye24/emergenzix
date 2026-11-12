# Deep market sequence research v1

**Status:** implemented and run on the Ningxia A10G on 2026-11-12. This is a
separate supervised research experiment, not a replacement for BRLA-G2's
PAPER PPO campaign or a trading signal.

## Input and isolation

The GPU snapshot contains exactly 30 immutable public Parquet files: BTC,
ETH, and BNB, monthly from 2025-11 through 2026-08. Its collection SHA-256 is
`56a8128b812e0ceebf9c679f7023b79642cccf06c7f5236cd6919d998abb7117`.
No file for 2026-09 or later was copied into the training directory. Features
use the completed candle before each next-candle target. Normalization is
fitted on the TRAIN period ending 2026-06-30; July and August are validation
only. The resulting dataset has 90,495 TRAIN and 23,436 VALID sequences across
BTC/ETH/BNB and 15m/1h/4h. Each sequence has 60 causal time steps and nine
features.

## Model and measured result

The experiment uses a four-layer, eight-head PyTorch Transformer with width
128, regression and direction heads, seed `2026111211`, batch size 256, and a
20-epoch ceiling. Validation MAE early stopping finished after 11 epochs;
the best checkpoint was epoch 6. The best VALID MAE was `0.0017571442` in
fractional-return units, compared with `0.0017590807` for the zero forecast
baseline: an approximately **0.11% relative reduction in MAE**. Best-epoch
direction accuracy was about 52.11%, compared with a 50.64% majority class
baseline. No test period or trading return was scored. The observed validation
gain is small and does not justify model promotion.

The GPU reached 99% computation utilization during training. This is an
instantaneous training-phase observation, not a 24-hour average. The best model
file SHA-256 is
`d13efe666b570bec240655b7225039a2d1557aba006197721eb82bf15871d923`.
The CPU independently checked the copied model and report hashes, source
manifest, partition boundary, training count, and validation metrics.

## Limits and next work

- Validation follows training chronologically but is not a sealed test.
- The training data cover ten months, so model diversity and regime coverage
  remain limited. A longer, quality-gated public-history snapshot is needed
  before increasing architecture size or claiming generalization.
- PyTorch warned that its memory-efficient attention backward kernel can be
  nondeterministic. The seed, source hashes, and artifacts are recorded, but
  bitwise identical retraining is not claimed.
- The experiment has no exchange credentials, position permission, order
  permission, automatic promotion, or LIVE execution path.

GPU run: `/home/ubuntu/emergenzix-training-runs/20261112-deep-sequence-v1`.
CPU audit: `/home/ubuntu/emergenzix-training-runs/20261112-deep-sequence-cpu-audit-v1`.
