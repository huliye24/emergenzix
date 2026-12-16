"""Tests for the trend-following entry executor (disabled by default)."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

from emergenzix_api import ai_entry

NOW = datetime(2026, 12, 16, 5, 0, tzinfo=UTC)
CONFIG = {**ai_entry.DEFAULT_CONFIG, "enabled": True}


def _analysis(flow=0.25, flow72=0.2, momentum=0.2, regime="up"):
    return {
        "trace": {"flow_score": flow, "flow_score_72h": flow72,
                  "momentum_score": momentum, "regime": regime},
        "levels": {"price": 100.0},
    }


def _brain(stance="hold", actions=("open",), stop=96.0):
    return {"stance": stance, "stop_suggestion": stop,
            "actions": [{"action": name, "reason": "r"} for name in actions]}


def _plan(**overrides):
    params = dict(
        symbol="ETHUSDT", mark=100.0, analysis=_analysis(), brain_entry=_brain(),
        wallet=100.0, available=100.0, gross_notional=0.0, state={}, now=NOW,
        config=CONFIG,
    )
    params.update(overrides)
    return ai_entry.plan_entry(**params)


def test_up_trend_entry_sizes_by_risk_and_places_stop() -> None:
    plan = _plan()
    assert plan["action"] == "entry" and plan["side"] == 1
    assert plan["stop"] == 96.0 and plan["stop_text"] == "96.00"
    assert plan["qty"] == 0.25  # risk 1 USDT / 4 USDT stop distance
    assert plan["notional"] == 25.0 and plan["trend_score"] == 4


def test_down_trend_opens_short() -> None:
    plan = _plan(
        analysis=_analysis(flow=-0.25, flow72=-0.2, momentum=-0.2, regime="down"),
        brain_entry=_brain(stop=104.0),
    )
    assert plan["action"] == "entry" and plan["side"] == -1
    assert plan["qty"] == 0.25 and plan["stop"] == 104.0


def test_mixed_or_weak_trend_is_blocked() -> None:
    tie = _plan(analysis=_analysis(flow=0.25, flow72=-0.2, momentum=0.2, regime="down"))
    assert tie["action"] == "blocked" and "ambiguous" in tie["reason"]
    weak = _plan(analysis=_analysis(flow=0.2, flow72=0.05, momentum=0.2, regime="range"))
    assert weak["action"] == "blocked" and "main trend" in weak["reason"]


def test_counter_trend_long_is_blocked_in_a_downtrend() -> None:
    # short-term flows/momentum up but main trend down -> small bounce, stay flat
    plan = _plan(analysis=_analysis(flow=0.25, flow72=0.2, momentum=0.2, regime="down"))
    assert plan["action"] == "blocked" and "counter-trend blocked" in plan["reason"]


def test_short_blocked_while_bounce_momentum_is_still_positive() -> None:
    plan = _plan(analysis=_analysis(flow=-0.25, flow72=-0.2, momentum=0.2, regime="down"))
    assert plan["action"] == "blocked" and "momentum not aligned" in plan["reason"]


def test_manager_stay_flat_blocks_new_entries() -> None:
    plan = _plan(stay_flat=True)
    assert plan["action"] == "blocked" and "stay_flat" in plan["reason"]


def test_brain_stance_stop_side_and_missing_stop_are_blocked() -> None:
    exiting = _plan(brain_entry=_brain(stance="exit"))
    assert exiting["action"] == "blocked" and "stance" in exiting["reason"]
    no_stop = _plan(brain_entry=_brain(stop=None))
    assert no_stop["action"] == "blocked" and "stop suggestion" in no_stop["reason"]
    wrong_side = _plan(brain_entry=_brain(stop=101.0))
    assert wrong_side["action"] == "blocked" and "stop on wrong side" in wrong_side["reason"]


def test_stop_bounds_min_notional_leverage_caps_and_cooldowns() -> None:
    wide = _plan(brain_entry=_brain(stop=85.0))
    assert wide["action"] == "blocked" and "stop distance" in wide["reason"]
    tiny = _plan(wallet=10.0)
    assert tiny["action"] == "blocked" and "below min" in tiny["reason"]
    leveraged = _plan(gross_notional=280.0)
    assert leveraged["action"] == "blocked" and "gross leverage cap" in leveraged["reason"]
    cooling = _plan(state={"last_entry_at": (NOW.isoformat())})
    assert cooling["action"] == "blocked" and "cooldown" in cooling["reason"]
    capped = _plan(state={"entries_date": NOW.strftime("%Y-%m-%d"), "entries_count_today": 2})
    assert capped["action"] == "blocked" and "daily entry cap" in capped["reason"]


class FakeEntryAdapter:
    def __init__(self, stop_ok=True):
        self.amt = 0.0
        self.stop_ok = stop_ok
        self.market_orders: list[dict] = []
        self.stop_orders: list[dict] = []
        self.orders: list[dict] = []

    def position(self, symbol):
        return 200, [{"symbol": symbol, "positionAmt": str(self.amt)}]

    def place_market_order(self, *, symbol, side, quantity, reduce_only=True,
                           position_side="BOTH"):
        self.market_orders.append({"side": side, "quantity": quantity,
                                   "reduce_only": reduce_only})
        qty = float(quantity)
        if side == "BUY":
            self.amt = self.amt + qty
        else:
            self.amt = self.amt - qty
        return 200, {"status": "FILLED", "executedQty": quantity}

    def place_stop_market(self, *, symbol, side, quantity, trigger_price, reduce_only=True,
                          working_type="MARK_PRICE", client_algo_id=None,
                          position_side="BOTH"):
        if not self.stop_ok:
            return 400, {"code": -2021, "msg": "rejected"}
        self.stop_orders.append({"side": side, "quantity": quantity,
                                 "trigger": trigger_price, "reduce_only": reduce_only})
        self.orders.append({"algoId": 777, "orderType": "STOP_MARKET", "side": side,
                            "quantity": quantity, "triggerPrice": trigger_price,
                            "reduceOnly": True})
        return 200, {"algoId": 777}

    def open_algo_orders(self, symbol):
        return 200, json.loads(json.dumps(self.orders))


def test_execute_entry_opens_and_places_verified_stop(tmp_path: Path, monkeypatch) -> None:
    monkeypatch.setattr(ai_entry.time, "sleep", lambda _s: None)
    adapter = FakeEntryAdapter()
    state: dict = {}
    audit = tmp_path / "audit.jsonl"
    plan = _plan()
    result = ai_entry.execute_entry(
        symbol="ETHUSDT", plan=plan, adapter=adapter, now=NOW,
        audit_path=audit, state=state,
    )
    assert result["executed"] is True
    assert adapter.market_orders == [{"side": "BUY", "quantity": "0.250", "reduce_only": False}]
    assert adapter.stop_orders == [{"side": "SELL", "quantity": "0.250",
                                    "trigger": "96.00", "reduce_only": True}]
    assert state["entries_count_today"] == 1 and state["last_entry_symbol"] == "ETHUSDT"
    assert audit.read_text(encoding="utf-8").strip()


def test_stop_failure_flattens_position_fail_closed(tmp_path: Path, monkeypatch) -> None:
    monkeypatch.setattr(ai_entry.time, "sleep", lambda _s: None)
    adapter = FakeEntryAdapter(stop_ok=False)
    state: dict = {}
    audit = tmp_path / "audit.jsonl"
    result = ai_entry.execute_entry(
        symbol="ETHUSDT", plan=_plan(), adapter=adapter, now=NOW,
        audit_path=audit, state=state,
    )
    assert result["executed"] is False and result["result"] == "stop_failed_closed"
    assert adapter.amt == 0.0
    assert adapter.market_orders[-1] == {"side": "SELL", "quantity": "0.250",
                                         "reduce_only": True}
    assert state == {}
    record = json.loads(audit.read_text(encoding="utf-8").strip())
    assert record["result"] == "stop_failed_closed" and record["final_amt"] == 0.0


def test_disabled_config_is_a_noop(tmp_path: Path) -> None:
    config_path = tmp_path / "entry-config.json"
    config_path.write_text(json.dumps({"enabled": False}), encoding="utf-8")
    summary = ai_entry.run_entry(root=tmp_path, config_path=config_path, execute=True,
                                 notify=False, now=NOW)
    assert summary["enabled"] is False and summary["reason"] == "entry_disabled"
    assert summary["symbols"] == {}


def _bars(n=20, start_ms=1_700_000_000_000):
    return [
        {"open_ms": start_ms + i * 900_000, "close_ms": start_ms + i * 900_000 + 899_999,
         "o": 100.0, "h": 101.0, "l": 99.0, "c": 100.0}
        for i in range(n)
    ]


def _signal_analysis():
    return {
        "trace": {"flow_score": -0.25, "flow_score_72h": -0.2,
                  "momentum_score": -0.2, "regime": "down"},
        "levels": {"price": 102.5,
                   "web": {"latest_resistance": 108.0, "latest_support": 90.0}},
    }


def _two_b_top_bars():
    bars = _bars(20)
    bars[7]["h"] = 104.0
    bars[-2] = {"open_ms": bars[-2]["open_ms"], "close_ms": bars[-2]["close_ms"],
                "o": 104.0, "h": 106.0, "l": 102.5, "c": 105.0}
    bars[-1] = {"open_ms": bars[-1]["open_ms"], "close_ms": bars[-1]["close_ms"],
                "o": 105.0, "h": 106.5, "l": 102.0, "c": 102.5}
    return bars


def test_closed_bars_drops_the_forming_candle() -> None:
    raw = [[i, 1, 2, 0.5, 1.5, 10, i * 900 + 899] for i in range(5)]
    bars = ai_entry.closed_bars(raw)
    assert len(bars) == 4 and bars[-1]["open_ms"] == 3


def test_2b_top_with_bearish_engulfing_and_trace_web_validation() -> None:
    bars = _two_b_top_bars()
    analysis = _signal_analysis()
    assert ai_entry.web_filter(analysis, -1, 102.5)
    assert ai_entry.side_trend_ok(analysis, -1)
    structure = ai_entry.detect_structure(bars, -1, analysis)
    assert structure is not None and structure["kind"] == "2B_top"
    assert structure["invalidation"] == 106.5
    naked = ai_entry.naked_k_signal(bars, -1)
    assert naked is not None and naked["kind"] == "bearish_engulfing"
    signal = ai_entry.detect_entry_signal(bars, -1, analysis)
    assert signal is not None and signal["signal_bar_close_ms"] == bars[-1]["close_ms"]
    assert signal["invalidation"] == 106.5


def test_naked_k_missing_means_no_signal() -> None:
    bars = _two_b_top_bars()
    bars[-1] = {"open_ms": bars[-1]["open_ms"], "close_ms": bars[-1]["close_ms"],
                "o": 104.3, "h": 104.6, "l": 103.2, "c": 103.5}
    analysis = _signal_analysis()
    assert ai_entry.detect_structure(bars, -1, analysis) is not None
    assert ai_entry.naked_k_signal(bars, -1) is None
    assert ai_entry.detect_entry_signal(bars, -1, analysis) is None


def test_three_closed_bars_confirm_or_invalidate() -> None:
    bars = _two_b_top_bars()
    analysis = _signal_analysis()
    signal_close = bars[-1]["close_ms"]
    invalidation = 106.5
    after = _bars(3, start_ms=signal_close + 1)
    for bar in after:
        bar["c"] = 101.0
    confirmed_bars = bars + after
    assert ai_entry.bars_since(confirmed_bars, signal_close) == 3
    ok, reason = ai_entry.validate_confirmation(
        confirmed_bars, side=-1, signal_bar_close_ms=signal_close,
        invalidation=invalidation, analysis=analysis,
    )
    assert ok is True and reason == "confirmed"
    broken = [dict(bar) for bar in after]
    broken[1]["c"] = 107.0
    ok2, reason2 = ai_entry.validate_confirmation(
        bars + broken, side=-1, signal_bar_close_ms=signal_close,
        invalidation=invalidation, analysis=analysis,
    )
    assert ok2 is False and "invalidated" in reason2
    ok3, reason3 = ai_entry.validate_confirmation(
        bars + after[:2], side=-1, signal_bar_close_ms=signal_close,
        invalidation=invalidation, analysis=analysis,
    )
    assert ok3 is False and "enough closed bars" in reason3


def test_structural_stop_rounds_to_tick() -> None:
    assert ai_entry.structural_stop("ETHUSDT", -1, 100.0) == 100.1
    assert ai_entry.structural_stop("ETHUSDT", 1, 100.0) == 99.9


def test_tight_stop_is_widened_to_min_distance() -> None:
    plan = _plan(brain_entry=_brain(stop=99.0))  # 1% stop, wider floor is 3.5%
    assert plan["action"] == "entry"
    assert plan["stop"] == 96.5 and plan["stop_widened"] is True
    assert plan["stop_pct"] == 0.035


def test_structural_stop_respects_wide_stop_floor() -> None:
    assert ai_entry.structural_stop(
        "ETHUSDT", -1, 100.0, mark=100.0, min_stop_pct=0.035
    ) == 103.5
    assert ai_entry.structural_stop(
        "ETHUSDT", 1, 100.0, mark=100.0, min_stop_pct=0.035
    ) == 96.5
    # structural invalidation already wider than the floor is kept
    assert ai_entry.structural_stop(
        "ETHUSDT", -1, 104.0, mark=100.0, min_stop_pct=0.035
    ) == 104.1
