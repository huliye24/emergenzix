"""Run the first BTCUSDT stationary-bootstrap path distribution experiment.

This is a RESEARCH_ONLY runner.  It reads a pinned immutable candle-v2
manifest, verifies every selected Parquet object, constructs synthetic 4-hour
paths with auditable source indices, and evaluates the long/cash time-series
momentum baselines.  It has no exchange order capability.
"""

from __future__ import annotations

import argparse
import csv
from datetime import datetime, timedelta, timezone
import hashlib
import io
import json
from pathlib import Path
from types import SimpleNamespace
from typing import Any

import boto3
import pyarrow as pa
import pyarrow.parquet as pq

from emergenzix_api.classic_strategy_baselines import run_time_series_momentum
from emergenzix_api.stationary_bootstrap import stationary_bootstrap_indices


DEFAULT_BUCKET = "emergenzix-research-382309211832-cn-northwest-1-an"
DEFAULT_MANIFEST_KEY = (
    "market-data/v2/manifests/"
    "snapshot=c9b190d23a9597620ab98960164a443b420eab74656ba0b1a9c888e4362c925c/"
    "manifest.json"
)
DEFAULT_CUTOFF = "2026-10-31T20:00:00+00:00"
LOOKBACKS = (180, 540, 1080, 2160)


def _sha256(payload: bytes) -> str:
    return hashlib.sha256(payload).hexdigest()


def _canonical_sha(value: Any) -> str:
    return _sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode())


def _percentile(values: list[float], probability: float) -> float:
    ordered = sorted(values)
    location = (len(ordered) - 1) * probability
    left = int(location)
    right = min(left + 1, len(ordered) - 1)
    weight = location - left
    return ordered[left] * (1.0 - weight) + ordered[right] * weight


