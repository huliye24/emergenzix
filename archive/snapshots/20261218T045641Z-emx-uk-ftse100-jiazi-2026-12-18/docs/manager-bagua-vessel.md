# Bagua-Style Vessel Typology (working model)

The previous ten-stem layer is too coarse for thousands of stocks. A single
8-way label is also too coarse. Use the bagua structure as **8 primary types x
8 secondary types = 64 vessel archetypes**, not as a claim about literal fate.

Strictly, the traditional eight characters are four pillars (year/month/day/
hour), two characters each; the day pillar is the primary attribute and the
hour pillar is the changing/secondary attribute. The analogy here is structural.

## Vessel type

```text
VesselType = PrimaryType (8) x SecondaryType (8)
           = 64 archetypes
```

- **Primary (日柱)**: stable, long-horizon stock nature.
- **Secondary (时柱)**: shorter-horizon, regime/flow-sensitive expression.
- **Continuous profile**: eight measured traits, not just a label.

This is separate from **State64**, which is the market's current state:

```text
State64 = market time/state
Vessel64 = stock nature/archetype
Decision = State64 x Vessel64 x position/risk
```

## Eight primary trigram-like types

Names are labels for behavioral prototypes; clusters should eventually be fitted
on data rather than assigned by industry alone.

| Type | Working meaning | Measured tendencies |
|---|---|---|
| 乾 | forceful trend / high beta | strong trend persistence, high beta, high liquidity |
| 兑 | sharp selective moves | event sensitivity, sharper tails, lower beta |
| 离 | momentum / volatility | high volatility, bursty returns, high turnover |
| 震 | shock / jump risk | rapid regime shifts, gap/tail risk |
| 巽 | flow / liquidity | high volume, market-flow following, broad participation |
| 坎 | risk / deep drawdown | deep tail, high downside, severe drawdown |
| 艮 | stability / range | low volatility, range behavior, stable trend |
| 坤 | receptive / mean reversion | mean-reverting, slower, defensive behavior |

These are **initial archetypes**, not fixed doctrine. The actual 8 clusters must
be learned from standardized stock features and checked for out-of-sample
stability.

## Eight secondary types

The secondary 8 should use shorter-horizon or flow-sensitive features:

- short-term momentum
- volatility burst
- gap/jump behavior
- volume surge
- tail event sensitivity
- mean-reversion speed
- state-response consistency
- regime-switch behavior

## Eight measured traits

Candidate standardized features for the vessel profile:

1. annualized volatility
2. beta to the broad market
3. correlation to the broad market
4. maximum drawdown / tail loss
5. median ATR%
6. median volume / turnover
7. trend persistence vs mean reversion
8. 64-state response consistency / entropy

## WDC and STX

At the ten-stem layer:

- WDC provisional type: 庚金 (hard cyclical, higher beta/liquidity, shallower drawdown).
- STX provisional type: 辛金 (lower beta/liquidity, deeper tail).

At the bagua layer they would get a **primary x secondary** pair, not a single
label. A natural initial reading:

- WDC: primary 乾 / secondary 震-巽 (high beta, strong/liquid flow, but shocks matter).
- STX: primary 兑 / secondary 坎 (sharper selective behavior, deeper tail risk).

These are hypotheses only. They require data-driven clustering and independent
validation before being used for risk or allocation.

## Validation rule

Do not use a vessel label by itself as a trade signal. The label is only a
compression of the profile. Every decision still requires:

- current State64,
- asset-specific sample and playbook,
- current position/risk,
- out-of-sample validation,
- deterministic risk checks.

No live order is authorized by this typology.
