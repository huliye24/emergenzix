# Rolling adds (滚仓) on a hedged pair — NVDA/GOOGL

Status: **research only**. No promotion, no order permission.

- window: 2023-06-01 → 2026-12-10 (evaluation starts 2024-01-02)
- bars: 886 total, 739 evaluated
- data: cache of the Nasdaq fetch

## Schemes

| scheme | return % | annualized % | max DD % | vol % | Sharpe | β QQQ | β SMH | time in % | tranches | first add funded % | max locked % | fees |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| long_only | 67.64 | 19.27 | 32.70 | 21.15 | 0.94 | 0.49 | 0.29 | 64.68 | — | n/a | n/a | 2374.43 |
| fixed_pyramid | 30.33 | 9.45 | 11.74 | 12.90 | 0.76 | 0.26 | 0.17 | 71.31 | — | n/a | n/a | 867.45 |
| roll_cap2_fast | 6.01 | 2.01 | 37.03 | 16.07 | 0.20 | 0.15 | 0.12 | 43.17 | 78 | 1.43 | 21.59 | 10230.30 |
| roll_wide | 0.28 | 0.10 | 28.41 | 12.38 | 0.07 | 0.13 | 0.10 | 43.17 | 19 | 6.97 | 21.82 | 1896.92 |
| roll_cap1 | -12.04 | -4.28 | 32.07 | 10.62 | -0.36 | 0.14 | 0.10 | 46.96 | 52 | 3.19 | 11.59 | 4961.16 |
| roll_cap2_halfbudget | -15.66 | -5.64 | 38.31 | 13.92 | -0.35 | 0.15 | 0.11 | 47.23 | 59 | 3.19 | 13.09 | 5721.47 |
| roll_cap2 | -18.39 | -6.70 | 41.08 | 15.44 | -0.37 | 0.15 | 0.11 | 47.23 | 54 | 3.19 | 18.47 | 6001.77 |
| roll_cap2_fin | -18.45 | -6.72 | 41.10 | 15.44 | -0.37 | 0.15 | 0.11 | 47.23 | 54 | 3.19 | 18.47 | 5999.25 |
| roll_tuned | -19.02 | -6.94 | 37.22 | 14.23 | -0.43 | 0.10 | 0.08 | 40.05 | 30 | 7.42 | 7.42 | 3669.38 |
| roll_cap3 | -27.74 | -10.49 | 49.48 | 20.22 | -0.45 | 0.17 | 0.13 | 47.23 | 57 | 3.19 | 18.47 | 7084.53 |

## Calendar years

| scheme | 2024 | 2025 | 2026 |
|---|---|---|---|
| fixed_pyramid | 32.53 / 10.59 | -3.20 / 8.33 | 1.60 / 5.38 |
| long_only | 62.34 / 17.19 | 3.56 / 29.38 | -0.29 / 13.17 |
| roll_cap1 | 3.24 / 18.57 | -12.79 / 12.79 | -2.29 / 9.70 |
| roll_cap2 | -0.21 / 26.55 | -12.79 / 12.79 | -6.22 / 16.31 |
| roll_cap3 | -9.00 / 35.14 | -12.79 / 12.79 | -8.95 / 19.36 |
| roll_cap2_fin | -0.27 / 26.57 | -12.79 / 12.79 | -6.23 / 16.31 |
| roll_cap2_fast | 29.23 / 21.58 | -8.82 / 10.16 | -10.03 / 17.79 |
| roll_cap2_halfbudget | 4.10 / 22.20 | -12.08 / 12.24 | -7.85 / 15.57 |
| roll_tuned | 4.48 / 18.51 | -7.71 / 7.71 | -16.01 / 19.80 |
| roll_wide | 16.49 / 14.86 | -7.96 / 8.96 | -6.46 / 12.50 |

Cells are `return % / max drawdown %` for that calendar year, each restarted with fresh cash.

## Roll parameters

- require_leg_trends: False
- exit_on_regime: False
- entry_band: 0.0
- initial_weight: 0.5
- stop_unit: 0.02
- trail_ratio: 0.5
- review_bars: 5
- max_tranches: 6
- add_spacing: 1.0
- profit_budget_fraction: 1.0
- campaign_drawdown: 0.08
- gross_cap: 2.0

## Rules taken from the repository records

- First tranche spends principal risk; later tranches spend only max(0, locked profit - open risk).
- Each tranche carries its own stop, entry and review clock, so exits are partial.
- The first review may only reduce risk; a second independent advance may cross entry and lock profit.
- Adds need a new spread pivot at least one stop unit above the previous add.
- An 8% equity drawdown from the campaign peak ends the campaign.

## Limits

- Daily closes only; the repository records use 15-minute bars with 4-hour structure reviews, which a daily series cannot reproduce.
- Tranche stops are modelled in spread-return units, not as real exchange orders with slippage through the stop.
- Gross above 1x is simulated leverage: the gross cap stands in for margin capacity and no liquidation is modelled.
- Borrow, locate and financing costs are zero unless a financing variant is shown.
- The 2024 start and the pair are the hypothesis, not a rule-selected sample; every number is in-sample.
- Calendar-year cells restart with fresh cash and do not compound into the full-period figure.
