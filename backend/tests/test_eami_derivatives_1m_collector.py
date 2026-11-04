from emergenzix_api.eami_derivatives_15m_collector import WindowBook
from emergenzix_api.eami_derivatives_1m_collector import WINDOW_MS


def test_minute_book_routes_trade_and_closes_at_one_minute():
    start = 1_799_000_040_000
    book = WindowBook(("BTCUSDT",), start, window_ms=WINDOW_MS)
    book.accept(
        "btcusdt@trade",
        {
            "s": "BTCUSDT", "T": start + 10_000,
            "p": "100", "q": "2", "m": False,
        },
    )
    window = book.pop("BTCUSDT", start)
    assert window.end_ms == start + 60_000
    assert window.trade_events == 1
    assert window.active_buy_quote == 200
    assert window.active_sell_quote == 0


def test_minute_book_marks_all_symbols_incomplete_after_disconnect():
    start = 1_799_000_040_000
    book = WindowBook(("BTCUSDT", "ETHUSDT"), start, window_ms=WINDOW_MS)
    book.mark_current_incomplete(start + 20_000)
    for symbol in book.symbols:
        window = book.get(symbol, start)
        assert window.complete_capture is False
        assert window.connection_failures == 1
