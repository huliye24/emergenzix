# WDC / STXX Forward Watch Plan

As of the latest closed daily State64 v3-Daily observations and live watcher context.
This is a watch plan, not an order instruction. No pre-orders are placed.
The exchange hard stops and partial-stop executors remain authoritative.

## Current state

| Vessel | State64 v3-Daily | State sample | 6-day up probability | Live scenario |
|---|---|---:|---:|---|
| WDCUSDT | `011111` | 0 | n/a | SHALLOW_PULLBACK |
| STXXUSDT | `001111` | 9 | 22.2% | SHALLOW_PULLBACK |
| WDC (US equity) | `001110` | 166* | 43.4% | not live |
| STX (US equity) | `001110` | 146* | 39.7% | not live |

`*` US equity 20-year sample; live perps use the shorter Binance daily history.

Current playbook: `NO_ADD; observation only` for both live contracts.
The model is advisory only and currently outputs HOLD.

## WDCUSDT next levels

| Zone | Trigger | Action / plan |
|---|---|---|
| Breakout | 4h close above **384.02** and retest holds | No pre-order. Wait for trend confirmation; model may consider ADD only after V3/risk checks |
| Current shallow | 366.41–384.02 | HOLD; no ADD |
| 0.382 | 355.52–366.41 | HOLD; no ADD; watch |
| 0.500 | 346.72–355.52 | 4h close below 346.72 → partial-stop executor reduces 0.01 |
| 0.618 | 337.92–346.72 | Cumulative reduce to 0.03 below 337.92 |
| 0.700 | 331.80–337.92 | Cumulative reduce to 0.04 below 331.80 |
| Deep pullback | 295.5–331.80 | Tail 0.01 left; reduce/exit per model/risk; no add |
| Hard stop | At or below **295.5** | Exchange STOP_MARKET reduceOnly; authoritative |

## STXXUSDT next levels

| Zone | Trigger | Action / plan |
|---|---|---|
| Breakout | 4h close above **636.45** and retest holds | No pre-order. Wait for trend confirmation; model may consider ADD only after V3/risk checks |
| Current shallow | 580.85–636.45 | HOLD; no ADD |
| 0.382 | 563.67–580.85 | 4h close below 563.67 → partial-stop executor reduces 0.01 |
| 0.500 | 546.49–563.67 | 4h close below 546.49 → reduce remaining 0.01 (flat) |
| 0.618 | 534.56–546.49 | 4h close below 534.56 → close all |
| Deep | 485.0–534.56 | No add; reduce/exit per model/risk |
| Hard stop | At or below **485.0** | Exchange STOP_MARKET reduceOnly; authoritative |

## Market-state change rule

- State64 v3-Daily is computed only from **closed daily bars**.
- On every new daily close, re-check the state and the current registry playbook.
- A state change alone is not an entry signal; it only changes the allowed-action context.
- The existing partial-stop ladders are triggered by **4h close** rules.
- No pre-orders for upside breakout; no averaging down.
- If data is missing, the model call fails, or risk checks fail: fail closed / HOLD.

## Current live constraints

- WDCUSDT: hard stop 295.5; no add.
- STXXUSDT: hard stop 485.0; no add.
- Existing partial-stop executors continue running.
- Model watcher continues read-only; no order authority.
