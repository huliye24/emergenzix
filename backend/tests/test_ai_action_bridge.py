"""Tests for the GPU brain -> guarded executor bridge and direction guard."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

from emergenzix_api import ai_action_bridge as bridge

NOW = datetime(2026, 12, 16, 0, 50, tzinfo=UTC)


def _analysis(flow=-0.23, momentum=-0.29, price=44500.0,
              resistance=45151.6, support=44710.8):
    return {
        "trace": {"flow_score": flow, "momentum_score": momentum},
        "levels": {"price": price,
                   "web": {"latest_support": support, "latest_resistance": resistance}},
    }


def _monitor_position(stance="hold"):
    return {"side": "short", "qty": 0.002, "entry": 44925.2, "mark": 44500.0,
            "stance": stance, "proposed_stop": 46255.0, "support_score": 0.25,
            "ledger": {"coverage": 1.0}}


def _orders(stop_trigger=46703.0):
    return [
        {"symbol": "BTCUSDT", "algoId": 1, "type": "STOP_MARKET", "side": "BUY",
         "qty": 0.002, "trigger": stop_trigger, "reduceOnly": True},
        {"symbol": "BTCUSDT", "algoId": 2, "type": "STOP_MARKET", "side": "SELL",
         "qty": 0.002, "trigger": 43656.0, "reduceOnly": False},
        {"symbol": "BTCUSDT", "algoId": 3, "type": "STOP_MARKET", "side": "SELL",
         "qty": 0.002, "trigger": 40797.0, "reduceOnly": False},
    ]


def _brain(stance="reduce_or_exit", actions=("cancel_add",), stop=46255.0):
    return {"stance": stance, "confidence": 0.7, "stop_suggestion": stop,
            "actions": [{"action": name, "trigger": None, "reason": "r"} for name in actions]}


def _plan(**overrides):
    params = dict(
        symbol="BTCUSDT", side=-1, qty=0.002, mark=44500.0,
        monitor_position=_monitor_position(), analysis=_analysis(),
        brain_entry=_brain(), account_orders=_orders(), state={}, now=NOW,
    )
    params.update(overrides)
    return bridge.plan_brain_actions(**params)


def test_cancel_add_blocked_when_flow_still_supports_the_short() -> None:
    planned = _plan()
    assert planned["cancel_add"] is None
    assert any("direction guard" in reason for reason in planned["blocked"])
    assert not planned["move_stop"]


def test_cancel_add_allowed_when_price_reclaims_web_resistance() -> None:
    planned = _plan(analysis=_analysis(price=46000.0, resistance=45151.6))
    assert planned["cancel_add"] is not None
    assert len(planned["cancel_add"]["orders"]) == 2
    assert planned["cancel_add"]["evidence"]["evidence_against"] is True


def test_cancel_add_allowed_when_flow_and_momentum_turn_against_short() -> None:
    planned = _plan(analysis=_analysis(flow=0.3, momentum=0.2))
    assert planned["cancel_add"] is not None
    evidence = planned["cancel_add"]["evidence"]
    assert evidence["flow_against"] and evidence["momentum_against"]


def test_cancel_add_requires_reduce_or_exit_brain_stance() -> None:
    planned = _plan(brain_entry=_brain(stance="hold", actions=("cancel_add",)))
    assert planned["cancel_add"] is None
    assert any("brain stance" in reason for reason in planned["blocked"])


def test_move_stop_planned_through_the_guarded_planner() -> None:
    planned = _plan(
        brain_entry=_brain(stance="hold", actions=("move_stop",), stop=46254.98),
    )
    move = planned["move_stop"]
    assert move is not None and move["action"] == "move_stop"
    assert move["new_trigger"] == 46255.0 and move["coverage"] == 1.0


def test_reduce_close_open_need_the_manager_and_amd_is_advisory_only() -> None:
    planned = _plan(
        brain_entry=_brain(stance="reduce_or_exit", actions=("reduce", "close", "open", "cancel_add")),
    )
    assert {a["action"] for a in planned["needs_manager"]} == {"reduce", "close", "open"}
    amd = _plan(symbol="AMDUSDT", side=-1, qty=0.5, mark=413.0,
                monitor_position={"side": "short", "qty": 0.5, "stance": "reduce_or_exit"},
                analysis=None,
                brain_entry=_brain(stance="reduce_or_exit", actions=("cancel_add", "reduce"),
                                   stop=None))
    assert amd["cancel_add"] is None and amd["move_stop"] is None
    assert "non_trace_symbol_advisory_only" in amd["blocked"]
    assert any(a["action"] == "reduce" for a in amd["needs_manager"])


class FakeAdapter:
    def __init__(self):
        self.orders = [
            {"algoId": 1, "orderType": "STOP_MARKET", "side": "BUY", "quantity": "0.002",
             "triggerPrice": "46703.0", "reduceOnly": True},
            {"algoId": 2, "orderType": "STOP_MARKET", "side": "SELL", "quantity": "0.002",
             "triggerPrice": "43656.0", "reduceOnly": False},
            {"algoId": 3, "orderType": "STOP_MARKET", "side": "SELL", "quantity": "0.002",
             "triggerPrice": "40797.0", "reduceOnly": False},
        ]

    def open_algo_orders(self, symbol):
        return 200, json.loads(json.dumps(self.orders))

    def cancel_algo_order(self, *, symbol, algo_id):
        self.orders = [o for o in self.orders if str(o["algoId"]) != str(algo_id)]
        return 200, {"algoId": int(algo_id)}


def test_execute_cancel_adds_removes_only_adds_and_reconciles(tmp_path: Path) -> None:
    adapter = FakeAdapter()
    adds = [o for o in _orders() if not o["reduceOnly"]]
    result = bridge.execute_cancel_adds(
        symbol="BTCUSDT", orders=adds, adapter=adapter, now=NOW,
        audit_path=tmp_path / "audit.jsonl",
    )
    assert result["executed"] is True and result["result"] == "executed"
    assert [o["algoId"] for o in adapter.orders] == [1]  # protective stop untouched
    assert (tmp_path / "audit.jsonl").read_text(encoding="utf-8").strip()


def test_run_bridge_dry_run_writes_summary_without_adapter(tmp_path: Path) -> None:
    base = tmp_path / "data" / "ai-monitor"
    (base / "latest").mkdir(parents=True)
    (base / "brain").mkdir(parents=True)
    (base / "latest" / "ai-monitor-report.json").write_text(json.dumps({
        "symbols": {"BTCUSDT": _analysis()},
        "positions": {"BTCUSDT": _monitor_position()},
    }), encoding="utf-8")
    (base / "account.json").write_text(json.dumps({"positions": [], "algo_orders": _orders()}),
                                       encoding="utf-8")
    (base / "brain" / "brain-report.json").write_text(json.dumps({
        "ok": True, "brain": {"symbols": {"BTCUSDT": _brain()}},
    }), encoding="utf-8")
    summary = bridge.run_bridge(root=tmp_path, dry_run=True, now=NOW)
    assert "BTCUSDT" in summary["symbols"]
    assert summary["dry_run"] is True
    assert (base / "latest" / "brain-action.json").exists()
    assert summary["symbols"]["BTCUSDT"]["planned"]["cancel_add"] is None
