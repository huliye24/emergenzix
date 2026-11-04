"""Deterministic strategy validation gate.

This module deliberately has no database, environment, network, or clock
dependencies. Callers must provide immutable validation metrics and the exact
versioned gate configuration that should be evaluated.
"""

from __future__ import annotations

from typing import Any


def _clamp(value: float) -> float:
    return min(1.0, max(0.0, value))


def _check(
    name: str,
    *,
    actual: float | int,
    operator: str,
    threshold: float | int,
    passed: bool,
    kind: str,
) -> dict[str, Any]:
    return {
        "name": name,
        "actual": actual,
        "operator": operator,
        "threshold": threshold,
        "passed": passed,
        "kind": kind,
    }


def evaluate_gate(
    in_sample: dict[str, Any],
    out_of_sample: dict[str, Any],
    cost_stress: dict[str, Any],
    config: dict[str, Any],
) -> dict[str, Any]:
    """Return a stable three-way verdict and normalized fitness score."""

    settings = config["checks"]
    weights = config["fitness_weights"]
    is_return = float(in_sample["total_return_pct"])
    oos_return = float(out_of_sample["total_return_pct"])
    oos_drawdown = float(out_of_sample["max_drawdown_pct"])
    stress_return = float(cost_stress["total_return_pct"])
    oos_trades = int(out_of_sample["number_of_trades"])
    oos_bars = int(out_of_sample["bars_count"])

    checks = [
        _check(
            "min_oos_bars",
            actual=oos_bars,
            operator=">=",
            threshold=int(settings["min_oos_bars"]),
            passed=oos_bars >= int(settings["min_oos_bars"]),
            kind="sample",
        ),
        _check(
            "min_oos_trades",
            actual=oos_trades,
            operator=">=",
            threshold=int(settings["min_oos_trades"]),
            passed=oos_trades >= int(settings["min_oos_trades"]),
            kind="sample",
        ),
        _check(
            "oos_return_positive",
            actual=oos_return,
            operator=">",
            threshold=0.0,
            passed=oos_return > 0.0,
            kind="hard",
        ),
        _check(
            "cost_stress_positive",
            actual=stress_return,
            operator=">",
            threshold=0.0,
            passed=stress_return > 0.0,
            kind="hard",
        ),
        _check(
            "max_oos_drawdown_pct",
            actual=oos_drawdown,
            operator="<=",
            threshold=float(settings["max_oos_drawdown_pct"]),
            passed=oos_drawdown <= float(settings["max_oos_drawdown_pct"]),
            kind="hard",
        ),
    ]

    decay = None if is_return <= 0.0 else 1.0 - oos_return / is_return
    checks.append(
        {
            "name": "oos_decay",
            "actual": decay,
            "operator": "<=",
            "threshold": float(settings["oos_decay_max"]),
            "passed": decay is not None and decay <= float(settings["oos_decay_max"]),
            "kind": "soft",
        }
    )

    stability = _clamp(oos_return / max(is_return, 1e-9))
    return_score = _clamp(oos_return / 30.0)
    drawdown_score = _clamp(1.0 - oos_drawdown / 40.0)
    cost_survival = 1.0 if stress_return > 0.0 else 0.0
    fitness = round(
        float(weights["stability"]) * stability
        + float(weights["return"]) * return_score
        + float(weights["drawdown"]) * drawdown_score
        + float(weights["cost_survival"]) * cost_survival,
        6,
    )
    if not 0.0 <= fitness <= 1.0:
        raise ValueError("gate fitness must be between 0 and 1")

    if not checks[0]["passed"] or not checks[1]["passed"]:
        verdict = "INCONCLUSIVE"
        failure_reason = "OOS_SAMPLE_TOO_SMALL"
    else:
        hard_failures = [
            item
            for item in checks
            if item["kind"] == "hard" and not item["passed"]
        ]
        if hard_failures:
            verdict = "FAIL"
            failure_reason = hard_failures[0]["name"].upper()
        elif decay is None:
            verdict = "INCONCLUSIVE"
            failure_reason = "IS_RETURN_NON_POSITIVE"
        elif not checks[-1]["passed"]:
            verdict = "FAIL"
            failure_reason = "OOS_DECAY"
        else:
            verdict = "PASS"
            failure_reason = None

    return {
        "verdict": verdict,
        "fitness": fitness,
        "failure_reason": failure_reason,
        "checks": checks,
    }
