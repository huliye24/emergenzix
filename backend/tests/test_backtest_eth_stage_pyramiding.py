import sys
from pathlib import Path

import pytest


sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "ops"))
from backtest_eth_stage_pyramiding import STEP, completed_atr, simulate


def fixture():
    rows = [{"open_ms": i*STEP, "high": 101.0, "low": 99.0,
             "close": 100.0} for i in range(400)]
    prices = [{"open": 100.0, "high": 100.2, "low": 99.8,
               "close": 100.0}
              for _ in rows]
    event = {"low_ms": rows[280]["open_ms"],
             "seller_ms": rows[300]["open_ms"], "break_ms": None}
    return rows, prices, event


def test_four_hour_atr_is_unavailable_until_fourteen_complete_blocks():
    rows, _, _ = fixture()
    atr = completed_atr(rows)
    assert atr[14*16-2] is None
    assert atr[14*16-1] == pytest.approx(2)
    rows[14*16]["high"] = 200
    assert completed_atr(rows)[14*16-1] == pytest.approx(2)


def test_three_25_percent_units_require_three_independent_stage_signals():
    rows, prices, event = fixture()
    prices[280]["high"] = 110.0
    prices[304] = {"open": 98.0, "high": 98.2, "low": 97.9, "close": 97.5}
    prices[305] = {"open": 97.5, "high": 97.7, "low": 96.4, "close": 96.5}
    prices[306] = {"open": 96.5, "high": 96.7, "low": 96.4, "close": 96.0}
    for j in range(307, 315):
        prices[j] = {"open": 96.0, "high": 96.2, "low": 95.9, "close": 96.0}
    second = {"low_ms": rows[281]["open_ms"],
              "seller_ms": rows[302]["open_ms"], "break_ms": None}
    third = {"low_ms": rows[282]["open_ms"],
             "seller_ms": rows[304]["open_ms"], "break_ms": None}
    result = simulate(rows, prices, [], [event, second, third], 10, 5)
    trade = result["trades"][0]
    assert trade["unit_count"] == 3
    assert [u["bar"] for u in trade["units"]] == [302, 304, 306]
    assert trade["maximum_margin_fraction"] == .75
    assert all(a >= b for a, b in zip(trade["stop_history"], trade["stop_history"][1:]))
    assert trade["exit_reason"] != "stop_after_add"
    assert trade["initial_stop"] == pytest.approx(112.0)
    assert trade["accepted_add_signals"] == 2
    assert trade["stop_history"] == pytest.approx([112.0, 100.0, 98.5])
    assert len(trade["stop_history"]) == 3


def test_stop_stays_above_stage_high_until_first_add():
    rows, prices, event = fixture()
    prices[280]["high"] = 105.0
    prices[304] = {"open": 98.0, "high": 98.2, "low": 97.9, "close": 98.0}
    second = {"low_ms": rows[281]["open_ms"],
              "seller_ms": rows[302]["open_ms"], "break_ms": None}
    trade = simulate(rows, prices, [], [event, second], 10, 3)["trades"][0]
    assert trade["initial_stop"] == pytest.approx(107.0)
    assert trade["unit_count"] == 2
    assert trade["stop_history"][0] == pytest.approx(107.0)
    assert trade["stop_history"][1] == pytest.approx(100.0)


def test_stop_does_not_trail_before_a_favorable_add():
    rows, prices, event = fixture()
    trade = simulate(rows, prices, [], [event], 10, 3)["trades"][0]
    assert trade["unit_count"] == 1
    assert trade["stop_history"] == pytest.approx([102.2])


def test_favorable_price_move_without_new_stage_signal_does_not_add():
    rows, prices, event = fixture()
    prices[303]["close"] = 98.0
    prices[304] = {"open": 98.0, "high": 98.2, "low": 97.9, "close": 98.0}
    trade = simulate(rows, prices, [], [event], 10, 5)["trades"][0]
    assert trade["unit_count"] == 1
    assert trade["accepted_add_signals"] == 0


def test_stop_precedes_add_and_gap_uses_worse_open():
    rows, prices, event = fixture()
    prices[303]["close"] = 98.0
    prices[304] = {"open": 103.0, "high": 103.5, "low": 102.0, "close": 103.0}
    trade = simulate(rows, prices, [], [event], 10, 3)["trades"][0]
    assert trade["unit_count"] == 1
    assert trade["exit_reason"] == "stop"
    assert trade["exit_price"] == 103.0


def test_new_stage_signal_adds_without_an_atr_price_threshold():
    rows, prices, event = fixture()
    prices[304] = {"open": 99.5, "high": 99.6, "low": 99.4, "close": 99.5}
    second = {"low_ms": rows[281]["open_ms"],
              "seller_ms": rows[302]["open_ms"], "break_ms": None}
    trade = simulate(rows, prices, [], [event, second], 10, 3)["trades"][0]
    assert trade["unit_count"] == 2
    assert trade["units"][1]["price"] == pytest.approx(99.5)


def test_missing_atr_and_market_data_gap_fail_closed():
    rows, prices, event = fixture()
    short = simulate(rows[:210], prices[:210], [], [], 10, 3)
    assert short["trades_count"] == 0
    rows[50]["open_ms"] += 1
    with pytest.raises(ValueError, match="gap"):
        simulate(rows, prices, [], [event], 10, 3)


def test_invalid_leverage_is_rejected():
    rows, prices, event = fixture()
    with pytest.raises(ValueError, match="invalid"):
        simulate(rows, prices, [], [event], 10, 10)
