import importlib.util
import sys
from pathlib import Path

import pytest


ROOT = Path(__file__).resolve().parents[2] / "ops"
sys.path.insert(0, str(ROOT))
SPEC = importlib.util.spec_from_file_location("backtest_eth_stage_sequence",
                                              ROOT / "backtest_eth_stage_sequence.py")
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def fixture():
    rows = [{"open_ms": i * MODULE.STEP} for i in range(30)]
    prices = [{"open": 100.0 - i, "high": 101.0 - i,
               "low": 99.0 - i} for i in range(30)]
    return rows, prices


def test_confirmed_candidate_enters_and_exits_after_lag():
    rows, prices = fixture()
    event = {"seller_ms": rows[10]["open_ms"],
             "break_ms": rows[15]["open_ms"], "lead_minutes": 75}
    trades, censored = MODULE.simulate_events(rows, prices, [], [event], 10)
    assert censored == 0
    assert trades[0]["entry_ms"] == rows[12]["open_ms"]
    assert trades[0]["exit_ms"] == rows[17]["open_ms"]
    assert trades[0]["confirmed"]
    assert trades[0]["net_notional_return"] > 0


def test_unconfirmed_candidate_is_not_dropped():
    rows, prices = fixture()
    event = {"seller_ms": rows[10]["open_ms"],
             "break_ms": None, "lead_minutes": None}
    trades, censored = MODULE.simulate_events(rows, prices, [], [event], 10)
    assert censored == 0
    assert trades[0]["exit_ms"] == rows[22]["open_ms"]
    assert not trades[0]["confirmed"]


def test_overlapping_candidates_block_simulation():
    rows, prices = fixture()
    events = [{"seller_ms": rows[10]["open_ms"], "break_ms": None,
               "lead_minutes": None},
              {"seller_ms": rows[15]["open_ms"], "break_ms": None,
               "lead_minutes": None}]
    with pytest.raises(ValueError, match="overlap"):
        MODULE.simulate_events(rows, prices, [], events, 10)
