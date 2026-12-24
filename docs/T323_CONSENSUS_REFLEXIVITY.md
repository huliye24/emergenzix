# T323 · BTC Long / ETH Short: Consensus, Divergence and Reflexivity

Status: research task batch, 2026-12-24. This is a research program, not a
live-trading change.

## User direction

```text
BTC: long-horizon strategy
ETH: short-horizon strategy
One account, multiple strategies: two different strategy families
No pyramiding for now
Start with the short-horizon ETH work
```

## Theory to make testable

```text
Consensus: smart money comes to believe a direction / endpoint.
Trend validation: price moves in that direction and confirms the belief.
Self-reinforcement: confirmation attracts more participants and strengthens the trend.
Divergence: different participants form different endpoint/timing expectations;
            some smart money starts to exit; retail becomes crowded.
Fragility/stampede: crowding, thinning smart money and stretched positioning
                    make a sharp reversal/volatility event more likely.
```

The theory must not become a story fitted to price. Each statement needs:

```text
observable proxies at decision time
explicit lag / availability / missing-data policy
rival explanation
falsifier or negative evidence
asset-specific calibration (BTC long vs ETH short)
```

## 64-state decomposition

`State64` has 64 observable labels. The research must classify every label
causally into at least:

```text
direction: up / down / neutral / unknown
phase: early / middle / late / exhausted / unknown
consensus: forming / established / diverging / exhausted / unknown
divergence: contained / starting / widening / reset / unknown
```

BTC long-horizon and ETH short-horizon use separate thresholds and horizons;
labels must not be copied across symbols. A phase label may only use information
visible at or before the decision bar. Missing data stays `UNKNOWN`.

## Proposed observables (to verify, not assume)

```text
trend/price validation: 1d/4h/1h/15m returns, trend alignment, State64
consensus: persistence of direction, alignment, breadth/volume confirmation
divergence/endpoint: disagreement proxies, reversal/roll volatility, price-distance
smart-money proxy: top-trader/position ratios, OI/funding/basis where available
retail crowding: taker/volume acceleration, funding extremes, position concentration
fragility: liquidity/volatility/spread, gap risk, failed validation
```

If a proxy is unavailable, the research must report `UNKNOWN`; it must not
substitute BTC data or a 4h series for ETH 15m. The previous audit found ETH
1h/15m and derivative/orderbook gaps; T323.2 must verify current KHS holdings.

## Portfolio contract

```text
one account
BTC long owner: one strategy writer at a time
ETH short owner: one strategy writer at a time
max one tranche per position; no add_states; no pyramiding
shared account risk budget; conflict/unknown state fail closed
no live key, order, service or promotion change in T323
```

Initial execution priority is ETH short-horizon research; BTC long-horizon
remains a separate candidate and cannot inherit ETH thresholds or Paper results.

## Cards

```text
T323.1  BTC long / ETH short single-account contract          ready
T323.2  ETH 15m/1h + derivatives feature gap audit            ready
T323.3  64-state direction/phase/consensus/divergence taxonomy backlog -> T323.1,T323.2
T323.4  reflexivity proxies and falsifiable contract          backlog -> T323.2
T323.5  point-in-time consensus/reflexivity feature matrix    backlog -> T323.2,T323.3,T323.4
T323.6  BTC long consensus trend candidate (no add)           backlog -> T323.5
T323.7  ETH short divergence-reconfirmation candidate (no add) backlog -> T323.2,T323.4,T323.5
T323.8  one-account two-strategy routing and shared risk      backlog -> T323.1,T323.6,T323.7
T323.9  GPT-OSS reflexivity evidence and negative archive     backlog -> T323.6,T323.7
T323.10 first KHS+Paper short-horizon joint pilot             backlog -> T323.8,T323.9
```
