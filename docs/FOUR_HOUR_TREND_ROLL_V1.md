# 4-Hour Trend with Dynamic Stops and Profit-Funded Rolling Adds — v1

Status: **research only. Not promoted. No order permission.**

The question: on a 4-hour timeframe, does a **dynamic stop** (trailing) plus
**profit-funded rolling adds (浮盈滚仓)** beat a static stop? The rule set is the
one recorded in [MARKET_TRACE_4H_ROLLING_METHOD_V1.md](MARKET_TRACE_4H_ROLLING_METHOD_V1.md),
simplified to price-only signals so it can be applied to BTC and ETH.

## 1. What was built

`backend/emergenzix_api/four_hour_roll.py`

| Rule | Implementation |
|---|---|
| Entry | Donchian breakout: close above the prior 20-bar high (long) or below the low (short) |
| Initial stop | 2 × ATR(14) from entry; tranche sized so a stop costs 1% of equity |
| Dynamic stop | Chandelier: highest high since entry − `trail_mult` × ATR (mirror for shorts); ratchets only |
| Rolling adds | D+ may spend only `max(0, locked profit − open risk)`; needs price to advance 1.5 × ATR from the previous add; max 6 tranches |
| Campaign exit | 8% equity drawdown from the campaign peak, or every tranche stopped |
| Costs | 5 bps fee + 2 bps slippage per side; stop fills at the stop price or the open on a gap |
| Leverage | gross cap 3× (10× variant tested); no liquidation or funding modelled |

Data: Binance USDⓈ-M futures `BTCUSDT` and `ETHUSDT`, **4h bars from 2021-01-01 to
2026-12-15 (13,050 bars each)**, pulled from the public klines endpoint through
the node's pinned proxy. Raw bars: `outputs/four-hour-roll-v1/data/`.

## 2. Full-sample result (2021-01 → 2026-12)

| Symbol | Variant | Return | Max DD | Sharpe | Campaigns | Tranches |
|---|---|---|---|---|---|---|
| BTC | static stop | +6.93% | 31.53% | 0.15 | 77 | 77 |
| BTC | static stop + roll | +6.93% | 31.53% | 0.15 | 77 | 77 |
| BTC | trailing stop (2×ATR) | −4.83% | 19.55% | −0.04 | 536 | 536 |
| BTC | trailing + roll (2×ATR) | +10.78% | 31.13% | 0.18 | 528 | 750 |
| BTC | **trailing + roll (3×ATR)** | **+178.70%** | 28.84% | **0.76** | 413 | 670 |
| BTC | trailing + roll (3×ATR, 12-bar cooldown) | +165.26% | 26.34% | **0.82** | 311 | 506 |
| BTC | trailing + roll (3×ATR, 10× cap) | +232.48% | 28.84% | 0.75 | 414 | 671 |
| BTC | buy & hold | +55.52% | — | — | — | — |
| ETH | static stop | −1.81% | 29.05% | 0.04 | 67 | 67 |
| ETH | static stop + roll | −1.81% | 29.05% | 0.04 | 67 | 67 |
| ETH | trailing stop (2×ATR) | −9.34% | 21.05% | −0.13 | 536 | 536 |
| ETH | trailing + roll (2×ATR) | −21.23% | 38.87% | −0.15 | 527 | 754 |
| ETH | **trailing + roll (3×ATR)** | **+21.90%** | 31.90% | 0.26 | 436 | 676 |
| ETH | trailing + roll (3×ATR, 12-bar cooldown) | +11.67% | 36.33% | 0.20 | 329 | 509 |
| ETH | trailing + roll (3×ATR, 10× cap) | +20.18% | 35.88% | 0.26 | 436 | 676 |
| ETH | buy & hold | +89.70% | — | — | — | — |

## 3. In-sample vs recent split

| Symbol | Variant | 2021–2023 | 2024–2026 | Buy & hold 2021–23 / 2024–26 |
|---|---|---|---|---|
| BTC | static stop | +7.86% | −16.68% | +46.17% / +6.39% |
| BTC | trailing stop (3×ATR) | −6.20% | +0.29% | |
| BTC | trailing + roll (3×ATR) | +89.63% | +47.03% | |
| BTC | trailing + roll (3×ATR, 10× cap) | +144.99% | +37.26% | |
| ETH | static stop | −8.11% | +7.94% | +209.81% / −38.77% |
| ETH | trailing stop (3×ATR) | −9.93% | +1.11% | |
| ETH | trailing + roll (3×ATR) | −20.29% | +55.41% | |
| ETH | trailing + roll (3×ATR, 10× cap) | −20.73% | +54.08% | |

