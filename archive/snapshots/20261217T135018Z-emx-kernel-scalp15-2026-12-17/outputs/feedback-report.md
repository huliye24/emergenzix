# Feedback System v1 — 4h V3 Decision Dataset (2026-11-17 → 2026-12-17)

## What was built

- `backend/emergenzix_api/feedback.py`
  - forward labels from the entry bar: MFE/MAE in R, stop-hit, 1R/2R/4R hit flags, raw return, net return after fees;
  - `append_jsonl` logger for future decisions;
  - summary helper.
- `scripts/build_feedback_dataset.py`
  - 4-symbol, 4h V3 replay (WDCUSDT, STXXUSDT, BTCUSDT, ETHUSDT);
  - records every 4h bar, including **NO_TRADE** (no survivorship bias);
  - features: trend/slope, wave, E/E slope, V2 low/mid/high, v_state, price position, web state/support/resistance, 3×15m confirmation, 4h ATR/ATR%, V3 long/short grades;
  - labels: both long and short candidates from next 4h open with standardized R=3.5% of entry; main horizon 5 days (30×4h) plus 24h labels; 7 bps per side.
- Outputs:
  - `data/research/feedback/decisions_4h.jsonl`
  - `data/research/feedback/summary.json`
  - local copies: `outputs/decisions_4h.jsonl`, `outputs/feedback-summary.json`.

## Dataset summary

- Period: 2026-11-17 12:00 UTC → 2026-12-17 08:00 UTC
- Rows: **716** (179 per symbol)
- A/B signal rows: **20** total; most rows are NO_TRADE by design.
- Unit tests: `test_feedback.py` 4/4 pass.

## A/B signal label snapshot (5-day horizon, small sample — do not overfit)

| Symbol | Signal | n | Directional 1R hit | Directional 2R hit |
|---|---|---:|---:|---:|
| BTCUSDT | SHORT_B | 7 | 100% | 86% |
| ETHUSDT | SHORT_B | 2 | 100% | 100% |
| STXXUSDT | SHORT_B | 4 | 25% | 25% |
| WDCUSDT | LONG_B | 4 | 75% | 50% |
| STXXUSDT | LONG_B | 2 | 50% | 50% |
| STXXUSDT | LONG_A | 1 | 0% | 0% |

- Sample sizes are tiny; these numbers are for feedback monitoring, not proof of edge.
- 24h labels are also stored; 5-day labels are the main swing horizon.
- 15m OI/top-ratio history is only ~5 days; a 15m decision dataset/logger is not yet built.

## Next iteration steps

1. Add a 15m decision logger with its own labels (R = 1.5×ATR15m; 4h trend alignment; 5 batches/2% risk).
2. Wire `append_jsonl` into the live paper/filter loop so every future candidate and model opinion is captured.
3. Split the dataset into train / validation / out-of-sample by time; train a simple meta-labeling baseline (entry quality and exit continuation) and compare against the rule baseline.
4. Only promote rule/model changes after out-of-sample improvement; keep model advisory and risk engine authoritative.
