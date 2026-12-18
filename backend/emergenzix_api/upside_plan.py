"""Persistent upside watch plans for legacy live WDC/STXX.

These are model-visible plans, not orders. No order can be placed before a
confirmed trend; add execution will be a separate authorized executor.
"""
from __future__ import annotations

WDC_UPSIDE = {
    "symbol": "WDCUSDT",
    "swing_low": 309.42, "swing_high": 384.02,
    "first_breakout": 384.02,
    "extensions": [404.31, 430.12, 458.62],
    "pullback_invalidation": [366.41, 355.52],
    "rule": "4h close above breakout and retest holds, then model may consider ADD; no pre-order",
}
STXX_UPSIDE = {
    "symbol": "STXXUSDT",
    "swing_low": 490.89, "swing_high": 636.45,
    "first_breakout": 636.45,
    "extensions": [676.04, 726.41, 782.01],
    "pullback_invalidation": [580.85, 563.67],
    "rule": "4h close above breakout and retest holds, then model may consider ADD; no pre-order",
}
UPSIDE_PLANS = {"WDCUSDT": WDC_UPSIDE, "STXXUSDT": STXX_UPSIDE}


def ensure_upside_plan(symbol: str) -> dict | None:
    return UPSIDE_PLANS.get(symbol)
