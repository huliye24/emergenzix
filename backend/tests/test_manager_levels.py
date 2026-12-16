"""Tests for deterministic manager-level execution (24/7, not LLM-driven)."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

from emergenzix_api import manager_levels as ml

NOW = datetime(2026, 12, 16, 1, 10, tzinfo=UTC)


def _rules():
    return [
        {"symbol": "AMDUSDT", "if": "above", "level": 504.91,
         "action": "close_and_cancel_adds", "note": "trend reversal -> stay flat"},
        {"symbol": "AMDUSDT", "if": "below", "level": 371.0,
         "action": "alert", "note": "big crash zone"},
    ]


class FakeAdapter:
    def __init__(self, amt=-0.5):
        self.amt = amt
        self.market_orders: list[dict] = []
        self.stop_orders: list[dict] = []
        self.cancelled: list[str] = []
        self.orders = [
            {"algoId": 1, "orderType": "STOP_MARKET", "side": "BUY", "quantity": "0.17",
             "triggerPrice": "448.0", "reduceOnly": True},
            {"algoId": 2, "orderType": "STOP_MARKET", "side": "BUY", "quantity": "0.17",
             "triggerPrice": "466.0", "reduceOnly": True},
            {"algoId": 3, "orderType": "STOP_MARKET", "side": "BUY", "quantity": "0.17",
             "triggerPrice": "505.0", "reduceOnly": True},
            {"algoId": 4, "orderType": "STOP_MARKET", "side": "SELL", "quantity": "0.25",
             "triggerPrice": "404.46", "reduceOnly": False},
            {"algoId": 5, "orderType": "STOP_MARKET", "side": "SELL", "quantity": "0.25",
             "triggerPrice": "395.72", "reduceOnly": False},
        ]

    def position(self, symbol):
        return 200, [{"symbol": symbol, "positionAmt": str(self.amt)}]

    def place_market_order(self, *, symbol, side, quantity, reduce_only=True,
                           position_side="BOTH"):
        self.market_orders.append({"side": side, "quantity": quantity,
                                   "reduce_only": reduce_only})
        qty = float(quantity)
        self.amt = self.amt + qty if side == "BUY" else self.amt - qty
        return 200, {"status": "FILLED", "executedQty": quantity}

    def open_algo_orders(self, symbol):
        return 200, json.loads(json.dumps(self.orders))

    def cancel_algo_order(self, *, symbol, algo_id):
        self.cancelled.append(str(algo_id))
        self.orders = [o for o in self.orders if str(o["algoId"]) != str(algo_id)]
        return 200, {"algoId": int(algo_id)}

    def place_stop_market(self, *, symbol, side, quantity, trigger_price, reduce_only=True,
                          working_type="MARK_PRICE", client_algo_id=None,
                          position_side="BOTH"):
        self.stop_orders.append({"side": side, "quantity": quantity,
                                 "trigger": trigger_price, "reduce_only": reduce_only})
        return 200, {"algoId": 99}


def _process(adapter, *, mark, rules=None, execute=True, state=None):
    notes: list[str] = []
    result = ml.process_symbol(
        symbol="AMDUSDT", rules=rules or _rules(), mark=mark, amt=adapter.amt,
        adapter=adapter, state=state if state is not None else {}, now=NOW,
        execute=execute, audit_path=Path("/tmp/ml-test-audit.jsonl"), notes=notes,
    )
    return result, notes


def test_check_rules() -> None:
    assert len(ml.check_rules(_rules(), 505.5, "AMDUSDT")) == 1
    assert len(ml.check_rules(_rules(), 370.0, "AMDUSDT")) == 1
    assert ml.check_rules(_rules(), 410.0, "AMDUSDT") == []
    assert ml.check_rules(_rules(), 505.5, "BTCUSDT") == []


def test_reversal_level_closes_position_cancels_adds_and_latches(tmp_path: Path) -> None:
    adapter = FakeAdapter(-0.5)
    state: dict = {}
    notes: list[str] = []
    result = ml.process_symbol(
        symbol="AMDUSDT", rules=_rules(), mark=505.0, amt=-0.5, adapter=adapter,
        state=state, now=NOW, execute=True,
        audit_path=tmp_path / "audit.jsonl", notes=notes,
    )
    assert adapter.market_orders == [{"side": "BUY", "quantity": "0.50", "reduce_only": True}]
    assert sorted(adapter.cancelled) == ["4", "5"]  # adds only
    assert [o["algoId"] for o in adapter.orders] == [1, 2, 3]  # ladder untouched
    detail = result["triggered"][0]
    assert detail["executed"] is True and detail["closed"] is True
    assert "AMDUSDT:above:504.91:close_and_cancel_adds" in state
    assert "AMDUSDT:stay_flat" in state
    assert any("已市价平仓" in note for note in notes)
    assert (tmp_path / "audit.jsonl").read_text(encoding="utf-8").strip()
    again, _ = _process(adapter, mark=505.0, state=state)
    assert again["triggered"] == [] and adapter.market_orders == [
        {"side": "BUY", "quantity": "0.50", "reduce_only": True}
    ]


def test_below_crash_level_alerts_only() -> None:
    adapter = FakeAdapter(-0.5)
    result, notes = _process(adapter, mark=370.5)
    assert adapter.market_orders == [] and adapter.cancelled == []
    assert adapter.stop_orders == []
    assert result["triggered"] and result["triggered"][0]["action"] == "alert"
    assert any("触发经理价位 below 371.0" in note for note in notes)


def test_coverage_topup_places_protective_stop_after_add_fills() -> None:
    adapter = FakeAdapter(-1.0)  # position grew by the two 0.25 adds
    result, notes = _process(adapter, mark=412.0)
    assert adapter.market_orders == [] and adapter.cancelled == []
    assert adapter.stop_orders == [{"side": "BUY", "quantity": "0.49",
                                    "trigger": "505.00", "reduce_only": True}]
    topup = result["coverage_topup"]
    assert topup is not None and topup["executed"] is True and topup["gap"] == 0.49
    assert any("补保护止损 0.49" in note for note in notes)


def test_dry_run_does_not_execute_or_latch() -> None:
    adapter = FakeAdapter(-0.5)
    state: dict = {}
    result, notes = _process(adapter, mark=505.0, execute=False, state=state)
    assert adapter.market_orders == [] and adapter.cancelled == []
    assert state == {}
    assert result["triggered"] and result["triggered"][0]["executed"] is False
    assert notes == []
