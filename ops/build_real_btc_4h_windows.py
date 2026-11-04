#!/usr/bin/env python3
"""Build five precommitted BTCUSDT 4h historical PAPER evaluation windows."""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
from datetime import datetime, timedelta, timezone
from pathlib import Path
from typing import Any


WINDOWS = ((2021, 1), (2022, 7), (2023, 1), (2024, 2), (2025, 8))
WARMUP_BARS = 180
EVALUATION_BARS = 186


def _canonical(value: Any) -> bytes:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()


def _sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def build_windows(source: Path) -> list[dict[str, Any]]:
    import pyarrow.parquet as pq

    table = pq.read_table(source, columns=(
        "timestamp", "open", "high", "low", "close", "base_volume",
        "is_closed", "is_imputed",
    ))
    groups: dict[datetime, list[dict[str, Any]]] = {}
    for row in table.to_pylist():
        if not row["is_closed"] or row["is_imputed"]:
            continue
        timestamp = row["timestamp"].astimezone(timezone.utc)
        bucket = timestamp.replace(hour=(timestamp.hour // 4) * 4, minute=0, second=0, microsecond=0)
        groups.setdefault(bucket, []).append(row)
    four_hour = []
    for timestamp in sorted(groups):
        rows = sorted(groups[timestamp], key=lambda item: item["timestamp"])
        expected = [timestamp + timedelta(minutes=15 * index) for index in range(16)]
        observed = [item["timestamp"].astimezone(timezone.utc) for item in rows]
        if len(rows) != 16 or observed != expected:
            continue
        four_hour.append({
            "timestamp": timestamp.isoformat(), "open": float(rows[0]["open"]),
            "high": max(float(item["high"]) for item in rows),
            "low": min(float(item["low"]) for item in rows),
            "close": float(rows[-1]["close"]),
            "volume": sum(float(item["base_volume"]) for item in rows),
        })
    index_by_time = {item["timestamp"]: index for index, item in enumerate(four_hour)}
    source_sha = _sha256(source)
    episodes = []
    for episode_index, (year, month) in enumerate(WINDOWS):
        evaluation_start = datetime(year, month, 1, tzinfo=timezone.utc)
        start = evaluation_start - timedelta(hours=4 * WARMUP_BARS)
        start_index = index_by_time.get(start.isoformat())
        if start_index is None:
            raise ValueError(f"real window start is unavailable: {start.isoformat()}")
        bars = four_hour[start_index:start_index + WARMUP_BARS + EVALUATION_BARS]
        if len(bars) != WARMUP_BARS + EVALUATION_BARS:
            raise ValueError(f"real window is incomplete: {year}-{month:02d}")
        expected_times = [start + timedelta(hours=4 * index) for index in range(len(bars))]
        if [item["timestamp"] for item in bars] != [item.isoformat() for item in expected_times]:
            raise ValueError(f"real window contains a 4h gap: {year}-{month:02d}")
        episode = {
            "protocol": "eami-real-btcusdt-perpetual-4h/v1",
            "episode_index": episode_index, "seed": year * 100 + month,
            "profile": f"REAL_{year}_{month:02d}",
            "warmup_bars": WARMUP_BARS, "evaluation_bars": EVALUATION_BARS,
            "source_sha256": source_sha, "bars": bars,
        }
        episode["episode_sha256"] = hashlib.sha256(_canonical(episode)).hexdigest()
        episodes.append(episode)
    return episodes


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    episodes = build_windows(args.source)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with gzip.open(args.output, "wt", encoding="utf-8", newline="\n") as stream:
        for episode in episodes:
            stream.write(json.dumps(episode, separators=(",", ":")) + "\n")
    print(json.dumps({
        "episodes": len(episodes), "windows": [item["profile"] for item in episodes],
        "order_permission": False,
    }))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
