"""4h exit management: TP targets and ATR trailing for the runner.

This is the single improvement that amplifies the validated 4h swing edge:
- define TP1=1R, TP2=2R, TP4=4R targets;
- after TP2, activate a 2.5x ATR4h trailing stop for the remaining runner;
- trailing stop only tightens, never widens;
- model never sets exit levels.

Returns plans only; no order placement.
"""
from __future__ import annotations

from typing import Any


def tp_targets(side: str, entry: float, stop: float) -> dict[str, float] | None:
    side = side.lower()
    if side not in ("long", "short") or entry <= 0 or stop <= 0:
        return None
    r = abs(entry - stop)
    if r <= 0:
        return None
    sign = -1.0 if side == "short" else 1.0
    return {"r": round(r, 2), "tp1": round(entry + sign * r, 2),
            "tp2": round(entry + sign * 2 * r, 2), "tp4": round(entry + sign * 4 * r, 2)}


def trailing_stop_4h(
    *,
    side: str,
    current_stop: float,
    extreme_price: float,
    atr4h: float,
    multiplier: float = 2.5,
    tp2_done: bool = True,
) -> dict[str, Any]:
    """Return a tighter trailing stop after TP2; never loosens the stop.

    For a short: extreme_price is the lowest favorable price since TP2/entry;
    candidate stop = extreme + multiplier * ATR. For a long: highest favorable
    price; candidate = extreme - multiplier * ATR.
    """
    side = side.lower()
    out = {"side": side, "old_stop": current_stop, "new_stop": current_stop,
           "changed": False, "candidate": None, "active": bool(tp2_done),
           "reason": "trailing inactive until TP2 done"}
    if side not in ("long", "short"):
        out["reason"] = "invalid side"
        return out
    if current_stop <= 0 or extreme_price <= 0 or atr4h <= 0 or multiplier <= 0:
        out["reason"] = "invalid inputs"
        return out
    if not tp2_done:
        return out
    if side == "short":
        candidate = extreme_price + multiplier * atr4h
        new_stop = min(current_stop, candidate)  # lower = tighter for short
    else:
        candidate = extreme_price - multiplier * atr4h
        new_stop = max(current_stop, candidate)  # higher = tighter for long
    new_stop = round(new_stop, 2)
    out.update({"candidate": round(candidate, 2), "new_stop": new_stop,
                "changed": new_stop != current_stop,
                "reason": "trailing tighten" if new_stop != current_stop else "trailing candidate looser; keep stop"})
    return out
