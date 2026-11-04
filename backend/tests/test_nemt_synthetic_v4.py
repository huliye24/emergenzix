from __future__ import annotations

from datetime import datetime, timedelta, timezone
from types import SimpleNamespace

from emergenzix_api.nemt_strategy.nemt_pyramiding_v4 import (
    PyramidDecision, PyramidPosition,
)
from emergenzix_api.nemt_synthetic_v4 import (
    VARIANTS, _v47_parent_consensus_add, run_nemt_v4_variant,
)


def _bars(count: int = 220):
    start = datetime(2030, 1, 1, tzinfo=timezone.utc)
    return [SimpleNamespace(
        timestamp=start + timedelta(hours=4 * index),
        open=100 + index * 0.4, high=102 + index * 0.4,
        low=98 + index * 0.4, close=101 + index * 0.4,
        volume=1000 + index,
    ) for index in range(count)]


def test_all_nemt_variants_are_deterministic_and_research_only():
    for variant in VARIANTS:
        kwargs = dict(
            variant=variant, initial_cash=10_000, fee_bps=10,
            slippage_bps=5, evaluation_start_index=180,
        )
        first = run_nemt_v4_variant(_bars(), **kwargs)
        second = run_nemt_v4_variant(_bars(), **kwargs)
        assert first == second
        assert first["initial_cash"] == 10_000
        assert first["assumptions"]["order_permission"] is False
        assert first["assumptions"]["automatic_promotion"] is False


def test_future_bar_change_does_not_change_earlier_decisions():
    original = _bars()
    changed = _bars()
    changed[-1].close *= 2
    kwargs = dict(
        variant="v4a", initial_cash=10_000, fee_bps=10,
        slippage_bps=5, evaluation_start_index=180,
    )
    before = run_nemt_v4_variant(original, **kwargs)["decisions"][:-1]
    after = run_nemt_v4_variant(changed, **kwargs)["decisions"][:-1]
    assert before == after


def test_v47_is_executable_and_records_parent_consensus_behavior():
    result = run_nemt_v4_variant(
        _bars(420), variant="v47", initial_cash=10_000,
        fee_bps=10, slippage_bps=5, evaluation_start_index=180,
    )
    assert result["assumptions"]["strategy"] == "NEMT_V47"
    assert result["assumptions"]["order_permission"] is False
    assert result["assumptions"]["automatic_promotion"] is False
    position = PyramidPosition(
        side=1, initial_entry=100, initial_stop=95, initial_notional=1_000,
        total_quantity=10, total_cost=1_000, protective_stop=99,
    )
    eligible = PyramidDecision(500, 99, 0, "add_1")
    assert _v47_parent_consensus_add(position, eligible) == (
        0.0, "v4c_protection_not_at_break_even",
    )
    position.protective_stop = 100
    assert _v47_parent_consensus_add(position, eligible) == (
        500, "v47_parent_consensus_add",
    )
    ineligible = PyramidDecision(0, 100, None, "hold")
    assert _v47_parent_consensus_add(position, ineligible) == (
        0.0, "v4b_add_threshold_not_met",
    )
