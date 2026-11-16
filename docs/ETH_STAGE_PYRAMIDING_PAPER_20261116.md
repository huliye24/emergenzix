# ETH stage sequence and 25% margin pyramiding — 2026-11-16

**Status: PAPER research simulation; no validated trading edge.** This study
tests the user's clarified allocation: each short entry or add-on commits 25%
of starting account equity as futures margin; at most three units commit 75%.
No order endpoint, credentials, or real-money permission was used.

**Historical policy version:** the half-ATR initial stop and continuous
tightening below were replaced for the next PAPER comparison by the
[structural one-ATR stop audit](ETH_STAGE_STRUCTURAL_STOP_PAPER_20261116.md).
The results below remain the recorded results of this earlier policy.

## Frozen observations and candidate rule

The [market trace study](ETH_MARKET_TRACE_GPU_RESEARCH_20261116.md) describes
the two checksum-verified, continuous ETHUSDT 15-minute datasets. The ordered
four-stage detector records low-price spot-sell absorption, a later rally with
rejections, a higher-price futures taker-sell and OI-rise candidate, and a
subsequent spot-sell breakdown. These are **public-data proxies**. OI growth
does not reveal whether the new positions are long or short, and no public
feed identifies a particular participant's inventory or cost basis.

The archive (2026-07-01 through 2026-10-14 UTC) produced 8 stage-three
candidates; 3 later met the spot-break rule. The recent window (2026-10-18
through 2026-11-16 UTC) produced one stage-three candidate on November 5
Beijing time, which later met the spot-break rule within 24 hours. Detection
thresholds were developed while examining these periods, so these results are
**not untouched out-of-sample validation**.

## Fixed PAPER execution assumptions

- A completed 15-minute stage-three bar can fill at the perpetual open two
  bars later. A spot-break confirmation exits at the open two bars later;
  otherwise the fixed 8-hour or 24-hour observation window expires.
- The initial short stop is the highest perpetual high from the detected low
  stage through the stage-three bar, plus 0.5 × the latest completed 4-hour
  ATR(14). ATR uses Wilder smoothing and only completed four-hour blocks.
- Each unit uses 25% of trade-start account equity as margin; notional is
  margin × either 3 or 5. A second or third unit may be added at the next
  15-minute open after a completed perpetual close moves at least 0.5 × the
  latest completed 4-hour ATR below the previous unit's fill. The cap is three
  units; the next open must also remain beyond that threshold. The 75% margin
  cap equals 225% or 375% account-equity notional at 3× or
  5× before price movement.
- The stop can only tighten. After an add, it moves toward the quantity-weighted
  entry plus 0.5 ATR, provided this remains above the new bar's open. At each
  completed bar, a close + 1 ATR trailing level may tighten it further.
  An intrabar high touching the stop exits before any add on that bar. A gap
  through the stop fills at the worse open.
- Fees and slippage total 0.15% of notional per side, plus historical funding.
  This is an OHLC stop approximation, not an exchange mark-price, liquidation,
  queue-position, or order-book fill model. Account drawdown below is measured
  at trade exits and omits intratrade equity drawdown.

## Results

| Frozen window | Candidates | 3× account return | 5× account return | Stopped | Added at least once |
| --- | ---: | ---: | ---: | ---: | ---: |
| Archive, 8h or 24h confirmation window | 8 | −5.25% | −8.65% | 5 | 3 |
| Recent, 8h or 24h confirmation window | 1 | −1.70% | −2.84% | 1 | 1 |

All simulated exits occurred before the two confirmation-window lengths could
change the result. No candidate reached a third unit. The largest archive
**initial** stop distance implied an account loss of 2.65% at 3× and 4.42% at
5× before fees, funding, gaps, or a later add. The 75% margin ceiling does not
itself cap account loss at 25% or 75%.

For the recent candidate, the 5× PAPER first fill was 2430.37 at Beijing
November 5 00:30. It added once near 2405.01, then hit a tightened stop near
2437.82 around 06:30. Its net account return was −2.84%. The later spot-break
was observed only after this stopped trade. A no-stop retrospective exit at
that later breakdown would answer a different question.

The complete JSON audit files and code copy are on the Ningxia CPU node in
`/home/ubuntu/emergenzix-training-runs/20261116-eth-market-trace-v1/` as
`archive-stage-pyramid-{32,96}.json` and `recent-stage-pyramid-{32,96}.json`.
The recent 24-hour report SHA-256 is
`d41e5296f469caa339e514da401629e836c76945e7370267e576c960098195cf`.
The historical phase classifier and ATR/stop choices need independent future
data, fee sensitivity, and mark-price liquidation modelling before they can
support a trading decision. No automatic strategy promotion is allowed.
