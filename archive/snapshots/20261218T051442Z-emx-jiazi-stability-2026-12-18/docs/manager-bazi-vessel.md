# BaZi-Style Vessel Chart (working model)

This is a quantitative analogy, not literal astrology. A stock gets a full
eight-character chart, arranged as four pillars with four upper (heavenly stem)
and four lower (earthly branch) positions. The day pillar is primary.

## Four pillars

| Column | Time scale / role | Upper: visible (天干) | Lower: hidden (地支) |
|---|---|---|---|
| 年柱 | long-run background (years) | long-term growth / regime | long-term tail / structural risk |
| 月柱 | intermediate environment (months) | cycle / sector / flow | liquidity / positioning structure |
| 日柱 (primary) | stock nature (core) | core trend / style | volatility / drawdown / mean reversion |
| 时柱 | current / short horizon | short-term momentum / event | current microstructure / state response |

The chart is a 2-row x 4-column profile, not a single ten-category label:

```text
            年柱      月柱      日柱      时柱
天干（上4）  year-s    month-s   day-s     hour-s
地支（下4）  year-b    month-b   day-b     hour-b
```

It can also be laid out as eight positions around a circle (upper four / lower
four) for a bagua-like visual. The day pillar remains the center/main attribute.

## Quantified eight-character fields

Each character is a scored/typed feature, not an arbitrary name:

1. year stem: long-term trend / growth exposure
2. year branch: long-term tail / structural regime risk
3. month stem: cycle / sector / flow exposure
4. month branch: liquidity / positioning structure
5. day stem: core trend / style
6. day branch: volatility / drawdown / mean-reversion nature
7. hour stem: short-term momentum / event sensitivity
8. hour branch: intraday/flow microstructure / State64 response

A stock can have a **chart vector** of eight characters, plus continuous scores.

## Relationship to the 64 market states

```text
State64 = market time/state
VesselChart = stock nature (8-character chart)
Decision = State64 x VesselChart x position/risk
```

The two 64s are different systems. State64 is the current market; the vessel chart
is the asset's long-lived profile. The day pillar is the main identity, the other
pillars are modifiers.

## WDC / STX provisional day pillars

From the 20-year profile:

- WDC: higher beta, higher liquidity, shallower drawdown, more market-following;
  provisional ten-stem day pillar: **庚金**; provisional bagua reading: 乾 / 震-巽.
- STX: lower beta, lower liquidity, deeper tail; provisional ten-stem day pillar:
  **辛金**; provisional bagua reading: 兑 / 坎.

These day pillars are provisional. The year/month/hour characters must be filled
from measured features, not by intuition or industry labels.

## Validation rule

1. Compute the eight standardized fields for many stocks.
2. Cluster/assign the four stems and four branches from data.
3. Test stability across time and across sectors.
4. Check whether the day pillar is more stable than the hour pillar.
5. Only then use the chart as a risk/observation layer.
6. It is never a standalone entry signal. No live order authority.
