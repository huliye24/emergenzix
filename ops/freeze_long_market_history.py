#!/usr/bin/env python3
"""CPU-side, hash-verified 2020-2026 TRAIN/VALID public-candle snapshot."""

from __future__ import annotations

import argparse
import hashlib
import io
import json
import os
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

START_MONTH = "2020-01"
END_MONTH = "2026-08"
SYMBOLS = ("btcusdt", "ethusdt", "bnbusdt")


def sha256(payload: bytes) -> str:
    return hashlib.sha256(payload).hexdigest()


def months() -> tuple[str, ...]:
    result = []
    for year in range(2020, 2027):
        for month in range(1, 13):
            value = f"{year}-{month:02d}"
            if START_MONTH <= value <= END_MONTH:
                result.append(value)
    return tuple(result)


def select_objects(manifest: dict, symbol: str) -> list[dict]:
    if symbol not in SYMBOLS:
        raise ValueError("unsupported symbol")
    selected = [row for row in manifest.get("objects", [])
                if row.get("timeframe") == "15m" and
                START_MONTH <= row.get("first_at", "")[:7] <= END_MONTH]
    by_month = {row["first_at"][:7]: row for row in selected}
    if (len(selected) != len(months()) or set(by_month) != set(months()) or
            any(f"symbol={symbol}/" not in row["key"] or
                row["last_at"][:7] != month or row["rows"] < 100 or
                len(row["sha256"]) != 64 for month, row in by_month.items())):
        raise ValueError("manifest lacks one unique, complete month per symbol")
    return [by_month[month] for month in months()]


def freeze(plan: dict, output: Path) -> dict:
    import boto3
    import pyarrow.parquet as pq
    import pandas as pd

    if output.exists():
        raise FileExistsError("long-history output already exists")
    if (plan.get("bucket") != "emergenzix-research-382309211832-cn-northwest-1-an" or
            plan.get("region") != "cn-northwest-1" or
            set(plan.get("manifests", {})) != set(SYMBOLS)):
        raise ValueError("fixed source plan mismatch")
    selections = {}
    for symbol in SYMBOLS:
        spec = plan["manifests"][symbol]
        payload = Path(spec["local_path"]).read_bytes()
        manifest = json.loads(payload)
        if (sha256(payload) != spec["sha256"] or
                manifest.get("snapshot_id") != spec["snapshot_id"]):
            raise ValueError("source manifest identity mismatch")
        selections[symbol] = select_objects(manifest, symbol)
    output.mkdir(parents=True)
    s3 = boto3.client("s3", region_name=plan["region"])

    def copy_one(item: tuple[str, dict]) -> dict:
        symbol, record = item
        month = record["first_at"][:7]
        payload = s3.get_object(Bucket=plan["bucket"], Key=record["key"])["Body"].read()
        if sha256(payload) != record["sha256"]:
            raise ValueError(f"S3 object hash mismatch: {symbol} {month}")
        table = pq.read_table(io.BytesIO(payload), columns=[
            "timestamp", "is_closed", "is_imputed", "taker_buy_base_volume"])
        if table.num_rows != record["rows"]:
            raise ValueError(f"row count mismatch: {symbol} {month}")
        frame = table.to_pandas()
        times = pd.DatetimeIndex(frame["timestamp"])
        if (not times.is_monotonic_increasing or times.has_duplicates or
                str(times[0])[:7] != month or str(times[-1])[:7] != month or
                not bool(frame["is_closed"].all()) or
                bool(frame["is_imputed"].any()) or
                frame["taker_buy_base_volume"].isna().any()):
            raise ValueError(f"candle integrity mismatch: {symbol} {month}")
        filename = f"{symbol}-{month}.parquet"
        temporary = output / f"{filename}.tmp"
        temporary.write_bytes(payload)
        os.replace(temporary, output / filename)
        return {"name": filename, "sha256": record["sha256"],
                "source_key": record["key"], "rows": record["rows"],
                "first_at": str(times[0]), "last_at": str(times[-1]),
                "within_month_gaps": int((times.to_series().diff().dropna() !=
                                          pd.Timedelta(minutes=15)).sum())}

    jobs = [(symbol, record) for symbol in SYMBOLS for record in selections[symbol]]
    with ThreadPoolExecutor(max_workers=6) as executor:
        records = sorted(executor.map(copy_one, jobs), key=lambda row: row["name"])
    boundary_gaps = {}
    for symbol in SYMBOLS:
        ordered = [row for row in records if row["name"].startswith(symbol + "-")]
        boundary_gaps[symbol] = sum(
            pd.Timestamp(right["first_at"]) - pd.Timestamp(left["last_at"])
            != pd.Timedelta(minutes=15)
            for left, right in zip(ordered, ordered[1:]))
    digest = hashlib.sha256()
    for record in records:
        digest.update(f"{record['sha256']}  {record['name']}\n".encode())
    report = {"protocol": "emergenzix-long-market-train-valid-snapshot-v1",
              "mode": "PAPER_RESEARCH", "bucket": plan["bucket"],
              "source_manifests": {symbol: {key: plan["manifests"][symbol][key]
                   for key in ("sha256", "snapshot_id")} for symbol in SYMBOLS},
              "start_month": START_MONTH, "end_month": END_MONTH,
              "train_end": "2025-12-31T23:59:59Z",
              "valid_start": "2026-01-01T00:00:00Z",
              "valid_end": "2026-08-31T23:59:59Z",
              "files": records, "file_count": len(records),
              "rows": sum(row["rows"] for row in records),
              "within_month_gaps": sum(row["within_month_gaps"] for row in records),
              "boundary_gaps": boundary_gaps,
              "collection_sha256": digest.hexdigest(),
              "test_files_copied": False, "automatic_promotion": False,
              "order_permission": False}
    temporary = output / "manifest.json.tmp"
    temporary.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    os.replace(temporary, output / "manifest.json")
    for record in records:
        (output / record["name"]).chmod(0o444)
    return report


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plan", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = freeze(json.loads(args.plan.read_text(encoding="utf-8")), args.output)
    print(json.dumps({key: result[key] for key in ("file_count", "rows",
        "within_month_gaps", "boundary_gaps", "collection_sha256")}, indent=2))


if __name__ == "__main__":
    main()
