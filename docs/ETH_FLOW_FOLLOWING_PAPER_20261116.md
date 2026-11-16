# ETH data-only flow following — PAPER study, 2026-11-16

**Status:** implemented as a read-only simulation, not a validated strategy or
an order system. No chart-pattern or TradingView input is used. The researcher
may inspect price data, but all signals come from completed market-data rows.

## Fixed first-pass interpretation

- A 15-minute spot taker-buy or taker-sell amount is a surge when it is at least
  1.8 times the median of the preceding 16 complete intervals and represents
  at least 55% of that interval's spot taker quote volume.
- Long entry: spot buy surge and rising spot close. Short entry: spot sell surge
  and spot close below the lowest spot price in the preceding 16 intervals.
- Long exit: spot sell surge. Short exit: spot buy surge, or a spot sell surge
  accompanied by at least 0.3% OI contraction over one interval. An open
  position otherwise exits after at most 96 intervals (24 hours).
- Every signal is filled two 15-minute opens later using the **perpetual**
  price. Only one position is open at a time. The strategy does not assert that
  OI growth identifies short rather than long positions.

These thresholds are explicit first-pass assumptions. They were not selected
by optimizing the reported windows. Market phases such as low-price inventory
building, higher-price rally and exhaustion are not yet encoded.

## Cost and exposure assumptions

Every trade uses 10% of current account equity as isolated-margin allocation.
The three scenarios apply 1x, 3x or 5x leverage to that allocation. A 0.30%
round-trip cost on position notional represents assumed fees and slippage.
Historical Binance USD-M funding rates are applied to each held position.
Adverse intratrade perpetual high/low is checked for a simple possible
liquidation flag; this uses last-trade prices, not the exchange's mark-price,
maintenance-margin and liquidation engine. Zero flags do not certify that a
real exchange account would avoid liquidation. Equity drawdown is marked at
trade exits only.

## Results

The data files are the two immutable datasets documented in
`ETH_MARKET_TRACE_GPU_RESEARCH_20261116.md`. Both runs use the same fixed rule.
Results below are **account-level**, after assumed costs and funding.

| Data window | Trades (long/short) | 1x account return | 3x account return | 5x account return | 5x exit-marked drawdown |
| --- | ---: | ---: | ---: | ---: | ---: |
| 2026-07-01–10-14 | 397 (290/107) | −10.06% | **−27.33%** | **−41.38%** | 43.25% |
| 2026-10-18–11-16 07:45 UTC | 106 (66/40) | −1.51% | **−4.49%** | **−7.43%** | 11.77% |

Win rates were 24.43% and 27.36%, respectively. The simple last-price
liquidation proxy raised no flag. These results do **not** support applying
3–5x leverage to this first-pass rule.

## Audit artifacts and limits

Full JSON reports and individual trades are retained on the Ningxia CPU node
under `/home/ubuntu/emergenzix-training-runs/20261116-eth-market-trace-v1/`:
`archive-flow-follow-paper.json`, `archive-flow-follow-paper.trades.json`,
`recent-flow-follow-paper.json` and `recent-flow-follow-paper.trades.json`.
The full strategy is in `ops/evaluate_flow_following_eth.py`; narrow tests are
in `backend/tests/test_evaluate_flow_following_eth.py`.

The two study windows were already examined while forming this hypothesis.
They are retrospective research and do not establish prospective edge. The
fixed thresholds also ignore passive limit orders, order-book replenishment,
cross-exchange flow and the difference between opening and closing OI by side.
No result grants position, order or LIVE permission.
