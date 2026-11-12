#!/usr/bin/env python3
"""Copy only pre-September public candles into an immutable deep-training input."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import shutil
from pathlib import Path

from train_deep_market_sequence import MONTHS, SYMBOLS, sha256


def freeze(source: Path, output: Path) -> dict:
    if output.exists():
        raise FileExistsError("snapshot output already exists")
    names = sorted(f"{symbol}-{month}.parquet" for symbol in SYMBOLS for month in MONTHS)
    if any(not (source / name).is_file() for name in names):
        raise FileNotFoundError("required pre-September source month is missing")
    output.mkdir(parents=True)
    records = []
    for name in names:
        origin = source / name
        before = sha256(origin)
        shutil.copyfile(origin, output / name)
        if sha256(origin) != before or sha256(output / name) != before:
            raise ValueError("source changed during snapshot copy")
        records.append({"name": name, "sha256": before})
    digest = hashlib.sha256()
    for record in records:
        digest.update(f"{record['sha256']}  {record['name']}\n".encode())
    report = {"protocol": "emergenzix-deep-market-train-valid-snapshot-v1",
              "source": str(source), "file_count": len(records),
              "collection_sha256": digest.hexdigest(), "files": records,
              "latest_allowed_month": "2026-08", "test_files_copied": False,
              "order_permission": False}
    temp = output / "manifest.json.tmp"
    temp.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    os.replace(temp, output / "manifest.json")
    for name in names:
        (output / name).chmod(0o444)
    return report


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    print(json.dumps(freeze(args.source, args.output), indent=2))


if __name__ == "__main__":
    main()
