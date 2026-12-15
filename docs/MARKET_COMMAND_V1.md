# Iron Horizon Market Command — v1

Status: **research report pipeline. No order path, no automatic promotion.**

Implements the five-step method:

1. **Intelligence** — Iron Horizon events (news/filings) + structural calendar
   (halving cycle, lock-up expiry, macro dates) are scored with direction,
   source weight, category weight and an age decay.
2. **Trace verification** — 15m perp/spot taker flow, OI change, top long-short
   position ratio and funding produce fund-flow scores on **24h and 72h**.
   Intel is `verified` only when its score is meaningful (|score| >= 0.15) and
   agrees with both horizons; `contradicted` when it opposes the 24h flow;
   `conflicted` when 24h and 72h flow disagree. Fund flow wins.
3. **Resistance and momentum** — nearest support/resistance from 3d/7d/29d
   swing levels, volume nodes and the latest accepted web nodes; momentum from
   price, taker flow, OI and funding; regime from 7d/29d returns (`down` when
   29d <= -8%, or 7d <= -3% with a falling 29d; `up` symmetric; else `range`).
4. **Position management** — combined score
   `0.45*flow_24h + 0.20*flow_72h + 0.25*momentum_24h + 0.10*intel_score`
   (flat inside +/-0.15). High conviction requires `verified`, momentum
   alignment, a fresh web node, combined >= 0.35 and **not counter-trend**
   (1% risk). Medium conviction allows the other non-contradicted cases at
   0.5% risk, or 0.25% when it is counter-trend ("tactical"). Stop =
   web node +/- V4h (ATR fallback); D+ only with a fresh accepted web node,
   locked profit > open risk, 1.5xATR spacing, max 6 tranches; 8% campaign
   drawdown.
5. **Risk control** — data freshness, stop distance, gross leverage cap (3x),
   margin buffer (20%), stop coverage, and a hard block: no new notional while
   gross leverage exceeds 3x equity.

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

## Snapshot 2026-12-15 23:36 UTC (revised logic)

| | BTC | ETH |
|---|---|---|
| News intel score | −0.006 (18 items) | +0.103 (13 items) — below the 0.15 threshold |
| Structural (halving) score | +0.234 | 0.000 |
| Flow 24h / 72h | −0.156 / −0.257 | +0.175 / **−0.279** (timeframes disagree) |
| Momentum 24h | −0.140 | +0.315 |
| Regime (7d / 29d) | down (−5.33% / −31.09%) | down (−2.30% / −23.39%) |
| Verification | unverified (intel weak) | unverified (intel weak, 24h/72h conflict) |
| Price | 44,968.8 | 1,400.73 |
| Nearest resistance | 45,151.6 (+0.41%) | 1,497.51 (+6.91%) |
| Nearest support | 44,743.16 (−0.50%) | 1,391.7 (−0.64%) |
| Plan | **short, medium** (combined −0.163), blocked by gross leverage cap | **flat** (combined +0.11) |

Intel-only tickers: MU +1.000 (68 items, top: Micron rises 4% ahead of the
Dec 17 report), AMD +0.825 (31), SHAZ +0.084 (2). Calendar pending: MU two-year
lock-up expiry (add confirmed date), FOMC rate decision placeholder.

Account risk flags from the snapshot: gross leverage 5.76× fails the 3× cap;
MU stop coverage 1.769 fails the 10% band (stop qty 0.23 vs position 0.13);
AMD 1.02 and BTC 1.00 are within band; available margin 18.92 USDT (27.6%)
passes.

### Why the earlier ETH "long high" disappeared

The first version labelled ETH `long / high` because it only looked at the
24h window (+0.175 flow, +1.84% price, spot taker net +0.04) and treated a
+0.103 intel score as a direction. The 72h flow is −0.279, the 29d return is
−23.4%, OI rose 17.8% during the decline, and the top-position long/short
ratio fell by 0.167 over the last 24h — the 24h bounce did not survive
multi-timeframe and regime checks. The scoring now requires a meaningful intel
score, checks 24h vs 72h agreement, and labels counter-trend longs as at most
medium/tactical.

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
- Risk thresholds (3× gross cap, 1%/0.5%/0.25% risk, 3× per-plan notional cap)
  are first-pass choices and are not tuned.

## Next

1. Run this on the node every 4h (timer) with a read-only account snapshot and
   push/email the report.
2. Confirm the missing calendar dates (MU lock-up expiry, FOMC schedule).
3. Validate the intel keyword score and the flow weights against forward
   returns (walk-forward) before trusting conviction labels.
4. Add stock flow/positioning data for MU/AMD so their intel can be verified
   the same way as BTC/ETH.
