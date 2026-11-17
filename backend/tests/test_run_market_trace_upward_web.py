import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_upward_web.py"
SPEC = importlib.util.spec_from_file_location("up_web", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_upward_web_requires_breakout_and_new_support():
    source = PATH.read_text(encoding="utf-8")
    assert '"UP_ATTACK", "BREAKOUT", "ACCEPTED_SUPPORT"' in source
    assert '"UP_ATTACK->BREAKOUT->ACCEPTED_SUPPORT"' in source


def test_upward_web_uses_small_independent_risk():
    source = PATH.read_text(encoding="utf-8")
    assert '"independent_risk_fractions": [.10, .20, .30]' in source