The two halves disagree sign for sign on ETH and for the leverage variant on BTC.
The "2024–2026" half is a period split, **not** a true holdout: the 3×ATR trail was
chosen after seeing the full sample.

## 4. What this actually says

1. **A static stop cannot fund rolling adds — by construction.** The static stop
   never rises above the entry, so locked profit is never positive, `max(0, L − O)`
   is zero, and `static_stop + roll` is byte-identical to `static_stop` for both
   symbols. Your instinct that dynamic stop and dynamic adds belong together is
   mechanically correct: **the trailing stop is what creates the locked profit that
   the D+ tranche is allowed to spend.**
2. **Trail width dominates rolling.** With a 2×ATR trail the book churns (528–536
   campaigns, 750–754 tranches) and loses; with 3×ATR it earns. The same 24-config
   grid produces a median BTC return of +15.1% (22/24 positive) and an ETH median
   of +1.1% (15/24 positive). A single "4h + roll" number is not a result; the
   result is a fragile parameter region around "wide trailing".
3. **Rolling adds amplify the trend when the trend exists.** 2024–2026: BTC
   trailing-only +0.29% → trailing+roll +47.03%; ETH +1.11% → +55.41%. In
   2021–2023 ETH the same rolling book lost −20% while buy & hold made +210%:
   adds expand profit in a trend and expand loss in a whipsaw.
4. **Leverage is not a free multiplier.** BTC 2021–23: 10× cap +144.99% vs +89.63%;
   BTC 2024–26: +37.26% vs +47.03%; ETH 2024–26 max drawdown rose from 27.28% to
   35.88% with no return gain. With a 68 USDT wallet and 8× open positions, the
   10× variant is not relevant risk capacity.
5. **This is a price-only proxy, not the full market-trace method.** The repository
   method reviews 4-hour market structure on 15-minute spot/perp/OI traces and uses
   structural lows as stops; this engine uses Donchian + ATR. The two should not be
   compared numerically.

## 5. Limits

- Price-only, single asset, no OI / spot flow / funding / liquidation.
- In-sample parameter selection; the period split is not a held-out test.
- 4h bars; intrabar stop fills assume the stop price (or the open on a gap); no
  partial fills, spread widening, exchange outage or funding payments.
- Stops are checked on every 4h bar, not tick by tick; a wick through the stop
  is filled at the stop price.
- 10× cap is simulated capacity; gross leverage drifts above the cap when equity
  falls (observed max 11.77).

## 6. Reproduce

```bash
cd backend
python -m emergenzix_api.four_hour_roll \
  --data-dir ../outputs/four-hour-roll-v1/data \
  --output-dir ../outputs/four-hour-roll-v1
```

Outputs: `outputs/four-hour-roll-v1/four-hour-roll-report.{json,md}` and
`four-hour-roll-split.{json,md}`; per-variant equity curves under `curves/`.

## 7. Verification

- `backend/tests/test_four_hour_roll.py` — 11 tests: deterministic replay,
  static stop vs static+roll identity (the funding rule), every ADD funded by
  positive `locked − open risk`, rolling adds more tranches and amplifies a
  trending fixture, shorts mirror on a downtrend, invalid parameters fail closed.
- Two Binance fetches produced 13,050 4h bars per symbol (2021-01-01 → 2026-12-15).

## 8. Next bounded steps

1. **Walk-forward** the trail width and add spacing: fit on 2021–2023, test on
   2024–2026, then roll forward quarter by quarter; report the distribution, not
   one number.
2. **Add the missing leading evidence**: 4h OI / funding / spot-perp flow, which is
   what the repository's own 4h method actually uses.
3. **Shadow monitor** on the node: emits "move stop to X / add 1 tranche / exit"
   for BTC and ETH every 4h; PAPER only, no orders, until the walk-forward passes.
