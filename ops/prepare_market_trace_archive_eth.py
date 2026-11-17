#!/usr/bin/env python3
"""Freeze ETH 15m research data using official daily futures OI metric ZIPs.

Only post-2026-06-25 archives are accepted. For this archive format, each
``create_time`` labels the START of a five-minute metric interval. OI at T
becomes visible at T+5m; the common assembler then adds a further 15m lag.
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import io
import json
import zipfile
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.request import ProxyHandler, build_opener

from prepare_market_trace_eth import STEP, SYMBOL, combine, freeze, pages


FIVE_MINUTES = 300_000
BASE = "https://data.binance.vision/data/futures/um/daily/metrics/ETHUSDT"
CHANGE = datetime(2026, 6, 25, tzinfo=timezone.utc)


def archive_day(opener, day: datetime) -> tuple[str, list[dict]]:
    label = day.strftime("%Y-%m-%d")
    filename = f"ETHUSDT-metrics-{label}.zip"
    url = f"{BASE}/{filename}"
    with opener.open(url, timeout=30) as response:
        raw = response.read()
    with opener.open(url + ".CHECKSUM", timeout=30) as response:
        checksum = response.read().decode().split()[0].lower()
    if hashlib.sha256(raw).hexdigest() != checksum:
        raise ValueError(f"archive checksum mismatch: {label}")
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        if archive.namelist() != [filename.removesuffix(".zip") + ".csv"]:
            raise ValueError(f"unexpected archive member: {label}")
        with archive.open(archive.namelist()[0]) as stream:
            records = list(csv.DictReader(io.TextIOWrapper(stream, encoding="utf-8")))
    return checksum, records


def oi_period_ends(days: list[tuple[str, list[dict]]], start: int, end: int) -> list[dict]:
    observed = {}
    for _, records in days:
        for record in records:
            if record["symbol"] != SYMBOL:
                raise ValueError("wrong archive symbol")
            label = datetime.strptime(record["create_time"], "%Y-%m-%d %H:%M:%S")
            at = int(label.replace(tzinfo=timezone.utc).timestamp() * 1000)
            if at % FIVE_MINUTES:
                raise ValueError("off-grid OI metric")
            visible_at = at + FIVE_MINUTES
            if visible_at % STEP or not start < visible_at <= end:
                continue
            value = float(record["sum_open_interest"])
            if value <= 0:
                raise ValueError(f"nonpositive OI: {visible_at}")
            if visible_at in observed and observed[visible_at] != value:
                raise ValueError(f"conflicting OI metric: {visible_at}")
            observed[visible_at] = value
    return [{"timestamp": at, "sumOpenInterest": str(value)}
            for at, value in sorted(observed.items())]


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--start-utc", required=True, help="YYYY-MM-DD")
    parser.add_argument("--end-utc", required=True, help="exclusive YYYY-MM-DD")
    parser.add_argument("--proxy", default="")
    parser.add_argument("--workers", type=int, default=4)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    date = lambda value: datetime.strptime(value, "%Y-%m-%d").replace(tzinfo=timezone.utc)
    start_day, end_day = date(args.start_utc), date(args.end_utc)
    if start_day < CHANGE or start_day >= end_day or end_day > datetime.now(timezone.utc):
        raise ValueError("archive range is unavailable or crosses timestamp convention")
    start, end = (int(value.timestamp() * 1000) for value in (start_day, end_day))
    opener = build_opener(ProxyHandler({"https": args.proxy}) if args.proxy else ProxyHandler())
    labels = [start_day + timedelta(days=i) for i in range((end_day - start_day).days)]
    if args.workers < 1 or args.workers > 8:
        raise ValueError("workers must be between 1 and 8")
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        archives = list(pool.map(lambda day: archive_day(opener, day), labels))
    oi = oi_period_ends(archives, start, end)
    spot = pages(opener, "https://api.binance.com", "/api/v3/klines", start, end)
    perp = pages(opener, "https://fapi.binance.com", "/fapi/v1/klines", start, end)
    rows = combine(spot, perp, oi, start, end)
    manifest = freeze(rows, args.output,
                      source="Binance public spot/futures REST + official daily UM metrics archive")
    manifest["archive_first_day"] = args.start_utc
    manifest["archive_last_day"] = labels[-1].strftime("%Y-%m-%d")
    manifest["archive_checksums_sha256"] = hashlib.sha256(
        "\n".join(item[0] for item in archives).encode()).hexdigest()
    manifest["archive_oi_label_semantics"] = "start_of_5m_period; value at label+5m"
    args.output.with_suffix(".manifest.json").write_text(
        json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(json.dumps(manifest, sort_keys=True))


if __name__ == "__main__":
    main()
