#!/usr/bin/env python3
"""Freeze completed ETHUSDT 15m spot, perpetual and OI research rows.

OI history timestamps mark period ends. The record for a candle is deliberately
released one further candle later because historical API publication time is
unknown. No account data or order endpoint is used.
"""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import time
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlencode
from urllib.request import ProxyHandler, build_opener


STEP = 900_000
LIMIT = 500
SYMBOL = "ETHUSDT"


def request_json(opener, base: str, path: str, params: dict) -> list:
    url = f"{base}{path}?{urlencode(params)}"
    with opener.open(url, timeout=30) as response:
        value = json.load(response)
    if not isinstance(value, list):
        raise ValueError(f"unexpected response from {path}: {value!r}")
    return value


def pages(opener, base: str, path: str, start: int, end: int, *, oi=False) -> list:
    result = []
    cursor = start
    while cursor < end:
        # Binance OI history can return the newest LIMIT rows in a wide range.
        # Bound each request to LIMIT periods so pagination remains chronological.
        page_end = min(end, cursor + (LIMIT - 1) * STEP)
        params = {"symbol": SYMBOL, "startTime": cursor,
                  "endTime": page_end if oi else page_end + STEP - 1,
                  "limit": LIMIT}
        params["period" if oi else "interval"] = "15m"
        batch = request_json(opener, base, path, params)
        if not batch:
            break
        timestamp = lambda row: int(row["timestamp"] if oi else row[0])
        result.extend(row for row in batch if start <= timestamp(row) < end)
        next_cursor = timestamp(batch[-1]) + STEP
        if next_cursor <= cursor:
            raise ValueError(f"pagination did not advance: {path}")
        cursor = next_cursor
        time.sleep(0.15)
    return result


def index_unique(rows: list, *, oi=False) -> dict[int, object]:
    indexed = {}
    for row in rows:
        at = int(row["timestamp"] if oi else row[0])
        if at in indexed:
            raise ValueError(f"duplicate timestamp: {at}")
        indexed[at] = row
    return indexed


def combine(spot: list, perp: list, oi: list, start: int, end: int) -> list[dict]:
    if start % STEP or end % STEP or start >= end:
        raise ValueError("range must use aligned, increasing 15m boundaries")
    s, f, o = index_unique(spot), index_unique(perp), index_unique(oi, oi=True)
    expected = range(start, end, STEP)
    if set(s) != set(expected) or set(f) != set(expected):
        raise ValueError("missing or unexpected spot/perpetual candles")
    # First row has no prior-bar OI: one-bar availability lag is mandatory.
    missing_oi = [t for t in range(start + STEP, end + STEP, STEP) if t not in o]
    if missing_oi:
        raise ValueError(f"missing period-end OI observation: count={len(missing_oi)}, "
                         f"first_ms={missing_oi[0]}, last_ms={missing_oi[-1]}, "
                         f"received={len(o)}")
    result = []
    for t in expected:
        spot_row, perp_row = s[t], f[t]
        if int(spot_row[6]) < t + STEP - 1 or int(perp_row[6]) < t + STEP - 1:
            raise ValueError("unfinished candle")
        sq, sb = float(spot_row[7]), float(spot_row[10])
        fq, fb = float(perp_row[7]), float(perp_row[10])
        if not (0 <= sb <= sq and 0 <= fb <= fq and sq > 0 and fq > 0):
            raise ValueError("invalid taker volume")
        result.append({
            "open_ms": t, "available_ms": t + 2 * STEP,
            "open": float(spot_row[1]), "high": float(spot_row[2]),
            "low": float(spot_row[3]), "close": float(spot_row[4]),
            "spot_buy_usdt": sb, "spot_sell_usdt": sq - sb,
            "perp_buy_usdt": fb, "perp_sell_usdt": fq - fb,
            "oi_eth": float(o[t + STEP]["sumOpenInterest"])
            if t + STEP in o else None,
        })
    return result


def freeze(rows: list[dict], output: Path, *, source="Binance public spot/futures REST") -> dict:
    output.parent.mkdir(parents=True, exist_ok=True)
    with gzip.open(output, "wt", encoding="utf-8") as stream:
        for row in rows:
            stream.write(json.dumps(row, sort_keys=True, allow_nan=False) + "\n")
    digest = hashlib.sha256(output.read_bytes()).hexdigest()
    manifest = {
        "protocol": "eth-market-trace-15m-v1", "mode": "PAPER_RESEARCH",
        "symbol": SYMBOL, "rows": len(rows), "first_open_ms": rows[0]["open_ms"],
        "last_open_ms": rows[-1]["open_ms"], "oi_timestamp_semantics": "period_end",
        "oi_feature_delay_bars": 1, "source": source,
        "data_sha256": digest, "automatic_promotion": False,
        "order_permission": False,
    }
    output.with_suffix(".manifest.json").write_text(
        json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    return manifest


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--start-utc", required=True, help="YYYY-MM-DD HH:MM")
    parser.add_argument("--end-utc", required=True, help="exclusive YYYY-MM-DD HH:MM")
    parser.add_argument("--proxy", default="")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    stamp = lambda value: int(datetime.strptime(value, "%Y-%m-%d %H:%M")
                              .replace(tzinfo=timezone.utc).timestamp() * 1000)
    start, end = stamp(args.start_utc), stamp(args.end_utc)
    if end > int(time.time() * 1000) // STEP * STEP:
        raise ValueError("end includes a forming candle")
    opener = build_opener(ProxyHandler({"https": args.proxy}) if args.proxy else ProxyHandler())
    spot = pages(opener, "https://api.binance.com", "/api/v3/klines", start, end)
    perp = pages(opener, "https://fapi.binance.com", "/fapi/v1/klines", start, end)
    oi = pages(opener, "https://fapi.binance.com", "/futures/data/openInterestHist",
               start + STEP, end + STEP, oi=True)
    rows = combine(spot, perp, oi, start, end)
    print(json.dumps(freeze(rows, args.output), sort_keys=True))


if __name__ == "__main__":
    main()
