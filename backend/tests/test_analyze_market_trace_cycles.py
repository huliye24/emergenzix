import importlib.util
from pathlib import Path


PATH = Path(__file__).resolve().parents[2] / "ops" / "analyze_market_trace_cycles.py"
SPEC = importlib.util.spec_from_file_location("analyze_market_trace_cycles", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_confirmed_legs_separate_three_percent_reversals():
    closes = [100, 104, 108, 103, 99, 104]
    bars = [{"open_ms": i * MODULE.FOUR_HOURS, "close": close}
            for i, close in enumerate(closes)]
    legs = MODULE.confirmed_legs(bars, reversal=.03)
    assert [leg["direction"] for leg in legs] == ["UP", "DOWN", "UP"]
    assert [leg["end_price"] for leg in legs] == [108, 99, 104]


def test_event_point_requires_turnover_for_oi_event():
    base = {"open_ms": 0, "close": 100, "return_pct": 0,
            "spot_ratio": 1.0, "perp_ratio": 1.0, "oi_change_pct": .8,
            "spot_buy_usdt": 50, "spot_quote": 100}
    assert MODULE.event_points([base]) == []
    base["perp_ratio"] = 2.0
    assert MODULE.event_points([base])[0]["kinds"] == ["OI_OPEN_CANDIDATE"]
