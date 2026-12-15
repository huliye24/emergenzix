"""Tests for the 4h trend + profit-funded rolling engine."""

from __future__ import annotations

import math
import random

import pytest

from emergenzix_api.four_hour_roll import run_four_hour_roll


def _bars(seed: int = 7, bars: int = 1500, drift: float = 0.0012, vol: float = 0.012):
    rng = random.Random(seed)
    out = []
    price = 100.0
    for index in range(bars):
        shock = rng.gauss(drift, vol)
        open_price = price
        price = price * math.exp(shock)
        high = max(open_price, price) * (1 + abs(rng.gauss(0, 0.002)))
        low = min(open_price, price) * (1 - abs(rng.gauss(0, 0.002)))
        out.append([index * 4 * 3600 * 1000, open_price, high, low, price, 1.0,
                    index * 4 * 3600 * 1000 + 4 * 3600 * 1000 - 1])
    return out


def test_deterministic_and_roll_requires_a_locked_stop() -> None:
    bars = _bars()
    first = run_four_hour_roll(bars, include_events=True)
    second = run_four_hour_roll(bars, include_events=True)
    assert first["total_return_pct"] == second["total_return_pct"]
    assert first["tranches_opened"] == second["tranches_opened"]

    static = run_four_hour_roll(bars, trailing=False, rolling=False)
    static_roll = run_four_hour_roll(bars, trailing=False, rolling=True)
    assert static["total_return_pct"] == static_roll["total_return_pct"]
    assert static["tranches_opened"] == static_roll["tranches_opened"]
    assert static_roll["tranches_opened"] == static_roll["campaigns"]


def test_adds_are_funded_by_locked_profit_only() -> None:
    bars = _bars(seed=11, drift=0.0018, vol=0.010)
    result = run_four_hour_roll(bars, trailing=True, rolling=True, trail_mult=3.0,
                                include_events=True)
    adds = [e for e in result["events"] if e["action"] == "ADD"]
    assert adds, "an uptrend fixture must produce D+ adds"
    for event in adds:
        assert event["locked"] > event["open_risk"]
        assert event["locked"] > 0


def test_roll_adds_tranches_and_amplifies_a_trending_fixture() -> None:
    bars = _bars(seed=11, drift=0.0018, vol=0.010)
    trail = run_four_hour_roll(bars, trailing=True, rolling=False, trail_mult=3.0)
    roll = run_four_hour_roll(bars, trailing=True, rolling=True, trail_mult=3.0)
    # On a monotone uptrend a never-stopped static tranche can beat both; what
    # this checks is that rolling adds tranches to the trailing book and that the
    # extra exposure amplifies the move.
    assert roll["total_return_pct"] >= trail["total_return_pct"]
    assert roll["tranches_opened"] > trail["tranches_opened"]


def test_short_side_mirrors_on_a_downtrend() -> None:
    bars = _bars(seed=3, drift=-0.0020, vol=0.010)
    long_only = run_four_hour_roll(bars, allow_short=False, rolling=False)
    both = run_four_hour_roll(bars, allow_short=True, rolling=False)
    assert both["total_return_pct"] > long_only["total_return_pct"]
    events = run_four_hour_roll(bars, allow_short=True, include_events=True)["events"]
    assert any(event["side"] == -1 for event in events if event["action"] == "OPEN")


@pytest.mark.parametrize(
    "override, message",
    [
        ({"entry_bars": 1}, "lookbacks"),
        ({"risk_per_tranche": 0.0}, "risk_per_tranche"),
        ({"max_tranches": 0}, "max_tranches"),
        ({"gross_cap": 0}, "gross_cap"),
        ({"campaign_drawdown": 0.0}, "campaign_drawdown"),
        ({"fee_bps": -1.0}, "costs"),
        ({"cooldown_bars": -1}, "cooldown_bars"),
    ],
)
def test_invalid_parameters_fail_closed(override, message) -> None:
    with pytest.raises(ValueError, match=message):
        run_four_hour_roll(_bars(bars=400), **override)
