"""Persist compact 15-minute derivatives market evidence.

Public events are aggregated in memory. Only completed 15-minute evidence
windows and operational failures are appended to the immutable ledger. The
collector has no account credentials and no order-management capability.
"""

from __future__ import annotations

import argparse
import asyncio
import json
import time
from dataclasses import asdict, dataclass
from decimal import Decimal
from pathlib import Path
from typing import Any, Iterable

import httpx

from .eami_derivatives_collector import (
    ChainedJsonlWriter,
    REST_BASE,
    WS_BASE,
    normalize_symbols,
)


WINDOW_SECONDS = 15 * 60
WINDOW_MS = WINDOW_SECONDS * 1000
FINALIZATION_GRACE_SECONDS = 2
STREAM_SUFFIXES = ("trade", "forceOrder")
WS_SUBSCRIBE_URL = "wss://fstream.binance.com/ws"


def combined_stream_url(symbols: Iterable[str]) -> str:
    streams = (
        f"{symbol.lower()}@{suffix}"
        for symbol in normalize_symbols(symbols)
        for suffix in STREAM_SUFFIXES
    )
    return f"{WS_BASE}?streams={'/'.join(streams)}"


def subscription_request(symbols: Iterable[str]) -> dict[str, Any]:
    return {
        "method": "SUBSCRIBE",
        "params": [
            f"{symbol.lower()}@{suffix}"
            for symbol in normalize_symbols(symbols)
            for suffix in STREAM_SUFFIXES
        ],
        "id": 1,
    }


def window_start_ms(event_at_ms: int, interval_ms: int = WINDOW_MS) -> int:
    return event_at_ms - event_at_ms % interval_ms


@dataclass
class FlowWindow:
    symbol: str
    start_ms: int
    capture_started_ms: int
    complete_capture: bool
    window_ms: int = WINDOW_MS
    connection_failures: int = 0
    trade_events: int = 0
    active_buy_base: Decimal = Decimal("0")
    active_buy_quote: Decimal = Decimal("0")
    active_sell_base: Decimal = Decimal("0")
    active_sell_quote: Decimal = Decimal("0")
    open_price: Decimal | None = None
    high_price: Decimal | None = None
    low_price: Decimal | None = None
    close_price: Decimal | None = None
    liquidation_events: int = 0
    liquidation_buy_quote: Decimal = Decimal("0")
    liquidation_sell_quote: Decimal = Decimal("0")

    @property
    def end_ms(self) -> int:
        return self.start_ms + self.window_ms

    def accept(self, stream: str, payload: dict[str, Any]) -> None:
        if stream.endswith("@trade"):
            self._accept_trade(payload)
        elif stream.endswith("@forceOrder"):
            self._accept_liquidation(payload["o"])

    def _accept_trade(self, payload: dict[str, Any]) -> None:
        price = Decimal(str(payload["p"]))
        quantity = Decimal(str(payload["q"]))
        quote = price * quantity
        self.trade_events += 1
        if bool(payload["m"]):
            self.active_sell_base += quantity
            self.active_sell_quote += quote
        else:
            self.active_buy_base += quantity
            self.active_buy_quote += quote
        if self.open_price is None:
            self.open_price = price
            self.high_price = price
            self.low_price = price
        self.high_price = max(self.high_price or price, price)
        self.low_price = min(self.low_price or price, price)
        self.close_price = price

    def _accept_liquidation(self, order: dict[str, Any]) -> None:
        price = Decimal(str(order.get("ap") or order.get("p") or "0"))
        if price == 0:
            price = Decimal(str(order.get("p") or "0"))
        quantity = Decimal(str(order.get("z") or order.get("q") or "0"))
        quote = price * quantity
        self.liquidation_events += 1
        if str(order["S"]).upper() == "BUY":
            self.liquidation_buy_quote += quote
        else:
            self.liquidation_sell_quote += quote

    def mark_connection_failure(self) -> None:
        self.complete_capture = False
        self.connection_failures += 1

    def payload(self) -> dict[str, Any]:
        raw = asdict(self)
        raw["end_ms"] = self.end_ms
        for key, value in tuple(raw.items()):
            if isinstance(value, Decimal):
                raw[key] = str(value)
        raw["net_active_quote"] = str(
            self.active_buy_quote - self.active_sell_quote
        )
        return raw


