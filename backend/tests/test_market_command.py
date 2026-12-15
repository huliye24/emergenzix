"""Tests for the market command pipeline (intel -> trace -> levels -> plan -> risk)."""

from __future__ import annotations

import json
import math
from datetime import UTC, datetime, timedelta
from pathlib import Path

import pytest

from emergenzix_api import market_command as mc

NOW = datetime(2026, 12, 15, 23, 30, tzinfo=UTC)
STEP = 900_000
BASE = int(datetime(2026, 12, 10, 0, 0, tzinfo=UTC).timestamp() * 1000)


def _events():
    return [
        {"event_id": "hack", "tickers": ["BTC"], "title": "Bitcoin exchange hacked, funds drained",
         "summary": "", "topics": ["LEGAL"], "source": "coindesk_rss", "category": "LEADING",
         "relevance": 0.6, "published_at": (NOW - timedelta(hours=2)).isoformat()},
        {"event_id": "etf", "tickers": ["BTC"],
         "title": "Bitcoin ETF inflow surges as rate cut hopes rise",
         "summary": "", "topics": ["CAPITAL_RETURN"], "source": "google_news_rss",
         "category": "COINCIDENT", "relevance": 0.5,
         "published_at": (NOW - timedelta(hours=3)).isoformat()},
        {"event_id": "mu", "tickers": ["MU"],
         "title": "Micron raises guidance on HBM demand", "summary": "",
         "topics": ["GUIDANCE", "DEMAND"], "source": "yahoo_rss", "category": "LEADING",
         "relevance": 0.55, "published_at": (NOW - timedelta(hours=1)).isoformat()},
        {"event_id": "noise", "tickers": ["BTC"], "title": "Bitcoin ETF inflow record",
         "summary": "", "topics": [], "source": "yahoo_rss", "category": "LEADING",
         "relevance": 0.1, "published_at": (NOW - timedelta(hours=1)).isoformat()},
        {"event_id": "old", "tickers": ["BTC"], "title": "Bitcoin hack drains exchange",
         "summary": "", "topics": [], "source": "coindesk_rss", "category": "LEADING",
         "relevance": 0.9, "published_at": (NOW - timedelta(days=40)).isoformat()},
    ]


def _rows(count: int = 720, *, up: bool = True) -> list[dict]:
    rows = []
    price = 100.0
    oi = 1000.0
    for index in range(count):
        drift = 0.0005 if up else -0.0005
        open_price = price
        price = price * (1 + drift)
        high = max(open_price, price) * 1.002
        low = min(open_price, price) * 0.998
        oi *= 1.0002 if up else 1.0001
        buy = 6000.0 if up else 4000.0
        sell = 4000.0 if up else 6000.0
        open_ms = BASE + index * STEP
        rows.append({
            "open_ms": open_ms, "close_ms": open_ms + STEP - 1,
            "open": open_price, "high": high, "low": low, "close": price,
            "quote_volume": buy + sell, "spot_quote_volume": 10000.0,
            "perp_taker_buy_quote": buy, "perp_taker_sell_quote": sell,
            "spot_taker_buy_quote": 5500.0 if up else 4500.0,
            "spot_taker_sell_quote": 4500.0 if up else 5500.0,
            "spot_taker_buy_share": 0.55 if up else 0.45,
            "perp_taker_buy_share": buy / (buy + sell),
            "open_interest": oi, "open_interest_value": oi * price,
            "funding_rate": 0.0001 if up else -0.0001,
            "top_position_long_short_ratio": 2.0 if up else 1.5,
            "trace_regime": "LEVERAGED_RISE" if up else "SPOT_SELL_IMPULSE",
            "return_pct": drift * 100, "strength_score": 2,
        })
    return rows


def _klines(count: int = 44) -> list[list[float]]:
    bars = []
    for index in range(count):
        open_ms = BASE + index * 16 * STEP
        bars.append([open_ms, 100.0, 101.0, 99.0, 100.0, 1.0, open_ms + 16 * STEP - 1])
    return bars


