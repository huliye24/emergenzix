# Entry-Level Model Risk Brake (Core Fix)

## Problem

Day8 and day14 restarts both had a deterministic 4h short setup while the guarded
model said **EXIT (confidence 0.8)** at the candidate checkpoint. The risk engine
entered anyway because v4 treated the model as advisory only. Both trades stopped
out (-133.57 and -121.95 USDT).

The model watch/brake added earlier only covered an **already-open position**. It
did not cover the entry decision.

## Fix

`backend/emergenzix_api/model_brake.py` now has `evaluate_entry_model_brake(...)`:

- `EXIT`, `RISK_EXIT_STOP`, `HIGH_RISK`, `RISK_BLOCK_NEW_ADDS` with confidence ≥0.70:
  **block the entry** (risk_fraction 0);
- `REDUCE` with confidence ≥0.70: **allow entry at 50% of planned risk**;
- `HOLD`, `ENTER_SHORT`, `ENTER_LONG`, `ADD`: model cannot authorize an entry;
  deterministic rules decide and the planned risk is unchanged;
- confidence <0.70: no model brake; deterministic rule applies;
- model can never open, add, increase risk, change stop/leverage, or affect live orders.

## Integration rule for future paper entries

After the deterministic v4 setup is found and the guarded model call returns a
validation result, call `evaluate_entry_model_brake(validation["effective_action"],
confidence)`:

- `allow_entry == false`: log `ENTRY_BLOCKED_MODEL_RISK`, do not open;
- `risk_fraction == 0.5`: use half the planned 8% risk for this paper entry;
- otherwise: execute normal deterministic paper entry with normal risk checks.

## Validation

- Tests: `backend/tests/test_model_brake.py` 10/10 (including entry cases)
- Historical counter-check: the rule would have blocked both day8 and day14
  entries because both model checkpoints returned EXIT 0.8.
- Status: paper/research only; live untouched; hard stop independent.
