# Model Deep Review (Analyst + Critic)

## Purpose

The deterministic kernel answers "what rules say"; the model must additionally answer
"what is the argument, what is the counter-argument, what would falsify it". This is
review, not execution: the model still cannot set quantity, stop, leverage, or place orders.

## Process (two passes, sequenced)

1. **Analyst** sees a bounded evidence pack (latest bars, signals, position, risk,
   risk policy) and returns:
   - market thesis
   - evidence for / evidence against
   - main risk / black-swan scenario
   - agreement with deterministic decision (AGREE/DISAGREE/UNCERTAIN)
   - risk stance (NORMAL/REDUCE/BLOCK)
   - confidence, missing information, what would change its mind
2. **Critic** sees the analyst output and evidence and returns:
   - fatal flaw
   - counter-scenario
   - final risk stance (NORMAL/REDUCE/BLOCK)
   - confidence, what would change its mind

Final stance = most restrictive of Analyst/Critic (NORMAL < REDUCE < BLOCK).
The model can only reduce risk, never increase it. Invalid model output fails safe to
NORMAL and is logged; it never authorizes a trade or overrides a hard stop.

## A10 constraints

- bounded evidence pack: latest 8 bars, latest 5 signals; prompt <= 4000 chars;
- max 512 output tokens per pass, temperature 0.1, timeout 90s;
- one request at a time; two calls per review; no live order path;
- no raw history/depth/secret payloads in prompts.

## Implementation

- `backend/emx_kernel/analyst.py`: `compact_context`, `run_deep_review`
- `scripts/emx_kernel_analyst.py`: run review on a completed day's files
- Tests: `backend/tests/test_emx_analyst.py` 4/4

## Day24 actual review (2026-12-10 12:00 → 12-11 12:00 UTC)

- Analyst: thesis short-term BTC weakness; counter-evidence: price near stop and
  rebound risk; risk stance NORMAL, confidence 0.6, agreement UNCERTAIN;
- Critic: main counter-scenario is a sharp reversal; final risk stance **REDUCE**,
  confidence 0.8;
- Final risk stance: **REDUCE** (most restrictive);
- Report: `outputs/emx-analyst-day24.json`;
- The model review is advisory and was not used to alter existing hard stops,
  existing position, or live orders.

## Status

- Review layer implemented and day24 reviewed.
- Next step: store the review verdict as a pre-day risk input (only reduce/block,
  never authorize) and make the paper step refuse to run without a review when
  configured; 15m/4h historical engines still separate ledgers pending portfolio unification.
