# NVDA long / GOOGL short — 2024 start, static hedge vs profit tilt

Status: **research only**. No promotion, no order permission, no exchange path.

- window: 2023-06-01 → 2026-12-10 (evaluation starts 2024-01-02)
- bars: 886 total, 739 evaluated
- pair: long NVDA / short GOOGL; measurement proxies QQQ and SMH

## Full period

| scheme | return % | annualized % | max DD % | vol % | Sharpe | β QQQ | β SMH | time in % | adds | tilt rebalances | max net | fees |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| hold_static_net20 | 31.02 | 9.65 | 11.74 | 12.57 | 0.80 | 0.25 | 0.17 | 71.31 | 2 | 0 | 0.20 | 890.67 |
| hold_static | 30.33 | 9.45 | 11.74 | 12.90 | 0.76 | 0.26 | 0.17 | 71.31 | 2 | 0 | 0.23 | 867.45 |
| hold_static_net35 | 30.33 | 9.45 | 11.74 | 12.90 | 0.76 | 0.26 | 0.17 | 71.31 | 2 | 0 | 0.23 | 867.45 |
| hold_static_net10 | 29.86 | 9.32 | 8.05 | 9.16 | 1.02 | 0.18 | 0.12 | 66.71 | 2 | 0 | 0.10 | 517.82 |
| hold_equal | 25.29 | 7.99 | 10.21 | 10.59 | 0.78 | 0.15 | 0.12 | 71.31 | 2 | 0 | 0.00 | 718.81 |
| hold_tilt_net10 | 24.28 | 7.69 | 7.04 | 8.35 | 0.93 | 0.14 | 0.10 | 66.71 | 2 | 8 | 0.10 | 513.20 |
| hold_tilt_net20 | 22.99 | 7.31 | 9.80 | 10.39 | 0.73 | 0.15 | 0.11 | 71.18 | 2 | 9 | 0.20 | 960.56 |
| hold_tilt_net05 | 18.94 | 6.09 | 5.24 | 6.31 | 0.97 | 0.11 | 0.07 | 68.20 | 1 | 8 | 0.05 | 411.14 |
| hold_tilt_1.0 | 18.75 | 6.03 | 17.44 | 12.61 | 0.53 | 0.12 | 0.11 | 71.18 | 3 | 17 | 0.35 | 1318.44 |
| hold_tilt_net35 | 18.75 | 6.03 | 17.44 | 12.61 | 0.53 | 0.12 | 0.11 | 71.18 | 3 | 17 | 0.35 | 1318.44 |
| long_only_nvda | 18.35 | 5.91 | 17.61 | 12.98 | 0.51 | 0.16 | 0.10 | 26.66 | 3 | 0 | 1.00 | 1098.46 |
| hold_static_net05 | 17.64 | 5.70 | 5.24 | 6.01 | 0.95 | 0.11 | 0.07 | 68.20 | 1 | 0 | 0.05 | 452.31 |
| hold_market_beta_tilt_1.0 | 11.12 | 3.66 | 14.41 | 13.79 | 0.33 | 0.39 | 0.24 | 99.32 | 2 | 10 | 0.35 | 464.41 |
| hold_equal_tilt_1.0 | 6.47 | 2.16 | 17.64 | 11.11 | 0.25 | 0.09 | 0.09 | 71.18 | 2 | 12 | 0.35 | 1076.70 |
| equal_tilt_1.0 | 2.45 | 0.83 | 11.36 | 6.37 | 0.16 | 0.06 | 0.04 | 27.06 | 0 | 3 | 0.21 | 767.44 |
| equal_static | -0.43 | -0.15 | 9.71 | 5.93 | 0.00 | 0.05 | 0.04 | 27.06 | 0 | 0 | 0.00 | 694.83 |
| tilt_1.0 | -0.65 | -0.22 | 11.81 | 7.42 | 0.01 | 0.07 | 0.05 | 27.06 | 0 | 4 | 0.31 | 786.05 |
| static_beta | -5.16 | -1.79 | 14.98 | 6.76 | -0.23 | 0.06 | 0.05 | 27.06 | 0 | 0 | 0.30 | 708.91 |
| hold_market_beta | -5.86 | -2.04 | 19.47 | 10.69 | -0.14 | 0.00 | 0.05 | 91.20 | 1 | 0 | 0.27 | 353.69 |

## Profit tilt vs static hedge at the same net budget

| net cap | static return % | static DD % | static Sharpe | tilt return % | tilt DD % | tilt Sharpe |
|---|---|---|---|---|---|---|
| 0.05 | 17.64 | 5.24 | 0.95 | 18.94 | 5.24 | 0.97 |
| 0.10 | 29.86 | 8.05 | 1.02 | 24.28 | 7.04 | 0.93 |
| 0.20 | 31.02 | 11.74 | 0.80 | 22.99 | 9.80 | 0.73 |
| 0.35 | 30.33 | 11.74 | 0.76 | 18.75 | 17.44 | 0.53 |

