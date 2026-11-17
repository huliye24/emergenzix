import importlib.util
import math
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "analyze_eth_inventory_price_map.py"
SPEC = importlib.util.spec_from_file_location("inventory_map", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_price_bins_are_proportional_and_contain_price():
    _, low, high = MODULE.price_bin(2000.0)
    assert low <= 2000.0 <= high
    assert math.isclose(high / low, 1 + MODULE.BIN_FRACTION)


def test_short_cover_reduces_losing_short_inventory_first():
    zones = {
        1: {"center": 90.0, "short_inventory": 100.0},
        2: {"center": 110.0, "short_inventory": 100.0},
    }
    MODULE.reduce_inventory(zones, "short_inventory", 20.0, 100.0)
    assert zones[1]["short_inventory"] < zones[2]["short_inventory"]


def test_repaired_oi_bar_and_following_delta_are_excluded():
    def row(at, price, oi):
        return {"open_ms": at, "open": price, "high": price + 1,
                "low": price - 1, "close": price, "oi_eth": oi,
                "perp_buy_usdt": 50.0, "perp_sell_usdt": 50.0,
                "spot_buy_usdt": 50.0, "spot_sell_usdt": 50.0}
    step = MODULE.trace.STEP
    rows = [row(0, 100, 1000), row(step, 100, 1100), row(2 * step, 100, 1200)]
    result = MODULE.build_map(rows, {2 * step})
    assert result["events"]["excluded_repaired_oi"] == 2
