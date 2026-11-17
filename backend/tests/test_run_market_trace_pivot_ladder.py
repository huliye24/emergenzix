import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_pivot_ladder.py"
SPEC = importlib.util.spec_from_file_location("pivot_ladder", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_ladder_keeps_ten_x_and_four_hour_stops():
    source = PATH.read_text(encoding="utf-8")
    assert '"leverage": 10' in source
    assert '"stop_review_cycle_ms": trace.FOUR_HOURS' in source


def test_ladder_splits_locked_profit_budget():
    source = PATH.read_text(encoding="utf-8")
    assert '"D_plus_budget_cap": "L-O"' in source
    assert '"budget_fraction_by_strength"' in source
