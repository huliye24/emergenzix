"""Append-only Binance USD-M futures microstructure collector.

The collector uses public market data only.  It never loads exchange
credentials and cannot submit, amend, or cancel orders.
"""

from __future__ import annotations

import argparse
import asyncio
import hashlib
import json
import os
import re
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Iterable
import httpx


WS_BASE = "wss://fstream.binance.com/stream"
REST_BASE = "https://fapi.binance.com"
SYMBOL_PATTERN = re.compile(r"^[A-Z0-9]{3,20}$")
STREAM_SUFFIXES = (
    "aggTrade",
    "depth@100ms",
    "forceOrder",
    "markPrice@1s",
    "bookTicker",
)
MAX_SYMBOLS_PER_CONNECTION = 100


def normalize_symbols(symbols: Iterable[str]) -> tuple[str, ...]:
    normalized = tuple(dict.fromkeys(symbol.strip().upper() for symbol in symbols))
    if not normalized or len(normalized) > MAX_SYMBOLS_PER_CONNECTION:
        raise ValueError(f"choose between 1 and {MAX_SYMBOLS_PER_CONNECTION} symbols")
    if any(not SYMBOL_PATTERN.fullmatch(symbol) for symbol in normalized):
        raise ValueError("symbols must contain only uppercase letters and digits")
    return normalized


def stream_names(symbols: Iterable[str]) -> tuple[str, ...]:
    return tuple(
        f"{symbol.lower()}@{suffix}"
        for symbol in normalize_symbols(symbols)
        for suffix in STREAM_SUFFIXES
    )


def combined_stream_url(symbols: Iterable[str]) -> str:
    return f"{WS_BASE}?streams={'/'.join(stream_names(symbols))}"


class ChainedJsonlWriter:
    """Durably append records whose hashes make deletion/reordering detectable."""

    def __init__(self, root: Path):
        self.root = root
        self.root.mkdir(parents=True, exist_ok=True)
        self.checkpoint_path = self.root / "checkpoint.json"
        self.sequence = 0
        self.previous_hash = "0" * 64
        if self.checkpoint_path.exists():
            checkpoint = json.loads(self.checkpoint_path.read_text(encoding="utf-8"))
            self.sequence = int(checkpoint["sequence"])
            self.previous_hash = str(checkpoint["record_hash"])

    def append(
        self, *, kind: str, symbol: str, payload: Any,
        source_event_at: int | None = None,
        observed_at: datetime | None = None,
    ) -> dict[str, Any]:
        observed = (observed_at or datetime.now(timezone.utc)).astimezone(timezone.utc)
        core = {
            "sequence": self.sequence + 1,
            "observed_at": observed.isoformat(),
            "source_event_at_ms": source_event_at,
            "kind": kind,
            "symbol": symbol,
            "payload": payload,
            "previous_hash": self.previous_hash,
        }
        canonical = json.dumps(core, sort_keys=True, separators=(",", ":"), ensure_ascii=False)
        record_hash = hashlib.sha256(
            (self.previous_hash + canonical).encode("utf-8")
        ).hexdigest()
        record = {**core, "record_hash": record_hash}
        partition = self.root / observed.strftime("date=%Y-%m-%d")
        partition.mkdir(parents=True, exist_ok=True)
        path = partition / observed.strftime("events-%Y%m%dT%H.jsonl")
        with path.open("a", encoding="utf-8", newline="\n") as handle:
            handle.write(json.dumps(record, sort_keys=True, ensure_ascii=False) + "\n")
            handle.flush()
            os.fsync(handle.fileno())
        temporary = self.checkpoint_path.with_suffix(".tmp")
        temporary.write_text(
            json.dumps(
                {"sequence": record["sequence"], "record_hash": record_hash},
                sort_keys=True,
            ) + "\n",
            encoding="utf-8",
        )
        temporary.replace(self.checkpoint_path)
        self.sequence = record["sequence"]
        self.previous_hash = record_hash
        return record


@dataclass
class DepthContinuity:
    last_update_id: dict[str, int]

    def __init__(self):
        self.last_update_id = {}

    def accept_snapshot(self, symbol: str, last_update_id: int) -> None:
        self.last_update_id[symbol] = int(last_update_id)

    def inspect(self, symbol: str, event: dict[str, Any]) -> dict[str, Any] | None:
        current = int(event["u"])
        previous = event.get("pu")
        expected = self.last_update_id.get(symbol)
        gap = None
        if expected is not None and previous is not None and int(previous) != expected:
            gap = {
                "expected_previous_update_id": expected,
                "observed_previous_update_id": int(previous),
                "observed_final_update_id": current,
            }
        self.last_update_id[symbol] = current
        return gap


