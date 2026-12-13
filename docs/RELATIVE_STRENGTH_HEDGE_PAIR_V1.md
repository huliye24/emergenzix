# Relative-Strength Hedge Pair — Research Model v1

Status: **M1 model implemented and tested; one two-name historical run observed.
Not promoted to a strategy. No order permission and no exchange execution path.**

The hypothesis under review is the one stated in the trading note: long the strong
name of an industry cohort, short the weak one, hold the short leg at a *dynamic*
hedge ratio rather than a fixed notional, add only while the spread is winning, and
give up upside in exchange for a much thinner drawdown. This document separates what
that idea can be measured to do from what the note claims it does.

## 1. Hypothesis stated as falsifiable claims

| ID | Claim | Falsified by |
|---|---|---|
| H1 | Within one industry cohort the strong name outruns the weak one, so `A - B` spread earns a return | spread return ≈ 0 or negative across most cohort months |
| H2 | Hedging the pair's common market exposure keeps most of the spread return while cutting drawdown | hedge drawdown ≥ unhedged drawdown, or the hedge removes the return too |
| H3 | Adding only while the spread is in profit, with worst-case risk falling per add, raises return without raising bounded loss | adds occur on losing positions, or per-add risk rises |
| H4 | When the weak leg becomes the strong leg ("double-kill"), the position exits before the loss compounds | loss exceeds the declared risk unit, or the model re-enters immediately and repeatedly |
| H5 | The hedge is refused when the statistical relationship itself breaks | the model keeps holding a pair whose beta leaves the admissible band |

## 2. Specification

**Universe and selection.** `select_relative_strength_pair` ranks an aligned cohort on
the formation-window return, excluding the most recent `skip_bars` so the ranking does
not chase the move it measures. Members must share identical timestamps; a short-history
name is refused rather than imputed or spliced.

**Entry.** With `r = log A - log B`:

- `r > mean(r, 63) + 0.5 · sd(r, 63)` (the spread is stretched to the strong side),
- `r - r[21] > 0` (the spread is still rising),
- `A` trades above its 50-day mean and `B` below its own,
- the 63-day OLS beta of `A`'s log return on `B`'s log return is inside `[0.2, 3.0]`.

**Dynamic hedge.** The short notional is the rolling beta, not a fixed 1:1
notional:

```text
gross            g = 0.50 → 0.75 → 1.00
w_long           =  g / (1 + b)
w_short          = -g · b / (1 + b)          b = cov(ret_A, ret_B) / var(ret_B), 63 bars
net exposure     =  g (1 - b) / (1 + b)
```

For `b > 1` this is beta-neutral but *net short in dollars*: a broad market rally
costs money on the net leg. Beta is re-estimated every bar and the position is
rebalanced only when a leg drifts more than 0.10 of equity, which bounds turnover.

**Profit pyramid.** Exposure steps `0.50 → 0.75 → 1.00`. An add requires

- cumulative spread P&L since entry ≥ `(adds + 1) · add_trigger_r · stop_decline`,
- the spread above its entry level, and
- `stop_decline` strictly falling on each add: `0.0200 → 0.0180 → 0.0162`
  (`max_loss_fraction · risk_decay^adds`).

Because the allowed decline is a fraction of *equity*, total worst-case loss falls
per add while the *spread* distance that triggers the stop shrinks — the position
gets bigger and its protection gets tighter at the same time.

**Exits.** Checked in this order every completed close, filled at the next open:

| Reason | Trigger |
|---|---|
| `HEDGE_INVALID` | beta leaves `[0.2, 3.0]` or becomes undefined — the hedge no longer exists |
| `SPREAD_STOP` | cumulative spread P&L ≤ `-stop_decline` |
| `TRAIL_EXIT` | after +1R, giving back half of the R distance from the spread's high |
| `REGIME_FLIP` | the spread falls back below its 63-day mean with negative 21-day momentum |

Loss adds are impossible by construction, which is the rule the repository already
enforces elsewhere (`STRATEGY_DEVELOPMENT_STANDARD`, `SYMMETRIC_POSITION_MANAGEMENT_V1`).

**Execution.** Completed-close signals, next-bar-open fills, explicit fees and
slippage on every turnover unit, terminal position flattened at the last close with
costs. No leverage, funding, borrow cost, or liquidation modelling.

## 3. Data

Yahoo daily reference closes through the existing AI-hardware intake
([DATA_LAKE_AI_HARDWARE_COHORT.md](DATA_LAKE_AI_HARDWARE_COHORT.md)), inner-joined on
calendar date with no filling:

