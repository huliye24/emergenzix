"""Fail-closed CPU blind-validation decisions for market-making candidates."""

from __future__ import annotations

from typing import Any, Mapping


def assess_market_maker(
    candidate: Mapping[str, float], parent: Mapping[str, float]
) -> dict[str, Any]:
    checks = {
        "median_return_above_parent": candidate["median_return"] > parent["median_return"],
        "p05_return_not_below_parent": candidate["p05_return"] >= parent["p05_return"],
        "max_drawdown_not_above_parent": candidate["max_drawdown"] <= parent["max_drawdown"],
        "positive_window_majority": candidate["profitable_window_rate"] >= .5,
        "minimum_active_path_rate": candidate["active_path_rate"] >= .75,
        "inventory_hard_limit": candidate["inventory_breach_count"] == 0,
    }
    return {
        "status": "CPU_BLIND_SUPPORTED" if all(checks.values()) else "CPU_BLIND_REJECTED",
        "checks": checks,
        "automatic_promotion": False,
        "order_permission": False,
        "evidence_scope": "REAL_PRICE_PATH_WITH_SYNTHETIC_FILL_MODEL",
    }
