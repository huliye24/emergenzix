# Jiazi Vessel Research Framework

## Correction: one pillar is 60, not 120

The ten heavenly stems and twelve earthly branches do not form an arbitrary
10 x 12 = 120 grid. Only same-parity stem/branch pairs are valid; therefore one
pillar has **60 Jiazi** combinations.

```text
year pillar:  60
month pillar: 60
day pillar:   60
hour pillar:  60
full chart:   60^4 = 12,960,000 theoretical combinations
```

Day pillar is primary. Do not enumerate all 12.96 million combinations for a
stock universe; use hierarchical labels:

```text
Day pillar (60) -> primary vessel type
Year pillar (60) -> long-term modifier
Month pillar (60) -> cycle/regime modifier
Hour pillar (60) -> current/short-term modifier
```

## Which "birth" is being used?

Two different experiments must not be mixed:

1. **Literal birth-date chart**: derive four pillars from the company's
   incorporation/IPO date using the Chinese calendar. This is calendar-based
   astrology, not the 20-year trading behavior.
2. **Quantitative stock-nature chart** (recommended here): derive four pillars
   from eight standardized behavioral traits over 20 years.

The current research goal is (2). The IPO date can be studied later as an
independent experiment, but it is not the same as the 20-year trait chart.

## Eight traits and four pillar pairs

Each pillar uses two traits (upper/lower); both are standardized across a US
stock universe before assigning a 60-Jiazi rank.

| Pillar | Upper trait (stem) | Lower trait (branch) |
|---|---|---|
| Year | 20-year growth / CAGR | long-term tail / max drawdown |
| Month | cycle beta / market exposure | liquidity / dollar volume |
| **Day (primary)** | core trend persistence (VR20) | volatility / mean-reversion nature |
| Hour | event/jump sensitivity | 64-state response entropy |

The day pillar is the core identity. Its two traits should be the most stable
across time once enough stocks are available.

## Mapping to 60 Jiazi

For a universe with enough stocks:

1. Compute the eight traits for every stock over the same 20-year window.
2. Standardize each trait cross-sectionally (or use robust quantiles).
3. For each pillar, form a two-dimensional score; assign one of the 60 valid
   stem/branch pairs using a stable quantile/cluster procedure that respects
   the stem-branch parity constraint.
4. Validate that day-pillar assignments are stable across sub-periods and are
   not driven by a single outlier.
5. Compare vessel types only after the universe calibration.

Do **not** assign final stem/branch labels to WDC and STX from two stocks alone.
With only two observations, every percentile/60-bin mapping is unstable.

## WDC/STX provisional reading

Raw 20-year traits already show different vessels:

- WDC: CAGR 16.76%, max drawdown 75.16%, beta 1.412, VR20 0.945,
  volatility 48.51%, jump 1.57%, state entropy 0.9226.
- STX: CAGR 16.55%, max drawdown 89.13%, beta 1.209, VR20 1.089,
  volatility 47.73%, jump 1.67%, state entropy 0.9221.

Day-pillar direction (provisional, not final Jiazi):

- WDC: more mean-reverting at 20-day horizon (VR20 < 1), higher beta/liquidity,
  shallower drawdown.
- STX: more trend-continuing at 20-day horizon (VR20 > 1), lower beta/liquidity,
  deeper tail.

The earlier ten-stem labels (WDC 庚金, STX 辛金) remain provisional hypotheses.

## Current market state vs vessel chart

State64 and the Jiazi vessel chart remain separate layers:

```text
State64 = current market state (时)
Jiazi chart = stock nature (器)
Position/risk = 位
```

A vessel chart never authorizes an order by itself. Any live action still needs
State64, asset-specific sample, position/risk, and deterministic risk checks.

## Next step

Build a US stock universe (e.g. S&P 500 or sector peers), fetch 20 years of
daily data, compute the eight traits, and calibrate the 60 Jiazi day-pillar
classification. No live orders during this research.
