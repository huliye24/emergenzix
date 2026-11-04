"""Resumably archive closed 15-minute USD-M futures candles by symbol."""

from __future__ import annotations

import argparse
import asyncio
import hashlib
import json
import time
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

import httpx

from .eami_contract_universe import discover_top_usdt_perpetuals
from .eami_derivatives_collector import REST_BASE


INTERVAL_MS = 15 * 60 * 1000
PAGE_LIMIT = 1000
SCHEMA_VERSION = "eami-usdm-perpetual-15m-history-v1"


def parse_klines(symbol: str, payload: list[list[Any]]) -> list[dict[str, Any]]:
    rows = []
    for item in payload:
        if len(item) < 11:
            raise ValueError("kline payload has fewer than 11 fields")
        opened = int(item[0])
        rows.append({
            "symbol": symbol,
            "timestamp": datetime.fromtimestamp(opened / 1000, tz=timezone.utc),
            "close_time": datetime.fromtimestamp(int(item[6]) / 1000, tz=timezone.utc),
            "open": float(item[1]), "high": float(item[2]),
            "low": float(item[3]), "close": float(item[4]),
            "base_volume": float(item[5]), "quote_volume": float(item[7]),
            "trade_count": int(item[8]),
            "taker_buy_base_volume": float(item[9]),
            "taker_buy_quote_volume": float(item[10]),
            "is_closed": True, "is_imputed": False,
        })
    return rows


def quality_summary(rows: list[dict[str, Any]]) -> dict[str, Any]:
    if not rows:
        raise ValueError("history asset cannot be empty")
    timestamps = [int(item["timestamp"].timestamp() * 1000) for item in rows]
    if timestamps != sorted(set(timestamps)):
        raise ValueError("history timestamps must be unique and ordered")
    gaps = [
        {"left_ms": left, "right_ms": right, "missing_bars": (right - left) // INTERVAL_MS - 1}
        for left, right in zip(timestamps, timestamps[1:])
        if right - left != INTERVAL_MS
    ]
    return {
        "rows": len(rows),
        "first_at": rows[0]["timestamp"].isoformat(),
        "last_at": rows[-1]["timestamp"].isoformat(),
        "gap_count": len(gaps),
        "missing_bars": sum(item["missing_bars"] for item in gaps),
        "gap_examples": gaps[:20],
    }


async def download_symbol(
    client: httpx.AsyncClient,
    *,
    symbol: str,
    onboard_date_ms: int,
    completed_open_ms: int,
    output: Path,
    request_delay_seconds: float = 0.25,
) -> dict[str, Any]:
    import pyarrow as pa
    import pyarrow.parquet as pq

    cursor = onboard_date_ms - onboard_date_ms % INTERVAL_MS
    by_time: dict[int, dict[str, Any]] = {}
    requests = 0
    while cursor <= completed_open_ms:
        response = await client.get(
            f"{REST_BASE}/fapi/v1/klines",
            params={
                "symbol": symbol, "interval": "15m", "startTime": cursor,
                "endTime": completed_open_ms + INTERVAL_MS - 1,
                "limit": PAGE_LIMIT,
            },
        )
        response.raise_for_status()
        payload = response.json()
        requests += 1
        if not payload:
            break
        parsed = parse_klines(symbol, payload)
        for row in parsed:
            opened = int(row["timestamp"].timestamp() * 1000)
            if opened <= completed_open_ms:
                by_time[opened] = row
        next_cursor = int(parsed[-1]["timestamp"].timestamp() * 1000) + INTERVAL_MS
        if next_cursor <= cursor:
            raise ValueError("kline pagination did not advance")
        cursor = next_cursor
        if len(payload) < PAGE_LIMIT:
            break
        await asyncio.sleep(request_delay_seconds)
    rows = [by_time[key] for key in sorted(by_time)]
    quality = quality_summary(rows)
    table = pa.Table.from_pylist(rows).replace_schema_metadata({
        b"schema_version": SCHEMA_VERSION.encode(),
        b"provider": b"binance", b"market": b"usdm_perpetual",
        b"symbol": symbol.encode(), b"timeframe": b"15m",
        b"causal": b"true", b"order_permission": b"false",
    })
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_suffix(output.suffix + ".tmp")
    pq.write_table(table, temporary, compression="zstd", version="2.6")
    temporary.replace(output)
    return {
        **quality,
        "symbol": symbol,
        "path": str(output.resolve()),
        "sha256": hashlib.sha256(output.read_bytes()).hexdigest(),
        "bytes": output.stat().st_size,
        "requests": requests,
    }


def _write_manifest(path: Path, manifest: dict[str, Any]) -> None:
    temporary = path.with_suffix(".tmp")
    temporary.write_text(
        json.dumps(manifest, indent=2, sort_keys=True, allow_nan=False) + "\n",
        encoding="utf-8",
    )
    temporary.replace(path)


async def run_backfill(*, root: Path, top_n: int = 100) -> dict[str, Any]:
    observed = datetime.now(timezone.utc)
    completed_open_ms = int(observed.timestamp() * 1000) // INTERVAL_MS * INTERVAL_MS - INTERVAL_MS
    root.mkdir(parents=True, exist_ok=True)
    manifest_path = root / "history-manifest.json"
    if manifest_path.exists():
        manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
        completed = manifest.get("completed", {})
    else:
        completed = {}
        manifest = {
            "schema_version": SCHEMA_VERSION,
            "started_at": observed.isoformat(),
            "completed": completed,
            "failures": {},
            "order_permission": False,
        }
    async with httpx.AsyncClient(timeout=httpx.Timeout(30.0)) as client:
        universe = await discover_top_usdt_perpetuals(client, limit=top_n)
        manifest["universe"] = universe
        _write_manifest(manifest_path, manifest)
        for contract in universe["contracts"]:
            symbol = contract["symbol"]
            output = root / f"symbol={symbol}" / f"{symbol.lower()}-15m.parquet"
            previous = completed.get(symbol)
            if previous and output.exists() and hashlib.sha256(output.read_bytes()).hexdigest() == previous.get("sha256"):
                continue
            try:
                result = await download_symbol(
                    client,
                    symbol=symbol,
                    onboard_date_ms=contract["onboard_date_ms"],
                    completed_open_ms=completed_open_ms,
                    output=output,
                )
                completed[symbol] = result
                manifest["failures"].pop(symbol, None)
            except Exception as exc:
                manifest["failures"][symbol] = {
                    "error_type": type(exc).__name__, "message": str(exc)
                }
            manifest["updated_at"] = datetime.now(timezone.utc).isoformat()
            _write_manifest(manifest_path, manifest)
    return manifest


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--top-n", type=int, default=100)
    args = parser.parse_args()
    result = asyncio.run(run_backfill(root=args.root, top_n=args.top_n))
    print(json.dumps({
        "root": str(args.root.resolve()),
        "completed": len(result["completed"]),
        "failures": len(result["failures"]),
        "order_permission": False,
    }, sort_keys=True))
    return 0 if not result["failures"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