- six names (`AMD`, `MU`, `WDC`, `STX`, `AMAT`, `CAT`), **1262 common bars**,
  2021-12-01 → 2026-12-10
- `SHAZ` excluded from this panel: its ~10-month history cannot support a 126-bar
  formation window inside a five-year common window, and it was not imputed
- an equal-weight index of the six aligned names is used **only** to measure the
  pair's market beta; it is not a tradable instrument
- provider bars are cached as JSON under the run directory (`cache/`, local only, not
  committed) so the same window can be replayed offline on the machine that fetched it

## 4. Measured results

Fixed pair as stated in the note — **long MU / short AMD** — plus three controls run
through the identical timing engine so only the weight rule differs:

| Run | Total | Annualized | Vol | Max DD | Sharpe | β to proxy | R² | Down capture | Time in market | Adds | Exits |
|---|---|---|---|---|---|---|---|---|---|---|---|
| `hedged_beta` | **+24.41%** | 4.70% | 9.36% | **10.62%** | 0.54 | **0.048** | 0.049 | **0.057** | 31.2% | 3 | 2 trail, 9 flip, 2 hedge-invalid |
| `hedged_equal_notional` | +0.05% | 0.01% | 7.75% | 13.84% | 0.04 | 0.013 | 0.005 | 0.017 | 31.4% | 2 | 2 trail, 9 flip, 2 hedge-invalid |
| `long_only_strong` (MU) | +57.95% | 10.09% | 15.79% | 24.57% | **0.69** | 0.140 | 0.146 | 0.163 | 31.6% | 5 | 1 stop, 4 trail, 7 flip, 2 hedge-invalid |
| `reversed_pair` (AMD long / MU short) | −11.58% | −2.56% | 8.54% | 22.23% | −0.26 | 0.042 | 0.045 | 0.058 | 26.7% | 1 | 1 trail, 12 flip |

Costs: 10 bps fee + 5 bps slippage per turnover unit; the hedge run paid 1.52% of
initial equity in fees and 0.76% in slippage over five years.

### What the numbers support

- **The drawdown claim holds.** 10.62% versus 24.57% for the same signal held
  long-only, at 59% of the volatility (9.36% vs 15.79%). Exposure was identical
  (31.2% vs 31.6% of bars), so this is a hedge effect, not a "trade less" effect.
- **Common risk is genuinely reduced.** Equity-curve beta to the cohort proxy fell
  from 0.140 to 0.048 and R² from 0.146 to 0.049; on down-market days the hedge
  captured 0.057 of the index move against 0.163 unhedged.
- **The pyramid rule behaved as specified.** Three adds across two trades
  (2024-06, 2025-12, 2026-01), each only while the spread was in profit, with the
  declared risk unit falling 2.00% → 1.80% → 1.62%. The two trades that pyramided
  ended in trailing exits, not stops.
- **The relationship-break guard fired.** In September 2025 beta fell to 0.199 and
  then 0.161, and the model exited both times with `HEDGE_INVALID` instead of holding
  a pair whose hedge had stopped existing.
- **The price is paid, not hidden.** The hedge gives up 33.5 percentage points of
  return (24.41% vs 57.95%) to buy 14 points of drawdown. That is exactly the trade
  the note describes, and it is a real cost, not a free lunch.

### What the numbers do not support

- **No risk-adjusted improvement in this sample.** Sharpe is 0.54 for the hedge and
  0.69 for long-only MU. Smoothing the curve did not, here, raise return per unit of
  volatility. A single pair over one five-year window cannot settle that question
  either way, but the honest reading is "not demonstrated".
- **The pair is not a 1:1 hedge.** Mean rolling beta at entry/add was **0.53**, so
  the short leg was sized near half the long leg. Plain equal-notional long/short
  produced +0.05%: on this pair, dollar-neutral is the *wrong* neutral.
- **Leverage arithmetic is not modelled.** Doubling the hedge's exposure would put
  it near +49% return and ~21% drawdown on a linear approximation, which looks
  competitive with long-only MU at a similar drawdown — but fees, financing, margin
  maintenance, borrow, and gap risk all scale too and are not simulated. Treat the
  comparison as an untested claim, not a result.
- **The stated pair is discretionary.** The cohort rule picked MU/AMD in **1 of 54**
  monthly observations. MU was the strongest name in 7 months; AMD was the strongest
  in 12 and the weakest in 17. The fixed pair is a human hypothesis, and the most
  common rule picks were AMD/CAT (7), CAT/AMD (6), and STX/AMD (6).

