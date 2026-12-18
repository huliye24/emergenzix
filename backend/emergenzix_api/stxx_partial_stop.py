"""STXX partial-stop ladder for the legacy live long position."""
from __future__ import annotations

LEVELS = (
    (563.67, 0.01),
    (546.49, 0.02),
    (534.56, 0.02),
)
TAIL_QTY = 0.0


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