Both columns hold the pair from 2024-01-02 with the same stops; only the net-exposure budget and the tilt rule differ.

## Cost-free references

- buy and hold NVDA: 160.69%
- buy and hold GOOGL: 96.84%
- equal-notional long/short, daily rebalanced, no costs: 18.54%
- constant market-beta long/short (ratio 2.10), daily rebalanced, no costs: -17.69%
- measured market beta over the window: NVDA 1.77, GOOGL 0.84

## Calendar years

| scheme | 2024 | 2025 | 2026 |
|---|---|---|---|
| static_beta | -1.20 / 9.68 | 2.35 / 1.85 | -6.21 / 9.13 |
| tilt_1.0 | -2.54 / 11.09 | 8.70 / 1.73 | -6.21 / 9.13 |
| equal_static | -1.94 / 9.63 | 3.02 / 2.22 | -1.44 / 3.96 |
| equal_tilt_1.0 | -4.44 / 11.23 | 8.78 / 1.83 | -1.44 / 3.96 |
| long_only_nvda | 0.44 / 17.61 | 31.06 / 4.68 | -10.09 / 13.30 |
| hold_static | 32.53 / 10.59 | -3.20 / 8.33 | 1.60 / 5.38 |
| hold_tilt_1.0 | 25.77 / 11.07 | -4.88 / 7.49 | -0.73 / 5.17 |
| hold_equal | 23.95 / 10.00 | -0.39 / 7.83 | 1.48 / 5.16 |
| hold_equal_tilt_1.0 | 14.18 / 10.07 | -2.62 / 6.26 | -4.24 / 8.24 |
| hold_market_beta | 4.51 / 9.84 | -13.21 / 16.94 | -1.71 / 8.96 |
| hold_market_beta_tilt_1.0 | 15.34 / 11.97 | -7.63 / 13.72 | -3.85 / 10.34 |
| hold_static_net05 | 14.86 / 5.24 | 1.97 / 2.96 | 0.44 / 1.22 |
| hold_static_net10 | 21.92 / 6.38 | 5.63 / 5.13 | 0.83 / 2.44 |
| hold_static_net20 | 33.55 / 9.78 | -3.30 / 8.33 | 1.45 / 4.92 |
| hold_static_net35 | 32.53 / 10.59 | -3.20 / 8.33 | 1.60 / 5.38 |
| hold_tilt_net05 | 14.95 / 5.24 | 3.02 / 2.75 | 0.44 / 1.22 |
| hold_tilt_net10 | 20.60 / 6.60 | 2.20 / 4.12 | 0.83 / 2.44 |
| hold_tilt_net20 | 25.00 / 8.35 | -0.46 / 5.69 | -1.16 / 4.93 |
| hold_tilt_net35 | 25.77 / 11.07 | -4.88 / 7.49 | -0.73 / 5.17 |

Cells are `return % / max drawdown %` inside that calendar year.

## Parameters

- rs_window: 63
- hedge_bars: 63
- momentum_lookback: 21
- trend_window: 50
- entry_band: 0.5
- exit_band: 0.0
- require_leg_trends: True
- max_gross: 1.0
- base_gross: 0.5
- add_step: 0.25
- add_trigger_r: 1.0
- max_adds: 2
- max_loss_fraction: 0.02
- risk_decay: 0.9
- trail_giveback: 0.5
- beta_min: 0.2
- beta_max: 3.0
- rebalance_band: 0.1
- tilt_strength: 0.0
- tilt_full_scale_r: 1.5
- max_net_exposure: 0.35
- beta_override: None
- exit_on_regime: True
- fee_bps: 10.0
- slippage_bps: 5.0

## Notes and limits

- Nasdaq daily reference closes substitute for Yahoo, which returned HTTP 403 for this host; split discontinuities are detected and repaired, dividends are not adjusted.
- Spot long/short simulation: no borrow fee, locate cost, financing, margin or liquidation modelling.
- The 2024 start and the NVDA/GOOGL pair were chosen by the hypothesis, not selected by a rule; treat as one in-sample case.
- Profit tilt deliberately raises net exposure toward the winning leg, so a mean-reverting spread hurts more than the static hedge.
- The constant market-beta ratio is fitted on the whole window it is evaluated on; it is a diagnostic, not a tradable rule.
- Tilt strength, net cap and the hold schemes were not tuned on a holdout; the comparison is descriptive, not a validated selection.
- Calendar-year cells are separate simulations restarted with fresh cash, not the same equity path compounded.