class WindowBook:
    def __init__(
        self,
        symbols: tuple[str, ...],
        started_at_ms: int,
        *,
        window_ms: int = WINDOW_MS,
    ):
        self.symbols = symbols
        self.started_at_ms = started_at_ms
        self.window_ms = window_ms
        self.windows: dict[tuple[str, int], FlowWindow] = {}
        self.finalized_through: dict[str, int] = {symbol: 0 for symbol in symbols}

    def get(self, symbol: str, start_ms: int) -> FlowWindow:
        key = (symbol, start_ms)
        if key not in self.windows:
            capture_started = max(self.started_at_ms, start_ms)
            self.windows[key] = FlowWindow(
                symbol=symbol,
                start_ms=start_ms,
                capture_started_ms=capture_started,
                complete_capture=capture_started <= start_ms + 2_000,
                window_ms=self.window_ms,
            )
        return self.windows[key]

    def accept(self, stream: str, payload: dict[str, Any]) -> None:
        symbol = str(payload.get("s") or payload.get("o", {}).get("s")).upper()
        event_at = int(payload.get("T") or payload.get("E") or time.time() * 1000)
        start = window_start_ms(event_at, self.window_ms)
        if start <= self.finalized_through.get(symbol, 0):
            return
        self.get(symbol, start).accept(stream, payload)

    def mark_current_incomplete(self, at_ms: int) -> None:
        start = window_start_ms(at_ms, self.window_ms)
        for symbol in self.symbols:
            self.get(symbol, start).mark_connection_failure()

    def pop(self, symbol: str, start_ms: int) -> FlowWindow:
        window = self.get(symbol, start_ms)
        self.windows.pop((symbol, start_ms), None)
        self.finalized_through[symbol] = start_ms
        return window


async def _rest_get(
    client: httpx.AsyncClient, path: str, params: dict[str, Any]
) -> Any:
    response = await client.get(f"{REST_BASE}{path}", params=params)
    response.raise_for_status()
    return response.json()


def summarize_depth(depth: dict[str, Any]) -> dict[str, Any]:
    bids = [(Decimal(p), Decimal(q)) for p, q in depth["bids"]]
    asks = [(Decimal(p), Decimal(q)) for p, q in depth["asks"]]
    if not bids or not asks:
        raise ValueError("depth snapshot has an empty side")
    mid = (bids[0][0] + asks[0][0]) / 2
    bands: dict[str, Any] = {}
    for fraction in (Decimal("0.001"), Decimal("0.005"), Decimal("0.01"), Decimal("0.02")):
        bid_quote = sum(p * q for p, q in bids if p >= mid * (1 - fraction))
        ask_quote = sum(p * q for p, q in asks if p <= mid * (1 + fraction))
        total = bid_quote + ask_quote
        bands[f"{fraction * 100}%"] = {
            "bid_quote": str(bid_quote),
            "ask_quote": str(ask_quote),
            "imbalance": str((bid_quote - ask_quote) / total) if total else "0",
        }
    supports = sorted(bids, key=lambda item: item[0] * item[1], reverse=True)[:10]
    resistances = sorted(asks, key=lambda item: item[0] * item[1], reverse=True)[:10]
    return {
        "last_update_id": depth["lastUpdateId"],
        "mid_price": str(mid),
        "bands": bands,
        "support_candidates": [
            {"price": str(p), "quantity": str(q), "quote": str(p * q)}
            for p, q in supports
        ],
        "resistance_candidates": [
            {"price": str(p), "quantity": str(q), "quote": str(p * q)}
            for p, q in resistances
        ],
    }


