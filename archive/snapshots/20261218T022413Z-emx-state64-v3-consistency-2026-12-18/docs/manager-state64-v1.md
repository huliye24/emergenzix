# State64 v1 — 64 Market States and Conditional Playbook

## 1. Fixed market-state layer

State64 v1 freezes six binary conditions and exactly 64 combinations:

| Bit | Name | 1 means |
|---|---|---|
| 1 | `1d_trend` | 1D bullish trend |
| 2 | `4h_trend` | 4h bullish trend |
| 3 | `momentum` | 4h close above prior 4h close |
| 4 | `volume` | volume above prior 20-bar 4h median |
| 5 | `taker_buy` | taker-buy quote share > 50% |
| 6 | `volatility` | ATR above prior 20-bar 4h median |

The market-state layer does not grow beyond 64. A seventh market bit would
require State64 v2 and invalidate cross-version comparisons.

## 2. Condition layer (does not create new states)

Every state is interpreted with these overlays:

- asset: BTCUSDT, WDCUSDT, STXXUSDT;
- timeframe / holding time;
- position side, size, entry, cost and floating PnL;
- hard stop and partial-stop ladder progress;
- total risk, risk governor state and remaining budget;
- V3 live playbook and model context.

The conditional decision is:

```text
Plan = f(State64, asset, time, position, risk)
```

It is not a 65th state and not a 128-state expansion.

## 3. Statistical protocol

- state formed at a completed 4h close;
- outcomes from the next 4h open;
- 3-bar and 6-bar close outcomes;
- binomial z / normal approximation for p_up_6;
- Bonferroni correction across 64 states;
- no costs in the raw historical probability;
- descriptive study, not a live entry signal.

## 4. BTC result and decision tiers

All 64 states occurred in BTCUSDT history (15,258 4h bars / 2,543 1D bars;
15,232 valid observations). No state passed Bonferroni 0.05/64.

| Tier | Count | Plan |
|---|---:|---|
| `LONG_WATCH` | 6 | Observe only; ADD requires asset-specific structure, V3 permission, profit, +1R, 24h, batch and risk checks |
| `BEARISH_WATCH` | 2 | No add; keep partial-stop ladders; model may reduce/exit; hard stop stays |
| `NEUTRAL_NO_ADD` | 49 | No add; manage existing risk |
| `SPARSE_NO_ACTION` | 7 | Insufficient sample; no new action |

`LONG_WATCH` states: `110101`, `111010`, `110001`, `101111`, `100001`, `110010`.

`BEARISH_WATCH` states: `011110`, `101100`.

## 5. Current WDC/STXX state

WDCUSDT and STXXUSDT are both currently `010111`:

- WDC own sample: 4;
- STXX own sample: 12;
- BTC same-state sample: 45;
- BTC 6-bar up probability: 44.4%;
- BTC 6-bar average return: -0.37%.

Decision: No add. Continue WDC/STXX partial-stop ladders and fixed hard stops;
model remains observational until conditional sample size and forward evidence
are sufficient.

## 6. Boundary

This is a **risk-triage playbook**, not proof of a universal market law. The
six bits are a chosen coordinate system. No state automatically opens or adds a
position; the deterministic risk kernel and the existing V3/position rules
remain authoritative.