### Double-kill evidence

This is the case the note calls out explicitly — AMD stronger than MU. Over the
window the short leg beat the long leg on **184 of the 374 bars held (49%)**: a
double-kill bar is the *normal* condition inside a long-spread, not a rare accident,
which is why the position is sized on the hedge ratio rather than on the long leg
alone. Held in the wrong direction, the same engine produced **−11.58%** with a
**22.23%** drawdown and 12 regime-flip exits, versus +24.41% in the stated direction.
Two conclusions:

1. Direction selection, not the stop logic, dominates the outcome. The stop bounded
   each episode but did not rescue a persistently wrong ordering.
2. A relative-strength rule that re-ranked every month would have moved the pair; a
   fixed discretionary pair cannot. That is the concrete operational risk behind the
   note's "多空双杀" warning.

## 5. Honest gaps

- One pair, one sample, in-sample. No walk-forward, no frozen holdout, no cost grid,
  no parameter-sensitivity surface — so the run is **evidence about the mechanism**,
  not a validated strategy.
- No borrow availability, short-interest, or locate cost; shorting a US equity with
  zero borrow cost is optimistic.
- Daily bars only; no intraday gap, halt, or partial-fill behaviour.
- Raw provider closes, no corporate-action adjustment; a split inside the window
  would corrupt the spread. The six names happen to be split-free in this window,
  which is a fact to verify rather than assume on the next run.
- Selection is implemented but was **not** wired into the simulated engine: the
  ledger is descriptive. A rotating-pair run is the next necessary test.

## 6. Verification performed

- `backend/tests/test_relative_strength_hedge.py` — **18 tests pass**: determinism,
  truncation causality (no future information leaks into earlier equity), hedge beta
  and drawdown reduction against long-only, profit-only adds with strict per-add risk
  decay, long-only mode never holding the short leg, bounded loss when the weak leg
  outruns the long leg, misaligned/short/invalid input rejection, ten
  out-of-range parameter rejections, zero-cost vs costed ordering, and selection
  behaviour including refusal of misaligned or short-history cohorts.
- CLI executed end to end against Yahoo: 1262 common bars, six instruments, all four
  runs and the 54-month ledger produced without errors.
- Reproduced on the Ningxia CPU research node (`cn-northwest-1`, Python 3.12.3, bundle
  at `/home/ubuntu/relative-strength-hedge-20261213`, offline replay of the same cached
  bars): 18/18 tests passed there and all four runs plus the 54-month ledger are
  byte-identical to the local artifacts; only `generated_at` and the `cache` provenance
  label differ.
- Artifacts: `outputs/relative-strength-hedge-v1/relative-strength-hedge-run.json`,
  `…-run.md`, `…-equity.png`, plus `cache/` with the exact provider bars.

## 7. Reproduce

```bash
cd backend
python -m emergenzix_api.relative_strength_hedge_cli \
  --output-dir ../outputs/relative-strength-hedge-v1
# offline replay from the cached bars
python -m emergenzix_api.relative_strength_hedge_cli --offline \
  --output-dir ../outputs/relative-strength-hedge-v1
```

Each run writes a JSON artifact carrying `research_only: true`,
`promotion_permission: "none"`, `order_permission: false`. No API route, registry
status, or promotion path reads it.

## 8. Next bounded experiments

1. **Rotating pair.** Feed the monthly selection into the engine as a pair switch and
   report the distribution over 54 rebalances; the fixed-pair result above is then a
   control, not the experiment.
2. **Borrow and financing cost.** Add a short-borrow rate and a financing rate to the
   cost model before any leverage arithmetic is quoted again.
3. **Beta-stability gate.** Replace the hard band with a rolling R² and beta-drift
   test, and count how many entries it removes.
4. **Walk-forward.** Freeze the parameters in this document, then evaluate on a
   chronological holdout that excludes 2021-12 → 2026-12.
5. **Cohort expansion.** Include `SHAZ` only in a window where it has real history, and
   test whether a *sector* proxy (rather than an equal-weight cohort index) changes the
   measured hedge beta.

## References

- [AI hardware cohort intake](DATA_LAKE_AI_HARDWARE_COHORT.md)
- [Strategy development standard](STRATEGY_DEVELOPMENT_STANDARD.md)
- [Symmetric position management](SYMMETRIC_POSITION_MANAGEMENT_V1.md)
- [Architecture](ARCHITECTURE.md), [Strategy lifecycle](STRATEGY_LIFECYCLE.md)
