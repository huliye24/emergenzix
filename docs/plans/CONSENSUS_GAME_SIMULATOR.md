# Consensus Game Simulator

Updated 2026-12-20.

## Purpose

A synthetic multi-player laboratory to study:

- consensus formation;
- reflexive price feedback;
- smart-money exit into strength;
- late entrants becoming exit liquidity;
- crowding/fragility;
- phase transitions;
- whether game rules survive changes in player composition.

Research only. It never places orders. Synthetic results are not market evidence.

## Players

| Player | Information / rule | Role |
|---|---|---|
| SmartMoney | observes a slow narrative/value; targets value-price gap | early capital |
| TrendFollower | follows price vs MA50 | validation/amplification |
| LateEntrant | chases 5-bar return; long-only in this toy | late exit liquidity hypothesis |
| MeanReversion | fades price vs MA50 | liquidity/contrarian |
| OurAgent | small public-signal trend/extension player | our proxy; not full risk model |

## Price formation

```text
target fraction for each player
 -> rebalance to target notional (capital * target / price)
 -> aggregate dollar order flow
 -> price impact + noise
 -> new price
 -> feedback into next beliefs/actions
```

A slow sinusoidal narrative/value wave drives cycles. Smart money observes it;
trend followers and late entrants see only price/return.

## First experiment

Parameters:

```text
steps: 600
period: 120
impact: 0.15
noise: 0.002
trend_gain: 15
late_gain: 30
late_threshold: 0.002
seeds: 50
```

Result:

```text
mean final price: 100.50
mean late peak exposure: 0.90
mean smart-exit steps: 85.2

phase totals across 50 runs:
  DISAGREEMENT   864
  SEED           7580
  EARLY          8119
  VALIDATION     623
  REINFORCEMENT  313
  FRAGILE        2395
  DIVERGENCE     7921
  UNWIND         2185

mean PnL:
  SmartMoney     -21.57
  TrendFollower  +15.05
  LateEntrant    +35.69
  MeanReversion  -2.49
  OurAgent       +1.43
```

## What this result means

The simulator now produces all phases, including reinforcement, fragility,
divergence and unwind. But the **player rules are not yet credible enough**:

- the "smart money" value trader loses in this parameterization;
- the late entrant profits because it follows recent returns and exits quickly;
- this contradicts the intended "smart money exits early" story.

That is useful: it shows the game outcome is highly sensitive to agent rules,
capital, horizon, entry delay, exit behavior and market impact. We must not
select parameters to make a preferred ideology look true.

## Refined agent experiment

The first experiment's SmartMoney was a simple value buyer/seller and the late
entrant revisited every short-term return, so the roles did not match the
intended game. The refined run:

- SmartMoney knows the narrative slope and exits when price is above the
  narrative value;
- LateEntrant enters only after price is above narrative value and short-term
  extension exists, then holds until a 5% drawdown or MA20 loss.

Result (50 seeds):

```text
mean PnL:
  SmartMoney     +17.88
  TrendFollower  +3.21
  LateEntrant    +4.25
  MeanReversion  -0.55
  OurAgent       +4.51

mean late peak exposure: 0.648
mean smart-exit steps: 18.12
phase totals:
  REINFORCEMENT  9
  FRAGILE        880
  DIVERGENCE     9275
  UNWIND         6447
```

SmartMoney is now positive and exits before fragility, but LateEntrant still
makes a small profit. The simulator does not yet prove the "late entrant is
exit liquidity" hypothesis. Missing mechanisms include liquidity shocks,
spread/fees, forced margin exits and richer multi-period memory.

## Fees, liquidity shocks and liquidity provider

The next version adds:

- 0.05% fee per rebalance;
- random liquidity shocks (impact multiplier 2.5x, higher fee);
- a LiquidityProvider agent;
- 1.8x leverage and a 50% equity halt for LateEntrant.

Result (50 seeds):

