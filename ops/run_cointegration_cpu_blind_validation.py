#!/usr/bin/env python3
"""Validate frozen GPU pair candidates on CPU-only historical windows."""

from __future__ import annotations

import argparse
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
from statistics import median
import sys
from types import SimpleNamespace

import pyarrow.parquet as pq

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))

from emergenzix_api.cointegration_blind_validation import assess_against_parent  # noqa: E402
from emergenzix_api.cointegration_pairs import run_cointegration_pair  # noqa: E402
from emergenzix_api.evolution_campaign import canonical_sha256  # noqa: E402


PARENT = {"regression_bars": 540, "entry_z": 2.0, "exit_z": .5}
TEST_BARS = 1080
WINDOWS = 4


def percentile(values: list[float], quantile: float) -> float:
    ordered = sorted(values); position = (len(ordered) - 1) * quantile
    lower = int(position); upper = min(lower + 1, len(ordered) - 1); weight = position - lower
    return ordered[lower] * (1 - weight) + ordered[upper] * weight


def summary(rows: list[dict[str, float]]) -> dict[str, float]:
    returns = [row["total_return_pct"] / 100 for row in rows]
    return {"median_return": median(returns), "p05_return": percentile(returns, .05),
            "max_drawdown": max(row["max_drawdown_pct"] / 100 for row in rows),
            "turnover": sum(row["turnover"] for row in rows) / len(rows),
            "profitable_window_rate": sum(value > 0 for value in returns) / len(returns)}


def load_pair(asset: Path, manifest_path: Path):
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    observed = hashlib.sha256(asset.read_bytes()).hexdigest()
    if observed != manifest.get("asset_sha256"):
        raise ValueError("hidden CPU asset checksum mismatch")
    grouped = {}
    for row in pq.read_table(asset).to_pylist():
        grouped.setdefault(row["symbol"], []).append(SimpleNamespace(**{
            key: row[key] for key in ("timestamp", "open", "high", "low", "close", "volume")
        }))
    left, right = grouped["BTCUSDT"], grouped["ETHUSDT"]
    if len(left) != len(right): raise ValueError("hidden pair is not aligned")
    return left, right, observed


def evaluate_windows(left, right, parameters):
    warmup = int(parameters["regression_bars"]) + 1
    required = warmup + WINDOWS * TEST_BARS
    if len(left) < required: raise ValueError("hidden CPU history is too short")
    test_start = len(left) - WINDOWS * TEST_BARS
    rows = []
    for window in range(WINDOWS):
        end = test_start + (window + 1) * TEST_BARS
        start = test_start + window * TEST_BARS - warmup
        result = run_cointegration_pair(left[start:end], right[start:end],
            left_symbol="BTCUSDT", right_symbol="ETHUSDT",
            regression_bars=int(parameters["regression_bars"]),
            entry_z=float(parameters["entry_z"]), exit_z=float(parameters["exit_z"]),
            initial_cash=10_000, fee_bps=10, slippage_bps=5,
            evaluation_start_index=warmup)
        rows.append({"window": window + 1,
            "start": left[start + warmup].timestamp.isoformat(),
            "end": left[end - 1].timestamp.isoformat(),
            "total_return_pct": result["total_return_pct"],
            "max_drawdown_pct": result["max_drawdown_pct"],
            "turnover": result["turnover"], "rebalance_count": result["rebalance_count"]})
    return rows


def main() -> None:
    parser = argparse.ArgumentParser(); parser.add_argument("--queue-dir", type=Path, required=True)
    parser.add_argument("--input", type=Path, required=True); parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True); args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=False)
    queue = json.loads((args.queue_dir / "cpu-blind-validation-queue.json").read_text())
    if queue["status"] != "AWAITING_CPU_BLIND_VALIDATION" or queue["automatic_promotion"] is not False:
        raise ValueError("queue is not eligible for CPU blind validation")
    left, right, asset_sha = load_pair(args.input, args.manifest)
    parent_rows = evaluate_windows(left, right, PARENT); parent_summary = summary(parent_rows)
    results = []
    for candidate_id in queue["candidate_packages"]:
        package = json.loads((args.queue_dir / "candidate-packages" / f"{candidate_id}.json").read_text())
        body = {key: value for key, value in package.items() if key != "candidate_id"}
        if canonical_sha256(body) != candidate_id: raise ValueError("candidate package hash mismatch")
        if package["order_permission"] is not False or not package["qualification"].get("eligible_for_cpu_blind_validation"):
            raise ValueError("candidate package is not eligible")
        rows = evaluate_windows(left, right, package["parameters"]); candidate_summary = summary(rows)
        results.append({"candidate_id": candidate_id, "parameters": package["parameters"],
            "windows": rows, "summary": candidate_summary,
            "decision": assess_against_parent(candidate_summary, parent_summary)})
    payload = {"schema_version": "emergenzix-cointegration-cpu-blind-validation-v1",
        "observed_at": datetime.now(timezone.utc).isoformat(), "hidden_asset_sha256": asset_sha,
        "hidden_asset_disclosed_to_gpu": False, "parent": {"parameters": PARENT,
            "windows": parent_rows, "summary": parent_summary}, "candidates": results,
        "automatic_promotion": False, "order_permission": False}
    payload["result_sha256"] = canonical_sha256(payload)
    (args.output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    print(json.dumps({"result_sha256": payload["result_sha256"],
        "supported": sum(r["decision"]["status"] == "CPU_BLIND_SUPPORTED" for r in results),
        "rejected": sum(r["decision"]["status"] == "CPU_BLIND_REJECTED" for r in results)}))


if __name__ == "__main__": main()
