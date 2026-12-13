# Profit-Tilt Hedge — Long NVDA / Short GOOGL from 2024

Status: **research only. Not a promoted strategy. No order permission.**

This document answers one concrete question: if the pair had been opened in
January 2024 — long NVDA, short GOOGL — and the model had been allowed to move
exposure toward whichever leg was winning, would that have beaten the static
hedge? The engine, the schemes and the measured answer are all here, including
the cases where the tilt loses.

## The four questions this run separates

| Question | Scheme family |
|---|---|
| Does the timed v1 entry/exit add anything on this pair? | `static_beta` |
| Does shifting notional to the winning leg help? | `tilt_1.0` and the net-cap grid |
| What does holding the pair from day one do instead? | `hold_*` |
| Is the result "market neutral", or is it beta the hedge never removed? | `hold_market_beta`, cost-free references |

## Data

- Daily closes for `NVDA`, `GOOGL` and two measurement proxies `QQQ`, `SMH`.
- **Provider: Nasdaq quote API.** Yahoo returned HTTP 403 for this host during the
  run, so the same daily series was fetched from Nasdaq and written into the
  existing cache format. Split discontinuities are detected and repaired; dividends
  are not adjusted. This is recorded on every artifact.
- 886 daily bars, 2023-06-01 → 2026-12-10, inner-joined on common dates with no
  filling; **739 bars evaluated**, starting 2024-01-02.
- Costs: 10 bps fee + 5 bps slippage per turnover unit; terminal flatten included.

Measured over the evaluation window: NVDA beta to QQQ **1.77**, GOOGL beta to QQQ
**0.84** (ratio **2.10**), and the 63-day pairwise rolling beta used by the model
averaged **0.54**.

## Headline result (2024-01-02 → 2026-12-10)

| Scheme | Return | Annualized | Max DD | Vol | Sharpe | β to QQQ |
|---|---|---|---|---|---|---|
| **hold_static** (beta hedge, held) | **+30.33%** | 9.45% | 11.74% | 12.90% | 0.76 | 0.26 |
| **hold_static_net20** | **+31.02%** | 9.65% | 11.74% | 12.57% | 0.80 | 0.25 |
| **hold_static_net10** | +29.86% | 9.32% | **8.05%** | 9.16% | **1.02** | 0.18 |
| hold_static_net05 | +17.64% | 5.70% | 5.24% | 6.01% | 0.95 | 0.11 |
| hold_equal (dollar neutral, held) | +25.29% | 7.99% | 10.21% | 10.59% | 0.78 | 0.15 |
| hold_tilt_1.0 | +18.75% | 6.03% | 17.44% | 12.61% | 0.53 | 0.12 |
| hold_tilt_net10 | +24.28% | 7.69% | 7.04% | 8.35% | 0.93 | 0.14 |
| long_only_nvda (same timing engine) | +18.35% | 5.91% | 17.61% | 12.98% | 0.51 | 0.16 |
| hold_market_beta (short 2.10x GOOGL) | −5.86% | −2.04% | 19.47% | 10.69% | −0.14 | **0.00** |
| static_beta (v1 timed rules) | −5.16% | −1.79% | 14.98% | 6.76% | −0.23 | 0.06 |
| tilt_1.0 (timed + tilt) | −0.65% | −0.22% | 11.81% | 7.42% | 0.01 | 0.07 |

Cost-free references for the same window: buy and hold NVDA **+160.69%**, buy and
hold GOOGL **+96.84%**, daily-rebalanced equal-notional long/short **+18.54%**,
daily-rebalanced constant market-beta (2.10x) long/short **−17.69%**.

## The controlled answer: static vs tilt at the same net budget

Both columns hold the pair from 2024-01-02 with identical stops; only the net
budget and the tilt rule differ.

| Net cap | Static return | Static DD | Static Sharpe | Tilt return | Tilt DD | Tilt Sharpe |
|---|---|---|---|---|---|---|
| 0.05 | +17.64% | 5.24% | 0.95 | +18.94% | 5.24% | 0.97 |
| 0.10 | **+29.86%** | 8.05% | **1.02** | +24.28% | 7.04% | 0.93 |
| 0.20 | **+31.02%** | 11.74% | 0.80 | +22.99% | 9.80% | 0.73 |
| 0.35 | **+30.33%** | 11.74% | 0.76 | +18.75% | 17.44% | 0.53 |

The tilt is a wash at a 5% directional budget and a clear loss from 10% upward. It
buys drawdown only where it also gives up the return, and its loss widens exactly
where the user's intuition expects a gain — in the wide-budget case.

## Why the tilt loses here

1. **The tilt *is* net exposure.** Moving notional to the winning leg raises net
   exposure to the market and to the spread's recent direction. Once the budget is
   full, the tilt rule can only redistribute, and it redistributes toward the leg
   that has already moved.
