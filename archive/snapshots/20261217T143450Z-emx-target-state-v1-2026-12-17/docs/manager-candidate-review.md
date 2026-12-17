# Candidate-Bound Pre-Trade Review

## Problem fixed

Day28 used the day27 day-level review as the risk gate. The model never saw the
actual day28 candidate. That was a stale, mis-specified gate, not a decision at the
trade point.

## Contract

At the signal close, before the entry/intent is processed:

1. Build a candidate with deterministic `candidate_id` from
   `symbol|side|reference_ts|entry|stop`.
2. Include the exact candidate in the bounded prompt:
   - entry, stop, R distance, planned qty/risk, planned TP1/TP2/TP4;
   - 4h trend, ATR, setup;
   - invalidation condition;
   - current account state and risk policy;
   - latest 8 bars.
3. Analyst and Critic must return the same `candidate_id`.
4. Any mismatch, invalid JSON, missing ID or model failure fails closed.
5. The gate maps final stance to model brake:
   NORMAL -> no brake; REDUCE -> 50% risk; BLOCK -> block entry/add.
6. Model never sizes, sets stops, changes leverage, or places orders.

## Implementation

- `backend/emx_kernel/candidate_review.py`
  - `make_candidate`, `build_candidate_context`, `run_candidate_review`,
    `evaluate_candidate_gate`;
- `scripts/emx_kernel_forward_loop.py`
  - when flat and a 4h setup appears, computes planned deterministic risk, runs
    candidate review, logs to `emx-forward-candidate-reviews.jsonl`, and passes
    the candidate-bound gate to `PaperEngine`;
  - existing positions/adds still use the latest watcher review for now;
- tests: `backend/tests/test_candidate_review.py` 5/5.

## Actual day28 candidate validation

- candidate_id: `C-8f6b587ffac7a8aa`
- entry 45173.40, stop 46754.47, short, planned risk 2%.
- Analyst: thesis short, cited entry/stop/invalidation; stance NORMAL;
- Critic: fatal flaw "stop too close"; final stance REDUCE;
- Final gate: REDUCE, 50% risk;
- Report: `outputs/emx-candidate-day28.json`.

## Remaining

- Adds are still day-level watcher-gated, not candidate-add-bound.
- Model quality/evaluation (calibration vs deterministic baseline) is still
  unmeasured; this fix only removes the stale-gate defect.
- Forward loop and watcher remain stopped for the reflection; no live orders.
