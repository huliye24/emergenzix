"""Build the reproducible BTCUSDT 4h EAMI market-fluid feature asset."""

from __future__ import annotations

import argparse
import hashlib
import json
import math
from datetime import datetime, timedelta, timezone
from pathlib import Path


SOURCE_COLUMNS = (
    "timestamp", "open", "high", "low", "close", "base_volume",
    "quote_volume", "trade_count", "taker_buy_base_volume",
    "taker_buy_quote_volume", "is_closed", "is_imputed",
)
FEATURE_VERSION = "eami-g1-market-fluid-v1"
FOUR_HOURS_SECONDS = 4 * 60 * 60
EPSILON = 1e-12


def _finite_non_negative(value: object, field: str) -> float:
    number = float(value)
    if not math.isfinite(number) or number < 0:
        raise ValueError(f"{field} must be finite and non-negative")
    return number


def _validate_source_row(row: dict) -> dict:
    if row["is_closed"] is not True or row["is_imputed"] is True:
        raise ValueError("only closed, non-imputed source candles are accepted")
    result = dict(row)
    for field in ("open", "high", "low", "close"):
        result[field] = float(row[field])
        if not math.isfinite(result[field]) or result[field] <= 0:
            raise ValueError(f"{field} must be finite and positive")
    for field in (
        "base_volume", "quote_volume", "taker_buy_base_volume",
        "taker_buy_quote_volume",
    ):
        result[field] = _finite_non_negative(row[field], field)
    result["trade_count"] = int(row["trade_count"])
    if result["trade_count"] < 0 or result["trade_count"] != row["trade_count"]:
        raise ValueError("trade_count must be a non-negative integer")
    if result["taker_buy_base_volume"] > result["base_volume"] + EPSILON:
        raise ValueError("taker buy base volume exceeds total base volume")
    if result["taker_buy_quote_volume"] > result["quote_volume"] + EPSILON:
        raise ValueError("taker buy quote volume exceeds total quote volume")
    return result


def _aggregate_complete_groups(rows: list[dict]) -> list[dict]:
    groups: dict[datetime, list[dict]] = {}
    for row in rows:
        if row["timestamp"].tzinfo is None:
            raise ValueError("source timestamps must be timezone-aware")
        stamp = row["timestamp"].astimezone(timezone.utc)
        bucket = stamp.replace(
            hour=(stamp.hour // 4) * 4, minute=0, second=0, microsecond=0
        )
        groups.setdefault(bucket, []).append(row)

    completed = []
    for bucket, members in sorted(groups.items()):
        members.sort(key=lambda item: item["timestamp"])
        expected = [bucket + timedelta(minutes=15 * index) for index in range(16)]
        observed = [item["timestamp"].astimezone(timezone.utc) for item in members]
        if observed != expected:
            raise ValueError(f"incomplete 4h source group at {bucket.isoformat()}")
        buy_quote = sum(item["taker_buy_quote_volume"] for item in members)
        quote_volume = sum(item["quote_volume"] for item in members)
        sell_quote = quote_volume - buy_quote
        net_flow = buy_quote - sell_quote
        completed.append({
            "timestamp": bucket,
            "open": members[0]["open"],
            "high": max(item["high"] for item in members),
            "low": min(item["low"] for item in members),
            "close": members[-1]["close"],
            "base_volume": sum(item["base_volume"] for item in members),
            "quote_volume": quote_volume,
            "trade_count": sum(item["trade_count"] for item in members),
            "active_buy_quote": buy_quote,
            "active_sell_quote": sell_quote,
            "net_active_flow_quote": net_flow,
            "flow_imbalance": net_flow / (quote_volume + EPSILON),
            "flow_velocity_quote_per_second": net_flow / FOUR_HOURS_SECONDS,
        })
    return completed


def _derive_causal_features(candles: list[dict]) -> list[dict]:
    for index, candle in enumerate(candles):
        previous = candles[index - 1] if index else None
        log_return = math.log(candle["close"] / previous["close"]) if previous else None
        acceleration = (
            candle["flow_velocity_quote_per_second"]
            - previous["flow_velocity_quote_per_second"] if previous else None
        )
        persistence = (
            candle["flow_imbalance"] * previous["flow_imbalance"]
            if previous else None
        )
        impact = None
        if log_return is not None and abs(candle["flow_imbalance"]) > EPSILON:
            impact = log_return / candle["flow_imbalance"]

        directional_efficiency = None
        if index >= 3:
            path_length = sum(
                abs(math.log(candles[offset]["close"] / candles[offset - 1]["close"]))
                for offset in range(index - 2, index + 1)
            )
            displacement = abs(math.log(candle["close"] / candles[index - 3]["close"]))
            directional_efficiency = (
                displacement / path_length if path_length > EPSILON else 0.0
            )
        candle.update({
            "log_return_1": log_return,
            "candle_body": math.log(candle["close"] / candle["open"]),
            "high_low_range": math.log(candle["high"] / candle["low"]),
            "flow_acceleration_quote_per_second": acceleration,
            "flow_persistence": persistence,
            "impact_efficiency": impact,
            "directional_efficiency_3": directional_efficiency,
        })
    return candles


def build_features(*, input_root: Path, output: Path) -> dict:
    import pyarrow as pa
    import pyarrow.parquet as pq

    paths = sorted(input_root.glob("btcusdt-*.parquet"), key=lambda item: item.name)
    if not paths:
        raise ValueError("no BTCUSDT Parquet inputs found")
    rows = []
    source_hashes = []
    for path in paths:
        source_hashes.append(hashlib.sha256(path.read_bytes()).hexdigest())
        missing = set(SOURCE_COLUMNS).difference(pq.read_schema(path).names)
        if missing:
            raise ValueError(f"missing source columns: {sorted(missing)}")
        rows.extend(pq.read_table(path, columns=list(SOURCE_COLUMNS)).to_pylist())
    rows.sort(key=lambda row: row["timestamp"])
    if not rows or len({row["timestamp"] for row in rows}) != len(rows):
        raise ValueError("source timestamps must be non-empty and unique")
    completed = _derive_causal_features(
        _aggregate_complete_groups([_validate_source_row(row) for row in rows])
    )
    if len(completed) < 2:
        raise ValueError("at least two complete 4h candles are required")

    table = pa.Table.from_pylist(completed).replace_schema_metadata({
        b"schema_version": FEATURE_VERSION.encode(),
        b"feature_version": FEATURE_VERSION.encode(),
        b"symbol": b"BTCUSDT", b"source_timeframe": b"15m",
        b"timeframe": b"4h", b"causal": b"true",
        b"depth_semantics": b"not_available_trade_flow_proxy_only",
    })
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_suffix(output.suffix + ".tmp")
    pq.write_table(table, temporary, compression="zstd", version="2.6")
    temporary.replace(output)
    return {
        "output": str(output.resolve()),
        "content_sha256": hashlib.sha256(output.read_bytes()).hexdigest(),
        "source_file_count": len(paths), "source_sha256": source_hashes,
        "rows": len(completed), "first_at": completed[0]["timestamp"].isoformat(),
        "last_at": completed[-1]["timestamp"].isoformat(),
        "feature_version": FEATURE_VERSION, "order_permission": False,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input-root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    print(json.dumps(build_features(input_root=args.input_root, output=args.output), sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