2. **The spread mean-reverts at daily scale.** In 2024-2026 the pair made its money
   in long, quiet stretches (hold_static 71% of bars in market at ~0.23 net) and lost
   it in short violent reversals. Adding beta after a run increased drawdown from
   11.74% to 17.44% while return fell from 30.33% to 18.75%.
3. **The beta-neutral book is already net long.** With pairwise beta 0.54, the
   dollar-net exposure of a beta-neutral hedge is `(1-b)/(1+b) ≈ +0.30`. The hedge
   never was market-neutral, so the tilt was adding a second layer of the same bet.
4. **The edge is partly the market-beta gap.** Forcing real neutrality — short
   GOOGL at the 2.10x market-beta ratio — takes β to QQQ to 0.00 and turns
   +30.33% into −5.86%. Removing common risk removed the P&L that came from NVDA's
   higher market beta, which is not "hedging a spread" but "shorting the beta
   spread".

Timing mattered as much as weighting: the v1 timed rules (`static_beta`, 27% of bars
in market) returned −5.16% while the same hedge held continuously returned +30.33%.
The regime filter exited exactly when the pair was about to recover.

## Calendar-year behaviour

| Scheme | 2024 | 2025 | 2026 |
|---|---|---|---|
| hold_static | +32.53% / 10.59% | −3.20% / 8.33% | +1.60% / 5.38% |
| hold_static_net10 | +21.92% / 6.38% | +5.63% / 5.13% | +0.83% / 2.44% |
| hold_tilt_1.0 | +25.77% / 11.07% | −4.88% / 7.49% | −0.73% / 5.17% |
| long_only_nvda | +0.44% / 17.61% | +31.06% / 4.68% | −10.09% / 13.30% |
| static_beta | −1.20% / 9.68% | +2.35% / 1.85% | −6.21% / 9.13% |

Cells are `return / max drawdown` and each year is a separate restart with fresh
cash, not the same compounded path. The tight-budget hedge is the only scheme that
is positive in all three years; the wide-budget hedge and the tilt both give back
2024's gains in 2025.

## Answer to the question asked

- **Better than the tilt: hold the pair and keep the beta hedge** — `hold_static`
  (+30.33%, DD 11.74%, Sharpe 0.76) or `hold_static_net20` (+31.02%, Sharpe 0.80).
- **Best risk-adjusted: tighten the net budget instead of tilting** —
  `hold_static_net10` (+29.86%, DD 8.05%, Sharpe 1.02).
- **The profit tilt as implemented does not add value on this pair.** It is neutral
  at the tightest budget and costs return and drawdown from 10% net upward. The
  sizing decision (how much net exposure, how much hedge) dominates the dynamic
  "move to the winner" rule.
- **Do not mistake the result for market neutrality.** The winning scheme carries
  β≈0.26 to QQQ and roughly 0.23 net long; the genuinely neutral version (2.10x)
  loses money.

## Limits

- One pair, one window, chosen by the hypothesis. No holdout, no walk-forward, no
  cross-pair distribution. Every number here is in-sample.
- Nasdaq reference closes substitute for Yahoo (HTTP 403). Splits are repaired,
  dividends are not; borrow, locate and financing costs are not modelled at all.
- `hold_*` schemes still stop out and re-enter, so "held" means 71–91% of bars in
  market, not buy-and-hold.
- The 2.10x market-beta ratio and the 0.54 pairwise beta are both fitted on the
  window they are evaluated on.
- Calendar-year cells restart with fresh cash, so they do not compound into the
  full-period number.
- Profit tilt is implemented as tilt ∝ (long-leg P&L − short-leg P&L) with
  bisection clipping against gross and net caps; a different tilt definition
  (e.g. on spread momentum, with a volatility target) is untested here.

## Reproduce

```bash
cd backend
python -m emergenzix_api.megacap_pair_tilt_cli \
  --offline --output-dir ../outputs/nvda-googl-2024-tilt-v1
```

Artifacts: `outputs/nvda-googl-2024-tilt-v1/nvda-googl-2024-tilt-run.json`,
`…-run.md`, `…-tilt.png`, plus the raw `cache/` bars and `fetch-summary.json`.

## Verification

- `backend/tests/test_relative_strength_hedge.py` — 23 tests pass, including the
  tilt allocator's caps, tilt-zero equivalence, override handling and fail-closed
  parameter checks.
- The MU/AMD artifacts from the v1 run were re-generated after the tilt additions and
  are byte-identical to the committed run, so the new options did not change the old
  behaviour.

## References

- [Relative-strength hedge pair v1](RELATIVE_STRENGTH_HEDGE_PAIR_V1.md)
- [Strategy development standard](STRATEGY_DEVELOPMENT_STANDARD.md)
