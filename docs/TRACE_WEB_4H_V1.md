# Trace + Web Gating on the 4h Trend Engine — First Round

Status: **research only, mechanism check. 29-day sample, in-sample.**
No order path; no promotion.

## 1. Question

Can the repository's market-trace / web state machine improve the 4h trend
engine that was tested on BTC/ETH in `FOUR_HOUR_TREND_ROLL_V1.md`? This round
answers a narrower question first: does **gating entries / D+ adds** with the
15m web acceptance or trace regime, and using **web-node stops**, change the
result on the 29 days of trace data that now exists?

## 2. Data

- 15m trace store: `outputs/trace-web-2026-12-v1/data/<SYMBOL>/bars-*.jsonl`
  (pulled from the node's `data/trace-15m`), 29 days from 2026-11-16 23:00 UTC.
- 4h klines: `outputs/four-hour-roll-v1/data/<SYMBOL>-4h.json`, sliced to bars
  fully covered by the trace window.
- Evaluation window: **2026-11-17 00:00 → 2026-12-15 16:00 UTC, 173 4h bars**,
  BTC and ETH. A falling window: buy & hold −30.09% (BTC) and −23.17% (ETH).

## 3. What was built

`backend/emergenzix_api/trace_web_4h.py`

| Piece | Rule (ported from `ops/backtest_market_trace_profit_roll.py`, plus mirror) |
|---|---|
| Attack | matching trace regime (bullish for long / bearish for short) and price close within 1.5% of the prior-16-bar high/low, direction-aligned return |
| Breakout | a 15m close beyond that level |
| Accepted support / resistance | 2 full 15m bars (30 min) after breakout with no close back through the level by more than 0.5%; node = `min(level, post-low)` long / `max(level, post-high)` short |
| Rejected | close back through attack origin by 1%, or no breakout within 4h |
| False break | close back through the level by more than 0.5% after breakout |
| `web` gate | latest same-direction accepted node still fresh (≤24h) with price on the correct side |
| `trace` gate | any directional trace regime printed in the last 4h of 15m bars |
| `web` stop | `node × (1 −/+ 1.0 × V4h)`, `V4h` = median of the last 6 completed 4h amplitude ratios `(H−L)/prev_close` |

`run_four_hour_roll` gained three optional parameters — `entry_gate`,
`add_gate`, `stop_nodes` — all `None` by default, so the committed baseline
results are unchanged (18 tests pass).

## 4. First-round result

| Symbol | Variant | Return | Max DD | Sharpe | Campaigns | Tranches | Win rate |
|---|---|---|---|---|---|---|---|
| BTC | price_wide (3×ATR trail + roll) | −3.48% | 6.92% | −2.63 | 8 | 10 | 0.20 |
| BTC | trace gate | −2.51% | 6.92% | −1.87 | 7 | 9 | 0.22 |
| BTC | web gate | −3.48% | 6.92% | −2.63 | 8 | 10 | 0.20 |
| BTC | web gate, no roll | −2.57% | 4.99% | −2.40 | 8 | 8 | 0.13 |
| BTC | web gate + web stop | −4.89% | 5.58% | −6.66 | 9 | 10 | 0.20 |
| BTC | buy & hold | −30.09% | — | — | — | — | — |
| ETH | price_wide (3×ATR trail + roll) | −5.63% | 6.53% | −8.82 | 8 | 8 | 0.00 |
| ETH | trace gate | −5.63% | 6.53% | −8.82 | 8 | 8 | 0.00 |
| ETH | web gate | −5.63% | 6.53% | −8.82 | 8 | 8 | 0.00 |
| ETH | web gate, no roll | −5.63% | 6.53% | −8.82 | 8 | 8 | 0.00 |
| ETH | web gate + web stop | −4.02% | 4.60% | −7.35 | 8 | 8 | 0.13 |
| ETH | buy & hold | −23.17% | — | — | — | — | — |

Web state counts in the window: BTC 38 accepted supports / 55 accepted
resistances / 14 up-rejected / 11 down-rejected / 8 false breaks; ETH 31 / 53 /
18 / 15 / 7. Trace event bars: BTC 82 bullish / 106 bearish; ETH 77 / 105.

## 5. What this says

1. **In this falling window all variants lost money, but far less than buy &
   hold** (−2.5% to −5.6% versus −23% to −30%). The 4h engine was short-biased
   and the stops did most of the defensive work; an 8-campaign sample is too
   small to read as edge.
2. **The web gate was loose, not decisive.** `web_gate` is identical to the
   baseline on both symbols: with 31–55 accepted nodes per symbol in 29 days
   (about 2–3 a day), the latest accepted node is almost always fresh within
   24h and price is on the correct side, so the gate passed at every entry
   and add. The trace gate behaved the same on ETH and only changed one BTC
   campaign.
3. **Rolling adds did not help here.** Only BTC rolled at all (10 tranches from
   8 campaigns); switching adds off improved BTC from −3.48% to −2.57% and cut
   drawdown from 6.92% to 4.99%. ETH never added.
4. **Web-node stops were mixed.** ETH did better with the web stop (−4.02%,
   DD 4.60%) than with the 3×ATR trail (−5.63%, DD 6.53%); BTC did worse
   (−4.89% versus −3.48%). One window cannot tell which stop rule is better.
5. **Mechanically the pipeline works**: 15m trace → 4h web state → engine gate
   → report, with the same state machine the repository documents. What is
   missing is a strict test of *selectivity*, not more gates.

## 6. Limits

- 29 days, one regime (down), in-sample; 173 four-hour bars; no walk-forward.
- `web` gate TTL 24h is too permissive to be a filter (see finding 2).
- The web/stop formula uses `V4h` median amplitude of the last six completed
  4h bars; the repository document's long-history OI timing caveat still
  applies to the state triggers.
- No funding, liquidation, slippage beyond the 5+2 bps assumption; no partial
  fills; stop fills at the stop price or gap open.
- State machine port excludes position sizing from `MARKET_TRACE_WEB_VOLATILITY_STOP_METHOD_V1`
  (A/B/C 10% risk tranches, attack/base lambda, account floor) — those are
  stage two.

## 7. Next (stage two)

1. **Tighten selectivity**: require the acceptance to be the *most recent*
   event (only one per direction per 4h?), test TTL 4h/8h/12h, require
   `strength_score ≥ 2`, or require the node to be re-tested (price comes back
   to the node and holds).
2. **Walk-forward**: fit gate/stop parameters on the first half of a longer
   trace history (merge the old ETH 15m trace and the node's BTC-only
   `derivatives-15m` data), evaluate on the second half.
3. **Stage two sizing**: use the web volatility stop for A/B/C position sizing
   per the repository method and re-test.

## 8. Reproduce

```bash
cd backend
python -m emergenzix_api.trace_web_4h \
  --trace-dir ../outputs/trace-web-2026-12-v1/data \
  --kline-dir ../outputs/four-hour-roll-v1/data \
  --output-dir ../outputs/trace-web-2026-12-v1
```

Artifacts: `outputs/trace-web-2026-12-v1/trace-web-4h-report.{json,md}`.
Tests: `backend/tests/test_trace_web_4h.py` (7) + `test_four_hour_roll.py` (11).
