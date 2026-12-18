"""WDC partial-stop ladder for the legacy V3 live position.

4h CLOSE only, reduce-only, no add/open/stop changes. Hard stop is never touched.
Tiers (relative to the 0.05 base position):
  4h close < 346.72 -> cumulative reduce 0.01
  4h close < 337.92 -> cumulative reduce 0.03
  4h close < 331.80 -> cumulative reduce 0.04
The final 0.01 remains protected by the exchange hard stop.
"""
from __future__ import annotations

LEVELS = (
    (346.72, 0.01),
    (337.92, 0.03),
    (331.80, 0.04),
)
TAIL_QTY = 0.01


def target_reduced(close: float, base_qty: float, tail_qty: float = TAIL_QTY) -> float:
    target = 0.0
    for level, qty in LEVELS:
        if close < level:
            target = max(target, qty)
    return min(base_qty - tail_qty, target)


def next_reduction(close: float, base_qty: float, already_reduced: float,
                   current_qty: float, tail_qty: float = TAIL_QTY) -> float:
    target = target_reduced(close, base_qty, tail_qty)
    want = max(0.0, target - max(0.0, already_reduced))
    max_reducible = max(0.0, current_qty - tail_qty)
    return round(min(want, max_reducible), 8)
