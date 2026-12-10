# Tokenized-equity basis — Binance prints vs underlying closes

Generated: `2026-12-10T02:30:34.239672+00:00`

Research only. No promotion or order permission is granted, and no bar from one
provider is used to fill a bar from the other.

## Daily basis

| Instrument | Token | Common days | Window | Mean | Median | Stdev | Min | Max | Latest | Return corr |
|---|---|---|---|---|---|---|---|---|---|---|
| AMD | `AMDBUSDT` | 119 | 2026-06-23 → 2026-12-09 | +0.04% | +0.03% | 1.61% | -8.65% | +6.60% | +1.34% | 0.897 |
| MU | `MUBUSDT` | 126 | 2026-06-11 → 2026-12-09 | +0.19% | +0.08% | 1.90% | -3.19% | +15.87% | +0.50% | 0.901 |
| WDC | `WDCBUSDT` | 110 | 2026-07-07 → 2026-12-09 | -0.17% | -0.05% | 1.85% | -11.59% | +5.04% | +1.63% | 0.889 |
| STX | `STXBUSDT` | 69 | 2026-09-02 → 2026-12-09 | -0.22% | -0.03% | 1.48% | -5.22% | +4.77% | +0.69% | 0.936 |
| AMAT | `AMATBUSDT` | 94 | 2026-07-29 → 2026-12-09 | +0.06% | +0.06% | 1.23% | -4.75% | +3.55% | +0.59% | 0.923 |
| SHAZ | `SHAZBUSDT` | 50 | 2026-09-30 → 2026-12-09 | +0.16% | +0.27% | 2.39% | -5.10% | +6.80% | +4.47% | 0.947 |

## Intraday liquidity (15m prints)

| Instrument | Bars | Missing 24x7 slots | Zero-volume share | US-session volume share |
|---|---|---|---|---|
| AMD | 999 | 0 | 0.60% | 37.70% |
| MU | 999 | 0 | 0.00% | 46.76% |
| WDC | 999 | 0 | 7.01% | 39.18% |
| STX | 999 | 0 | 12.41% | 28.76% |
| AMAT | 999 | 0 | 8.31% | 41.97% |
| SHAZ | 999 | 0 | 5.91% | 39.10% |

## Reading notes

- A positive basis means the token traded above the underlying close.
- The basis is measured at two different closes (24x7 vs US session), so part of
  the spread is timing, not mispricing.
- Zero-volume share is the fraction of 15-minute bars with no trades. A high value
  means a 15-minute strategy cannot assume a fill.
