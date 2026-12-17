# Typed Risk Kernel (architecture step 1)

## Objective

Move from ad-hoc day scripts / dicts to a single typed boundary:

```text
Strategy -> TradeSignal -> RiskKernel -> RiskDecision -> (future) paper/live executor
```

- Strategy submits only a `TradeSignal` (symbol, module, permission, side, reference price, technical stop distance).
- Strategy cannot choose quantity, risk %, leverage, final stop, or place orders.
- `RiskKernel` is the only place that produces a `RiskDecision`.
- Kernel is pure/deterministic: no network, no model call, no exchange, no order placement.

## Contracts

`backend/emergenzix_api/risk_kernel.py`:

- `Side` enum: LONG / SHORT.
- `TradeSignal` frozen dataclass; validates permission/side orientation, positive prices, tradable module; cannot use `NO_TRADE`.
- `RiskConfig` frozen dataclass; validates risk/leverage/stop/tail bounds.
- `RiskContext` frozen dataclass: equity, high-water mark, consecutive losses, existing position, optional model action/confidence.
- `RiskDecision` frozen dataclass: allowed, reason, qty, entry, stop, notional, risk %, leverage, stress loss %, governor state, model brake, tail-capped flag.
- `RiskKernel.evaluate(signal, ctx)` checks in order:
  1. no new entry while a position exists (no hidden averaging down);
  2. stop distance within [3.5%, 12%];
  3. model entry brake: EXIT/HIGH_RISK conf>=0.70 blocks; REDUCE halves; HOLD/ENTER cannot authorize;
  4. equity-curve risk governor: 10% drawdown or 2 losses -> half, 20% -> pause;
  5. risk-based size, step-size rounding;
  6. leverage cap;
  7. tail gap cap (BTC/ETH 30%, WDC/STXX 50%, max 25% equity stress loss); if exceeded, shrink quantity to cap; if still zero -> deny;
  8. unknown symbol / no gap assumption -> fail closed.

## Important invariant

Under the tail-risk policy, an 8% risk / 3.5% stop BTC entry is **not allowed at full size**:
the kernel reduces notional to the gap-stress cap (≈0.833x equity at 30% gap, 25% max loss),
lowering actual risk to about 2.9%. If the owner wants 8% risk, the stop must be wider,
leverage/notional lower, or a tail hedge used. The kernel enforces survival over target R.

## Tests

`backend/tests/test_risk_kernel.py` 9/9:
- valid signal + tail cap;
- permission/side and stop bounds;
- existing position block;
- model EXIT block / REDUCE half;
- governor half/pause;
- unknown symbol fail closed;
- leverage cap;
- model HOLD cannot authorize/increase risk.

## Status

- Foundation implemented; tests passing.
- Not yet wired to existing day scripts / live; next step is to replace paper entry sizing with this kernel.
- No live orders, no new model authority, no stop widening.
