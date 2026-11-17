import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_risk_isolated_grid.py"
SPEC = importlib.util.spec_from_file_location("risk_grid", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_grid_reserves_unconfirmed_risk_and_requires_proof():
    rules = PATH.read_text(encoding="utf-8")
    assert '"previous_D_plus_requires_stop_stage": 1' in rules
    assert '"unconfirmed_D_plus_budget_is_reserved_until_stage": 2' in rules


def test_grid_tapers_after_large_campaign_advance():
    rules = PATH.read_text(encoding="utf-8")
    assert '"after_15_percent_campaign_advance_multiplier": .50' in rules
