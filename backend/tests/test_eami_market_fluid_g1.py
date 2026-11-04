from __future__ import annotations

from datetime import datetime, timedelta, timezone
from types import SimpleNamespace

from emergenzix_api.eami_market_fluid_g1 import run_eami_market_fluid_g1


def _bars(count=100):
    start = datetime(2030, 1, 1, tzinfo=timezone.utc)
    result = []
    price = 100.0
    for index in range(count):
        price *= 1.004 if index < 70 else 0.995
        result.append(SimpleNamespace(
            timestamp=start + timedelta(hours=4 * index), open=price / 1.002,
            high=price * 1.01, low=price * 0.99, close=price,
            volume=1000.0 + index * 10,
        ))
    return result


def test_g1_is_deterministic_bounded_and_auditable():
    first = run_eami_market_fluid_g1(
        _bars(), initial_cash=10_000, fee_bps=10, slippage_bps=5,
        evaluation_start_index=60,
    )
    second = run_eami_market_fluid_g1(
        _bars(), initial_cash=10_000, fee_bps=10, slippage_bps=5,
        evaluation_start_index=60,
    )
    assert first == second
    assert first["assumptions"]["order_permission"] is False
    assert first["assumptions"]["missing_inputs"] == [
        "ORDER_BOOK", "OPEN_INTEREST", "FUNDING", "LIQUIDATIONS"
    ]
    assert first["decisions"]
    assert all(abs(item["target_fraction"]) <= 0.5 for item in first["decisions"])
    assert all(set(item["components"]) == {
        "velocity", "acceleration", "volume_force", "inertia", "irreversibility"
    } for item in first["decisions"])


def test_g1_uses_next_bar_for_execution():
    bars = _bars()
    result = run_eami_market_fluid_g1(
        bars, initial_cash=10_000, fee_bps=10, slippage_bps=5,
        evaluation_start_index=60,
    )
    assert all(item["decision_at"] < item["execution_at"] for item in result["decisions"])


def test_generation_two_variants_are_bounded_and_research_only():
    for variant in (
        "flow_drawdown_guard", "range_reversion_guard",
        "dual_horizon_consensus",
    ):
        first = run_eami_market_fluid_g1(
            _bars(), initial_cash=10_000, fee_bps=10, slippage_bps=5,
            evaluation_start_index=60, variant=variant,
        )
        second = run_eami_market_fluid_g1(
            _bars(), initial_cash=10_000, fee_bps=10, slippage_bps=5,
            evaluation_start_index=60, variant=variant,
        )
        assert first == second
        assert first["assumptions"]["order_permission"] is False
        assert all(abs(item["target_fraction"]) <= 0.5 for item in first["decisions"])
