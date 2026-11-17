import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "backtest_market_trace_profit_roll.py"
SPEC = importlib.util.spec_from_file_location("profit_roll", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_locked_profit_offsets_open_risk():
    lots = [
        {"entry": 100, "stop": 110, "quantity": 1},
        {"entry": 100, "stop": 95, "quantity": 1},
    ]
    locked, risk = MODULE.risk_ledger(lots)
    assert locked > risk
    assert locked - risk > 0


def test_initial_risk_is_ten_percent():
    assert MODULE.INITIAL_RISK_FRACTION == .10


def test_leverage_is_fixed_at_ten_for_experiment_baseline():
    assert MODULE.FIXED_LEVERAGE == 10


def test_scheduled_stop_review_is_lot_specific():
    source = Path(MODULE.__file__).read_text(encoding="utf-8")
    assert '"next_stop_review_ms": (at + stop_review_cycle_ms' in source
    assert 'window_start < seen_at <= at' in source
    assert '"latest_support_trace_ms": latest_support' in source
