import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_web_model.py"
SPEC = importlib.util.spec_from_file_location("web_model", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_web_model_requires_complete_reclaim_path():
    source = PATH.read_text(encoding="utf-8")
    assert '["ATTACK", "ABSORBED", "RECLAIM", "BREAK"]' in source
    assert '"completed ATTACK->ABSORBED->RECLAIM only"' in source


def test_web_model_keeps_ten_x_and_four_hour_stops():
    source = PATH.read_text(encoding="utf-8")
    assert '"leverage": 10' in source
    assert '"stop_review_cycle_ms": trace.FOUR_HOURS' in source


def test_web_adds_use_small_independent_risk_budgets():
    source = PATH.read_text(encoding="utf-8")
    assert '"independent_D_plus_risk_fractions": [.10, .20, .30]' in source
    assert '"support": "attack structure low"' in source
