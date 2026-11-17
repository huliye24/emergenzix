import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "backtest_market_trace_native_stops.py"
SPEC = importlib.util.spec_from_file_location("native_stops", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_two_zones_are_required_to_cross_entry_cost():
    lot = {"entry": 100, "stop": 90, "stage": 0}
    assert MODULE.apply_confirmed_zone(lot, 99)
    assert lot["stop"] < 100
    assert lot["stage"] == 1
    assert MODULE.apply_confirmed_zone(lot, 101)
    assert lot["stop"] > 100
    assert lot["stage"] == 2


def test_hold_control_has_no_support_events():
    assert MODULE.qualifies({"return_percent": 1}, "T5_HOLD") is False