def test_text_score_direction_and_structural() -> None:
    assert mc._text_score({"title": "Exchange hacked, funds drained", "summary": ""}) < 0
    assert mc._text_score({"title": "Rate cut hopes lift Bitcoin ETF inflow", "summary": ""}) > 0
    assert mc._text_score({"title": "Company updates website", "summary": ""}) == 0

    structural = mc.score_structural([], "BTC", NOW)
    assert structural["score"] > 0
    pending = mc.score_structural(
        [{"ticker": "MU", "date": None, "title": "MU lock-up expiry"}], "MU", NOW,
    )
    assert pending["pending"] == ["MU lock-up expiry"] and pending["score"] == 0
    dated = mc.score_structural(
        [{"ticker": "MU", "date": "2026-12-10", "title": "MU lock-up expiry",
          "direction": -1, "weight": 0.5, "half_life_days": 30}], "MU", NOW,
    )
    assert dated["score"] < 0


def test_score_intel_filters_noise_old_events_and_respects_age() -> None:
    events = _events()
    recent = mc.filter_events(events, NOW, days=14)
    ids = {event["event_id"] for event in recent}
    assert "old" not in ids and {"hack", "etf", "mu"} <= ids
    by_id = {event["event_id"]: event for event in recent}
    positive = mc.score_intel([by_id["etf"]], "BTC", NOW)
    negative = mc.score_intel([by_id["hack"]], "BTC", NOW)
    assert positive["score"] > 0 and negative["score"] < 0
    assert mc.score_intel([by_id["noise"]], "BTC", NOW)["count"] == 0
    stale = dict(by_id["etf"], published_at=(NOW - timedelta(days=20)).isoformat())
    assert mc.score_intel([stale], "BTC", NOW)["raw"] < positive["raw"]


def test_trace_metrics_flow_sign_flips_with_flow() -> None:
    up = mc.trace_metrics(_rows(up=True), NOW)
    down = mc.trace_metrics(_rows(up=False), NOW)
    assert up["flow_score"] > 0.3 and up["momentum_score"] > 0
    assert down["flow_score"] < -0.3 and down["momentum_score"] < 0
    assert up["regime"] == "up" and down["regime"] == "down"
    assert "flow_score_72h" in up and "window_7d" in up
    assert up["window_24h"]["oi_change_pct"] > 0
    assert up["window_24h"]["perp_taker_net"] > 0
    with pytest.raises(ValueError, match="too short"):
        mc.trace_metrics(_rows()[:10], NOW)


def test_level_map_has_support_resistance_and_web_state() -> None:
    rows = _rows()
    rows[-10]["high"] = 110.0
    rows[-20]["low"] = 90.0
    levels = mc.level_map(rows, _klines(), NOW)
    price = levels["price"]
    assert levels["nearest_resistance"] is not None and levels["nearest_resistance"] > price
    assert levels["nearest_support"] is not None and levels["nearest_support"] < price
    assert levels["resistance_gap_pct"] > 0 and levels["support_gap_pct"] > 0
    assert levels["v4h_pct"] > 0
    assert set(levels["web"]["outcomes"]) <= {
        "ACCEPTED_SUPPORT", "ACCEPTED_RESISTANCE", "UP_REJECTED", "DOWN_REJECTED", "FALSE_BREAK",
    }
    assert isinstance(levels["volume_nodes"], list) and levels["volume_nodes"]


