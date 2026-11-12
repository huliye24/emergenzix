#!/usr/bin/env python3
"""Independent CPU audit of the gap-aware long-history Transformer run."""

from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
from pathlib import Path

COLLECTION = "75caecf9b47684eb34453a11878e5143f7fb02204835ef84958e224778138146"
SYMBOLS = ("btcusdt", "ethusdt", "bnbusdt")
MONTHS = tuple(f"{year}-{month:02d}" for year in range(2020, 2027)
               for month in range(1, 13)
               if "2020-01" <= f"{year}-{month:02d}" <= "2026-08")


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def check_data(root: Path, manifest: dict) -> None:
    expected_names = {f"{symbol}-{month}.parquet" for symbol in SYMBOLS
                      for month in MONTHS}
    files = manifest.get("files", [])
    if ({row["name"] for row in files} != expected_names or
            {path.name for path in root.glob("*.parquet")} != expected_names):
        raise ValueError("CPU snapshot file set or partition mismatch")
    digest = hashlib.sha256()
    for row in sorted(files, key=lambda item: item["name"]):
        if sha256(root / row["name"]) != row["sha256"]:
            raise ValueError("CPU snapshot file hash mismatch")
        digest.update(f"{row['sha256']}  {row['name']}\n".encode())
    if digest.hexdigest() != manifest.get("collection_sha256"):
        raise ValueError("CPU collection hash mismatch")


def audit(manifest: dict, report: dict, model_hash: str) -> dict:
    files = manifest.get("files", [])
    report_files = report.get("source_files", [])
    history = report.get("history", [])
    expected = [{"name": row["name"], "sha256": row["sha256"]} for row in files]
    gaps = manifest.get("within_month_gaps", 0) + sum(
        manifest.get("boundary_gaps", {}).values())
    if (manifest.get("protocol") != "emergenzix-long-market-train-valid-snapshot-v1" or
            manifest.get("mode") != "PAPER_RESEARCH" or
            manifest.get("file_count") != 240 or len(files) != 240 or
            manifest.get("rows", 0) < 600_000 or
            manifest.get("test_files_copied") is not False or
            manifest.get("end_month") != "2026-08" or
            manifest.get("collection_sha256") != COLLECTION or
            any(row["name"][8:15] > "2026-08" for row in files) or
            report.get("protocol") != "emergenzix-deep-market-sequence-long-train-valid-v2" or
            report.get("mode") != "PAPER_RESEARCH" or
            report.get("data_partitions") != ["TRAIN", "VALID"] or
            report.get("test_accessed") is not False or
            report.get("automatic_promotion") is not False or
            report.get("position_permission") is not False or
            report.get("order_permission") is not False or
            report.get("source_collection_sha256") != manifest.get("collection_sha256") or
            report_files != expected or
            report.get("model_sha256") != model_hash or
            report.get("architecture") != "transformer-6x192-8head-v2" or
            sum(report.get("metadata", {}).get("segment_counts", {}).values()) != gaps + 3 or
            report.get("train_examples", 0) < 500_000 or
            report.get("valid_examples", 0) < 50_000 or
            report.get("epochs_observed") != len(history) or
            not history or report.get("best_epoch") not in
                [row.get("epoch") for row in history]):
        raise ValueError("long-history partition or artifact provenance mismatch")
    mae = float(report["best_valid_mae"])
    baseline = float(report["zero_forecast_valid_mae"])
    if (not math.isfinite(mae) or not math.isfinite(baseline) or
            mae < 0 or baseline <= 0 or
            abs(mae - min(row["valid_mae"] for row in history)) > 1e-10):
        raise ValueError("long-history validation metrics mismatch")
    return {"protocol": "emergenzix-deep-market-long-cpu-audit-v1",
            "source_collection_sha256": manifest["collection_sha256"],
            "source_rows": manifest["rows"],
            "source_gap_count": gaps,
            "model_sha256": model_hash,
            "train_examples": report["train_examples"],
            "valid_examples": report["valid_examples"],
            "epochs_observed": len(history), "best_epoch": report["best_epoch"],
            "best_valid_mae": mae, "zero_forecast_valid_mae": baseline,
            "validation_improvement_fraction": 1 - mae / baseline,
            "decision": "VALIDATION_GAIN_RESEARCH_ONLY" if mae < baseline
                        else "NO_VALIDATION_GAIN",
            "test_accessed": False, "automatic_promotion": False,
            "order_permission": False}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--data-root", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--model", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    manifest = json.loads(args.manifest.read_text(encoding="utf-8"))
    report = json.loads(args.report.read_text(encoding="utf-8"))
    check_data(args.data_root, manifest)
    receipt = audit(manifest, report, sha256(args.model))
    receipt["manifest_file_sha256"] = sha256(args.manifest)
    receipt["report_file_sha256"] = sha256(args.report)
    if args.output.exists():
        raise FileExistsError("CPU audit receipt already exists")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    temporary = args.output.with_suffix(".tmp")
    temporary.write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")
    os.replace(temporary, args.output)
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
