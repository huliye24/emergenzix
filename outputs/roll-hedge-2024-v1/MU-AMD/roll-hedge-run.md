# Rolling adds (滚仓) on a hedged pair — MU/AMD

Status: **research only**. No promotion, no order permission.

- window: 2021-12-01 → 2026-12-10 (evaluation starts 2024-01-02)
- bars: 1262 total, 739 evaluated
- data: cache of the Yahoo fetch

## Schemes

| scheme | return % | annualized % | max DD % | vol % | Sharpe | β QQQ | β SMH | time in % | tranches | first add funded % | max locked % | fees |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fixed_pyramid | 67.17 | 19.15 | 16.92 | 17.08 | 1.11 | n/a | n/a | 77.81 | — | n/a | n/a | 1388.41 |
| roll_wide | 39.35 | 11.98 | 8.10 | 12.62 | 0.96 | n/a | n/a | 44.52 | 20 | 8.91 | 11.46 | 2088.24 |
| roll_tuned | 36.10 | 11.08 | 11.29 | 16.00 | 0.74 | n/a | n/a | 40.73 | 28 | 9.36 | 9.36 | 4391.23 |
| long_only | 30.55 | 9.52 | 34.74 | 27.79 | 0.47 | n/a | n/a | 60.49 | — | n/a | n/a | 1949.67 |
| roll_cap1 | 25.89 | 8.17 | 18.21 | 17.07 | 0.54 | n/a | n/a | 47.09 | 46 | 10.32 | 14.71 | 5055.36 |
| roll_cap2_halfbudget | 22.16 | 7.06 | 33.94 | 24.72 | 0.40 | n/a | n/a | 46.82 | 56 | 10.32 | 24.96 | 5880.65 |
| roll_cap2 | 14.21 | 4.63 | 38.25 | 27.64 | 0.30 | n/a | n/a | 46.82 | 48 | 10.32 | 25.71 | 6197.04 |
| roll_cap2_fin | 14.06 | 4.59 | 38.26 | 27.64 | 0.30 | n/a | n/a | 46.82 | 48 | 10.32 | 25.71 | 6192.80 |
| roll_cap2_fast | 1.30 | 0.44 | 29.75 | 23.21 | 0.14 | n/a | n/a | 43.30 | 87 | 7.43 | 17.05 | 12207.26 |
| roll_cap3 | -30.24 | -11.56 | 49.46 | 31.79 | -0.22 | n/a | n/a | 46.55 | 51 | 10.32 | 10.70 | 6344.21 |

## Calendar years

| scheme | 2024 | 2025 | 2026 |
|---|---|---|---|
| fixed_pyramid | -0.02 / 16.13 | 24.89 / 13.19 | 13.35 / 15.59 |
| long_only | -2.84 / 25.56 | 24.59 / 22.17 | -6.23 / 28.76 |
| roll_cap1 | -1.47 / 17.38 | 8.80 / 8.87 | 10.46 / 10.59 |
| roll_cap2 | -24.41 / 33.35 | 7.80 / 16.61 | 19.91 / 12.69 |
| roll_cap3 | -35.41 / 41.88 | 8.02 / 23.43 | 26.79 / 13.91 |
| roll_cap2_fin | -24.44 / 33.36 | 7.76 / 16.61 | 19.87 / 12.69 |
| roll_cap2_fast | -4.69 / 29.75 | 16.44 / 16.83 | -9.62 / 23.57 |
| roll_cap2_halfbudget | -18.45 / 29.25 | 4.67 / 15.48 | 20.71 / 10.26 |
| roll_tuned | -0.59 / 11.29 | 5.74 / 10.27 | 6.08 / 14.00 |
| roll_wide | 10.13 / 5.88 | 17.45 / 8.10 | 13.94 / 6.30 |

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
