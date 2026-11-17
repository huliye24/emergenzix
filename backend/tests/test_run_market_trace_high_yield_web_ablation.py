import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_high_yield_web_ablation.py"
SPEC = importlib.util.spec_from_file_location("high_yield_web", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_completed_atr_is_causal_and_absent_before_fourteen_blocks():
    rows = []
    for index in range(16 * 16):
        rows.append({"high": 101.0, "low": 99.0, "close": 100.0})
    values = MODULE.completed_atr(rows)
    assert all(value is None for value in values[:16 * 14])
    assert values[16 * 14] == 2.0


def test_ablation_cost_is_round_trip_rate():
    assert 2 * MODULE.COST == .003
