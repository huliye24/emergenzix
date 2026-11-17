import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_high_yield_long.py"
SPEC = importlib.util.spec_from_file_location("high_yield_long", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_robust_z_is_centered_and_scale_robust():
    values = [1, 2, 3, 4, 5]
    assert MODULE.robust_z(values, 3) == 0
    assert MODULE.robust_z(values, 6) > 1


def test_long_engine_preserves_archived_cost_and_risk():
    assert MODULE.COST == .0015
    source = PATH.read_text(encoding="utf-8")
    assert "current_equity * .10" in source
    assert ".75 * current_equity" in source
