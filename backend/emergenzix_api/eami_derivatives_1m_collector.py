"""Record one-minute trade-flow evidence for the top futures universe."""

from __future__ import annotations

import argparse
import asyncio
import json
import time
from pathlib import Path

import httpx

from .eami_contract_universe import discover_top_usdt_perpetuals
from .eami_derivatives_15m_collector import (
    STREAM_SUFFIXES,
    WS_SUBSCRIBE_URL,
    WindowBook,
    subscription_request,
)
from .eami_derivatives_collector import ChainedJsonlWriter


WINDOW_SECONDS = 60
WINDOW_MS = WINDOW_SECONDS * 1000
FINALIZATION_GRACE_SECONDS = 2


async def finalize_minute_windows(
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
            writer.append(
                kind="DERIVATIVES_1M_FLOW",
                symbol=symbol,
                payload=window.payload(),
                source_event_at=window.end_ms,
            )


async def collect_forever(*, root: Path, top_n: int = 100) -> None:
    from websockets.asyncio.client import connect

    writer = ChainedJsonlWriter(root)
    async with httpx.AsyncClient(timeout=httpx.Timeout(30.0)) as client:
        universe = await discover_top_usdt_perpetuals(client, limit=top_n)
        selected = tuple(item["symbol"] for item in universe["contracts"])
        writer.append(kind="UNIVERSE_SNAPSHOT", symbol="MULTI", payload=universe)
        started_at_ms = int(time.time() * 1000)
        book = WindowBook(selected, started_at_ms, window_ms=WINDOW_MS)
        finalizer = asyncio.create_task(finalize_minute_windows(writer, book))
        try:
            while True:
                try:
                    async with connect(
                        WS_SUBSCRIBE_URL,
                        ping_interval=180,
                        ping_timeout=600,
                        max_queue=32768,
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
    parser.add_argument("--top-n", type=int, default=100)
    args = parser.parse_args()
    asyncio.run(collect_forever(root=args.root, top_n=args.top_n))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
