# Relative-Strength Hedge Pair — research run

Status: **research only**. No strategy promotion, no order permission, no exchange execution.

- generated: 2026-12-13T10:59:03.445622+00:00
- window: 2021-12-01 → 2026-12-10
- bars evaluated: 1262
- fixed pair: MU long / AMD short

## Data provenance

| instrument | vendor | rows | first | last | source |
|---|---|---|---|---|---|
| AMD | AMD | 1262 | 2021-12-01 | 2026-12-10 | cache |
| MU | MU | 1262 | 2021-12-01 | 2026-12-10 | cache |
| WDC | WDC | 1262 | 2021-12-01 | 2026-12-10 | cache |
| STX | STX | 1262 | 2021-12-01 | 2026-12-10 | cache |
| AMAT | AMAT | 1262 | 2021-12-01 | 2026-12-10 | cache |
| CAT | CAT | 1262 | 2021-12-01 | 2026-12-10 | cache |

## Run comparison

| run | total % | annualized % | max DD % | Sharpe | beta to proxy | R² | down capture | time in market % | adds | double-kill bars | fees |
|---|---|---|---|---|---|---|---|---|---|---|---|
| hedged_beta | 24.405 | 4.701 | 10.619 | 0.537 | 0.048 | 0.049 | 0.057 | 31.219 | 3 | 184 | 1523.754 |
| hedged_equal_notional | 0.053 | 0.011 | 13.839 | 0.040 | 0.013 | 0.005 | 0.017 | 31.386 | 2 | 186 | 1318.095 |
| long_only_strong | 57.952 | 10.093 | 24.573 | 0.688 | 0.140 | 0.146 | 0.163 | 31.553 | 5 | 182 | 1971.666 |
| reversed_pair | -11.584 | -2.556 | 22.232 | -0.261 | 0.042 | 0.045 | 0.058 | 26.711 | 1 | 167 | 1205.309 |

## Selection ledger

- months evaluated: 54
- MU/AMD was the rule's pick in 1 months (1.8519%)
- MU was the strongest name in 7 months; AMD was the weakest in 17 months.

| pair | months |
|---|---|
| AMD/CAT | 7 |
| CAT/AMD | 6 |
| STX/AMD | 6 |
| CAT/WDC | 4 |
| WDC/AMAT | 4 |
| WDC/AMD | 4 |
| AMD/WDC | 3 |
| MU/CAT | 3 |
| WDC/STX | 3 |
| MU/STX | 2 |
| STX/CAT | 2 |
| STX/MU | 2 |
| AMAT/CAT | 1 |
| AMD/AMAT | 1 |
| AMD/STX | 1 |
| CAT/AMAT | 1 |
| CAT/MU | 1 |
| CAT/STX | 1 |
| MU/AMAT | 1 |
| MU/AMD | 1 |

## Parameters (hedged beta run)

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

## Interpretation limits

- Daily Yahoo reference closes, not an execution venue; no intraday path is modelled.
- The pair is simulated as spot long/short with no borrow cost, funding, or margin call.
- Shorting a US equity realistically requires borrow availability and short interest cost that a zero-borrow simulation ignores.
- The fixed MU/AMD pair was named in the hypothesis before this run; it is a single in-sample pair, not evidence of a repeatable edge.
- The equal-weight cohort index is a research measurement proxy, not a tradable index.
- Corporate actions are not adjusted: raw provider closes are used, so a split inside the window would corrupt the spread.
- Selection ledger entries are descriptive; no walk-forward promotion decision is made here.