```text
mean final price: 102.64
mean late peak exposure: 0.666
mean smart-exit steps: 28.72
mean late-halted steps: 0.0
mean shock steps: 44.5

mean PnL:
  SmartMoney          +17.35
  TrendFollower        +3.57
  LateEntrant         +21.58
  MeanReversion        -1.37
  LiquidityProvider    -0.55
  OurAgent             +5.02
```

The late entrant still profits and the 50% equity halt never triggers. This
does not prove the "late entrant is exit liquidity" hypothesis. It suggests
that the toy's late entrant still has a positive trend-capture effect; real
losses would require a proper margin/liquidation model, delayed entry and
larger, faster shock moves. We must not tune the model simply to force the
preferred story.

## v2: margin and risk-constrained OurAgent (unstable)

The v2 file adds:

- explicit leverage and maintenance margin;
- forced liquidation when equity < maintenance * gross notional;
- a 4x levered LateEntrant;
- `OurRiskAgent` with 71u, 5u tranches, 20u budget, four tranches and
  independent 2.5-ATR-proxy stops.

Result (50 seeds):

```text
mean final price: 332.89
mean OurRiskAgent PnL: +750.40
mean liquidations: all zero
late_halted_steps: 0
SmartMoney: -29.09
LateEntrant: +315.89
```

This is **not a valid conclusion**: the levered feedback loop produces a large
one-sided price drift and no liquidation. The toy needs a better price-formation
and margin model before its PnL can inform strategy design. It is kept only as a
failed experiment and is not connected to paper/live.

## v3: smart money takes the other side

v3 adds a sell side from SmartMoney when price is above narrative value:
SmartMoney becomes long below value and short/overweight above value. It also
lowers impact and uses 3x late leverage.

Result (50 seeds):

```text
mean final price: 122.94
mean OurRiskAgent PnL: +104.57
mean late peak exposure: 0.342
mean liquidations: 0
mean late-halted steps: 0
mean SmartMoney PnL: -26.48
mean LateEntrant PnL: +41.40
```

v3 is more stable than v2 but is still not trustworthy: no liquidation triggers,
the late entrant still profits, and OurRiskAgent returns an implausible +104u
on a 71u account. The synthetic price formation and margin model need
calibration against historical distributions and cash constraints before any
ABM result can influence paper/live.

## v4: finite market depth

v4 changes the price impact to a saturating tanh of net order flow / total
capital with a market-depth parameter. The intent was to prevent unbounded
single-sided feedback.

Result (50 seeds):

```text
mean final price: 923.14
mean OurRiskAgent PnL: +1353.23
mean liquidations: 0
late-halted steps: 0
```

This is still invalid: saturating impact alone did not stabilize the price
formation and agent capital feedback. The simulator is currently a failed
research instrument.

## Decision

Do not tune v2/v3/v4 to manufacture a preferred narrative. Keep all versions as
failed experiments. The historical replay is the current gate. The next
simulator work must be a **different model class** (historical calibrated
liquidity/order-flow model or a much simpler bounded-capital game), not more
parameters on this toy. No ABM result may influence paper/live until it passes
a stability and calibration review.

## Implications for Kairos/Emergenzix

- Do not use this toy as evidence for a live strategy.
- Do not promote any strategy from this simulator without historical replay.
- Use it to generate and falsify hypotheses about player behavior.
- Calibrate agent behavior against historical empirical features before drawing
  conclusions about consensus/fragility.

## Next research

1. Add liquidity providers and spread/liquidity shocks.
2. Add fees, margin/funding and forced exit for leveraged late entrants.
3. Give LateEntrant multi-period memory and delayed participation.
4. Add stop-risk and fixed-risk rules to OurAgent (5u/20u/4 tranches).
5. Calibrate synthetic paths to historical distributions (not exact prices).
6. Record game composition sensitivity, not just one parameter set.

The goal is not to manufacture a winning story. The goal is to discover which
game rules remain robust when the population of players changes.
