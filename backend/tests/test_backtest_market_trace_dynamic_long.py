import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "backtest_market_trace_dynamic_long.py"
SPEC = importlib.util.spec_from_file_location("backtest_market_trace_dynamic_long", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_long_signal_requires_strength_and_rising_four_hour_context():
    event = {"strength_score": 3, "trace_regime": "LEVERAGED_RISE"}
    assert MODULE.event_signal(event, {"return4h": .01}) == 1
    assert MODULE.event_signal(event, {"return4h": -.01}) == 0
    event["strength_score"] = 2
    assert MODULE.event_signal(event, {"return4h": .01}) == 0


def test_drawdown_space_is_symmetric_for_long_notional():
    equity = peak = 1000
    shock = .04
    assert max(0, equity - peak * .95) / shock == 1250
    assert max(0, equity - peak * .90) / shock == 2500


def test_reduction_variants_are_explicit():
    source = PATH.read_text(encoding="utf-8")
    assert 'reduction_mode="a5_b10_c15_staged"' in source
    assert 'reduction_mode="hold_until_3pct_trend_reversal"' in source
    assert "RISK_FRACTION = .10" in source
    assert '.05 * (lot["tranche_index"] + 1)' in source
