import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_adaptive_core_search.py"
SPEC = importlib.util.spec_from_file_location("adaptive_core", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_adaptive_policy_is_trace_driven_and_keeps_four_hours():
    source = PATH.read_text(encoding="utf-8")
    assert 'core_policy="trace_adaptive"' in source
    assert '"stop_review_cycle_ms": trace.FOUR_HOURS' in source


def test_adaptive_rule_distinguishes_continuation_and_deleveraging():
    source = PATH.read_text(encoding="utf-8")
    assert '"LEVERAGED_RISE_or_SPOT_BUY_IMPULSE": 1.0' in source
    assert '"DELEVERAGING_RISE_CANDIDATE": 1.0' in source


def test_existing_core_is_not_closed_to_create_future_capacity():
    engine = (ROOT / "ops" / "backtest_market_trace_profit_roll.py").read_text(encoding="utf-8")
    assert 'rejection_reason"] = "ten_x_capacity_exhausted"' not in engine
