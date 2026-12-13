# Profit-Funded Rolling Adds (滚仓) on a Hedged Pair — v1

Status: **research only. Not promoted. No order permission.**

The rolling-add rule set is not invented here: it is the one already written down
in this repository's market-trace records. This document maps those rules onto the
hedged-pair model, runs them on two 2024-start pairs, and reports what they did —
including the result that they did **not** beat the simpler fixed-step pyramid.

## 1. The rules, as recorded

| Rule | Source |
|---|---|
| A/B/C may spend principal risk; each initial risk budget is 10% of equity | `docs/MARKET_TRACE_4H_ROLLING_METHOD_V1.md` §3.2 |
| Each tranche is its own book: own entry, own quantity, own structure stop, own review clock | same §3.2, §4.4 |
| Stops step S0 → S1 → S2: the first review may only reduce risk, a second independent advance may cross the cost line and lock profit; stops never loosen | same §4.2–§4.3 |
| Locked profit `L = Σ max(0, V_i)` and open risk `O = Σ max(0, −V_i)` per tranche | same §5; `risk_ledger` in `ops/backtest_market_trace_profit_roll.py` |
| D+ may only spend `max(0, L − O)`; principal risk may not be reused | same §6 |
| New tranche notional = risk budget ÷ (stop distance + round-trip cost) | `open_lot` in `ops/backtest_market_trace_profit_roll.py` |
| Campaign ends on an 8% retrace from the confirmed peak | same §7 |
| Adds must be strictly decreasing in risk, stop must tighten and lock, loss adds refused | `docs/SYMMETRIC_POSITION_MANAGEMENT_V1.md` |

## 2. How those rules map onto a hedged pair

`backend/emergenzix_api/profit_roll_hedge.py` implements the book in beta-hedged
spread units, with the pairwise beta fixed at campaign start:

| Record concept | Implementation field |
|---|---|
| price P&L of a lot | `weight × (cum_spread − tranche_entry)` |
| lot value at its stop `V_i` | `weight × (stop − entry) − weight × 2 × cost_rate` |
| `L`, `O` | `ledger()` sums the positive and negative parts |
| D+ budget | `max(0, L − O) × profit_budget_fraction` |
| new notional | `budget ÷ (stop_unit + 2 × cost_rate)` |
| 4-hour review cycle | `review_bars` (5 = weekly on daily bars) |
| S1 does not cross cost | first advance is clamped to the tranche entry |
| S2 may lock | later advances trail `trail_ratio × stop_unit` behind the spread |
| new trace required | `add_spacing × stop_unit` above the previous add pivot |
| 8% campaign retrace | `campaign_drawdown` on equity from the campaign peak |
| 10× leverage capacity | `gross_cap` (1.0–3.0 simulated here, financing optional) |

Two deliberate differences: the pair trades daily closes instead of 15-minute
bars, and stops are fixed spread distances rather than structural lows.

## 3. Result — NVDA long / GOOGL short, 2024-01-02 → 2026-12-10

739 bars, 10 bps fee + 5 bps slippage.

| Scheme | Return | Max DD | Vol | Sharpe | Tranches | Max gross |
|---|---|---|---|---|---|---|
| long NVDA only (same engine) | **+67.64%** | 32.70% | 21.15% | 0.94 | — | 1.00 |
| **fixed-step pyramid (v1)** | **+30.33%** | 11.74% | 12.90% | **0.76** | — | 1.00 |
| roll_cap2_fast | +6.01% | 37.03% | 16.07% | 0.20 | 78 | 2.00 |
| roll_wide | +0.28% | 28.41% | 12.38% | 0.07 | 19 | 1.00 |
| roll_cap1 | −12.04% | 32.07% | 10.62% | −0.36 | 52 | 1.00 |
| roll_cap2_halfbudget | −15.66% | 38.31% | 13.92% | −0.35 | 59 | 2.00 |
| roll_cap2 | −18.39% | 41.08% | 15.44% | −0.37 | 54 | 2.00 |
| roll_tuned | −19.02% | 37.22% | 14.23% | −0.43 | 30 | 2.00 |
| roll_cap3 | −27.74% | 49.48% | 20.22% | −0.45 | 57 | 3.00 |

Every rolling configuration loses to the fixed-step pyramid on this pair.

## 4. Result — MU long / AMD short, same window

| Scheme | Return | Max DD | Vol | Sharpe | Tranches | Max gross |
|---|---|---|---|---|---|---|
| **fixed-step pyramid (v1)** | **+67.17%** | 16.92% | 17.08% | **1.11** | — | 1.00 |
| roll_wide | +39.35% | **8.10%** | 12.62% | 0.96 | 20 | 1.00 |
| roll_tuned | +36.10% | 11.29% | 16.00% | 0.74 | 28 | 2.00 |
| long MU only (same engine) | +30.55% | 34.74% | 27.79% | 0.47 | — | 1.00 |
| roll_cap1 | +25.89% | 18.21% | 17.07% | 0.54 | 46 | 1.00 |
| roll_cap2_halfbudget | +22.16% | 33.94% | 24.72% | 0.40 | 56 | 2.00 |
| roll_cap2 | +14.21% | 38.25% | 27.64% | 0.30 | 48 | 2.00 |
| roll_cap2_fast | +1.30% | 29.75% | 23.21% | 0.14 | 87 | 2.00 |
| roll_cap3 | −30.24% | 49.46% | 31.79% | −0.22 | 51 | 3.00 |