async def market_snapshot(client: httpx.AsyncClient, symbol: str) -> dict[str, Any]:
    requests = (
        ("depth", "/fapi/v1/depth", {"symbol": symbol, "limit": 1000}),
        ("open_interest", "/fapi/v1/openInterest", {"symbol": symbol}),
        ("premium", "/fapi/v1/premiumIndex", {"symbol": symbol}),
        ("global_long_short", "/futures/data/globalLongShortAccountRatio", {"symbol": symbol, "period": "15m", "limit": 1}),
        ("top_account_long_short", "/futures/data/topLongShortAccountRatio", {"symbol": symbol, "period": "15m", "limit": 1}),
        ("top_position_long_short", "/futures/data/topLongShortPositionRatio", {"symbol": symbol, "period": "15m", "limit": 1}),
        ("taker_buy_sell", "/futures/data/takerlongshortRatio", {"symbol": symbol, "period": "15m", "limit": 1}),
    )
    values = await asyncio.gather(
        *(_rest_get(client, path, params) for _, path, params in requests)
    )
    result = {name: value for (name, _, _), value in zip(requests, values)}
    result["depth"] = summarize_depth(result["depth"])
    return result


async def finalize_windows(
    client: httpx.AsyncClient,
    writer: ChainedJsonlWriter,
    book: WindowBook,
) -> None:
    while True:
        now = time.time()
        next_boundary = (int(now) // WINDOW_SECONDS + 1) * WINDOW_SECONDS
        await asyncio.sleep(max(0, next_boundary + FINALIZATION_GRACE_SECONDS - now))
        completed_start = (next_boundary - WINDOW_SECONDS) * 1000
        for symbol in book.symbols:
            window = book.pop(symbol, completed_start)
            try:
                snapshot = await market_snapshot(client, symbol)
                payload = {"flow": window.payload(), "snapshot": snapshot}
            except asyncio.CancelledError:
                raise
            except Exception as exc:
                window.complete_capture = False
                payload = {
                    "flow": window.payload(),
                    "snapshot": None,
                    "snapshot_error": {
                        "error_type": type(exc).__name__, "message": str(exc)
                    },
                }
            writer.append(
                kind="DERIVATIVES_15M_EVIDENCE",
                symbol=symbol,
                payload=payload,
                source_event_at=window.end_ms,
            )


async def collect_forever(*, root: Path, symbols: Iterable[str]) -> None:
    from websockets.asyncio.client import connect

    selected = normalize_symbols(symbols)
    started_at_ms = int(time.time() * 1000)
    writer = ChainedJsonlWriter(root)
    book = WindowBook(selected, started_at_ms)
    async with httpx.AsyncClient(timeout=httpx.Timeout(20.0)) as client:
        finalizer = asyncio.create_task(finalize_windows(client, writer, book))
        try:
            while True:
                try:
                    async with connect(
                        WS_SUBSCRIBE_URL,
                        ping_interval=180,
                        ping_timeout=600,
                        max_queue=8192,
                    ) as websocket:
                        await websocket.send(json.dumps(subscription_request(selected)))
                        confirmation = json.loads(
                            await asyncio.wait_for(websocket.recv(), timeout=10)
                        )
                        if confirmation != {"result": None, "id": 1}:
                            raise ValueError(
                                f"unexpected subscription response: {confirmation!r}"
                            )
                        async for raw in websocket:
                            payload = json.loads(raw)
                            event_type = str(payload.get("e", ""))
                            symbol = str(
                                payload.get("s") or payload.get("o", {}).get("s")
                            ).lower()
                            if event_type not in STREAM_SUFFIXES or not symbol:
                                continue
                            book.accept(f"{symbol}@{event_type}", payload)
                except asyncio.CancelledError:
                    raise
                except Exception as exc:
                    failed_at = int(time.time() * 1000)
                    book.mark_current_incomplete(failed_at)
                    writer.append(
                        kind="CONNECTION_FAILURE",
                        symbol="MULTI",
                        payload={
                            "error_type": type(exc).__name__,
                            "message": str(exc),
                        },
                    )
                    await asyncio.sleep(5)
        finally:
            finalizer.cancel()
            await asyncio.gather(finalizer, return_exceptions=True)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--symbols", nargs="+", default=["BTCUSDT"])
    args = parser.parse_args()
    asyncio.run(collect_forever(root=args.root, symbols=args.symbols))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
