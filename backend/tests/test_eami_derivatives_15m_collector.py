from decimal import Decimal

from emergenzix_api.eami_derivatives_15m_collector import (
    FlowWindow,
    WindowBook,
    subscription_request,
    summarize_depth,
    window_start_ms,
)


def test_stream_only_receives_trade_flow_and_liquidations():
    assert subscription_request(["BTCUSDT"]) == {
        "method": "SUBSCRIBE",
        "params": ["btcusdt@trade", "btcusdt@forceOrder"],
        "id": 1,
    }


def test_trade_flow_is_aggregated_by_aggressor_side():
    window = FlowWindow("BTCUSDT", 0, 0, True)
    window.accept("btcusdt@trade", {"p": "100", "q": "2", "m": False})
    window.accept("btcusdt@trade", {"p": "110", "q": "1", "m": True})
    payload = window.payload()
    assert payload["active_buy_quote"] == "200"
    assert payload["active_sell_quote"] == "110"
    assert payload["net_active_quote"] == "90"
    assert payload["open_price"] == "100"
    assert payload["close_price"] == "110"


def test_restart_mid_window_is_explicitly_incomplete():
    start = window_start_ms(1_000_000)
    book = WindowBook(("BTCUSDT",), start + 30_000)
    assert book.get("BTCUSDT", start).complete_capture is False
    book.mark_current_incomplete(start + 60_000)
    assert book.get("BTCUSDT", start).connection_failures == 1


def test_depth_snapshot_becomes_bands_and_candidates():
    summary = summarize_depth(
        {
            "lastUpdateId": 7,
            "bids": [["99", "2"], ["98", "10"]],
            "asks": [["101", "1"], ["102", "20"]],
        }
    )
    assert summary["mid_price"] == "100"
    assert summary["bands"]["1.00%"]["bid_quote"] == "198"
    assert summary["bands"]["1.00%"]["ask_quote"] == "101"
    assert summary["support_candidates"][0]["quote"] == "980"
    assert summary["resistance_candidates"][0]["quote"] == "2040"
    assert Decimal(summary["bands"]["1.00%"]["imbalance"]) > 0
