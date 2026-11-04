from __future__ import annotations

import pytest

from emergenzix_api.strategy_gate import evaluate_gate


CONFIG = {
    "version": "gate-v1",
    "checks": {
        "oos_return_positive": True,
        "oos_decay_max": 0.40,
        "cost_stress_multiplier": 2.0,
        "min_oos_trades": 8,
        "min_oos_bars": 120,
        "max_oos_drawdown_pct": 25.0,
    },
    "fitness_weights": {
        "stability": 0.35,
        "return": 0.30,
        "drawdown": 0.20,
        "cost_survival": 0.15,
    },
    "hard_fail_checks": [
        "oos_return_positive",
        "cost_stress_positive",
        "max_oos_drawdown_pct",
    ],
}


def _metrics(
    return_pct: float,
    *,
    drawdown_pct: float = 10.0,
    trades: int = 12,
    bars: int = 180,
) -> dict[str, float | int]:
    return {
        "total_return_pct": return_pct,
        "max_drawdown_pct": drawdown_pct,
        "number_of_trades": trades,
        "win_rate_pct": 50.0,
        "bars_count": bars,
    }


def _evaluate(
    *,
    is_return: float = 20.0,
    oos_return: float = 15.0,
    stress_return: float = 8.0,
    drawdown: float = 10.0,
    trades: int = 12,
    bars: int = 180,
):
    return evaluate_gate(
        _metrics(is_return),
        _metrics(oos_return, drawdown_pct=drawdown, trades=trades, bars=bars),
        _metrics(stress_return),
        CONFIG,
    )


def test_gate_passes_when_all_checks_pass():
    result = _evaluate()

    assert result["verdict"] == "PASS"
    assert result["failure_reason"] is None
    assert [item["name"] for item in result["checks"]] == [
        "min_oos_bars",
        "min_oos_trades",
        "oos_return_positive",
        "cost_stress_positive",
        "max_oos_drawdown_pct",
        "oos_decay",
    ]
    assert all(item["passed"] for item in result["checks"])


def test_gate_fails_negative_out_of_sample_return():
    result = _evaluate(oos_return=-1.0)

    assert result["verdict"] == "FAIL"
    assert result["failure_reason"] == "OOS_RETURN_POSITIVE"


def test_gate_fails_fifty_one_percent_decay():
    result = _evaluate(is_return=20.0, oos_return=9.8)

    assert result["verdict"] == "FAIL"
    assert result["failure_reason"] == "OOS_DECAY"
    assert result["checks"][-1]["actual"] == pytest.approx(0.51)


def test_gate_fails_when_double_cost_stress_is_negative():
    result = _evaluate(stress_return=-0.01)

    assert result["verdict"] == "FAIL"
    assert result["failure_reason"] == "COST_STRESS_POSITIVE"


def test_gate_is_inconclusive_before_evaluating_small_sample():
    result = _evaluate(oos_return=-5.0, trades=7, bars=119)

    assert result["verdict"] == "INCONCLUSIVE"
    assert result["failure_reason"] == "OOS_SAMPLE_TOO_SMALL"


@pytest.mark.parametrize(
    ("kwargs", "expected"),
    [
        (
            {
                "is_return": 30.0,
                "oos_return": -1.0,
                "stress_return": -1.0,
                "drawdown": 40.0,
            },
            0.0,
        ),
        (
            {
                "is_return": 30.0,
                "oos_return": 30.0,
                "stress_return": 1.0,
                "drawdown": 0.0,
            },
            1.0,
        ),
    ],
)
def test_gate_fitness_clamps_to_boundaries(kwargs, expected):
    result = _evaluate(**kwargs)

    assert result["fitness"] == expected
