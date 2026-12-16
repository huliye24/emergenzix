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
    # flow still supports the short, so reduce/close/open are blocked/needs_manager
    assert {a["action"] for a in planned["needs_manager"]} == {"reduce", "close", "open"}
    assert planned["reduce_close"] == []
    amd = _plan(symbol="AMDUSDT", side=-1, qty=0.5, mark=413.0,
                monitor_position={"side": "short", "qty": 0.5, "stance": "reduce_or_exit"},
                analysis=None,
                brain_entry=_brain(stance="reduce_or_exit", actions=("cancel_add", "reduce"),
                                   stop=None))
    assert amd["cancel_add"] is None and amd["move_stop"] is None
    assert "non_trace_symbol_advisory_only" in amd["blocked"]
    assert any(a["action"] == "reduce" for a in amd["needs_manager"])


def _brain_reduce(action="reduce", fraction=0.5, stance="reduce_or_exit"):
    return {"stance": stance, "confidence": 0.8, "stop_suggestion": None,
            "actions": [{"action": action, "trigger": None, "fraction": fraction,
                         "reason": "direction flipped"}]}


def test_reduce_is_live_only_when_direction_guard_agrees() -> None:
    blocked = _plan(brain_entry=_brain_reduce())
    assert blocked["reduce_close"] == []
    assert any("direction guard" in reason for reason in blocked["blocked"])
    allowed = _plan(brain_entry=_brain_reduce(), analysis=_analysis(flow=0.3, momentum=0.2))
    assert allowed["reduce_close"] == [{"action": "reduce", "fraction": 0.5}]
    assert allowed["needs_manager"] == []


def test_close_uses_full_fraction_and_reduce_respects_caps() -> None:
    close_plan = _plan(brain_entry=_brain_reduce(action="close", fraction=1.0),
                       analysis=_analysis(price=46000.0))
    assert close_plan["reduce_close"] == [{"action": "close", "fraction": 1.0}]
    cooldown = _plan(brain_entry=_brain_reduce(),
                     analysis=_analysis(price=46000.0),
                     state={"last_reduce_at": (NOW.replace(minute=40)).isoformat()})
    assert cooldown["reduce_close"] == []
    assert any("cooldown" in reason for reason in cooldown["blocked"])
    capped = _plan(brain_entry=_brain_reduce(), analysis=_analysis(price=46000.0),
                   state={"reduce_date": NOW.strftime("%Y-%m-%d"), "reduce_count_today": 4})
    assert capped["reduce_close"] == []
    assert any("daily reduce cap" in reason for reason in capped["blocked"])


def test_strong_reversal_escalates_reduce_to_full_close_and_bypasses_caps() -> None:
    escalated = _plan(
        brain_entry=_brain_reduce(),
        analysis=_analysis(price=46000.0),
        monitor_position=_monitor_position(stance="reduce_or_exit"),
        state={"last_reduce_at": NOW.replace(minute=40).isoformat(),
               "reduce_date": NOW.strftime("%Y-%m-%d"), "reduce_count_today": 4},
    )
    assert escalated["reduce_close"] == [
        {"action": "close", "fraction": 1.0, "escalated": True}
    ]
    assert escalated["needs_manager"] == []


def test_explicit_close_bypasses_cooldown_and_daily_cap() -> None:
    close_plan = _plan(
        brain_entry=_brain_reduce(action="close", fraction=0.5),
        analysis=_analysis(price=46000.0),
        state={"last_reduce_at": NOW.replace(minute=40).isoformat(),
               "reduce_date": NOW.strftime("%Y-%m-%d"), "reduce_count_today": 4},
    )
    assert close_plan["reduce_close"] == [{"action": "close", "fraction": 1.0}]


class FakeTradeAdapter:
    def __init__(self, amt=-0.002):
        self.amt = amt
        self.market_orders: list[dict] = []

    def position(self, symbol):
        return 200, [{"symbol": symbol, "positionAmt": str(self.amt)}]

    def place_market_order(self, *, symbol, side, quantity, reduce_only=True,
                           position_side="BOTH"):
        self.market_orders.append({"side": side, "quantity": quantity,
                                   "reduce_only": reduce_only})
        delta = float(quantity)
        self.amt = self.amt + delta if side == "BUY" else self.amt - delta
        return 200, {"status": "FILLED", "executedQty": quantity}


def test_execute_reduce_half_and_close_full_with_reconcile(tmp_path: Path) -> None:
    adapter = FakeTradeAdapter(-0.002)
    state: dict = {}
    audit = tmp_path / "audit.jsonl"
    result = bridge.execute_reduce_close(
        symbol="BTCUSDT", side=-1, action="reduce", fraction=0.5, adapter=adapter,
        now=NOW, audit_path=audit, state=state,
    )
    assert result["executed"] is True and result["quantity"] == 0.001
    assert adapter.market_orders == [{"side": "BUY", "quantity": "0.001", "reduce_only": True}]
    assert result["new_amt"] == -0.001
    assert state["reduce_count_today"] == 1
    assert audit.read_text(encoding="utf-8").strip()

    close_result = bridge.execute_reduce_close(
        symbol="BTCUSDT", side=-1, action="close", fraction=1.0, adapter=adapter,
        now=NOW, audit_path=audit, state=state,
    )
    assert close_result["executed"] is True and close_result["quantity"] == 0.001
    assert adapter.market_orders[-1]["quantity"] == "0.001"
    assert adapter.amt == 0.0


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