def test_agreement_and_plan_states() -> None:
    assert mc.agreement({"direction": 1, "score": 0.4}, 0.5, 0.4)["status"] == "verified"
    assert mc.agreement({"direction": -1, "score": 0.4}, 0.5, 0.4)["status"] == "contradicted"
    assert mc.agreement({"direction": 0, "score": 0.0}, 0.5, 0.4)["status"] == "unverified"
    assert mc.agreement({"direction": 1, "score": 0.05}, 0.5, 0.4)["status"] == "unverified"
    assert mc.agreement({"direction": 1, "score": 0.4}, 0.5, 0.4, -0.3)["status"] == "conflicted"

    levels = {
        "price": 100.0, "nearest_resistance": 105.0, "nearest_support": 96.0,
        "resistance_gap_pct": 5.0, "support_gap_pct": 4.0,
        "web": {"latest_support": 95.0, "latest_resistance": 105.0},
        "v4h_pct": 2.0,
    }
    metrics = {"flow_score": 0.5, "momentum_score": 0.4}
    intel = {"direction": 1, "score": 0.4}
    klines = _klines()
    plan = mc.make_plan(
        "BTCUSDT", levels=levels, metrics=metrics, intel=intel, structural={"score": 0},
        klines=klines, equity=1000.0, account=None,
    )
    assert plan["bias"] == "long" and plan["conviction"] == "high"
    assert plan["stop_price"] < 100.0 and plan["suggested_qty"] > 0
    assert plan["risk_fraction_pct"] == 1.0

    contradicted = mc.make_plan(
        "BTCUSDT", levels=levels, metrics=metrics, intel={"direction": -1, "score": 0.5},
        structural={"score": 0}, klines=klines, equity=1000.0, account=None,
    )
    assert contradicted["bias"] == "flat"
    assert any("contradicted" in reason for reason in contradicted["reasons"])

    account = {"positions": [{"symbol": "MUUSDT", "amt": "1", "mark": "4000"}]}
    capped = mc.make_plan(
        "BTCUSDT", levels=levels, metrics=metrics, intel=intel, structural={"score": 0},
        klines=klines, equity=1000.0, account=account,
    )
    assert capped["suggested_qty"] == 0
    assert any("gross leverage cap" in reason for reason in capped["reasons"])

    counter_trend = mc.make_plan(
        "BTCUSDT", levels=levels,
        metrics={"flow_score": 0.5, "flow_score_72h": 0.4, "momentum_score": 0.4,
                 "regime": "down"},
        intel={"direction": 1, "score": 0.4}, structural={"score": 0},
        klines=klines, equity=1000.0, account=None,
    )
    assert counter_trend["conviction"] == "medium"
    assert counter_trend["counter_trend"] is True
    assert counter_trend["risk_fraction_pct"] == 0.25


def test_account_risk_flags_leverage_margin_and_over_hedged_stop() -> None:
    account = {
        "wallet": 68.0, "available": 10.0, "unrealized": -3.0,
        "positions": [
            {"symbol": "BTCUSDT", "amt": "-0.002", "entry": "44900", "mark": "45000",
             "upnl": "0", "lev": "10", "liq": "74000", "margin": "cross"},
            {"symbol": "MUUSDT", "amt": "0.20", "entry": "780", "mark": "750",
             "upnl": "-4", "lev": "8", "liq": "280", "margin": "cross"},
        ],
        "algo_orders": [
            {"symbol": "BTCUSDT", "type": "STOP_MARKET", "side": "BUY", "qty": "0.002",
             "trigger": "47960"},
            {"symbol": "MUUSDT", "type": "STOP_MARKET", "side": "SELL", "qty": "0.23",
             "trigger": "646"},
        ],
    }
    risk = mc.account_risk(account, 68.0)
    checks = {check["check"]: check["ok"] for check in risk["checks"]}
    assert risk["gross_leverage"] > 3.0
    assert checks["gross_leverage_le_3x"] is False
    assert checks["available_margin_ge_20pct"] is False
    assert checks["every_position_has_stop"] is True
    assert checks["stop_qty_matches_position_10pct"] is False


def test_build_report_writes_serializable_output(tmp_path: Path) -> None:
    trace_dir = tmp_path / "trace"
    (trace_dir / "BTCUSDT").mkdir(parents=True)
    rows = _rows(count=720)
    with (trace_dir / "BTCUSDT" / "bars-2026-12.jsonl").open("w", encoding="utf-8") as handle:
        for row in rows:
            handle.write(json.dumps(row) + "\n")
    events_dir = tmp_path / "events"
    events_dir.mkdir()
    with (events_dir / "events-2026-12.jsonl").open("w", encoding="utf-8") as handle:
        for event in _events():
            handle.write(json.dumps(event) + "\n")
    kline_dir = tmp_path / "klines"
    kline_dir.mkdir()
    (kline_dir / "BTCUSDT-4h.json").write_text(
        json.dumps({"symbol": "BTCUSDT", "bars": _klines()}), encoding="utf-8",
    )
    report = mc.build_report(
        trace_dir=trace_dir, events_dir=events_dir, kline_dir=kline_dir,
        symbols=("BTCUSDT",), calendar=[], equity=1000.0, now=NOW,
    )
    assert "BTCUSDT" in report["symbols"]
    assert report["symbols"]["BTCUSDT"]["intel"]["count"] >= 1
    assert report["symbols"]["BTCUSDT"]["plan"]["bias"] in ("long", "short", "flat")
    markdown = mc.render_markdown(report)
    assert "Iron Horizon Market Command" in markdown
    assert "## BTCUSDT" in markdown
    json.dumps(report)
    assert math.isfinite(report["symbols"]["BTCUSDT"]["trace"]["flow_score"])
