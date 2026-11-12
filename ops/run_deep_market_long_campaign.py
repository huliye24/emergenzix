#!/usr/bin/env python3
"""Bounded, fail-closed cloud continuation for the frozen long-history model."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import subprocess
import sys
import time
from pathlib import Path


PROTOCOL = "emergenzix-deep-market-sequence-long-train-valid-v2"
COLLECTION = "75caecf9b47684eb34453a11878e5143f7fb02204835ef84958e224778138146"
SEEDS = tuple(range(2026111216, 2026111224))


def digest(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def validate_run(directory: Path, seed: int) -> dict:
    report_path = directory / "report.json"
    model_path = directory / "model.pt"
    report = json.loads(report_path.read_text(encoding="utf-8"))
    model_hash = digest(model_path)
    if (report.get("protocol") != PROTOCOL or
            report.get("mode") != "PAPER_RESEARCH" or
            report.get("data_partitions") != ["TRAIN", "VALID"] or
            report.get("source_collection_sha256") != COLLECTION or
            report.get("seed") != seed or
            report.get("model_sha256") != model_hash or
            report.get("test_accessed") is not False or
            report.get("automatic_promotion") is not False or
            report.get("position_permission") is not False or
            report.get("order_permission") is not False or
            report.get("train_examples", 0) < 500_000 or
            report.get("valid_examples", 0) < 50_000):
        raise ValueError("frozen run contract failed")
    baseline = float(report["zero_forecast_valid_mae"])
    mae = float(report["best_valid_mae"])
    if not (0 < baseline < 1 and 0 <= mae < 1):
        raise ValueError("invalid validation metric")
    return {"seed": seed, "model_sha256": model_hash,
            "report_sha256": digest(report_path),
            "best_epoch": report["best_epoch"],
            "epochs_observed": report["epochs_observed"],
            "valid_mae": mae, "zero_baseline_mae": baseline,
            "relative_mae_gain": 1 - mae / baseline}


def stop_reason(results: list[dict]) -> str | None:
    if len(results) < 4:
        return None
    gains = [row["relative_mae_gain"] for row in results]
    if max(gains) < 0.005:
        return "UPGRADE_REQUIRED_WEAK_VALIDATION_GAIN"
    if len(gains) >= 6 and max(gains[-3:]) <= max(gains[:-3]) + 0.002:
        return "UPGRADE_REQUIRED_DIMINISHING_GAIN"
    if len(results) == len(SEEDS):
        return "UPGRADE_REQUIRED_BUDGET_COMPLETE"
    return None


def write_status(path: Path, results: list[dict], status: str) -> None:
    payload = {"protocol": "emergenzix-deep-market-long-campaign-v1",
               "status": status, "planned_seeds": list(SEEDS),
               "completed_seeds": [row["seed"] for row in results],
               "source_collection_sha256": COLLECTION,
               "results": results, "metric": "VALID relative MAE vs zero forecast",
               "trading_return_measured": False, "test_accessed": False,
               "automatic_promotion": False, "order_permission": False}
    temp = path.with_suffix(".tmp")
    temp.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
    os.replace(temp, path)


def run(args: argparse.Namespace) -> None:
    if digest(args.trainer) != args.trainer_sha256:
        raise ValueError("frozen trainer hash mismatch")
    manifest = json.loads((args.data_root / "manifest.json").read_text(encoding="utf-8"))
    if (manifest.get("collection_sha256") != COLLECTION or
            manifest.get("file_count") != 240 or
            manifest.get("test_files_copied") is not False):
        raise ValueError("frozen TRAIN/VALID snapshot mismatch")
    status_path = args.output_root / "status.json"
    if args.output_root.exists():
        state = json.loads(status_path.read_text(encoding="utf-8"))
        if (state.get("status") != "WAITING_FOR_FIRST_RUN" or
                state.get("completed_seeds") or
                state.get("source_collection_sha256") != COLLECTION):
            raise FileExistsError("campaign output exists; manual review required")
    else:
        args.output_root.mkdir(parents=True)
    results: list[dict] = []
    first = args.first_run
    write_status(status_path, results, "WAITING_FOR_FIRST_RUN")
    deadline = time.monotonic() + args.wait_seconds
    while not (first / "report.json").exists():
        if time.monotonic() >= deadline:
            write_status(status_path, results, "FAILED_FIRST_RUN_TIMEOUT")
            raise TimeoutError("first run report did not arrive")
        time.sleep(min(30, max(1, deadline - time.monotonic())))
    try:
        results.append(validate_run(first, SEEDS[0]))
    except (OSError, ValueError, KeyError, TypeError):
        write_status(status_path, results, "FAILED_FIRST_RUN_ARTIFACT")
        raise
    write_status(status_path, results, "RUNNING")
    for seed in SEEDS[1:]:
        output = args.output_root / f"seed-{seed}"
        command = [sys.executable, str(args.trainer), "--data-root", str(args.data_root),
                   "--collection-sha256", COLLECTION, "--output", str(output),
                   "--seed", str(seed), "--epochs", "16", "--batch-size", "256"]
        try:
            with (args.output_root / f"seed-{seed}.log").open("x", encoding="utf-8") as log:
                completed = subprocess.run(command, stdout=log, stderr=subprocess.STDOUT,
                                           timeout=4 * 3600, check=False)
        except (OSError, subprocess.TimeoutExpired):
            write_status(status_path, results, "FAILED_TRAINING")
            raise
        if completed.returncode != 0:
            write_status(status_path, results, "FAILED_TRAINING")
            raise RuntimeError(f"seed {seed} failed with status {completed.returncode}")
        try:
            results.append(validate_run(output, seed))
        except (OSError, ValueError, KeyError, TypeError):
            write_status(status_path, results, "FAILED_ARTIFACT")
            raise
        reason = stop_reason(results)
        write_status(status_path, results, reason or "RUNNING")
        if reason:
            break


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trainer", required=True, type=Path)
    parser.add_argument("--trainer-sha256", required=True)
    parser.add_argument("--data-root", required=True, type=Path)
    parser.add_argument("--first-run", required=True, type=Path)
    parser.add_argument("--output-root", required=True, type=Path)
    parser.add_argument("--wait-seconds", type=int, default=24 * 3600)
    run(parser.parse_args())


if __name__ == "__main__":
    main()
