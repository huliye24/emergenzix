import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_outcome_search.py"
SPEC = importlib.util.spec_from_file_location("outcome_search", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_search_keeps_leverage_fixed_and_includes_wide_tolerance():
    assert MODULE.roll.FIXED_LEVERAGE == 10
    assert MODULE.RETRACES[-1] is None
    assert len(MODULE.RETRACES) * len(MODULE.QUIET_WINDOWS_MS) == 15


def test_rank_prefers_final_equity_not_lowest_drawdown():
    results = [
        {"final_equity": 1200, "maximum_intrabar_drawdown_percent": 5},
        {"final_equity": 1500, "maximum_intrabar_drawdown_percent": 50},
    ]
    assert MODULE.rank(results)[0]["final_equity"] == 1500
