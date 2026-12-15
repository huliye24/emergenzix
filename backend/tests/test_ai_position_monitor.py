"""Tests for the AI position monitor (read-only stances and actions)."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

from emergenzix_api import ai_position_monitor as mon

NOW = datetime(2026, 12, 15, 23, 45, tzinfo=UTC)


def _analysis(*, flow=-0.3, flow72=-0.3, momentum=-0.3, intel_score=-0.2,
              resistance=45151.6, support=44743.2, resistance_age=2.0, support_age=2.0,
              v4h=3.0):
    return {
        "trace": {"flow_score": flow, "flow_score_72h": flow72, "momentum_score": momentum},
        "levels": {
            "price": 44276.0, "nearest_resistance": resistance,
            "nearest_support": support, "v4h_pct": v4h,
            "web": {
                "latest_support": support, "latest_resistance": resistance,
                "latest_support_age_h": support_age, "latest_resistance_age_h": resistance_age,
            },
        },
        "intel": {"score": intel_score, "direction": -1 if intel_score < 0 else 1},
        "agreement": {"status": "verified", "note": ""},
    }


def _stops(qty=0.002, trigger=47960.8):
    return [{"algoId": 1, "side": "BUY", "qty": qty, "trigger": trigger, "reduceOnly": True}]


def _adds():
    return [
        {"algoId": 2, "side": "SELL", "qty": 0.002, "trigger": 43656.0, "reduceOnly": False},
        {"algoId": 3, "side": "SELL", "qty": 0.002, "trigger": 40797.0, "reduceOnly": False},
    ]


def test_position_orders_splits_stops_and_adds_by_side() -> None:
    account = {"algo_orders": [
        {"symbol": "BTCUSDT", "type": "STOP_MARKET", "side": "BUY", "qty": "0.002",
         "trigger": "47960.8", "algoId": 1, "reduceOnly": True},
        {"symbol": "BTCUSDT", "type": "STOP_MARKET", "side": "SELL", "qty": "0.002",
         "trigger": "43656.0", "algoId": 2, "reduceOnly": False},
        {"symbol": "MUUSDT", "type": "STOP_MARKET", "side": "SELL", "qty": "0.1",
         "trigger": "646", "algoId": 3, "reduceOnly": True},
    ]}
    stops, adds = mon.position_orders(account, "BTCUSDT", -1)
    assert [s["algoId"] for s in stops] == [1]
    assert [a["algoId"] for a in adds] == [2]
    long_stops, long_adds = mon.position_orders(account, "BTCUSDT", 1)
    assert [s["algoId"] for s in long_stops] == [2]
    assert [a["algoId"] for a in long_adds] == [1]


def test_position_ledger_locked_profit_open_risk_and_coverage() -> None:
    loss_stop = mon.position_ledger(side=-1, qty=0.002, entry=44925.2,
                                    stops=_stops(qty=0.002, trigger=47960.8))
    assert loss_stop["locked_profit"] == 0
    assert loss_stop["open_risk"] == round(0.002 * (47960.8 - 44925.2), 6)
    assert loss_stop["coverage"] == 1.0

    profit_stop = mon.position_ledger(side=-1, qty=0.002, entry=44925.2,
                                      stops=_stops(qty=0.002, trigger=43000.0))
    assert profit_stop["locked_profit"] == round(0.002 * (44925.2 - 43000.0), 6)
    assert profit_stop["open_risk"] == 0

    partial = mon.position_ledger(side=-1, qty=0.002, entry=44925.2,
                                  stops=_stops(qty=0.001, trigger=47960.8))
    assert partial["coverage"] == 0.5
    assert partial["open_risk"] == round(0.001 * (47960.8 - 44925.2), 6)


def test_evaluate_short_hold_with_proposed_stop_and_kept_adds() -> None:
    result = mon.evaluate_position(
        side=-1, qty=0.002, entry=44925.2, mark=44276.0, stops=_stops(), adds=_adds(),
        analysis=_analysis(),
    )
    assert result["stance"] == "hold"
    assert result["support_score"] > 0.15
    assert result["proposed_stop"] is not None
    assert result["proposed_stop"] > 44276.0 and result["proposed_stop"] < 47960.8
    actions = [a["action"] for a in result["actions"]]
    assert "move_stop" in actions
    assert actions.count("keep_add") == 2


def test_evaluate_short_add_allowed_only_with_locked_profit_and_fresh_node() -> None:
    result = mon.evaluate_position(
        side=-1, qty=0.002, entry=44925.2, mark=44276.0,
        stops=_stops(qty=0.002, trigger=43000.0), adds=_adds(),
        analysis=_analysis(flow=-0.3, flow72=-0.3, momentum=-0.3),
    )
    assert result["stance"] == "add_allowed"
    assert result["ledger"]["net_lock"] > 0


def test_evaluate_short_invalidated_by_price_and_flow() -> None:
    reclaimed = mon.evaluate_position(
        side=-1, qty=0.002, entry=44925.2, mark=46000.0, stops=_stops(), adds=_adds(),
        analysis=_analysis(),
    )
    assert reclaimed["stance"] == "reduce_or_exit"
    assert [a["action"] for a in reclaimed["actions"]].count("cancel_add") == 2

    flow_flip = mon.evaluate_position(
        side=-1, qty=0.002, entry=44925.2, mark=44276.0, stops=_stops(), adds=_adds(),
        analysis=_analysis(flow=0.25, flow72=0.2, momentum=0.2),
    )
    assert flow_flip["stance"] == "reduce_or_exit"


def test_stop_coverage_actions() -> None:
    under = mon.evaluate_position(
        side=-1, qty=0.002, entry=44925.2, mark=44276.0,
        stops=_stops(qty=0.001, trigger=47960.8), adds=[], analysis=_analysis(),
    )
    assert "add_protective_stop" in [a["action"] for a in under["actions"]]

    over = mon.evaluate_position(
        side=-1, qty=0.002, entry=44925.2, mark=44276.0,
        stops=_stops(qty=0.004, trigger=47960.8), adds=[], analysis=_analysis(),
    )
    assert "trim_stop_qty" in [a["action"] for a in over["actions"]]

    uncovered = mon.evaluate_position(
        side=-1, qty=0.002, entry=44925.2, mark=44276.0, stops=[], adds=[],
        analysis=_analysis(),
    )
    assert uncovered["ledger"]["coverage"] == 0.0
    assert "add_protective_stop" in [a["action"] for a in uncovered["actions"]]


def _events() -> list[dict]:
    return [
        {"event_id": "amd", "tickers": ["AMD"],
         "title": "AMD beats estimates, raises guidance on AI demand, analyst upgrade",
         "summary": "", "topics": ["AI_DEMAND", "GUIDANCE"], "source": "yahoo_rss",
         "category": "LEADING", "relevance": 0.8,
         "published_at": "2026-12-15T18:00:00+00:00"},
    ]


def test_intel_only_position_warns_when_news_is_against_short() -> None:
    account = {
        "wallet": 100.0, "available": 60.0, "unrealized": 1.0,
        "positions": [{"symbol": "AMDUSDT", "amt": "-0.50", "entry": "418.8",
                       "mark": "415.2", "upnl": "1.8", "lev": "8", "liq": "537",
                       "margin": "cross"}],
        "algo_orders": [
            {"symbol": "AMDUSDT", "type": "STOP_MARKET", "side": "BUY", "qty": "0.17",
             "trigger": "448.0", "algoId": 11, "reduceOnly": True},
            {"symbol": "AMDUSDT", "type": "STOP_MARKET", "side": "BUY", "qty": "0.17",
             "trigger": "466.0", "algoId": 12, "reduceOnly": True},
            {"symbol": "AMDUSDT", "type": "STOP_MARKET", "side": "BUY", "qty": "0.17",
             "trigger": "505.0", "algoId": 13, "reduceOnly": True},
        ],
    }
    result = mon.evaluate_position_from_account(
        symbol="AMDUSDT", account=account, analysis=None, events=_events(), now=NOW,
    )
    assert result is not None
    assert result["stance"] == "reduce_or_exit"
    assert any("intel" in reason for reason in result["reasons"])
    assert result["ledger"]["coverage"] > 1.0


def test_build_report_with_trace_and_intel_only_positions(tmp_path: Path) -> None:
    # synthetic trace store (>= 300 bars), 4h klines covering the trace window, events
    step = 900_000
    base = int(datetime(2026, 12, 10, tzinfo=UTC).timestamp() * 1000)
    trace_dir = tmp_path / "trace"
    (trace_dir / "BTCUSDT").mkdir(parents=True)
    with (trace_dir / "BTCUSDT" / "bars-2026-12.jsonl").open("w", encoding="utf-8") as handle:
        for index in range(700):
            open_ms = base + index * step
            handle.write(json.dumps({
                "open_ms": open_ms, "close_ms": open_ms + step - 1,
                "open": 100.0, "high": 101.0, "low": 99.0, "close": 100.0,
                "quote_volume": 10000.0, "perp_taker_buy_quote": 4000.0,
                "perp_taker_sell_quote": 6000.0, "spot_taker_buy_quote": 4500.0,
                "spot_taker_sell_quote": 5500.0, "spot_taker_buy_share": 0.45,
                "open_interest": 1000.0, "funding_rate": 0.0001,
                "top_position_long_short_ratio": 1.5,
            }) + "\n")
    kline_dir = tmp_path / "klines"
    kline_dir.mkdir()
    bars = []
    for index in range(44):
        open_ms = base + index * 16 * step
        bars.append([open_ms, 100.0, 101.0, 99.0, 100.0, 1.0, open_ms + 16 * step - 1])
    (kline_dir / "BTCUSDT-4h.json").write_text(
        json.dumps({"symbol": "BTCUSDT", "interval": "4h", "bars": bars}), encoding="utf-8",
    )
    events_dir = tmp_path / "events"
    events_dir.mkdir()
    (events_dir / "events-2026-12.jsonl").write_text(
        json.dumps(_events()[0]) + "\n", encoding="utf-8",
    )
    account = {
        "wallet": 100.0, "available": 60.0, "unrealized": 1.0,
        "positions": [
            {"symbol": "BTCUSDT", "amt": "-0.002", "entry": "44925.2", "mark": "44276",
             "upnl": "1.3", "lev": "10", "liq": "75000", "margin": "cross"},
            {"symbol": "AMDUSDT", "amt": "-0.50", "entry": "418.8", "mark": "415.2",
             "upnl": "1.8", "lev": "8", "liq": "537", "margin": "cross"},
        ],
        "algo_orders": [
            {"symbol": "BTCUSDT", "type": "STOP_MARKET", "side": "BUY", "qty": "0.002",
             "trigger": "47960.8", "algoId": 1, "reduceOnly": True},
            {"symbol": "AMDUSDT", "type": "STOP_MARKET", "side": "BUY", "qty": "0.17",
             "trigger": "448.0", "algoId": 2, "reduceOnly": True},
        ],
    }
    report = mon.build_report(
        trace_dir=trace_dir, kline_dir=kline_dir, events_dir=events_dir, account=account,
        symbols=("BTCUSDT",), now=NOW,
    )
    assert "BTCUSDT" in report["symbols"]
    assert report["positions"]["BTCUSDT"]["stance"] in ("hold", "reduce_or_exit", "add_allowed")
    assert "AMDUSDT" in report["positions"]
    markdown = mon.render_markdown(report)
    assert "# AI Position Monitor" in markdown and "## BTCUSDT 持仓" in markdown
    json.dumps(report)
