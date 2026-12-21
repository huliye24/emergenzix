"""
Simple forward runner for paper simulations, applying slippage to orders.

This module intentionally keeps the logic minimal and deterministic to
serve as a reference implementation for tests that exercise forward
simulation behaviour.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Iterable, Iterator

__all__ = ["Order", "apply_slippage", "simulate_forward"]


@dataclass(frozen=True)
class Order:
    """Data class representing a trade order.

    The fields mirror those used in the Go `paper.Order` type but are kept
    self‑contained so that Python tests can work without importing the Go
    package.
    """

    id: str
    instrument: str
    side: str  # "buy" or "sell"
    quantity: float
    price: float


def apply_slippage(order: Order, slippage_rate: float = 0.001) -> Order:
    """Return a new :class:`Order` with a price adjusted for slippage.

    Parameters
    ----------
    order:
        The original order.
    slippage_rate:
        Positive slippage factor applied to the price.  For buy orders the
        price is increased, for sell orders it is decreased.
    """
    factor = 1 + slippage_rate if order.side.lower() == "buy" else 1 - slippage_rate
    new_price = order.price * factor
    return Order(
        id=order.id,
        instrument=order.instrument,
        side=order.side,
        quantity=order.quantity,
        price=round(new_price, 8),  # keep precision reasonable
    )


def simulate_forward(
    orders: Iterable[Order], slippage_rate: float = 0.001
) -> Iterator[Order]:
    """Yield orders with slippage applied.

    The function is intentionally lazy; it yields orders one by one so it
    can be pipelined with other generators or tests.  The default
    ``slippage_rate`` matches typical market practice (~0.1 % in many
    regimes) and can be overridden by callers.
    """
    for o in orders:
        yield apply_slippage(o, slippage_rate)
