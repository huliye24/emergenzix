"""Module-level promotion kill switch (v4 status).

Current decision: 15m scalping is disabled for automatic paper/live entries until
its out-of-sample evidence passes the 15m promotion gate. The 4h module continues.
No live orders are placed by this module.
"""
from __future__ import annotations

from typing import Any


DEFAULT_MODULE_STATUS: dict[str, dict[str, Any]] = {
    "4h_v3": {"enabled": True, "reason": "4h swing module continues in paper/research"},
    "15m_scalp": {
        "enabled": False,
        "reason": (
            "OOS evidence insufficient: 21 test short signals, 2R hit 33.3%; "
            "extreme_cold/ATR filters did not improve out-of-sample (noise/overfit risk). "
            "15m automatic entries are disabled until a passing OOS validation."
        ),
    },
}
PROMOTION_REQUIREMENTS_15M = {"min_oos_signals": 30, "min_oos_2R_hit": 0.40, "expectancy_positive": True}


def module_enabled(module: str) -> bool:
    return bool((DEFAULT_MODULE_STATUS.get(module) or {}).get("enabled", False))


def module_status(module: str) -> dict[str, Any]:
    return dict(DEFAULT_MODULE_STATUS.get(module) or {"enabled": False, "reason": "unknown module"})


def evaluate_15m_promotion(metrics: dict[str, Any]) -> tuple[bool, list[str]]:
    """Evaluate whether 15m passes promotion requirements; returns (pass, failures)."""
    fails = []
    if int(metrics.get("signals", 0)) < PROMOTION_REQUIREMENTS_15M["min_oos_signals"]:
        fails.append("oos_signals_below_30")
    if float(metrics.get("hit_2R", 0.0)) < PROMOTION_REQUIREMENTS_15M["min_oos_2R_hit"]:
        fails.append("oos_2r_below_40pct")
    if not bool(metrics.get("expectancy_positive", False)):
        fails.append("oos_expectancy_not_positive")
    return len(fails) == 0, fails
