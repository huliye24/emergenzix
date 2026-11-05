from datetime import datetime, timedelta, timezone

from emergenzix_api.market_duel_report import build_four_hour_duel_report, render_markdown


def _snapshot():
    start = datetime(2026, 1, 1, tzinfo=timezone.utc)
    klines = []
    for index in range(60):
        opened = start + timedelta(hours=4 * index)
        price = 100 + index * 0.5
        klines.append([
            int(opened.timestamp() * 1000), str(price), str(price + 2),
            str(price - 2), str(price + 1), "100",
            int((opened + timedelta(hours=4) - timedelta(milliseconds=1)).timestamp() * 1000),
        ])
    return {
        "source": "fixture", "symbol": "BTCUSDT", "timeframe": "4h",
        "observed_at": (start + timedelta(hours=4 * 61)).isoformat(),
        "klines": klines,
        "depth": {"bids": [["129.9", "20"], ["129.0", "40"]],
                  "asks": [["130.1", "5"], ["131.0", "10"]]},
        "trades": [
            {"p": "130", "q": "8", "m": False},
            {"p": "129.9", "q": "2", "m": True},
        ],
        "open_interest": {"openInterest": "1100"},
        "open_interest_history": [{"sumOpenInterest": "1000"}, {"sumOpenInterest": "1100"}],
        "premium": {"lastFundingRate": "0.0001"},
        "global_long_short": [{"longShortRatio": "1.1"}],
        "top_account_long_short": [{"longShortRatio": "1.2"}],
        "top_position_long_short": [{"longShortRatio": "1.3"}],
        "taker_buy_sell": [{"buySellRatio": "1.5"}],
    }


def test_builds_four_hour_duel_with_structure_flow_and_safety():
    result = build_four_hour_duel_report(_snapshot())
    assert result["schema_version"] == "emergenzix-market-duel-report/v1"
    assert result["duel"]["bull_score"] + result["duel"]["bear_score"] == 100
    assert result["duel"]["score_is_probability"] is False
    assert result["structure"]["kline_support"] < result["structure"]["kline_resistance"]
    assert result["structure"]["book_support"]["verification"] == "VISIBLE_SNAPSHOT_ONLY"
    assert result["orders_and_flow"]["aggressive_buy_notional"] > result["orders_and_flow"]["aggressive_sell_notional"]
    assert result["live_order_permission"] is False
    assert len(result["source_snapshot_sha256"]) == 64
    assert len(result["report_sha256"]) == 64


def test_markdown_preserves_advisory_boundary():
    text = render_markdown(build_four_hour_duel_report(_snapshot()))
    assert "4小时多空对决" in text
    assert "可见订单簿墙" in text
    assert "不授予 PAPER 或 LIVE 订单权限" in text
