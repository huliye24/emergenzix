import pandas as pd
import pytest

from emergenzix_api.eami_protective_exit import (
    ProtectionCandidates,
    ProtectionPlan,
    protection_candidates,
    protective_trigger,
    tighten_trailing_stop,
    validate_and_size_plan,
)


def test_candidates_are_causal_and_include_atr_bollinger_and_structure():
    index = pd.date_range("2026-01-01", periods=25, freq="4h", tz="UTC")
    candles = pd.DataFrame({
        "high": [101 + i for i in range(25)],
        "low": [99 + i for i in range(25)],
        "close": [100 + i for i in range(25)],
    }, index=index)
    first = protection_candidates(candles, decision_at=index[20])
    changed = candles.copy()
    changed.loc[index[21]:, ["high", "low", "close"]] = 10_000
    second = protection_candidates(changed, decision_at=index[20])
    assert first == second
    assert first.atr > 0
    assert first.support < first.resistance


def test_risk_gate_sizes_from_stop_distance_and_caps_exposure():
    plan = ProtectionPlan("ATR", 98.0, 104.0, 2.0, 1.5, 0.01)
    _, fraction = validate_and_size_plan(
        plan=plan, direction=1, entry_price=100.0, equity=10_000.0,
        maximum_target_fraction=0.5, atr=1.0,
    )
    assert fraction == pytest.approx(0.5)


def test_same_bar_stop_and_target_uses_adverse_stop():
    trigger = protective_trigger(
        direction=1, open_price=100.0, high=106.0, low=94.0,
        stop_price=95.0, take_profit_price=105.0,
    )
    assert trigger == ("STOP_AND_TARGET_SAME_BAR", 95.0)


def test_gap_and_short_trigger_semantics():
    assert protective_trigger(
        direction=-1, open_price=106.0, high=107.0, low=100.0,
        stop_price=105.0, take_profit_price=95.0,
    ) == ("GAP_STOP", 106.0)


def test_trailing_stop_never_widens():
    assert tighten_trailing_stop(
        direction=1, current_stop=95.0, close_price=110.0, atr=2.0, multiplier=1.5
    ) == 107.0
    assert tighten_trailing_stop(
        direction=1, current_stop=107.0, close_price=100.0, atr=2.0, multiplier=1.5
    ) == 107.0
