#!/usr/bin/env python3
"""Bounded GPU repeatability check for the frozen deep sequence experiment."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import subprocess
import sys
from pathlib import Path


def digest(path: Path) -> str:
    result = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            result.update(chunk)
    return result.hexdigest()


def run(args: argparse.Namespace) -> dict:
    if (len(args.seeds) != 4 or len(set(args.seeds)) != 4 or
            any(seed < 1 for seed in args.seeds)):
        raise ValueError("exactly four distinct positive seeds are required")
    if digest(args.trainer) != args.trainer_sha256:
        raise ValueError("frozen trainer changed")
    manifest = json.loads((args.data_root / "manifest.json").read_text())
    if (manifest.get("collection_sha256") != args.collection_sha256 or
            manifest.get("test_files_copied") is not False or
            manifest.get("file_count") != 30):
        raise ValueError("TRAIN/VALID input snapshot changed")
    args.output_root.mkdir(parents=True, exist_ok=True)
    results = []
    for seed in args.seeds:
        output = args.output_root / f"seed-{seed}"
        if output.exists():
            raise FileExistsError("existing seed output requires manual audit")
        command = [sys.executable, str(args.trainer), "--data-root", str(args.data_root),
                   "--collection-sha256", args.collection_sha256,
                   "--output", str(output), "--seed", str(seed),
                   "--epochs", "20", "--batch-size", "256"]
        with (args.output_root / f"seed-{seed}.log").open("x", encoding="utf-8") as log:
            subprocess.run(command, stdout=log, stderr=subprocess.STDOUT,
                           check=True, timeout=3600)
        report = json.loads((output / "report.json").read_text(encoding="utf-8"))
        model_hash = digest(output / "model.pt")
        if (report.get("seed") != seed or report.get("model_sha256") != model_hash or
                report.get("source_collection_sha256") != args.collection_sha256 or
                report.get("test_accessed") is not False or
                report.get("order_permission") is not False or
                report.get("automatic_promotion") is not False):
            raise ValueError("seed run failed frozen research contract")
        results.append({"seed": seed, "model_sha256": model_hash,
                        "report_file_sha256": digest(output / "report.json"),
                        "best_epoch": report["best_epoch"],
                        "best_valid_mae": report["best_valid_mae"],
                        "zero_forecast_valid_mae": report["zero_forecast_valid_mae"]})
        temp = args.output_root / "progress.json.tmp"
        temp.write_text(json.dumps({"completed": len(results), "planned": 4,
            "results": results, "test_accessed": False,
            "automatic_promotion": False, "order_permission": False}, indent=2) + "\n")
        os.replace(temp, args.output_root / "progress.json")
    summary = {"protocol": "emergenzix-deep-market-seed-stability-v1",
               "mode": "PAPER_RESEARCH", "partition": "TRAIN_VALID",
               "collection_sha256": args.collection_sha256,
               "trainer_sha256": args.trainer_sha256, "results": results,
               "test_accessed": False, "automatic_promotion": False,
               "order_permission": False}
    (args.output_root / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    return summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trainer", type=Path, required=True)
    parser.add_argument("--trainer-sha256", required=True)
    parser.add_argument("--data-root", type=Path, required=True)
    parser.add_argument("--collection-sha256", required=True)
    parser.add_argument("--output-root", type=Path, required=True)
    parser.add_argument("--seeds", type=int, nargs="+", required=True)
    args = parser.parse_args()
    print(json.dumps(run(args), indent=2))


if __name__ == "__main__":
    main()
