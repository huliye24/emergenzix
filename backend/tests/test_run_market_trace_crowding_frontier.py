import importlib.util
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))
PATH = ROOT / "ops" / "run_market_trace_crowding_frontier.py"
SPEC = importlib.util.spec_from_file_location("crowding_frontier", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_compact_preserves_capacity_and_reconciliation_metrics():
    result = {key: 1.0 for key in (
        "final_equity", "net_return_percent", "maximum_intrabar_drawdown_percent",
        "peak_equity", "final_profit_giveback_usdt", "maximum_open_notional",
        "entries", "rejected_entries", "crowding_events", "crowding_exits",
        "squeeze_frozen_entries", "cost", "maximum_profit_giveback_usdt",
        "minimum_current_equity", "minimum_stop_out_equity",
        "minimum_principal_safety_buffer", "principal_erosion_bars",
        "first_principal_erosion_ms", "last_principal_erosion_ms",
        "maximum_principal_erosion_usdt")}
    result.update({"principal_gate_rejections": 2,
                   "principal_gate_reductions": 3,
                   "trailing_stop_moves": 4,
                   "base_entries": 5, "attack_entries": 6,
                   "base_stop_moves": 7, "attack_stop_moves": 8,
                   "retail_tail_entries": 9,
                   "retail_tail_dominant_entries": 10})
    result["double_ledger"] = {
        "minimum_binance_available_balance_raw": 2.0,
        "minimum_liquidation_buffer": 3.0,
        "maximum_absolute_equity_error": 4.0,
    }

    summary = MODULE.compact(result)

    assert summary["minimum_available_balance_raw"] == 2.0
    assert summary["minimum_liquidation_buffer"] == 3.0
    assert summary["maximum_ledger_error"] == 4.0
    assert summary["principal_gate_rejections"] == 2
    assert summary["trailing_stop_moves"] == 4
