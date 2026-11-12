#!/usr/bin/env python3
"""Independent CPU audit of a frozen TRAIN/VALID sequence-model result."""

from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
from pathlib import Path


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def audit(manifest: dict, report: dict, model_hash: str) -> dict:
    source_files = manifest.get("files", [])
    report_files = report.get("source_files", [])
    history = report.get("history", [])
    if (manifest.get("protocol") != "emergenzix-deep-market-train-valid-snapshot-v1" or
            manifest.get("file_count") != 30 or len(source_files) != 30 or
            manifest.get("test_files_copied") is not False or
            source_files != report_files or
            any(not row["name"].endswith(".parquet") or
                row["name"][8:15] >= "2026-09" for row in source_files) or
            report.get("protocol") != "emergenzix-deep-market-sequence-train-valid-v1" or
            report.get("mode") != "PAPER_RESEARCH" or
            report.get("data_partitions") != ["TRAIN", "VALID"] or
            report.get("test_accessed") is not False or
            report.get("automatic_promotion") is not False or
            report.get("position_permission") is not False or
            report.get("order_permission") is not False or
            report.get("source_collection_sha256") != manifest.get("collection_sha256") or
            report.get("model_sha256") != model_hash or
            report.get("train_examples", 0) < 50_000 or
            report.get("valid_examples", 0) < 10_000 or
            report.get("epochs_observed") != len(history) or
            not history or report.get("best_epoch") not in
                [row.get("epoch") for row in history]):
        raise ValueError("frozen model, partition, or provenance audit failed")
    valid_mae = float(report["best_valid_mae"])
    baseline = float(report["zero_forecast_valid_mae"])
    if (not math.isfinite(valid_mae) or not math.isfinite(baseline) or
            valid_mae < 0 or baseline <= 0 or
            abs(min(row["valid_mae"] for row in history) - valid_mae) > 1e-10):
        raise ValueError("validation metrics are inconsistent")
    return {"protocol": "emergenzix-deep-market-sequence-cpu-audit-v1",
            "source_collection_sha256": manifest["collection_sha256"],
            "model_sha256": model_hash, "train_examples": report["train_examples"],
            "valid_examples": report["valid_examples"],
            "epochs_observed": len(history), "best_epoch": report["best_epoch"],
            "best_valid_mae": valid_mae, "zero_forecast_valid_mae": baseline,
            "validation_improvement_fraction": 1 - valid_mae / baseline,
            "decision": "VALIDATION_GAIN_RESEARCH_ONLY" if valid_mae < baseline
                        else "NO_VALIDATION_GAIN",
            "test_accessed": False, "automatic_promotion": False,
            "order_permission": False}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--model", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    manifest = json.loads(args.manifest.read_text(encoding="utf-8"))
    report = json.loads(args.report.read_text(encoding="utf-8"))
    receipt = audit(manifest, report, sha256(args.model))
    receipt["manifest_file_sha256"] = sha256(args.manifest)
    receipt["report_file_sha256"] = sha256(args.report)
    if args.output.exists():
        raise FileExistsError("CPU audit receipt already exists")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    temp = args.output.with_suffix(".tmp")
    temp.write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")
    os.replace(temp, args.output)
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