async def _rest_get(client: httpx.AsyncClient, path: str, params: dict[str, Any]) -> Any:
    response = await client.get(f"{REST_BASE}{path}", params=params)
    response.raise_for_status()
    return response.json()


async def snapshot_symbol(
    client: httpx.AsyncClient, writer: ChainedJsonlWriter,
    continuity: DepthContinuity, symbol: str,
) -> None:
    depth, interest = await asyncio.gather(
        _rest_get(client, "/fapi/v1/depth", {"symbol": symbol, "limit": 1000}),
        _rest_get(client, "/fapi/v1/openInterest", {"symbol": symbol}),
    )
    writer.append(kind="DEPTH_SNAPSHOT", symbol=symbol, payload=depth)
    continuity.accept_snapshot(symbol, int(depth["lastUpdateId"]))
    writer.append(
        kind="OPEN_INTEREST_SNAPSHOT", symbol=symbol, payload=interest,
        source_event_at=int(interest.get("time", 0)) or None,
    )


async def poll_position_metrics(
    client: httpx.AsyncClient, writer: ChainedJsonlWriter,
    symbols: tuple[str, ...], interval_seconds: float,
) -> None:
    endpoints = (
        ("GLOBAL_LONG_SHORT", "/futures/data/globalLongShortAccountRatio"),
        ("TOP_ACCOUNT_LONG_SHORT", "/futures/data/topLongShortAccountRatio"),
        ("TOP_POSITION_LONG_SHORT", "/futures/data/topLongShortPositionRatio"),
        ("TAKER_BUY_SELL_RATIO", "/futures/data/takerlongshortRatio"),
    )
    while True:
        for symbol in symbols:
            try:
                interest = await _rest_get(
                    client, "/fapi/v1/openInterest", {"symbol": symbol}
                )
                writer.append(
                    kind="OPEN_INTEREST_SNAPSHOT", symbol=symbol, payload=interest,
                    source_event_at=int(interest.get("time", 0)) or None,
                )
                for kind, path in endpoints:
                    payload = await _rest_get(
                        client, path,
                        {"symbol": symbol, "period": "5m", "limit": 1},
                    )
                    writer.append(kind=kind, symbol=symbol, payload=payload)
            except asyncio.CancelledError:
                raise
            except Exception as exc:
                writer.append(
                    kind="METRICS_POLL_FAILURE", symbol=symbol,
                    payload={
                        "error_type": type(exc).__name__,
                        "message": str(exc),
                    },
                )
        await asyncio.sleep(interval_seconds)


async def collect_forever(
    *, root: Path, symbols: Iterable[str], metrics_interval_seconds: float = 300.0,
) -> None:
    from websockets.asyncio.client import connect

    selected = normalize_symbols(symbols)
    writer = ChainedJsonlWriter(root)
    continuity = DepthContinuity()
    timeout = httpx.Timeout(15.0)
    async with httpx.AsyncClient(timeout=timeout) as client:
        for symbol in selected:
            await snapshot_symbol(client, writer, continuity, symbol)
        poller = asyncio.create_task(
            poll_position_metrics(client, writer, selected, metrics_interval_seconds)
        )
        try:
            while True:
                try:
                    async with connect(
                        combined_stream_url(selected), ping_interval=180,
                        ping_timeout=600, max_queue=8192,
                    ) as websocket:
                        async for raw in websocket:
                            message = json.loads(raw)
                            stream = str(message["stream"])
                            payload = message["data"]
                            symbol = str(payload.get("s", stream.split("@", 1)[0])).upper()
                            if "@depth" in stream:
                                gap = continuity.inspect(symbol, payload)
                                if gap is not None:
                                    writer.append(
                                        kind="DEPTH_GAP", symbol=symbol, payload=gap,
                                        source_event_at=payload.get("E"),
                                    )
                            writer.append(
                                kind="WS_EVENT", symbol=symbol,
                                payload={"stream": stream, "data": payload},
                                source_event_at=payload.get("E"),
                            )
                except asyncio.CancelledError:
                    raise
                except Exception as exc:
                    writer.append(
                        kind="CONNECTION_FAILURE", symbol="MULTI",
                        payload={"error_type": type(exc).__name__, "message": str(exc)},
                    )
                    await asyncio.sleep(5.0)
                    for symbol in selected:
                        await snapshot_symbol(client, writer, continuity, symbol)
        finally:
            poller.cancel()
            await asyncio.gather(poller, return_exceptions=True)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--symbols", nargs="+", default=["BTCUSDT"])
    parser.add_argument("--metrics-interval-seconds", type=float, default=300.0)
    args = parser.parse_args()
    if args.metrics_interval_seconds < 30:
        raise SystemExit("metrics interval must be at least 30 seconds")
    asyncio.run(
        collect_forever(
            root=args.root, symbols=args.symbols,
            metrics_interval_seconds=args.metrics_interval_seconds,
        )
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
