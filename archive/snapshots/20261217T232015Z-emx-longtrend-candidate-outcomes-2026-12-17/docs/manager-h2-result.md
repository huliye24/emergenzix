# H2 LongTrend Research Result — 2026-12-17

## Hypothesis

H1 failed with 4h-flip exits and avg hold ~1.5-1.8 days. H2 changes one structural
variable: no 4h trend-flip exit; exit only on 1D trend flip, hard stop, or
2.5×ATR4h trailing stop. No fixed TP, no pyramid, no model, no 15m/5m.

Fresh holdout: 2025-01-01 to 2026-12-15 (not used in H1's 2020-2024 test).
H2 uses 2020-2024 as development.

## Results (OOS 2025-2026)

| Metric | BTC | ETH |
|---|---:|---:|
| Trades | 59 | 62 |
| Expectancy (R) | **−0.0746** | **+0.1006** |
| 95% bootstrap CI | **[−0.2130, +0.1139]** | **[−0.1161, +0.4957]** |
| Profit factor | 0.847 | 1.253 |
| Max drawdown | 18.48% | 12.82% |
| Average hold | 1.42 days | 1.82 days |

## Verdict

H2 **did not pass**:

- BTC OOS negative and CI includes zero;
- ETH positive but CI includes zero;
- both test sets have fewer than 100 trades;
- average holding is still ~1.4–1.8 days despite removing the 4h flip. The 2.5×ATR4h
  trailing stop and 4h breakout structure still produce a medium-term, not
  long-term, holding profile;
- no evidence that the long-horizon trend edge is real under costs and funding.

No LongTrendEngine. No 15m/5m execution. No model. No live. Do not tune on this
holdout; a future H3 would need a genuinely new hypothesis and untouched data.

## Archive

- code: `backend/emx_kernel/longterm/research.py`, `scripts/emx_longtrend_h2.py`
- outputs: `outputs/emx-longtrend-h2/summary.json` and trades
- commit: see git log for `H2` record
