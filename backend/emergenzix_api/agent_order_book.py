"""Deterministic price-time-priority order book for research simulations.

This module is deliberately exchange-disconnected.  It models local orders and
fills only and cannot submit, route, or authorize an external order.
"""

from __future__ import annotations

from dataclasses import dataclass
from decimal import Decimal
from typing import Literal


Side = Literal["BUY", "SELL"]


@dataclass
class LimitOrder:
    order_id: str
    participant: str
    side: Side
    price_ticks: int
    quantity: Decimal
    remaining: Decimal
    sequence: int


@dataclass(frozen=True)
class Fill:
    maker_order_id: str
    maker_participant: str
    taker_side: Side
    price_ticks: int
    quantity: Decimal


class PriceTimeOrderBook:
    """Small auditable limit book with price-time priority and partial fills."""

    order_permission = False

    def __init__(self) -> None:
        self._orders: dict[str, LimitOrder] = {}
        self._sequence = 0
        self.total_submitted = Decimal("0")
        self.total_filled = Decimal("0")
        self.total_cancelled = Decimal("0")

    def submit_limit(
        self, *, order_id: str, participant: str, side: Side,
        price_ticks: int, quantity: Decimal,
    ) -> None:
        if order_id in self._orders:
            raise ValueError("duplicate order_id")
        if side not in ("BUY", "SELL"):
            raise ValueError("side must be BUY or SELL")
        if price_ticks <= 0 or quantity <= 0:
            raise ValueError("price and quantity must be positive")
        best_opposite = self.best_ask() if side == "BUY" else self.best_bid()
        if best_opposite is not None:
            crossed = price_ticks >= best_opposite if side == "BUY" else price_ticks <= best_opposite
            if crossed:
                raise ValueError("crossing limit orders are not accepted by this passive-book primitive")
        self._sequence += 1
        self._orders[order_id] = LimitOrder(
            order_id=order_id, participant=participant, side=side,
            price_ticks=price_ticks, quantity=quantity, remaining=quantity,
            sequence=self._sequence,
        )
        self.total_submitted += quantity

    def cancel(self, order_id: str) -> Decimal:
        order = self._orders.pop(order_id, None)
        if order is None:
            raise ValueError("unknown order_id")
        self.total_cancelled += order.remaining
        return order.remaining

    def execute_market(self, *, side: Side, quantity: Decimal) -> tuple[Fill, ...]:
        if side not in ("BUY", "SELL") or quantity <= 0:
            raise ValueError("valid side and positive quantity are required")
        opposite = "SELL" if side == "BUY" else "BUY"
        candidates = [order for order in self._orders.values() if order.side == opposite]
        candidates.sort(
            key=lambda order: (
                order.price_ticks if side == "BUY" else -order.price_ticks,
                order.sequence,
            )
        )
        remaining = quantity
        fills: list[Fill] = []
        for order in candidates:
            if remaining <= 0:
                break
            filled = min(remaining, order.remaining)
            order.remaining -= filled
            remaining -= filled
            self.total_filled += filled
            fills.append(Fill(
                maker_order_id=order.order_id,
                maker_participant=order.participant,
                taker_side=side,
                price_ticks=order.price_ticks,
                quantity=filled,
            ))
            if order.remaining == 0:
                del self._orders[order.order_id]
        return tuple(fills)

    def best_bid(self) -> int | None:
        prices = [order.price_ticks for order in self._orders.values() if order.side == "BUY"]
        return max(prices) if prices else None

    def best_ask(self) -> int | None:
        prices = [order.price_ticks for order in self._orders.values() if order.side == "SELL"]
        return min(prices) if prices else None

    def remaining_quantity(self) -> Decimal:
        return sum((order.remaining for order in self._orders.values()), Decimal("0"))

    def conservation_residual(self) -> Decimal:
        return self.total_submitted - self.total_filled - self.total_cancelled - self.remaining_quantity()

    def levels(self, side: Side) -> tuple[tuple[int, Decimal], ...]:
        aggregated: dict[int, Decimal] = {}
        for order in self._orders.values():
            if order.side == side:
                aggregated[order.price_ticks] = aggregated.get(order.price_ticks, Decimal("0")) + order.remaining
        reverse = side == "BUY"
        return tuple(sorted(aggregated.items(), key=lambda item: item[0], reverse=reverse))
