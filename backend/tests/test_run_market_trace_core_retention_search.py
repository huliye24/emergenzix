import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_core_retention_search.py"
SPEC = importlib.util.spec_from_file_location("core_search", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_core_fraction_comparison_has_control_and_requested_levels():
    assert MODULE.CORE_FRACTIONS == (0.0, .30, .40, .50)


def test_core_keeps_four_hour_method_and_ten_x_capacity():
    source = PATH.read_text(encoding="utf-8")
    assert "stop_review_cycle_ms=trace.FOUR_HOURS" in source
    assert "leverage=10" in source
