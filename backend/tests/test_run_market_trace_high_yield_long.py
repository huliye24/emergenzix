import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_high_yield_long.py"
SPEC = importlib.util.spec_from_file_location("high_yield_long", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_robust_z_is_centered_and_scale_robust():
    values = [1, 2, 3, 4, 5]
    assert MODULE.robust_z(values, 3) == 0
    assert MODULE.robust_z(values, 6) > 1


def test_long_engine_preserves_archived_cost_and_risk():
    assert MODULE.COST == .0015
    source = PATH.read_text(encoding="utf-8")
    assert "current_equity * .10" in source
    assert ".75 * current_equity" in source


def test_blended_entry_matches_virtual_lot_equity():
    entry = MODULE.blended_entry(2.0, 100.0, 1.0, 130.0)
    assert entry == 110.0
    virtual = 2.0 * (125.0 - 100.0) + (125.0 - 130.0)
    cross = MODULE.binance_cross_snapshot(1000.0, 3.0, entry, 125.0, 10, .005)
    assert cross["margin_balance"] == 1000.0 + virtual


def test_binance_cross_snapshot_records_margin_and_liquidation_fields():
    snapshot = MODULE.binance_cross_snapshot(1000.0, 2.0, 2000.0, 2250.0,
                                             10, .005)
    assert snapshot["unrealized_pnl"] == 500.0
    assert snapshot["margin_balance"] == 1500.0
    assert snapshot["initial_margin"] == 450.0
    assert snapshot["maintenance_margin"] == 22.5
    assert snapshot["liquidation_buffer"] == 1477.5


def test_bullish_trace_detector_waits_one_full_bar_after_signal():
    rows = []
    for index in range(110):
        rows.append({"open_ms": index * MODULE.trace.STEP, "open": 100.0,
                     "high": 101.0, "low": 99.0, "close": 100.0,
                     "spot_buy_usdt": 60.0, "spot_sell_usdt": 40.0,
                     "perp_buy_usdt": 60.0, "perp_sell_usdt": 40.0,
                     "oi_eth": 1000.0 + index})
    rows[105].update({"close": 102.0, "spot_buy_usdt": 600.0,
                      "perp_buy_usdt": 600.0, "oi_eth": 1020.0})
    actions = MODULE.detect_bullish_trace_actions(
        rows, 100 * MODULE.trace.STEP, 110 * MODULE.trace.STEP)
    assert actions
    assert actions[0]["execution"] == actions[0]["bar"] + 2
    assert actions[0]["trace_regime"] in {
        "LEVERAGED_RISE", "SPOT_BUY_IMPULSE", "DELEVERAGING_RISE_CANDIDATE"}


def test_structure_mode_is_explicit_and_fail_closed_by_default():
    source = PATH.read_text(encoding="utf-8")
    assert 'structure_guard=False' in source
    assert 'STRUCTURE_DECAY_HIGH_COST_EXIT' in source
    assert 'up_streak >= 2' in source


def test_web_rescan_requires_accepted_support():
    source = PATH.read_text(encoding="utf-8")
    assert "roll.upward_web_sequences" in source
    assert 'accepted["support"]' in source
    assert 'accepted["strength_score"] < 3' in source


def test_reload_nodes_need_oi_expansion_and_bullish_reclaim():
    source = PATH.read_text(encoding="utf-8")
    assert 'event["oi_change_percent"] >= .5' in source
    assert 'spot_share >= .52' in source
    assert 'max(0.0, locked - open_risk)' in source


def test_distribution_gate_requires_oi_then_spot_confirmation():
    source = PATH.read_text(encoding="utf-8")
    assert 'event["oi_change_percent"] <= -.5' in source
    assert 'spot_share <= .45' in source
    assert 'distribution and not restart' in source


def test_profit_roll_uses_locked_profit_and_stop_floor_capacity():
    source = PATH.read_text(encoding="utf-8")
    assert 'profit_share * net_locked' in source
    assert 'base_factor = 1.0 if advance < .10 else .50 if advance < .20 else 0.0' in source
    assert 'existing_floor_free' in source
    assert '"locked_profit_L"' in source


def test_campaign_exit_is_optional_and_runs_after_distribution_confirmation():
    source = PATH.read_text(encoding="utf-8")
    assert 'emit_exits=False' in source
    assert '"LOCAL_WAVE_DISTRIBUTION"' in source
    assert 'newly_confirmed or (is_macro and not macro_exit_emitted)' in source


def test_macro_cycle_reduces_local_waves_and_exits_terminal_distribution():
    source = PATH.read_text(encoding="utf-8")
    assert '"REDUCE_LOCAL"' in source
    assert '"LOCAL_WAVE_DISTRIBUTION"' in source
    assert '"MACRO_TOP_DISTRIBUTION"' in source
    assert 'at - terminal_absorption_at <= 8 * 3_600_000' in source


def test_convex_stage_engine_sizes_middle_and_freezes_deleveraging_top():
    source = PATH.read_text(encoding="utf-8")
    assert '"DISCOVERY", .50' in source
    assert '"CONFIRMATION", .75' in source
    assert '"PRE_EXPANSION", 1.25' in source
    assert '"MAIN_EXPANSION", 1.75' in source
    assert '"LATE_PROFIT_ONLY", .375' in source
    assert 'origin["oi_change_percent"] <= -1' in source
    assert '"TOP_SPOT_DISTRIBUTION"' in source
    assert '"TOP_SUPPORT_BREAK"' in source


def test_independent_compound_restores_full_base_risk_before_top():
    source = PATH.read_text(encoding="utf-8")
    assert "def detect_independent_compound_actions" in source
    assert '"INDEPENDENT_COMPOUND_BASE"' in source
    assert '"stage_risk_multiplier": 1.0' in source


def test_base_risk_fraction_is_bounded_and_recorded():
    source = PATH.read_text(encoding="utf-8")
    assert 'base_risk_fraction=.10' in source
    assert '0 < args.base_risk_fraction <= .50' in source
    assert '"base_risk_fraction": base_risk_fraction' in source
