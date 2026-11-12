# Completed-bar stop evidence v1

**Status: implemented and locally tested; no live market feed or API integration.** This is a PAPER candidate calculator for a direction chosen by the user. It never determines whether a trade should be opened.

Input is an explicit `BINANCE_USDM_PUBLIC_KLINE` source label, one of BTCUSDT/ETHUSDT/BNBUSDT/SOLUSDT, LONG or SHORT, an entry price, an aware `as_of` decision timestamp, and ordered 4h perpetual OHLCV bars. The label is a caller declaration; v1 does not authenticate the data source. The next integration must verify provider provenance before treating bars as exchange observations.

Only bars whose full four hours ended at or before `as_of` are eligible. The last 21 completed bars must be on the UTC 4h grid and contiguous; the last close may be at most eight hours old. Missing, duplicated, off-grid, future-only, or stale evidence blocks a stop candidate. The newest forming candle cannot change the candidate or its SHA-256 evidence fingerprint.

The calculator uses the latest 14 true ranges for ATR and the latest 20 completed highs/lows for structure. With a 0.15 ATR structure buffer, the SHORT stop is `max(entry + 2×ATR, 20-bar high + buffer)` and the LONG stop is `min(entry − 2×ATR, 20-bar low − buffer)`. This deliberately chooses the wider of volatility and structure protection. The existing risk calculator then reduces proposed notional to fit its account-equity risk budget; it never moves the stop to make a position fit. A liquidation snapshot before the candidate stop blocks the plan.

The calculation is a transparent heuristic, not a trained BRLA-G2 prediction or an out-of-sample validated profitable signal. It does not account for funding, order-book liquidity, exchange quantity filters, price gaps, or stop-fill guarantees. Outputs remain `PAPER`, with order permission false. No order adapter is called.
