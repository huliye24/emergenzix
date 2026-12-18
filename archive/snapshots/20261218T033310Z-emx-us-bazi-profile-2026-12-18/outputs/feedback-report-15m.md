# Feedback System v2 — BTC 15m Decision Dataset (2026-11-17 → 2026-12-17)

## What was built

- `scripts/build_feedback_15m.py`:
  - replays every 15m bar with only data available at that time;
  - features: 4h V3 trend/slope/wave/E/E-slope/V2/web, 15m EMA200/slope,
    Donchian20 high/low, ATR/ATR%, 3×5m up/down confirmation, allowed direction;
  - records every bar, including NO_TRADE; both long and short forward labels;
  - labels from next 15m open: R=1.5×ATR15m, MFE/MAE in R, stop hit, 1R/2R hit,
    4h (16 bars) and 24h (96 bars) horizons, 7 bps per side;
  - 15m OI/top history is only ~5 days, so full 15m E/V2 is not included; 4h V3 is the regime filter.

Outputs:
- `data/research/feedback/decisions_15m_btc.jsonl` (local: `outputs/decisions_15m_btc.jsonl`)
- `data/research/feedback/summary_15m_btc.json` (local: `outputs/feedback-summary-15m-btc.json`)

## Dataset summary

- Rows: **2,864** 15m bars
- 4h trend composition: **down 2,849 / range 15 / up 0**
- 15m short signals: **70**; long signals: **0** (4h was never up in this period)
- Short signal labels, 4h horizon (16 bars, R=1.5×ATR15m, net cost 7 bps/边):
  - hit 1R: **61.4%**
  - hit 2R: **40.0%**

## First filter clues (small sample, do not overfit)

| Slice | n | 1R hit | 2R hit |
|---|---:|---:|---:|
| ATR% low half | 36 | 67% | 42% |
| ATR% high half | 34 | 56% | 38% |
| wave normal | 43 | 63% | 37% |
| wave cold | 11 | 64% | 55% |
| wave extreme_cold | 13 | 54% | 31% |
| wave hot | 3 | 67% | 67% |
| price below V2 range | 9 | 67% | 56% |
| price inside V2 range | 61 | 61% | 38% |

Observations to test with more data:
- high 15m ATR% had somewhat lower 1R/2R hit rates than low ATR%;
- extreme_cold 4h wave had lower 2R continuation than cold/normal;
- sample sizes are tiny; none of these are approved rules yet.

## Day 18/19 reminder

- Day 18: strong downtrend, 15m short pyramid worked (+303.18 USDT).
- Day 19: 4h still down but price already deeply extended; 15m short entries were stopped twice (−41.45 USDT).
- Model outputs were ENTER_SHORT both days with confidence 0.8; model did not distinguish continuation from rebound.
- 15m rules should not be promoted live without out-of-sample validation of regime/extension/ATR filters and stop-reentry rules.

## Next iteration

1. Add model action/confidence to 15m feedback rows for future days (historical model calls only exist for selected days).
2. Test pre-registered filters (4h trend strength, distance from 4h EMA200/V2, ATR%, extreme_cold, time since last stop) on 15m labels.
3. Use time-based train/validation/out-of-sample split; simple meta-labeling baseline before any live deployment.
4. Only after consistent OOS improvement, update 15m rules and continue day-by-day paper testing.
