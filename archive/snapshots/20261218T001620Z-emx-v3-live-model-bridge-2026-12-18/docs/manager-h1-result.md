# H1 LongTrend Research Result — 2026-12-17

## Experiment

Hypothesis: a 1D/4h trend-aligned, 4h Donchian breakout, 2×ATR4h initial stop,
2.5×ATR4h trailing stop, no fixed TP, no pyramid strategy has positive OOS
expectancy after fees, slippage, and funding.

Protocol:

- symbols: BTCUSDT, ETHUSDT;
- data: Binance USD-M closed 1D/4h bars, 2020-01-01 to 2024-12-31
  (requested 2019 start; available bars begin 2020-01-01);
- 70% development / 30% test, test set opened only for the final metrics;
- fee: 7 bps per side; funding rates included;
- risk per trade: 2% of equity; no pyramid; max leverage/tail caps applied;
- no 15m/5m, no model;
- code: `backend/emx_kernel/longterm/research.py`
  (`test_longterm_research.py` 5/5).

## Results

| Metric | BTC OOS | ETH OOS |
|---|---:|---:|
| Trades | 59 | 60 |
| Expectancy (R) | **+0.1175** | **−0.2675** |
| 95% bootstrap CI | **[−0.1236, +0.3443]** | **[−0.4407, −0.1197]** |
| Profit factor | 1.271 | 0.388 |
| Max drawdown | 14.79% | 30.87% |
| Average hold | 1.83 days | 1.50 days |
| Fees | 69.49 | 54.91 |
| Funding | 42.32 | 27.24 |

Full-sample:

- BTC: 177 trades, expectancy +0.0884R, max DD 28.91%;
- ETH: 173 trades, expectancy −0.0284R, max DD 45.06%.

## Verdict

**H1 did not pass.**

Reasons:

1. BTC OOS expectancy is positive but its 95% CI includes zero;
2. ETH OOS expectancy is negative and the CI is below zero;
3. each symbol has fewer than 100 OOS trades;
4. average holding is about 1.5–1.8 days, not the intended multi-day-to-week
   long-term profile; the current exit logic is de facto medium-term;
5. no evidence that the proposed long-horizon trend system is robust.

Per pre-registration, we do **not** adjust parameters on this test set and do
not build LongTrendEngine on this result.

## Next decision

H1 is information, not a failure to patch. A future H2 must be a new
pre-registered hypothesis with a fresh untouched holdout (for example
2025-2026 data) and must explain why its holding-period and exit profile is
genuinely long-term. Do not add filters to rescue H1.

No LongTrendEngine, no 15m/5m execution, no model, no live execution.
