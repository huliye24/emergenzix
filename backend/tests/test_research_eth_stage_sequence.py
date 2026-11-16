import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2] / "ops"
sys.path.insert(0, str(ROOT))
SPEC = importlib.util.spec_from_file_location("research_eth_stage_sequence",
                                              ROOT / "research_eth_stage_sequence.py")
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def row(i, *, price=100.0, buy=100.0, sell=100.0, fbuy=100.0,
        fsell=100.0, oi=100.0):
    return {"open_ms": i * MODULE.STEP, "open": price, "high": price + 1,
            "low": price - 1, "close": price,
            "spot_buy_usdt": buy, "spot_sell_usdt": sell,
            "perp_buy_usdt": fbuy, "perp_sell_usdt": fsell,
            "oi_eth": oi}


def test_stage_three_never_appears_without_prior_stages():
    rows = [row(i) for i in range(250)]
    rows[150] = row(150, price=102, fsell=1000, oi=110)
    events, summary = MODULE.detect(rows)
    assert events == []
    assert summary["seller_build_candidate"] == 0


def test_future_rows_cannot_change_past_low_absorption():
    rows = [row(i) for i in range(250)]
    rows[96] = row(96, price=100, buy=100, sell=300)
    before = MODULE.low_absorption_proxy(rows, 96)
    rows[200] = row(200, price=200, buy=10000, oi=10000)
    assert MODULE.low_absorption_proxy(rows, 96) == before
