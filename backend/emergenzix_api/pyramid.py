"""4h pyramid add rule (single improvement to amplify the 4h swing edge).

Only adds to an existing profitable 4h position when:
- a new same-direction 4h ENTRY_SETUP appears;
- price has advanced at least 1R in favor of the position;
- price has additionally advanced **at least +1R from the last add price**;
- at least **24 hours** since the last pyramid add (when timestamps are supplied);
- existing position is in profit (not averaging down);
- batches < 5;
- batch risk is 2% of current equity;
- resulting total hard-stop risk <= 15% of equity;
- stop is unchanged/reduced; no widening, no sizing by model.

This module only returns a plan; it never places orders.
"""
from __future__ import annotations

from datetime import UTC, datetime
from typing import Any


def _utc(value: Any) -> datetime:
    if isinstance(value, datetime):
        dt = value
    else:
        dt = datetime.fromisoformat(str(value).replace("Z", "+00:00"))
    if dt.tzinfo is None:
        dt = dt.replace(tzinfo=UTC)
    return dt.astimezone(UTC)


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
    last_add_price: float | None = None,
    last_add_time: Any | None = None,
    now: Any | None = None,
    min_hours_between_adds: float = 24.0,
    r_reference_stop: float | None = None,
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
    # R must use the initial risk reference, because the active stop may have
    # been tightened to breakeven/TP1 after partial exits.
    r = abs(entry - (r_reference_stop if r_reference_stop is not None else stop))
    if r <= 0:
        out["reason"] = "invalid R"
        return out
    favorable = (entry - current_price) if side == "short" else (current_price - entry)
    if favorable < r:
        out["reason"] = "not yet +1R in favor"
        return out
    # Prevent repeated adds on the same trend leg: progress is measured from
    # the last add price (for the first add, pass the initial entry price).
    ref = last_add_price if last_add_price is not None else entry
    favorable_ref = (ref - current_price) if side == "short" else (current_price - ref)
    if favorable_ref < r:
        out["reason"] = "not yet +1R from last add/entry"
        return out
    # Cooldown prevents same-day / same-leg pyramid stacking.
    if last_add_time is not None and now is not None:
        hours = (_utc(now) - _utc(last_add_time)).total_seconds() / 3600.0
        if hours < min_hours_between_adds:
            out["reason"] = f"pyramid add cooldown: {hours:.1f}h < {min_hours_between_adds:.1f}h"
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
                "min_hours_between_adds": min_hours_between_adds,
                "note": "profit-funded pyramid add; +1R from last add; 24h cooldown; stop unchanged/tighter; no averaging down; risk engine sizes quantity"})
    return out
