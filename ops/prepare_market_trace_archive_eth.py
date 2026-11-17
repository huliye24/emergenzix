#!/usr/bin/env python3
"""Freeze ETH 15m research data using official daily futures OI metric ZIPs.

Post-2026-06-25 archives use verified start-of-interval labels. Earlier
archives require an explicit label-semantics assumption so sensitivity runs
cannot silently mix timestamp conventions.
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import io
import json
import time
import zipfile
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.request import ProxyHandler, build_opener

from prepare_market_trace_eth import STEP, SYMBOL, combine, freeze, pages


FIVE_MINUTES = 300_000
BASE = "https://data.binance.vision/data/futures/um/daily/metrics/ETHUSDT"
CHANGE = datetime(2026, 6, 25, tzinfo=timezone.utc)


def read_url(opener, url: str, *, attempts: int = 5) -> bytes:
    """Read an archive resource, retrying transient transport failures."""
    for attempt in range(attempts):
        try:
            with opener.open(url, timeout=30) as response:
                return response.read()
        except OSError:
            if attempt + 1 == attempts:
                raise
            time.sleep(2 ** attempt)
    raise AssertionError("unreachable")


def archive_day(opener, day: datetime) -> tuple[str, list[dict]]:
    label = day.strftime("%Y-%m-%d")
    filename = f"ETHUSDT-metrics-{label}.zip"
    url = f"{BASE}/{filename}"
    raw = read_url(opener, url)
    checksum = read_url(opener, url + ".CHECKSUM").decode().split()[0].lower()
    if hashlib.sha256(raw).hexdigest() != checksum:
        raise ValueError(f"archive checksum mismatch: {label}")
    with zipfile.ZipFile(io.BytesIO(raw)) as archive:
        if archive.namelist() != [filename.removesuffix(".zip") + ".csv"]:
            raise ValueError(f"unexpected archive member: {label}")
        with archive.open(archive.namelist()[0]) as stream:
            records = list(csv.DictReader(io.TextIOWrapper(stream, encoding="utf-8")))
    return checksum, records


def oi_period_ends(days: list[tuple[str, list[dict]]], start: int, end: int,
                   *, label_semantics="start", repair_nonpositive=False,
                   repair_log=None) -> list[dict]:
    if label_semantics not in {"start", "period-end"}:
        raise ValueError("unknown OI label semantics")
    observed = {}
    for _, records in days:
        for record in records:
            if record["symbol"] != SYMBOL:
                raise ValueError("wrong archive symbol")
            label = datetime.strptime(record["create_time"], "%Y-%m-%d %H:%M:%S")
            at = int(label.replace(tzinfo=timezone.utc).timestamp() * 1000)
            if at % FIVE_MINUTES:
                raise ValueError("off-grid OI metric")
            visible_at = at + FIVE_MINUTES if label_semantics == "start" else at
            if not start - FIVE_MINUTES < visible_at <= end + FIVE_MINUTES:
                continue
            value = float(record["sum_open_interest"])
            if visible_at in observed and observed[visible_at] != value:
                raise ValueError(f"conflicting OI metric: {visible_at}")
            observed[visible_at] = value
    for at, value in list(observed.items()):
        if at % STEP or not start < at <= end:
            continue
        if value > 0:
            continue
        if not repair_nonpositive:
            raise ValueError(f"nonpositive OI: {at}")
        previous_at = next((at - offset * FIVE_MINUTES for offset in range(1, 4)
                            if observed.get(at - offset * FIVE_MINUTES, 0) > 0), None)
        following_at = next((at + offset * FIVE_MINUTES for offset in range(1, 4)
                             if observed.get(at + offset * FIVE_MINUTES, 0) > 0), None)
        if previous_at is None or following_at is None:
            raise ValueError(f"nonpositive OI cannot be bounded-repaired: {at}")
        fraction = (at - previous_at) / (following_at - previous_at)
        observed[at] = (observed[previous_at]
                        + fraction * (observed[following_at] - observed[previous_at]))
        if repair_log is not None:
            repair_log.append(at)
    return [{"timestamp": at, "sumOpenInterest": str(value)}
            for at, value in sorted(observed.items())
            if not at % STEP and start < at <= end]


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--start-utc", required=True, help="YYYY-MM-DD")
    parser.add_argument("--end-utc", required=True, help="exclusive YYYY-MM-DD")
    parser.add_argument("--proxy", default="")
    parser.add_argument("--workers", type=int, default=4)
    parser.add_argument("--pre-change-label-semantics",
                        choices=("reject", "start", "period-end"), default="reject")
    parser.add_argument("--repair-isolated-zero-oi", action="store_true")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    date = lambda value: datetime.strptime(value, "%Y-%m-%d").replace(tzinfo=timezone.utc)
    start_day, end_day = date(args.start_utc), date(args.end_utc)
    if start_day >= end_day or end_day > datetime.now(timezone.utc):
        raise ValueError("archive range is unavailable or crosses timestamp convention")
    if start_day < CHANGE and args.pre_change_label_semantics == "reject":
        raise ValueError("pre-change archive requires explicit label semantics")
    if start_day < CHANGE < end_day:
        raise ValueError("one archive cannot cross the timestamp convention boundary")
    start, end = (int(value.timestamp() * 1000) for value in (start_day, end_day))
    opener = build_opener(ProxyHandler({"https": args.proxy}) if args.proxy else ProxyHandler())
    archive_days = ((end_day - start_day).days
                    + (1 if start_day < CHANGE
                       and args.pre_change_label_semantics == "period-end" else 0))
    labels = [start_day + timedelta(days=i) for i in range(archive_days)]
    if args.workers < 1 or args.workers > 8:
        raise ValueError("workers must be between 1 and 8")
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        archives = list(pool.map(lambda day: archive_day(opener, day), labels))
    semantics = (args.pre_change_label_semantics if start_day < CHANGE else "start")
    repaired_oi = []
    oi = oi_period_ends(
        archives, start, end, label_semantics=semantics,
        repair_nonpositive=args.repair_isolated_zero_oi, repair_log=repaired_oi)
    spot = pages(opener, "https://api.binance.com", "/api/v3/klines", start, end)
    perp = pages(opener, "https://fapi.binance.com", "/fapi/v1/klines", start, end)
    rows = combine(spot, perp, oi, start, end)
    manifest = freeze(rows, args.output,
                      source="Binance public spot/futures REST + official daily UM metrics archive")
    manifest["archive_first_day"] = args.start_utc
    manifest["archive_last_day"] = labels[-1].strftime("%Y-%m-%d")
    manifest["archive_checksums_sha256"] = hashlib.sha256(
        "\n".join(item[0] for item in archives).encode()).hexdigest()
    manifest["archive_oi_label_semantics"] = semantics
    manifest["archive_oi_label_semantics_verified"] = start_day >= CHANGE
    manifest["repaired_isolated_zero_oi_period_ends_ms"] = repaired_oi
    args.output.with_suffix(".manifest.json").write_text(
        json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(json.dumps(manifest, sort_keys=True))


if __name__ == "__main__":
    main()
