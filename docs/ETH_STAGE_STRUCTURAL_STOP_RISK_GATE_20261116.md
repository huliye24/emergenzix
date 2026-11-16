# ETH structural stop with bounded add-on risk — 2026-11-16

**Status: PAPER research only; strategy not validated or approved.** This
version applies the requested initial short stop above the prior stage high
with a full completed 4-hour ATR(14). It also enforces the user's intent that
moving the stop while adding must reduce, rather than silently increase, the
combined account loss possible at that stop. It supersedes the exploratory
[structural-stop comparison without this risk gate](ETH_STAGE_STRUCTURAL_STOP_PAPER_20261116.md).

## Causal stop and risk rule

- Initial resistance: highest Binance ETHUSDT perpetual 15-minute high from
  the detected low-price stage through the completed stage-three signal bar.
  Initial stop for a short = resistance + one *completed* 4-hour ATR(14).
- A second or third 25%-of-equity margin unit is considered after the prior
  completed perpetual close and the next open are both at least 0.5 ATR below
  the preceding unit's fill. At that moment only, the proposed stop may move
  down to the highest perpetual high since the preceding fill plus one ATR.
  The stop never rises and must remain above the new open.
- Before accepting an add, compute the whole position's projected loss if
  every unit exits at the proposed stop, including 0.15% notional cost on
  entry and exit. Reject the add if this exceeds the first unit's initial
  projected stop loss. A position may therefore remain at one unit despite
  favorable price movement. The ceiling remains three units / 75% margin.
- Intrabar high touching the active stop exits; an open gap through it fills
  at the worse open. No stop updates occur between adds. This is a last-price
  OHLC PAPER approximation, not a mark-price liquidation or real order model.

For Beijing November 5, the prior stage high was **2449.95** and the available
4-hour ATR was **40.36**. Thus initial stop = **2490.31** for first entry
**2430.37**. At 5× and 25% account-equity margin, the first unit's projected
loss at that stop, including the stated round-trip cost, is **3.46% of account
equity** before funding, gaps or liquidation effects. The earlier ungated
three-unit structural-stop run allowed about **12.92%** projected account loss
at its final stop despite a lower stop price. That exposure violated the
intended risk reduction and is retained only as a diagnostic comparison.

## Frozen-data PAPER outcomes

| Sample and fixed exit window | 3× net account return | 5× net account return | Stops | Accepted adds |
| --- | ---: | ---: | ---: | ---: |
| Archive, 8h, 8 candidates | −5.06% | −8.37% | 2 | 0 |
| Archive, 24h, 8 candidates | −5.51% | −9.10% | 3 | 0 |
| Recent, 8h, 1 candidate | −0.12% | −0.20% | 0 | 0 |
| Recent, 24h, 1 candidate | +4.61% | +7.68% | 0 | 0 |

No add-on in these nine observed candidates satisfied the whole-position risk
gate, although the price threshold was reached in several bars. This exposes
a tension between **25% equity margin per unit**, an **initial-stage-high +
one-ATR stop**, and **non-increasing total stop risk**. Keeping all three
rules may produce no pyramiding during the observed path. Relaxing the risk
gate would be a different strategy with materially more potential loss.

The recent 24-hour candidate entered near **2430.37** at Beijing November 5
00:30, held one unit, and exited after the spot-break confirmation near
**2274.07** around 23:30. The same entry under the fixed 8-hour observation
window exited around 08:30 near **2426.99**; costs turned that modest price
gain into a small account loss. The archive's eight candidates remained net
negative even with the wider stop and risk gate. The phase detector was
developed while examining these periods and the recent window has just one
trade, so neither result establishes a future trading edge.

The Ningxia CPU audit node holds `archive-stage-pyramid-v3-{32,96}.json` and
`recent-stage-pyramid-v3-{32,96}.json` under
`/home/ubuntu/emergenzix-training-runs/20261116-eth-market-trace-v1/`.
The recent 24-hour report SHA-256 is
`277cc5e1aa1273b111d30b16c17b882d2438f5016d090cadf2cb6840e832ad4b`.
No automatic promotion, position permission, or order permission was granted.
