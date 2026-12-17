"""4h pyramid add rule (single improvement to amplify the 4h swing edge).

Only adds to an existing profitable 4h position when:
- a new same-direction 4h ENTRY_SETUP appears;
- price has advanced at least 1R in favor of the position;
- existing position is in profit (not averaging down);
- batches < 5;
- batch risk is 2% of current equity;
- resulting total hard-stop risk <= 15% of equity;
- stop is unchanged/reduced; no widening, no sizing by model.

This module only returns a plan; it never places orders.
"""
from __future__ import annotations

from typing import Any


def evaluate_4h_pyramid_add(
    *,
    side: str,
    entry: float,
    current_price: float,
    stop: float,
    setup: str,
    batches: int,
    equity: float,
    existing_risk_at_stop_pct: float,
    batch_risk_pct: float = 2.0,
    max_batches: int = 5,
    max_total_risk_pct: float = 15.0,
) -> dict[str, Any]:
    """Validate a 4h pyramid add and return a risk-engine plan (no order)."""
    side = side.lower()
    out: dict[str, Any] = {"allowed": False, "reason": "", "side": side, "stop": stop,
                           "batch_risk_pct": batch_risk_pct, "max_batches": max_batches,
                           "max_total_risk_pct": max_total_risk_pct, "order": None}
    if side not in ("long", "short"):
        out["reason"] = "invalid side"
        return out
    if setup != ("LONG_ENTRY_SETUP" if side == "long" else "SHORT_ENTRY_SETUP"):
        out["reason"] = "no same-direction 4h setup"
        return out
    if entry <= 0 or stop <= 0 or current_price <= 0 or equity <= 0:
        out["reason"] = "invalid prices/equity"
        return out
    if batches >= max_batches:
        out["reason"] = "max 5 batches reached"
        return out
    r = abs(entry - stop)
    if r <= 0:
        out["reason"] = "invalid R"
        return out
    favorable = (entry - current_price) if side == "short" else (current_price - entry)
    if favorable < r:
        out["reason"] = "not yet +1R in favor"
        return out
    # position must be in profit and stop not breached
    in_profit = (current_price < entry) if side == "short" else (current_price > entry)
    breached = (current_price >= stop) if side == "short" else (current_price <= stop)
    if not in_profit or breached:
        out["reason"] = "position not in profit / stop breached"
        return out
    new_total = existing_risk_at_stop_pct + batch_risk_pct
    if new_total > max_total_risk_pct:
        out["reason"] = "total hard-stop risk would exceed 15%"
        return out
    out.update({"allowed": True, "reason": "ok",
                "new_total_risk_pct": round(new_total, 2),
                "batch_risk_usdt": round(equity * batch_risk_pct / 100.0, 2),
                "add_index": batches + 1,
                "note": "profit-funded pyramid add; stop unchanged/tighter; no averaging down; risk engine sizes quantity"})
    return out
