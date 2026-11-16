# ETH stage-three structural stop audit — 2026-11-16

**Status: PAPER research, not validated or approved for trading.** This is a
fixed-rule comparison with the earlier [half-ATR and continuously tightened
stop](ETH_STAGE_PYRAMIDING_PAPER_20261116.md). The entry candidates, datasets,
3×/5× leverage, 25%-per-unit margin, 75% margin ceiling, add-on distance,
transaction costs and exit windows are unchanged. Only the stop policy changed.

**Risk-gate correction:** this exploratory version allowed add-ons that could
increase combined loss at the stop. The subsequent
[bounded-risk audit](ETH_STAGE_STRUCTURAL_STOP_RISK_GATE_20261116.md) rejects
such adds. The performance figures below are retained as a diagnostic, not a
candidate rule for deployment.

## Structural stop rule

For a stage-three short candidate, the resistance is the highest **perpetual**
15-minute high observed from its detected low-price stage through the completed
stage-three signal bar. The initial short stop is resistance + **one completed
4-hour Wilder ATR(14)**. This uses only observations available before entry.
The old policy used half an ATR and then potentially tightened on every
completed 15-minute bar.

The revised stop does not trail each bar. It can tighten only when an add-on
fills after a favorable 0.5-ATR move. The proposed new stop is the highest
perpetual high from the preceding unit's fill through the bar before the add,
plus one completed 4-hour ATR. It applies only if it is below the existing stop
and above the new bar's open. An intrabar high touching the active stop exits;
a gap through it fills at the worse open. This is an OHLC/last-price PAPER
approximation, not a mark-price liquidation or executable stop-order model.

On November 5 Beijing time, the detected stage resistance was **2449.95**
and the completed 4-hour ATR was **40.36**. The initial stop is therefore
**2490.31**, versus **2470.13** in the earlier policy, for an initial entry
near **2430.37**. The 5× first-unit loss at that initial stop would be about
**3.08% of account equity before costs and any gap**, because the first unit
uses 25% account-equity margin. It is a risk estimate, not a loss guarantee.

## Same-data PAPER comparison

| Frozen sample / fixed observation window | 3× net account return | 5× net account return | Stopped candidates |
| --- | ---: | ---: | ---: |
| Archive, 8 hours, 8 candidates | −5.86% | −9.65% | 2 |
| Archive, 24 hours, 8 candidates | −6.31% | −10.37% | 3 |
| Recent, 8 hours, 1 candidate | −1.04% | −1.73% | 0 |
| Recent, 24 hours, 1 candidate | +11.62% | +19.36% | 0 |

The archive spans 2026-07-01 through 2026-10-14 UTC; the recent window spans
2026-10-18 through 2026-11-16 UTC. Stage definitions were developed while
examining these periods. The recent result is a **single retrospectively
examined trade**, not an out-of-sample performance estimate. The larger stop
reduced archive stop counts but made aggregate archive returns worse than the
earlier policy (−5.25% at 3× and −8.65% at 5×). Widening the stop did not fix
unconfirmed stage-three candidates.

For the recent 5× trade, the 8-hour rule exits around Beijing November 5
08:30 at **2426.99** after two units; gross price P&L is negative due to the
second unit and the assumed 0.75% account-equity fees/slippage, for **−1.73%**
net account return. The 24-hour rule adds a third unit near **2380.75**, then
exits at the spot-break confirmation around 23:30 at **2274.07**, for
**+19.36%** net account return after 1.09% account-equity fees/slippage.
Both use the same initial stop, **2490.31**. The very different results show
that the allowed waiting window is a major part of the strategy definition.

At 5×, the largest archive initial-stop distance implied **5.55% of account
equity** loss for the first unit before costs, funding, gaps, or later units.
Three units mean up to 75% account-equity margin and 375% account-equity
notional exposure. This simulation does not model mark-price liquidation,
margin mode, intrabar order sequencing beyond its conservative stop priority,
or full intratrade account drawdown. Those limits and the small candidate count
prevent strategy approval.

The Ningxia CPU audit node retains `archive-stage-pyramid-v2-{32,96}.json` and
`recent-stage-pyramid-v2-{32,96}.json` under
`/home/ubuntu/emergenzix-training-runs/20261116-eth-market-trace-v1/`, together
with the exact exploratory code copy `backtest_eth_stage_pyramiding_v2.py`.
The recent 24-hour result SHA-256 is
`06fe6bcc8377c4b4c0b060644eec63b8fa02ea1d2e31f24344cc7cf5b91e81f1`.
No automatic promotion, position permission or order permission was granted.
