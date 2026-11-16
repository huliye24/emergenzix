import importlib.util
import sys
from pathlib import Path

import pytest


ROOT = Path(__file__).resolve().parents[2] / "ops"
sys.path.insert(0, str(ROOT))
SPEC = importlib.util.spec_from_file_location("evaluate_flow_following_eth",
                                              ROOT / "evaluate_flow_following_eth.py")
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def row(i, *, buy=100, sell=100, price=100, oi=100):
    return {"open_ms": i * MODULE.STEP, "close": price,
            "low": price - 1, "spot_buy_usdt": buy,
            "spot_sell_usdt": sell, "oi_eth": oi}


def test_long_signal_and_two_bar_delayed_perpetual_fill():
    rows = [row(i) for i in range(25)]
    rows[16] = row(16, buy=300, sell=100, price=101)
    rows[19] = row(19, buy=100, sell=300, price=100)
    events = MODULE.classify(rows)
    prices = [{"open": 100.0, "high": 101.0, "low": 99.0} for _ in rows]
    trades = MODULE.candidate_trades(rows, prices, events, [])
    assert events[16]["long_entry"]
    assert trades[0]["entry_ms"] == rows[18]["open_ms"]
    assert trades[0]["exit_ms"] == rows[21]["open_ms"]
    assert trades[0]["side"] == "LONG"


def test_leverage_scales_fixed_margin_not_full_account():
    trade = {"side": "LONG", "adverse_price_fraction": .01,
             "net_notional_return": .02}
    assert MODULE.score([trade], 3)["account_return"] == pytest.approx(.006)
    assert MODULE.score([trade], 5)["account_return"] == pytest.approx(.01)


def test_short_breakdown_exits_after_oi_contraction():
    rows = [row(i) for i in range(25)]
    rows[16] = row(16, buy=100, sell=300, price=98, oi=105)
    rows[19] = row(19, buy=100, sell=300, price=97, oi=99)
    events = MODULE.classify(rows)
    prices = [{"open": 100.0, "high": 101.0, "low": 99.0} for _ in rows]
    trades = MODULE.candidate_trades(rows, prices, events, [])
    assert events[16]["short_entry"]
    assert events[19]["short_exit"]
    assert trades[0]["entry_ms"] == rows[18]["open_ms"]
    assert trades[0]["exit_ms"] == rows[21]["open_ms"]
    assert trades[0]["side"] == "SHORT"


def test_possible_liquidation_flags_and_caps_margin_loss():
    trade = {"side": "SHORT", "adverse_price_fraction": .21,
             "net_notional_return": .05}
    result = MODULE.score([trade], 5)
    assert result["possible_liquidations"] == 1
    assert result["account_return"] == pytest.approx(-.1)
