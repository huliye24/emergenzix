# Reho QM01 v0.1 Pre-registration

Date: 2026-12-30 UTC. Status: research candidate; synthetic only; historical HOLD.

## Research question

Under identical visible information, costs and risk budget, can a unified State64 + Reho state/duration model improve trend retention and hypothesis-failure loss control over the corrected-ledger State64 baseline A1—without increasing risk, leverage or hidden information?

## Frozen groups

- A0: State64 original action, A0 ledger.
- A1: State64 original action, A1 reference ledger (primary financial baseline).
- B: A1 + Reho HMM posterior (fixed transition/emission fitted on TRAIN).
- C: A1 + duration-aware transition/failure (hazard fitted on TRAIN; failure veto threshold 0.5 preregistered).
- D: A1 + Chronos — HOLD (no H02/H01 GPU authorization; no proxy).
- E: A1 + Reho + Chronos — HOLD.
- F: A1 + phase-space kNN probability baseline (TRAIN library, k=15).
- C0: cash.

## Splits and seeds

New QM01 synthetic worlds only: 4 classes (trend, range, switch, noisy) × 16 = 256 worlds, seeds `1200000 + class*1000 + j*29 + 11`; 32 TRAIN / 16 CAL / 8 VALID / 8 SEALED per class; daily/4h half. H01/H02 sealed worlds are not reused as QM01 independent tests. Model fitting only on TRAIN; CAL reserved for calibration; VALID for candidate diagnosis; SEALED evaluated once.

## Metrics

State Brier, ECE, log loss, accuracy, trend retention, wrong-exit rate; event-ledger final wealth, max drawdown, turnover, fills/rejects/halt; SN50/SN8 panels kept separate. Paired differences by independent world; bootstrap 95% intervals. Primary economic comparison is B/C/F minus A1 on SEALED. A positive result requires a preregistered, repeated, independent-world net advantage without survival/tail deterioration; otherwise NOT_SUPPORTED / INCONCLUSIVE / HOLD. No post-hoc threshold tuning.

## Gates

- D/E Chronos HOLD; no GPU use, no抢占 E08/E09/JL_CUDA.
- Historical stage HOLD under D01-A/D01-D; no real data download or mixing.
- Reference vectors must match MATLAB/Python before synthetic scoring; KTB independent receipt required.
- No real BTC, exchange/account, order, live executor, approval/leverage/risk/production change.
