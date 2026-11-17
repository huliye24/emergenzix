import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "backtest_market_trace_rolling_long.py"
SPEC = importlib.util.spec_from_file_location("rolling", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_rolling_stop_never_moves_down_and_can_cross_entry():
    assert MODULE.rolling_stop(90, 110, 5, 100) == 100
    assert MODULE.rolling_stop(103, 108, 5, 100) == 103


def test_locked_profit_releases_risk_budget():
    risky = [{"entry": 100, "stop": 90, "quantity": 1}]
    locked = [{"entry": 100, "stop": 105, "quantity": 1}]
    risky_budget = MODULE.risk_budget(1000, risky)[0]
    locked_budget = MODULE.risk_budget(1000, locked)[0]
    assert locked_budget > risky_budget


def test_stop_cannot_cross_entry_in_one_state_transition():
    lot = {"entry": 100, "stop": 90, "best": 120,
           "initial_risk": 10, "stage": 0}
    first = MODULE.advance_stop(lot, atr4h=5, event=None, scheme="atr_after_2r_1.25")
    assert first == 95
    assert lot["stage"] == 1
    lot["stop"] = first
    second = MODULE.advance_stop(lot, atr4h=5, event=None, scheme="atr_after_2r_1.25")
    assert second > 100
    assert lot["stage"] == 2
