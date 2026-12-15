"""Tests for the guarded auto-trailing executor."""

from __future__ import annotations

import json
from datetime import UTC, datetime, timedelta
from pathlib import Path

from emergenzix_api import ai_monitor_executor as ex

NOW = datetime(2026, 12, 15, 23, 50, tzinfo=UTC)


def _account_orders(qty="0.002", trigger="47960.8", algo_id=1):
    return [{
        "symbol": "BTCUSDT", "algoId": algo_id, "type": "STOP_MARKET", "side": "BUY",
        "qty": qty, "trigger": trigger, "reduceOnly": True,
    }]


def _report_position(*, side="short", qty=0.002, mark=44368.7, stance="hold",
                     proposed_stop=46703.008976):
    return {"side": side, "qty": qty, "mark": mark, "stance": stance,
            "proposed_stop": proposed_stop}


def _plan(**kwargs):
    defaults = dict(
        symbol="BTCUSDT", side=-1, qty=0.002, mark=44368.7,
        orders=_account_orders(), report_position=_report_position(),
        state={}, now=NOW,
    )
    defaults.update(kwargs)
    return ex.plan_trailing_action(**defaults)


def test_plan_moves_stop_tighter_and_rounds_to_tick() -> None:
    plan = _plan()
    assert plan["action"] == "move_stop"
    assert plan["new_trigger"] == 46703.0
    assert plan["new"]["qty"] == 0.002
    assert plan["old_order"]["algoId"] == 1
    assert plan["coverage"] == 1.0


def test_plan_skips_small_move_and_too_close_candidate() -> None:
    small = _plan(report_position=_report_position(proposed_stop=47910.0))
    assert small["action"] == "skip" and small["reason"] == "improvement_below_min_move"
    close = _plan(report_position=_report_position(proposed_stop=44500.0))
    assert close["action"] == "skip" and close["reason"] == "candidate_too_close_to_mark"


def test_plan_skips_when_stance_not_hold_or_current_near_mark() -> None:
    stance = _plan(report_position=_report_position(stance="reduce_or_exit"))
    assert stance["action"] == "skip" and stance["reason"] == "stance_not_hold"
    near = _plan(mark=47800.0)
    assert near["action"] == "skip" and near["reason"] == "current_stop_near_mark"


def test_plan_resizes_stop_to_fresh_position_quantity() -> None:
    plan = _plan(
        qty=0.004, orders=_account_orders(qty="0.002"),
        report_position=_report_position(qty=0.004, proposed_stop=None),
    )
    assert plan["action"] == "resize_stop"
    assert plan["new"]["qty"] == 0.004
    assert plan["new_trigger"] == 47960.8
    assert plan["coverage"] == 0.5


def test_plan_skips_multiple_stops_and_cooldown() -> None:
    orders = _account_orders() + [{
        "symbol": "BTCUSDT", "algoId": 9, "type": "STOP_MARKET", "side": "BUY",
        "qty": "0.001", "trigger": "49000", "reduceOnly": True,
    }]
    multiple = _plan(orders=orders)
    assert multiple["action"] == "skip"
    assert multiple["reason"] == "requires_exactly_one_protective_stop"
    cooldown = _plan(state={"last_move_at": (NOW - timedelta(minutes=5)).isoformat()})
    assert cooldown["action"] == "skip" and cooldown["reason"] == "cooldown"


def test_plan_long_mirror_raises_stop() -> None:
    plan = _plan(
        side=1, qty=0.5, mark=430.0,
        orders=[{"symbol": "BTCUSDT", "algoId": 3, "type": "STOP_MARKET", "side": "SELL",
                 "qty": "0.5", "trigger": "400", "reduceOnly": True}],
        report_position=_report_position(side="long", qty=0.5, mark=430.0,
                                         proposed_stop=415.0),
    )
    assert plan["action"] == "move_stop"
    assert plan["new_trigger"] == 415.0
    assert plan["protective_side"] == "SELL"


class FakeAdapter:
    def __init__(self, fail_cancel_old: bool = False):
        self.orders = [{"algoId": 1, "orderType": "STOP_MARKET", "side": "BUY",
                        "quantity": "0.002", "triggerPrice": "47960.8",
                        "reduceOnly": True, "clientAlgoId": "manual"}]
        self.calls: list[str] = []
        self.fail_cancel_old = fail_cancel_old
        self._next_id = 2

    def mark_price(self, symbol):
        self.calls.append("mark")
        return 200, {"symbol": symbol, "price": "44368.7"}

    def position(self, symbol):
        return 200, [{"symbol": symbol, "positionAmt": "-0.002"}]

    def open_algo_orders(self, symbol):
        return 200, json.loads(json.dumps(self.orders))

    def place_stop_market(self, *, symbol, side, quantity, trigger_price, reduce_only=True,
                          working_type="MARK_PRICE", client_algo_id=None,
                          position_side="BOTH"):
        self.calls.append("place")
        order = {"algoId": self._next_id, "orderType": "STOP_MARKET", "side": side,
                 "quantity": quantity, "triggerPrice": trigger_price,
                 "reduceOnly": reduce_only, "clientAlgoId": client_algo_id}
        self._next_id += 1
        self.orders.append(order)
        return 200, {"algoId": order["algoId"], "algoStatus": "NEW"}

    def cancel_algo_order(self, *, symbol, algo_id):
        self.calls.append(f"cancel:{algo_id}")
        if self.fail_cancel_old and str(algo_id) == "1":
            return 400, {"code": -2011, "msg": "Unknown order sent."}
        self.orders = [o for o in self.orders if str(o["algoId"]) != str(algo_id)]
        return 200, {"algoId": int(algo_id)}


def test_execute_plan_places_then_cancels_reconciles_and_audits(tmp_path: Path) -> None:
    adapter = FakeAdapter()
    plan = _plan()
    state: dict = {}
    audit = tmp_path / "audit.jsonl"
    result = ex.execute_plan(plan, adapter, state=state, now=NOW, audit_path=audit)
    assert result["executed"] is True and result["result"] == "executed"
    assert [call for call in adapter.calls if call.startswith("place")] == ["place"]
    assert "cancel:1" in adapter.calls
    assert len(adapter.orders) == 1 and adapter.orders[0]["triggerPrice"] == "46703.0"
    assert state["last_trigger"] == 46703.0 and state["moves_today"] == 1
    record = json.loads(audit.read_text(encoding="utf-8").strip().splitlines()[-1])
    assert record["result"] == "executed"
    assert any("reconcile" in str(step) for step in record["steps"])


def test_execute_plan_rolls_back_when_old_cancel_fails(tmp_path: Path) -> None:
    adapter = FakeAdapter(fail_cancel_old=True)
    plan = _plan()
    result = ex.execute_plan(plan, adapter, state={}, now=NOW,
                             audit_path=tmp_path / "audit.jsonl")
    assert result["executed"] is False
    assert result["result"] == "cancel_old_failed_rolled_back"
    assert [order["algoId"] for order in adapter.orders] == [1]
    assert "cancel:2" in adapter.calls


def test_execute_plan_skips_when_old_stop_missing(tmp_path: Path) -> None:
    adapter = FakeAdapter()
    adapter.orders = []
    result = ex.execute_plan(_plan(), adapter, state={}, now=NOW,
                             audit_path=tmp_path / "audit.jsonl")
    assert result["executed"] is False and result["result"] == "old_stop_not_found"
    assert "place" not in adapter.calls
