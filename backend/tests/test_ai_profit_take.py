"""Tests for deterministic partial take-profit on pullbacks."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

from emergenzix_api import ai_profit_take as pt

NOW = datetime(2026, 12, 16, 13, 30, tzinfo=UTC)
CONFIG = {**pt.DEFAULT_CONFIG, "enabled": True}


def _eval(**overrides):
    params = dict(
        side=1, entry=100.0, mark=102.0, qty=0.1, state={}, now=NOW,
        config={**CONFIG, "_step": 0.001},
    )
    params.update(overrides)
    return pt.evaluate_position(**params)


def test_long_pullback_with_profit_triggers_partial_take() -> None:
    state: dict = {}
    first = _eval(mark=104.0, state=state)
    assert first["action"] == "hold" and state["favorable"] == 104.0
    plan = _eval(mark=102.0, state=state)
    assert plan["action"] == "trigger"
    assert plan["reduce_qty"] == 0.025 and plan["fraction"] == 0.25
    assert plan["profit_pct"] == 2.0 and plan["pullback_pct"] == 2.0


def test_no_pullback_holds() -> None:
    state: dict = {}
    _eval(mark=102.0, state=state)
    plan = _eval(mark=102.0, state=state)
    assert plan["action"] == "hold" and "pullback" in plan["reason"]


def test_profit_below_threshold_holds() -> None:
    state: dict = {}
    _eval(mark=101.0, state=state)
    plan = _eval(mark=100.5, state=state)
    assert plan["action"] == "hold" and "profit" in plan["reason"]


def test_repeat_requires_new_favorable_extreme() -> None:
    state: dict = {"entry": 100.0, "side": 1, "favorable": 104.0,
                   "last_tp_favorable": 104.0}
    same = _eval(mark=103.5, state=state)
    assert same["action"] == "hold" and "no new favorable" in same["reason"]
    small_progress = _eval(mark=104.2, state=state)  # new high but < +0.5%
    assert small_progress["action"] == "hold"
    pull_small = _eval(mark=103.5, state=state)
    assert pull_small["action"] == "hold" and "no new favorable" in pull_small["reason"]
    _eval(mark=104.6, state=state)  # >= +0.5% new high
    pull = _eval(mark=103.8, state=state)
    assert pull["action"] == "trigger"


def test_short_pullback_mirror() -> None:
    state: dict = {}
    _eval(side=-1, mark=96.0, state=state)
    plan = _eval(side=-1, mark=97.0, state=state)
    assert plan["action"] == "trigger" and plan["profit_pct"] == 3.0
    assert plan["pullback_pct"] == 1.0 and plan["reduce_qty"] == 0.025


def test_tiny_btc_position_takes_one_step() -> None:
    state: dict = {"entry": 100.0, "side": 1, "favorable": 104.0}
    plan = _eval(mark=102.0, qty=0.003, state=state,
                 config={**CONFIG, "_step": 0.001})
    assert plan["action"] == "trigger" and plan["reduce_qty"] == 0.001


class FakeAdapter:
    def __init__(self, amt=0.1, mark=102.0):
        self.amt = amt
        self.mark = mark
        self.orders: list[dict] = []

    def mark_price(self, symbol):
        return 200, {"price": str(self.mark), "symbol": symbol}

    def position(self, symbol):
        return 200, [{"symbol": symbol, "positionAmt": str(self.amt)}]

    def place_market_order(self, *, symbol, side, quantity, reduce_only=True,
                           position_side="BOTH"):
        qty = float(quantity)
        self.orders.append({"side": side, "quantity": quantity, "reduce_only": reduce_only})
        self.amt = self.amt - qty if side == "SELL" else self.amt + qty
        return 200, {"status": "FILLED", "executedQty": quantity}


def test_run_profit_take_executes_and_audits(tmp_path: Path, monkeypatch) -> None:
    monkeypatch.setattr(pt.time, "sleep", lambda _s: None)
    import emergenzix_api.binance_algo_orders as adapter_module

    fake = FakeAdapter()
    monkeypatch.setattr(adapter_module, "BinanceAlgoClient", lambda: fake)
    base = tmp_path / "data" / "ai-monitor"
    (base / "latest").mkdir(parents=True)
    (base / "latest" / "ai-monitor-report.json").write_text(json.dumps({
        "positions": {"ETHUSDT": {"side": "long", "entry": 100.0, "mark": 102.0, "qty": 0.1}},
    }), encoding="utf-8")
    (base / "latest" / "profit-take-state.json").write_text(json.dumps({
        "ETHUSDT": {"entry": 100.0, "side": 1, "favorable": 104.0},
    }), encoding="utf-8")
    config_path = tmp_path / "profit-take-config.json"
    config_path.write_text(json.dumps(CONFIG), encoding="utf-8")
    summary = pt.run_profit_take(root=tmp_path, config_path=config_path, notify=False, now=NOW)
    record = summary["symbols"]["ETHUSDT"]
    assert record["executed"] is True and record["result"] == "executed"
    assert fake.orders == [{"side": "SELL", "quantity": "0.025", "reduce_only": True}]
    assert abs(fake.amt - 0.075) < 1e-9
    state = json.loads((base / "latest" / "profit-take-state.json").read_text(encoding="utf-8"))
    assert state["ETHUSDT"]["last_tp_favorable"] == 104.0
    assert (base / "latest" / "profit-take-audit-2026-12.jsonl").read_text(encoding="utf-8").strip()


def test_disabled_config_is_noop(tmp_path: Path) -> None:
    config_path = tmp_path / "config.json"
    config_path.write_text(json.dumps({"enabled": False}), encoding="utf-8")
    summary = pt.run_profit_take(root=tmp_path, config_path=config_path, notify=False, now=NOW)
    assert summary["enabled"] is False and summary["reason"] == "disabled"


def test_detect_whale_exit_needs_two_evidences() -> None:
    base = {"open_interest": 100.0, "top_position_long_short_ratio": 2.0,
            "top_account_long_short_ratio": 2.0, "open_ms": 1}
    rows = [base, {**base, "open_interest": 99.0,
                   "top_position_long_short_ratio": 2.05,
                   "top_account_long_short_ratio": 2.1, "open_ms": 2}]
    result = pt.detect_whale_exit(side=-1, rows=rows, config=CONFIG)
    assert result["detected"] is True and len(result["evidences"]) == 3
    assert result["bar_ms"] == 2
    only_one = [base, {**base, "top_position_long_short_ratio": 2.05, "open_ms": 2}]
    assert pt.detect_whale_exit(side=-1, rows=only_one, config=CONFIG)["detected"] is False


def test_whale_exit_triggers_partial_without_pullback() -> None:
    state = {"entry": 100.0, "side": 1, "favorable": 100.5,
             "last_tp_favorable": 100.5}
    whale = {"detected": True, "bar_ms": 123, "evidences": ["a", "b"]}
    plan = _eval(mark=100.5, state=state, whale=whale)  # 0.5% profit, no pullback
    assert plan["action"] == "trigger" and plan["trigger_kind"] == "whale_exit"
    assert plan["profit_pct"] == 0.5 and plan["reduce_qty"] == 0.025
    state["last_whale_tp_bar_ms"] = 123
    again = _eval(mark=100.5, state=state, whale=whale)
    assert again["action"] == "hold"
