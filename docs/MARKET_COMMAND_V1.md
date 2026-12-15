# Iron Horizon Market Command — v1

Status: **research report pipeline. No order path, no automatic promotion.**

Implements the five-step method:

1. **Intelligence** — Iron Horizon events (news/filings) + structural calendar
   (halving cycle, lock-up expiry, macro dates) are scored with direction,
   source weight, category weight and an age decay.
2. **Trace verification** — 15m perp/spot taker flow, OI change, top long-short
   position ratio and funding produce a fund-flow score. Intel is `verified`
   when its sign agrees with the flow, `contradicted` otherwise; fund flow wins.
3. **Resistance and momentum** — nearest support/resistance from 3d/7d/29d
   swing levels, volume nodes and the latest accepted web nodes; momentum from
   price, taker flow, OI and funding; the least-resistance side from momentum
   plus room to each side.
4. **Position management** — direction, conviction, risk-based size, stop from
   the web node +/- lambda * V4h (ATR fallback); D+ only with a fresh accepted
   web node and locked profit > open risk; max 6 tranches; 8% campaign drawdown.
5. **Risk control** — data freshness, stop distance, gross leverage cap, margin
   buffer, stop coverage, and a hard block: no new notional while gross
   leverage exceeds 3x equity.

## Files

- `backend/emergenzix_api/market_command.py` — pipeline + CLI.
- `backend/tests/test_market_command.py` — 7 tests.
- `ops/iron_horizon_calendar.json` — calendar entries needing a date
  (MU two-year lock-up expiry, FOMC placeholder); confirmed BTC halvings are in
  the module defaults (2024-04-20, next ~2028-04 estimated).

Run:

```bash
cd backend
python -m emergenzix_api.market_command \
  --trace-dir ../outputs/trace-web-2026-12-v1/data \
  --events-dir ../outputs/market-command-2026-12-15/data/events \
  --kline-dir ../outputs/four-hour-roll-v1/data \
  --account-json ../outputs/market-command-2026-12-15/data/account.json \
  --calendar ../ops/iron_horizon_calendar.json \
  --output-dir ../outputs/market-command-2026-12-15
```

(The account snapshot and events copy under `outputs/market-command-2026-12-15/data/`
are local working copies and are not committed.)

## Snapshot 2026-12-15 23:22 UTC (report output)

| | BTC | ETH |
|---|---|---|
| News intel score | −0.006 (18 items) | +0.103 (13 items) |
| Structural (halving) score | +0.234 | 0.000 |
| Flow score (24h) | −0.156 | +0.175 |
| Momentum score | −0.128 | +0.312 |
| Verification | unverified (flow bearish, intel neutral) | **verified** (both bullish) |
| Price | 44,968.8 | 1,400.73 |
| Nearest resistance | 45,151.6 (+0.41%) | 1,497.51 (+6.91%) |
| Nearest support | 44,743.16 (−0.50%) | 1,391.7 (−0.64%) |
| Latest web support / resistance | 44,710.8 / 45,151.6 | 1,391.7 / 1,373.68 |
| 4h median amplitude V4h | 3.436% | 2.975% |
| Plan | **flat** (combined score inside flat zone) | **long, high conviction**, entry 1,400.73, stop 1,350.30 (−3.6%), risk 0.684 USDT |
| Size | 0 | **0 — blocked by gross leverage cap** (gross 394.35 vs cap 3×68.45 = 205.35) |

Perp/spot taker net (24h): BTC +0.0082 / +0.0128, OI +3.13%, price −0.70%,
top position ratio 1.98 (Δ +0.087); ETH +0.0148 / +0.0400, OI +0.12%, price
+1.84%, top position ratio 1.94 (Δ −0.167).

Intel-only tickers: MU +1.000 (68 items, top: Micron rises 4% ahead of the
Dec 17 report), AMD +0.825 (31), SHAZ +0.084 (2). Calendar pending: MU two-year
lock-up expiry (add confirmed date), FOMC rate decision placeholder.

Account risk flags from the snapshot: gross leverage 5.76× fails the 3× cap;
MU stop coverage 1.769 fails the 10% band (stop qty 0.23 vs position 0.13);
AMD 1.02 and BTC 1.00 are within band; available margin 18.92 USDT (27.6%)
passes.

## Limits

- The news classifier is a keyword/topic heuristic, not semantics: e.g.
  "Coinbase falls 4% as Bitcoin slides" is scored negative while
  "Bitcoin buyers stack $250M orders near $40K … retest of crash low is a real
  risk" is scored positive because of the bullish keywords. Treat the intel
  score as a weak prior, which the flow layer has to verify.
- Stock tickers (MU/SHAZ/AMD) have intel only; there is no stock trace/flow
  verification in the repository yet.
- Structural calendar dates for MU lock-up expiry and FOMC are not configured.
- No exchange order is placed; the plan is a report object. Live execution
  still requires the owner's instruction and the trading safety rules.
- Risk thresholds (3× gross cap, 1%/0.5% risk, 3× per-plan notional cap) are
  first-pass choices and are not tuned.

## Next

1. Run this on the node every 4h (timer) with a read-only account snapshot and
   push/email the report.
2. Confirm the missing calendar dates (MU lock-up expiry, FOMC schedule).
3. Validate the intel keyword score against forward returns; replace with a
   better classifier only if it beats the flow layer.
4. Add stock flow/positioning data for MU/AMD so their intel can be verified
   the same way as BTC/ETH.