def _load_frozen_source(
    *, s3: Any, bucket: str, manifest_key: str, cutoff: datetime,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    manifest_bytes = s3.get_object(Bucket=bucket, Key=manifest_key)["Body"].read()
    manifest = json.loads(manifest_bytes)
    if manifest.get("schema_version") != "emergenzix-market-candle-v2":
        raise ValueError("unexpected market-data schema")
    if manifest.get("symbol") != "BTC/USDT" or manifest.get("market") != "spot":
        raise ValueError("manifest is not Binance spot BTCUSDT")

    selected = sorted(
        (
            item for item in manifest["objects"]
            if item.get("timeframe") == "4h"
            and datetime.fromisoformat(item["last_at"]) <= cutoff
        ),
        key=lambda item: item["first_at"],
    )
    if not selected:
        raise ValueError("no complete 4h objects at the cutoff")

    bars: list[dict[str, Any]] = []
    for item in selected:
        payload = s3.get_object(Bucket=bucket, Key=item["key"])["Body"].read()
        if _sha256(payload) != item["sha256"]:
            raise ValueError(f"Parquet checksum mismatch: {item['key']}")
        for row in pq.read_table(io.BytesIO(payload)).to_pylist():
            if row["timestamp"] <= cutoff and row["is_closed"] and not row["is_imputed"]:
                bars.append(row)
    bars.sort(key=lambda row: row["timestamp"])
    if not bars or bars[-1]["timestamp"] != cutoff:
        raise ValueError("frozen source does not end exactly at the declared cutoff")

    object_evidence = [
        {key: item[key] for key in ("key", "sha256", "rows", "first_at", "last_at")}
        for item in selected
    ]
    evidence = {
        "bucket": bucket,
        "manifest_key": manifest_key,
        "manifest_sha256": _sha256(manifest_bytes),
        "snapshot_id": manifest["snapshot_id"],
        "schema_version": manifest["schema_version"],
        "symbol": manifest["symbol"],
        "market": manifest["market"],
        "timeframe": "4h",
        "cutoff_inclusive": cutoff.isoformat(),
        "rows": len(bars),
        "first_at": bars[0]["timestamp"].isoformat(),
        "last_at": bars[-1]["timestamp"].isoformat(),
        "objects": object_evidence,
        "objects_aggregate_sha256": _canonical_sha(object_evidence),
    }
    evidence["frozen_source_id"] = _canonical_sha(evidence)
    return bars, evidence


def _synthetic_bars(source: list[dict[str, Any]], indices: tuple[int, ...]):
    """Rebuild a continuous path from sampled within-bar OHLC geometry."""
    previous_close = 10_000.0
    start = datetime(2030, 1, 1, tzinfo=timezone.utc)
    result = []
    for output_index, source_index in enumerate(indices):
        item = source[source_index]
        source_open = float(item["open"])
        open_price = previous_close
        close_price = open_price * float(item["close"]) / source_open
        result.append(SimpleNamespace(
            timestamp=start + timedelta(hours=4 * output_index),
            open=open_price,
            high=open_price * float(item["high"]) / source_open,
            low=open_price * float(item["low"]) / source_open,
            close=close_price,
            volume=float(item["base_volume"]),
        ))
        previous_close = close_price
    return result


def _summary(rows: list[dict[str, Any]]) -> list[dict[str, Any]]:
    summaries = []
    for lookback in LOOKBACKS:
        group = [item for item in rows if item["lookback_bars"] == lookback]
        returns = [float(item["total_return_pct"]) for item in group]
        drawdowns = [float(item["max_drawdown_pct"]) for item in group]
        summaries.append({
            "lookback_bars": lookback,
            "paths": len(group),
            "return_p05_pct": round(_percentile(returns, 0.05), 6),
            "return_p25_pct": round(_percentile(returns, 0.25), 6),
            "return_median_pct": round(_percentile(returns, 0.50), 6),
            "return_p75_pct": round(_percentile(returns, 0.75), 6),
            "return_p95_pct": round(_percentile(returns, 0.95), 6),
            "positive_path_rate_pct": round(100 * sum(v > 0 for v in returns) / len(returns), 6),
            "loss_50_path_rate_pct": round(100 * sum(v <= -50 for v in returns) / len(returns), 6),
            "median_max_drawdown_pct": round(_percentile(drawdowns, 0.50), 6),
            "p95_max_drawdown_pct": round(_percentile(drawdowns, 0.95), 6),
        })
    return summaries


def _write_svg(path: Path, summaries: list[dict[str, Any]]) -> None:
    width, height = 1080, 560
    all_values = [float(item[key]) for item in summaries for key in (
        "return_p05_pct", "return_p25_pct", "return_median_pct",
        "return_p75_pct", "return_p95_pct",
    )]
    low, high = min(all_values + [0]), max(all_values + [0])
    span = max(high - low, 1.0)
    x = lambda value: 230 + (float(value) - low) / span * 760
    parts = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}">',
        '<rect width="100%" height="100%" fill="#ffffff"/>',
        '<text x="70" y="62" font-family="Arial,sans-serif" font-size="27" font-weight="700" fill="#111827">TSMOM · Stationary Bootstrap 路径收益分布</text>',
        '<text x="70" y="94" font-family="Arial,sans-serif" font-size="15" fill="#64748b">线段 P05–P95 · 色块 P25–P75 · 圆点中位数</text>',
    ]
    zero_x = x(0)
    parts.append(f'<line x1="{zero_x:.1f}" y1="120" x2="{zero_x:.1f}" y2="475" stroke="#f97316" stroke-width="2" stroke-dasharray="6 6"/>')
    for index, item in enumerate(summaries):
        y = 165 + index * 90
        parts.extend([
            f'<text x="70" y="{y + 6}" font-family="Arial,sans-serif" font-size="18" font-weight="600" fill="#111827">{item["lookback_bars"]} bars</text>',
            f'<line x1="{x(item["return_p05_pct"]):.1f}" y1="{y}" x2="{x(item["return_p95_pct"]):.1f}" y2="{y}" stroke="#94a3b8" stroke-width="4"/>',
            f'<rect x="{x(item["return_p25_pct"]):.1f}" y="{y - 17}" width="{max(2, x(item["return_p75_pct"]) - x(item["return_p25_pct"])):.1f}" height="34" rx="10" fill="#dbeafe"/>',
            f'<circle cx="{x(item["return_median_pct"]):.1f}" cy="{y}" r="9" fill="#0284c7"/>',
            f'<text x="{x(item["return_median_pct"]) + 15:.1f}" y="{y - 24}" font-family="Arial,sans-serif" font-size="14" fill="#0369a1">median {item["return_median_pct"]:+.1f}%</text>',
        ])
    parts.extend([
        f'<text x="{x(low):.1f}" y="520" font-family="Arial,sans-serif" font-size="14" fill="#64748b">{low:.0f}%</text>',
        f'<text x="{x(high) - 35:.1f}" y="520" font-family="Arial,sans-serif" font-size="14" fill="#64748b">{high:.0f}%</text>',
        '</svg>',
    ])
    path.write_text("\n".join(parts), encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--bucket", default=DEFAULT_BUCKET)
    parser.add_argument("--manifest-key", default=DEFAULT_MANIFEST_KEY)
    parser.add_argument("--cutoff", default=DEFAULT_CUTOFF)
    parser.add_argument("--paths", type=int, default=256)
    parser.add_argument("--path-length", type=int, default=3000)
    parser.add_argument("--mean-block-length", type=float, default=42)
    parser.add_argument("--seed-base", type=int, default=20261105003)
    args = parser.parse_args()
    if args.paths < 2 or args.path_length <= max(LOOKBACKS) + 1:
        raise ValueError("experiment needs at least two paths and enough common evaluation bars")

    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    cutoff = datetime.fromisoformat(args.cutoff).astimezone(timezone.utc)
    s3 = boto3.client("s3", region_name="cn-northwest-1")
    source, source_evidence = _load_frozen_source(
        s3=s3, bucket=args.bucket, manifest_key=args.manifest_key, cutoff=cutoff,
    )
    frozen_path = output / "frozen-btcusdt-4h.parquet"
    pq.write_table(pa.Table.from_pylist(source), frozen_path, compression="zstd")
    source_evidence["local_frozen_asset"] = frozen_path.name
    source_evidence["local_frozen_asset_sha256"] = _sha256(frozen_path.read_bytes())
    (output / "input-manifest.json").write_text(
        json.dumps(source_evidence, indent=2, sort_keys=True), encoding="utf-8"
    )

    results: list[dict[str, Any]] = []
    path_evidence = []
    representative = None
    evaluation_start = max(LOOKBACKS) + 1
    for path_id in range(args.paths):
        seed = args.seed_base + path_id
        sample = stationary_bootstrap_indices(
            source_length=len(source), output_length=args.path_length,
            mean_block_length=args.mean_block_length, seed=seed,
            source_cutoff_index=len(source) - 1,
        )
        if representative is None:
            representative = sample.manifest()
        path_evidence.append({
            "path_id": path_id, "seed": seed,
            "provenance_sha256": sample.manifest_sha256(),
            "block_count": len(sample.blocks),
            "max_source_index": max(sample.indices),
        })
        bars = _synthetic_bars(source, sample.indices)
        for lookback in LOOKBACKS:
            result = run_time_series_momentum(
                bars, lookback_bars=lookback, initial_cash=10_000,
                fee_bps=10, slippage_bps=5,
                evaluation_start_index=evaluation_start,
            )
            results.append({
                "path_id": path_id, "seed": seed, "lookback_bars": lookback,
                "provenance_sha256": sample.manifest_sha256(),
                **{key: result[key] for key in (
                    "total_return_pct", "max_drawdown_pct", "number_of_trades",
                    "win_rate_pct", "fees_paid", "benchmark_return_pct",
                )},
            })

    summaries = _summary(results)
    config = {
        "execution_mode": "RESEARCH_ONLY",
        "order_permission": False,
        "experiment": "TSMOM_STATIONARY_BOOTSTRAP_PATH_DISTRIBUTION_V1",
        "algorithm": "stationary-bootstrap-v1",
        "paths": args.paths,
        "path_length_4h_bars": args.path_length,
        "mean_block_length_4h_bars": args.mean_block_length,
        "seed_base": args.seed_base,
        "lookback_bars": LOOKBACKS,
        "common_evaluation_start_index": evaluation_start,
        "fee_bps_per_side": 10,
        "slippage_bps_per_side": 5,
        "source": source_evidence,
    }
    config["configuration_sha256"] = _canonical_sha(config)
    payload = {"configuration": config, "summary": summaries, "paths": path_evidence}
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    (output / "representative-path-provenance.json").write_text(
        json.dumps(representative, indent=2), encoding="utf-8"
    )
    with (output / "path-results.csv").open("w", newline="", encoding="utf-8") as stream:
        writer = csv.DictWriter(stream, fieldnames=list(results[0]))
        writer.writeheader()
        writer.writerows(results)
    _write_svg(output / "return-distribution.svg", summaries)
    print(json.dumps({
        "output": str(output), "result_sha256": payload["result_sha256"],
        "frozen_source_id": source_evidence["frozen_source_id"],
        "summary": summaries,
    }, indent=2))


if __name__ == "__main__":
    main()
