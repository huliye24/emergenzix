import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_stop_cycle_search.py"
SPEC = importlib.util.spec_from_file_location("stop_cycle_search", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_cycles_include_six_eight_and_daily():
    assert MODULE.STOP_CYCLE_HOURS == (4, 6, 8, 24)


def test_comparison_keeps_other_capacity_rules_fixed():
    assert MODULE.roll.FIXED_LEVERAGE == 10
    assert MODULE.TREND_END_RETRACE == .08


def test_rank_uses_final_equity():
    ranked = MODULE.rank([{"final_equity": 2}, {"final_equity": 3}])
    assert ranked[0]["final_equity"] == 3