Here the rolling book is a genuine drawdown tool: `roll_wide` halves the drawdown
(8.10% vs 16.92%) and cuts volatility by a quarter, at 27 points less return.

## 5. Why it loses

1. **Tranche stops are a spread-noise stop.** The NVDA/GOOGL spread moves ~1.5–2%
   per day. A 2% per-tranche stop is inside one day's noise, so the book churns:
   52–78 tranches opened, 49 stopped out, ~5% of equity paid in costs. Widening the
   stop to 5% drops the count to 19–20 and the loss disappears — but so does most of
   the return.
2. **The fixed pyramid earns by staying in.** Its two adds fire at 1R and 2R and its
   stop trails at the campaign level, so a trending spread compounds. Per-tranche
   stops convert one good trend into many small round trips.
3. **The leverage cap is not free.** On both pairs the cap-3.0 variant loses the most
   (−27.7% and −30.2%): the D+ budget re-sizes the next tranche off locked profit, so
   by the time a big tranche opens, a normal pullback removes more than the earlier
   tranches locked. This is exactly the failure the repository's own
   `principal-profit-ledger` record warns about: "滚仓引擎给多个仓位重复使用了同一
   权益安全垫".
4. **The 8% campaign stop is too far to protect and too near to recover.** It fires
   only after several tranche stops, so it does not prevent the bleed, and when it
   fires the trend is often resumed the next month.

## 6. Why the pair matters more than the rule

The 96-configuration sweep (entry mode × review 5/10/20 × trail 0.5/0.8 × cooldown
0/10 × stop 2%/3% × cap 1/2):

| Pair | Positive configs | Median return | Best return |
|---|---|---|---|
| NVDA/GOOGL | 7 / 96 | −12.08% | +5.47% |
| MU/AMD | 93 / 96 | +25.65% | +131.42% |

On a spread that trends persistently (MU/AMD 2024–2026) almost any rolling
configuration makes money; on a choppy spread (NVDA/GOOGL) almost none does. The
rule amplifies what the pair already does; it does not create the edge.

## 7. Answer to the request

- 滚仓 is implemented faithfully to the repository's records: principal risk for the
  first tranche, `L − O` only afterwards, per-tranche stops and reviews, S1/S2
  progression, campaign drawdown exit, optional leverage cap.
- **On these two pairs it did not beat the simpler fixed-step pyramid** on return or
  Sharpe. Its one clear win is MU/AMD drawdown: 8.10% versus 16.92%.
- It is a **convexity / loss-control tool**, not a return enhancer. If the objective
  is a smooth curve at a fixed risk budget, the wide-stop rolling book is the better
  of the two; if the objective is terminal equity, the fixed pyramid won here.
- Leverage above 1× did not help in either pair; every cap-3.0 run was the worst of
  its family.

## 8. Limits

- Daily closes only. The source method reviews 4-hour structure on 15-minute bars and
  uses structural lows as stops; this engine uses fixed spread distances and a
  `review_bars` proxy, so the review cadence is not the same thing.
- Tranche stops are simulated at the close of the bar that breaches them, with no
  gap-through, no partial fill and no exchange liquidation model.
- No borrow, locate or short-interest cost; financing above 1× gross is zero except in
  the explicitly marked `roll_cap2_fin` variant (0.2 bps/bar ≈ 5%/yr).
- Both pairs, both windows and the "tuned" configuration are in-sample. The sweep is a
  sensitivity check, not a selection procedure.
- Calendar-year cells restart with fresh cash and do not compound into the full period.

## 9. Reproduce

```bash
cd backend
python -m emergenzix_api.roll_hedge_cli --pair NVDA/GOOGL --offline \
  --output-dir ../outputs/roll-hedge-2024-v1
python -m emergenzix_api.roll_hedge_cli --pair MU/AMD --offline \
  --output-dir ../outputs/roll-hedge-2024-v1
```

Artifacts: `outputs/roll-hedge-2024-v1/<pair>/roll-hedge-run.{json,md}` and
`roll-hedge.png`.

## 10. Verification

- `backend/tests/test_profit_roll_hedge.py` — 7 tests: determinism and truncation
  causality, stops never move backwards, the first advance never locks profit while a
  later one can, every add is funded by `max(0, L − O)`, a zero budget never adds,
  gross never exceeds the cap, partial exits close only the stopped tranche, the
  campaign drawdown flattens the book, and bad parameters fail closed.
- The rolling engine defaults keep the existing hedge engine untouched; the MU/AMD
  and NVDA/GOOGL artifacts in `outputs/` were regenerated against the same cached bars.

## References

- [4H 分仓止损与利润滚仓 v1](MARKET_TRACE_4H_ROLLING_METHOD_V1.md)
- [方向对称仓位管理接口 v1](SYMMETRIC_POSITION_MANAGEMENT_V1.md)
- [Profit tilt hedge — NVDA/GOOGL 2024](PROFIT_TILT_HEDGE_NVDA_GOOGL_2024.md)
- [Relative-strength hedge pair v1](RELATIVE_STRENGTH_HEDGE_PAIR_V1.md)
- `ops/backtest_market_trace_profit_roll.py`
