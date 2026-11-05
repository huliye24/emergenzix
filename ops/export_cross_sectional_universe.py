"""Freeze an aligned BTC/ETH/BNB 4h universe from pinned S3 manifests."""

from __future__ import annotations

import argparse
from datetime import datetime, timezone
import hashlib
import io
import json
from pathlib import Path

import boto3
import pyarrow as pa
import pyarrow.parquet as pq


BUCKET = "emergenzix-research-382309211832-cn-northwest-1-an"
MANIFESTS = {
    "BTCUSDT": "market-data/v2/manifests/snapshot=63e9655d2c58f2eafb040b0de08d895f542b2332b44e8fc4ff21cd219b3b2c70/manifest.json",
    "ETHUSDT": "market-data/v2/manifests/snapshot=ebe4a4e7b1512673cafc2c9eeb368a6acf417607d8d0ee7099946c6399534491/manifest.json",
    "BNBUSDT": "market-data/v2/manifests/snapshot=4861dff7aa031423ec0da9bc69472058a6dea64bf427b3b3c7e473c0110ad6b5/manifest.json",
}
DEFAULT_CUTOFF = "2026-10-31T20:00:00+00:00"


def _sha(payload: bytes) -> str:
    return hashlib.sha256(payload).hexdigest()


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--cutoff", default=DEFAULT_CUTOFF)
    args = parser.parse_args()
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    cutoff = datetime.fromisoformat(args.cutoff).astimezone(timezone.utc)
    s3 = boto3.client("s3", region_name="cn-northwest-1")
    by_symbol, evidence = {}, {}
    for symbol, manifest_key in MANIFESTS.items():
        manifest_bytes = s3.get_object(Bucket=BUCKET, Key=manifest_key)["Body"].read()
        manifest = json.loads(manifest_bytes)
        selected = sorted((item for item in manifest["objects"]
                           if item.get("timeframe") == "4h"
                           and datetime.fromisoformat(item["last_at"]) <= cutoff),
                          key=lambda item: item["first_at"])
        rows, objects = [], []
        for item in selected:
            payload = s3.get_object(Bucket=BUCKET, Key=item["key"])["Body"].read()
            if _sha(payload) != item["sha256"]:
                raise ValueError(f"object checksum mismatch: {symbol}")
            objects.append({key: item[key] for key in ("key", "sha256", "rows")})
            for row in pq.read_table(io.BytesIO(payload)).to_pylist():
                if row["timestamp"] <= cutoff and row["is_closed"] and not row["is_imputed"]:
                    rows.append(row)
        by_symbol[symbol] = {row["timestamp"]: row for row in rows}
        evidence[symbol] = {
            "manifest_key": manifest_key, "manifest_sha256": _sha(manifest_bytes),
            "snapshot_id": manifest["snapshot_id"], "selected_objects": objects,
        }
    common = sorted(set.intersection(*(set(rows) for rows in by_symbol.values())))
    if len(common) < 10_000 or common[-1] != cutoff:
        raise ValueError("aligned universe is incomplete at the cutoff")
    frozen = []
    for timestamp in common:
        for symbol in sorted(by_symbol):
            row = by_symbol[symbol][timestamp]
            frozen.append({
                "symbol": symbol, "timestamp": timestamp,
                "open": float(row["open"]), "high": float(row["high"]),
                "low": float(row["low"]), "close": float(row["close"]),
                "volume": float(row["base_volume"]),
            })
    asset = output / "btc-eth-bnb-4h-aligned.parquet"
    pq.write_table(pa.Table.from_pylist(frozen), asset, compression="zstd")
    manifest = {
        "schema_version": "emergenzix-cross-sectional-universe/v1",
        "symbols": sorted(by_symbol), "cutoff_inclusive": cutoff.isoformat(),
        "aligned_timestamps": len(common), "first_at": common[0].isoformat(),
        "last_at": common[-1].isoformat(), "source": evidence,
        "asset": asset.name, "asset_sha256": _sha(asset.read_bytes()),
        "point_in_time_membership": False, "order_permission": False,
    }
    manifest["record_sha256"] = _sha(json.dumps(
        manifest, sort_keys=True, separators=(",", ":")
    ).encode())
    (output / "manifest.json").write_text(json.dumps(manifest, indent=2), encoding="utf-8")
    print(json.dumps({"asset": str(asset), "asset_sha256": manifest["asset_sha256"],
                      "aligned_timestamps": len(common)}))


if __name__ == "__main__":
    main()
