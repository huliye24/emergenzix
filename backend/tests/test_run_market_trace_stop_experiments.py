import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_stop_experiments.py"
SPEC = importlib.util.spec_from_file_location("stop_experiments", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_controls_cannot_win_candidate_selection():
    assert "control_hold" in MODULE.SCHEMES
    assert "control_immediate_atr_2" in MODULE.SCHEMES
    assert "control_hold" not in MODULE.CANDIDATES
    assert "control_immediate_atr_2" not in MODULE.CANDIDATES


def test_final_holdout_is_disjoint():
    assert MODULE.PERIODS["development"][1] == MODULE.PERIODS["validation"][0]
    assert MODULE.PERIODS["validation"][1] == MODULE.PERIODS["holdout"][0]
