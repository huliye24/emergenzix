import importlib.util
import sys
from pathlib import Path

import pytest


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_high_yield_web_ablation.py"
SPEC = importlib.util.spec_from_file_location("high_yield_web", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_completed_atr_is_causal_and_absent_before_fourteen_blocks():
    rows = []
    for index in range(16 * 16):
        rows.append({"high": 101.0, "low": 99.0, "close": 100.0})
    values = MODULE.completed_atr(rows)
    assert all(value is None for value in values[:16 * 14])
    assert values[16 * 14] == 2.0


def test_completed_4h_range_volatility_is_visible_in_the_next_block():
    rows = [{"open": 100.0, "high": 105.0, "low": 95.0, "close": 100.0}
            for _ in range(32)]
    values = MODULE.completed_4h_range_volatility(rows)
    assert all(value is None for value in values[:16])
    assert values[16] == 0.1


def test_ablation_cost_is_round_trip_rate():
    assert 2 * MODULE.COST == .003


def test_short_cross_snapshot_reconciles_wallet_and_unrealized_pnl():
    snapshot = MODULE.short_cross_snapshot(1000.0, 2.0, 2000.0, 1800.0, 10)
    assert snapshot["unrealized_pnl"] == 400.0
    assert snapshot["margin_balance"] == 1400.0
    assert snapshot["initial_margin"] == 360.0
    assert snapshot["maintenance_margin"] == 18.0
    assert snapshot["liquidation_buffer"] == 1382.0


def test_short_stop_out_equity_includes_all_independent_stops_and_fees():
    positions = [{"qty": 2.0, "entry": 100.0, "stop": 110.0},
                 {"qty": 1.0, "entry": 90.0, "stop": 100.0}]
    expected = 1000.0 - 20.0 - 10.0 - MODULE.COST * 320.0
    assert MODULE.short_stop_out_equity(1000.0, positions) == expected


def test_principal_gate_and_structure_trailing_are_optional_replay_controls():
    source = PATH.read_text(encoding="utf-8")
    assert "principal_floor=None" in source
    assert "structure_trailing=False" in source
    assert 'seen + trace.FOUR_HOURS' in source
    assert "structure_atr_buffer=0.0" in source


def test_negative_structure_atr_buffer_is_rejected():
    with pytest.raises(ValueError, match="cannot be negative"):
        MODULE.replay([], [], start_ms=0, end_ms=1, structure_atr_buffer=-0.5)


def test_web_structure_stop_uses_latest_visible_strong_resistance_only():
    at = 200_000_000
    accepts = {
        at - 2 * MODULE.trace.STEP: {"strength_score": 4, "resistance": 105.0},
        at - MODULE.trace.STEP: {"strength_score": 2, "resistance": 110.0},
        at: {"strength_score": 5, "resistance": 120.0},
    }
    stop = MODULE.web_structure_stop(accepts, sorted(accepts), at, 100.0)
    assert stop == 105.0 * (1 + MODULE.COST)

    assert MODULE.web_structure_stop(accepts, sorted(accepts), at, 106.0) is None


def test_base_web_stop_uses_wider_stronger_resistance():
    at = 300_000_000
    accepts = {
        at - 10 * MODULE.trace.STEP: {"strength_score": 5, "resistance": 120.0},
        at - 2 * MODULE.trace.STEP: {"strength_score": 4, "resistance": 110.0},
    }
    stop = MODULE.web_structure_stop(
        accepts, sorted(accepts), at, 100.0, role="BASE")
    assert stop == 120.0 * (1 + MODULE.COST)


def test_retail_short_tail_uses_oi_weighted_liquidation_scenarios():
    rows = [
        {"open": 101.0, "close": 100.0, "oi_eth": 1000.0,
         "perp_buy_usdt": 40.0, "perp_sell_usdt": 60.0},
        {"open": 101.0, "close": 100.0, "oi_eth": 1010.0,
         "perp_buy_usdt": 40.0, "perp_sell_usdt": 60.0},
    ]
    expected = 100.0 * (1 + .1 - MODULE.RESEARCH_MAINTENANCE_MARGIN_RATE
                        - 2 * MODULE.COST) * (1 + MODULE.COST)
    assert MODULE.retail_short_tail_stop(rows, 2) == expected


def test_short_replay_has_optional_cross_capacity_guard():
    source = PATH.read_text(encoding="utf-8")
    assert "cross_capacity_guard=False" in source
    assert 'candidate["available_balance_raw"] < 0' in source


def test_squeeze_reset_requires_prior_short_attack_and_derivative_rebound():
    rows = []
    for index in range(21):
        rows.append({"open": 100.0, "close": 100.0, "oi_eth": 1000.0,
                     "perp_buy_usdt": 60.0, "perp_sell_usdt": 40.0,
                     "spot_buy_usdt": 50.0, "spot_sell_usdt": 50.0})
    rows[4]["close"], rows[4]["oi_eth"] = 100.0, 1000.0
    rows[8]["close"], rows[8]["oi_eth"] = 99.4, 1005.0
    rows[16]["oi_eth"] = 1010.0
    for index, close in zip(range(17, 21), (99.0, 99.3, 99.6, 100.0)):
        rows[index]["open"] = 99.0
        rows[index]["close"] = close
        rows[index]["oi_eth"] = 1007.0

    assert MODULE.squeeze_reset_bars(rows) == {20}

    rows[20]["spot_buy_usdt"] = 80.0
    rows[20]["spot_sell_usdt"] = 20.0
    assert MODULE.squeeze_reset_bars(rows) == set()


def test_crowded_short_tail_requires_concentrated_oi_with_poor_price_damage(monkeypatch):
    rows = [{"open": 100.0, "close": 100.0, "oi_eth": 1000.0,
             "perp_buy_usdt": 40.0, "perp_sell_usdt": 60.0}
            for _ in range(101)]
    rows[96]["oi_eth"] = 1000.0
    rows[100]["oi_eth"] = 1004.0
    rows[100]["close"] = 99.8
    monkeypatch.setattr(MODULE.compound, "robust_z", lambda *_: 3.0)

    assert MODULE.crowded_short_tail_bars(rows) == {100}

    rows[100]["close"] = 99.0
    assert MODULE.crowded_short_tail_bars(rows) == set()
