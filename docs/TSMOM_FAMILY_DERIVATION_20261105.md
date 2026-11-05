# TSMOM strategy-family derivation acceptance

## Status

- Date: 2026-11-05
- Execution mode: `RESEARCH_ONLY`
- Order permission: `false`
- Automatic promotion: `false`
- Outcome: one statistically stable research candidate; no mature strategy and no LIVE approval
- Public report: <https://postyouth.club/trade/docs/strategies/research-strategies/01e-time-series-momentum-family-v1>

## Frozen family

The family was declared before the shared-path rerun. It contains the frozen
540-bar long/cash parent plus five descendants: a Kaufman-efficiency range
gate, dual-horizon consensus, 15% volatility targeting, range gate plus
volatility targeting, and dual-horizon long/short plus volatility targeting.
No parameter search was performed after observing the results.

## Evidence stages

| Stage | Scope | Result identity | Reproduction |
| --- | --- | --- | --- |
| Random stress | 9 mechanisms × 256 seeds × 6 variants = 13,824 runs | `cb61ae53500d874877d9db2f3e08bbf57c4c6d92ad722685bbe11342d8aec377` | JSON, CSV and SVG byte-identical |
| Independent confirmation | fixed six-state arena plus 256 BTC Stationary Bootstrap paths | `76bb748569e716d3a212d4be98dcbfb3697502ecca4ff60e1dbafff9eca8c7bc` | JSON and CSV byte-identical |
| Overfitting tribunal | 17,947 aligned BTC observations, 66 CPCV splits | `c09cc4515db7e987aaf39145c9f0201c5bd09a05c7b4dc33e3918e2e33bbb05d` | JSON and split CSV byte-identical |
| Execution stress | 13,902 deterministic strategy-event/order-book combinations | `76c6878710ebdb6e2d70e27def1c9b187de80a7f1fd6bfd310b6ca6312810878` | JSON byte-identical |

All six variants used the same immutable random-stress archive:
`d0d4264af7870e11a8cdd12f7c8bb728d68fe0ea664a413d37f69fbe2b1487b8`.
Confirmation, tribunal and execution stages used the frozen BTCUSDT 4h asset:
`7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f`.

## Decision

`tsmom-range-vol15-540` is the only member eligible for the next research
stage. In random stress it improved the parent median from -23.44% to 0%, P05
from -55.76% to -2.73%, and median maximum drawdown from 31.45% to 1.22%.
The zero median reflects frequent cash exposure, not demonstrated positive
expectancy.

The independent BTC path distribution preserved the left-tail improvement:
P05 was -3.95% and median maximum drawdown was 2.84%. In the relative CPCV
tribunal the candidate was selected in all 66 training splits, with 6.06% PBO
and 0.9863 DSR. Its frozen chronological BTC result was +65.88% with 15.07%
maximum drawdown, but return kurtosis was approximately 194. These diagnostics
do not establish future profitability.

The candidate generated 2,052 small exposure adjustments versus 265 parent
switches, while total turnover fell from 265 to 74.36. The synthetic order
book was not calibrated to Binance historical L2 depth, so full fills are an
engineering observation rather than execution evidence.

## Rejected or retained siblings

- `tsmom-dual-consensus-180-540` did not improve the parent distribution.
- `tsmom-dual-long-short-vol15` remained materially negative in RANGE,
  FALSE_BREAKOUT and DISORDER and is stopped.
- `tsmom-range-gate-540` remains a documented low-frequency sibling, but was
  never selected over the range-plus-volatility candidate in the 66 CPCV
  training splits.
- `tsmom-vol15-540` provides single-factor attribution evidence only.

## Remaining acceptance gates

The candidate must still pass multi-asset tests, rolling out-of-sample tests,
historical L2 calibration, and forward PAPER observation. It must not receive
TESTNET or LIVE order permission from this evidence.

## Cloud evidence locations

- `/opt/emergenzix-research-runs/20261105-tsmom-family-random-stress-v1`
- `/opt/emergenzix-research-runs/20261105-tsmom-family-confirmation-v1`
- `/opt/emergenzix-research-runs/20261105-tsmom-family-tribunal-v1`
- `/opt/emergenzix-research-runs/20261105-tsmom-family-execution-v1`

The public documentation runtime is `emergenzix-docs-v15` on loopback port
3031. The previous `v14` container remains available for rollback.
