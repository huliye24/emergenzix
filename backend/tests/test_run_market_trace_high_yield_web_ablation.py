import importlib.util
import sys
from pathlib import Path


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


def test_ablation_cost_is_round_trip_rate():
    assert 2 * MODULE.COST == .003


def test_short_cross_snapshot_reconciles_wallet_and_unrealized_pnl():
    snapshot = MODULE.short_cross_snapshot(1000.0, 2.0, 2000.0, 1800.0, 10)
    assert snapshot["unrealized_pnl"] == 400.0
    assert snapshot["margin_balance"] == 1400.0
    assert snapshot["initial_margin"] == 360.0
    assert snapshot["maintenance_margin"] == 18.0
    assert snapshot["liquidation_buffer"] == 1382.0


def test_short_replay_has_optional_cross_capacity_guard():
    source = PATH.read_text(encoding="utf-8")
    assert "cross_capacity_guard=False" in source
    assert 'candidate["available_balance_raw"] < 0' in source
