from __future__ import annotations

from decimal import Decimal

import pytest

from emergenzix_api.agent_order_book import PriceTimeOrderBook


def test_market_order_obeys_price_then_time_priority():
    book = PriceTimeOrderBook()
    book.submit_limit(order_id="later-cheap", participant="noise", side="SELL", price_ticks=101, quantity=Decimal("2"))
    book.submit_limit(order_id="expensive", participant="maker", side="SELL", price_ticks=102, quantity=Decimal("2"))
    book.submit_limit(order_id="later-same", participant="fundamental", side="SELL", price_ticks=101, quantity=Decimal("2"))

    fills = book.execute_market(side="BUY", quantity=Decimal("5"))

    assert [fill.maker_order_id for fill in fills] == ["later-cheap", "later-same", "expensive"]
    assert [fill.quantity for fill in fills] == [Decimal("2"), Decimal("2"), Decimal("1")]


def test_partial_fill_and_cancellation_preserve_order_conservation():
    book = PriceTimeOrderBook()
    book.submit_limit(order_id="bid", participant="maker", side="BUY", price_ticks=99, quantity=Decimal("3.5"))
    book.submit_limit(order_id="ask", participant="maker", side="SELL", price_ticks=101, quantity=Decimal("5"))
    fills = book.execute_market(side="BUY", quantity=Decimal("1.25"))
    cancelled = book.cancel("ask")

    assert sum((fill.quantity for fill in fills), Decimal("0")) == Decimal("1.25")
    assert cancelled == Decimal("3.75")
    assert book.remaining_quantity() == Decimal("3.5")
    assert book.conservation_residual() == 0


def test_book_fails_closed_for_crossing_duplicate_and_invalid_orders():
    book = PriceTimeOrderBook()
    book.submit_limit(order_id="ask", participant="maker", side="SELL", price_ticks=101, quantity=Decimal("1"))
    with pytest.raises(ValueError):
        book.submit_limit(order_id="cross", participant="noise", side="BUY", price_ticks=101, quantity=Decimal("1"))
    with pytest.raises(ValueError):
        book.submit_limit(order_id="ask", participant="maker", side="SELL", price_ticks=102, quantity=Decimal("1"))
    with pytest.raises(ValueError):
        book.execute_market(side="BUY", quantity=Decimal("0"))
    assert book.order_permission is False
