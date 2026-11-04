"""Fail-closed multi-round parent selection for EAMI strategy populations."""

from __future__ import annotations

import statistics
from typing import Any


REQUIRED_SYNTHETIC_ROUNDS = 10
REQUIRED_REAL_ROUNDS = 5


def _round_delta(summary: dict[str, Any], candidate: str, parent: str) -> dict[str, float]:
    strategies = summary["strategies"]
    if candidate not in strategies or parent not in strategies:
        raise ValueError(f"summary is missing candidate or parent: {candidate}, {parent}")
    child, base = strategies[candidate], strategies[parent]
    return {
        "return_delta_pct": child["mean_return_pct"] - base["mean_return_pct"],
        "drawdown_delta_pct": child["mean_max_drawdown_pct"] - base["mean_max_drawdown_pct"],
        "candidate_worst_return_pct": child["worst_return_pct"],
        "parent_worst_return_pct": base["worst_return_pct"],
        "candidate_worst_drawdown_pct": child["worst_max_drawdown_pct"],
        "parent_worst_drawdown_pct": base["worst_max_drawdown_pct"],
    }


def assess_candidate(
    *, candidate: str, parent: str,
    synthetic_summaries: list[dict[str, Any]],
    real_summaries: list[dict[str, Any]],
) -> dict[str, Any]:
    """Recommend ancestry status; never grants execution or automatic promotion."""
    synthetic = [_round_delta(item, candidate, parent) for item in synthetic_summaries]
    real = [_round_delta(item, candidate, parent) for item in real_summaries]
    if len(synthetic) < REQUIRED_SYNTHETIC_ROUNDS or len(real) < REQUIRED_REAL_ROUNDS:
        recommendation = "INSUFFICIENT_EVIDENCE"
        rationale = "Requires at least 10 synthetic and 5 real historical PAPER rounds."
    else:
        selected = synthetic[:REQUIRED_SYNTHETIC_ROUNDS] + real[:REQUIRED_REAL_ROUNDS]
        synthetic_positive = sum(item["return_delta_pct"] > 0 for item in synthetic[:10])
        real_positive = sum(item["return_delta_pct"] > 0 for item in real[:5])
        median_return_delta = statistics.median(item["return_delta_pct"] for item in selected)
        median_drawdown_delta = statistics.median(item["drawdown_delta_pct"] for item in selected)
        severe_real_failure = any(
            item["candidate_worst_return_pct"] < item["parent_worst_return_pct"] - 10.0
            and item["candidate_worst_drawdown_pct"] > item["parent_worst_drawdown_pct"] + 5.0
            for item in real[:5]
        )
        if (
            synthetic_positive >= 6 and real_positive >= 3
            and median_return_delta > 0 and median_drawdown_delta <= 0.5
            and not severe_real_failure
        ):
            recommendation = "PARENT_ELIGIBLE"
            rationale = "Improved most synthetic and real rounds without material median drawdown regression."
        elif (
            severe_real_failure
            or (synthetic_positive <= 3 and real_positive <= 1 and median_return_delta < 0)
        ):
            recommendation = "PROBATION"
            rationale = "Material underperformance; two consecutive probation cycles are required before retirement."
        else:
            recommendation = "RETAIN_EXPLORER"
            rationale = "Evidence is mixed; retain for another independently sampled cycle."
    all_rounds = synthetic + real
    return {
        "candidate": candidate, "parent": parent,
        "synthetic_rounds": len(synthetic), "real_rounds": len(real),
        "recommendation": recommendation, "rationale": rationale,
        "synthetic_positive_rounds": sum(item["return_delta_pct"] > 0 for item in synthetic),
        "real_positive_rounds": sum(item["return_delta_pct"] > 0 for item in real),
        "median_return_delta_pct": round(statistics.median(
            [item["return_delta_pct"] for item in all_rounds]
        ), 6) if all_rounds else None,
        "median_drawdown_delta_pct": round(statistics.median(
            [item["drawdown_delta_pct"] for item in all_rounds]
        ), 6) if all_rounds else None,
        "automatic_promotion": False, "order_permission": False,
    }
