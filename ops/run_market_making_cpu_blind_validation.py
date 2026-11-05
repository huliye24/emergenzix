#!/usr/bin/env python3
"""CPU-only price-path validation for frozen market-making candidates."""

from __future__ import annotations

import argparse
import csv
import hashlib
import json
import math
import os
import statistics
import sys
from pathlib import Path
from typing import Any

import pyarrow.parquet as pq

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))

from emergenzix_api.evolution_campaign import canonical_sha256  # noqa: E402
from emergenzix_api.market_making_blind_validation import assess_market_maker  # noqa: E402
from emergenzix_api.market_making_simulation import (  # noqa: E402
    MarketMakingParameters, run_avellaneda_stoikov_path,
)


PARENT_ID = "avellaneda-stoikov-baseline-v1"
PARENT_PARAMETERS = {"risk_aversion_gamma": .35, "risk_horizon_steps": 48,
                     "minimum_spread_bps": 10.0, "max_inventory": 4}
SEEDS = tuple(31001 + index for index in range(16))
WINDOW_COUNT = 12
WINDOW_BARS = 720
MARKET_FILL_DECAY_KAPPA = 400.0
MARKET_BASE_INTENSITY = .35


def atomic_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(json.dumps(value, indent=2, sort_keys=True, default=str), encoding="utf-8")
    os.replace(temporary, path)


def file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for block in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def load_prices(path: Path) -> tuple[list[float], list[Any], str]:
    schema_names = pq.read_schema(path).names
    close_name = next((name for name in ("close", "Close", "close_price") if name in schema_names), None)
    time_name = next((name for name in ("open_time", "timestamp", "time", "datetime") if name in schema_names), None)
    if close_name is None or time_name is None:
        raise ValueError(f"required close/time columns missing from {schema_names}")
    table = pq.read_table(path, columns=[time_name, close_name])
    prices = [float(value) for value in table[close_name].to_pylist()]
    times = table[time_name].to_pylist()
    if len(prices) < WINDOW_BARS * 2 or any(not math.isfinite(value) or value <= 0 for value in prices):
        raise ValueError("price dataset is too short or contains invalid closes")
    return prices, times, time_name


def window_starts(length: int) -> list[int]:
    maximum = length - WINDOW_BARS
    return [round(index * maximum / (WINDOW_COUNT - 1)) for index in range(WINDOW_COUNT)]


def flow_proxy(prices: list[float]) -> list[float]:
    result = [0.0]
    returns: list[float] = []
    for index in range(1, len(prices)):
        value = math.log(prices[index] / prices[index - 1]); returns.append(value)
        sample = returns[max(0, len(returns) - 48):]
        volatility = statistics.stdev(sample) if len(sample) >= 2 else .001
        result.append(math.tanh(value / max(3 * volatility, 1e-6)))
    return result


def simulator_parameters(values: dict[str, Any]) -> MarketMakingParameters:
    return MarketMakingParameters(
        risk_aversion_gamma=float(values["risk_aversion_gamma"]),
        fill_decay_kappa=MARKET_FILL_DECAY_KAPPA,
        base_intensity=MARKET_BASE_INTENSITY,
        max_inventory=int(values["max_inventory"]),
        risk_horizon_steps=int(values["risk_horizon_steps"]),
        minimum_spread_bps=float(values["minimum_spread_bps"]),
    )


def summarize(rows: list[dict[str, Any]]) -> dict[str, float]:
    returns = [row["return"] for row in rows]
    sorted_returns = sorted(returns)
    p05 = sorted_returns[max(0, math.ceil(.05 * len(sorted_returns)) - 1)]
    window_medians = [statistics.median(row["return"] for row in rows if row["window"] == window)
                      for window in range(WINDOW_COUNT)]
    return {
        "median_return": statistics.median(returns),
        "p05_return": p05,
        "max_drawdown": max(row["max_drawdown"] for row in rows),
        "turnover": statistics.mean(row["turnover"] for row in rows),
        "profitable_window_rate": sum(value > 0 for value in window_medians) / WINDOW_COUNT,
        "active_path_rate": sum(row["fills"] >= 20 for row in rows) / len(rows),
        "inventory_breach_count": sum(row["max_absolute_inventory"] > row["max_inventory"] for row in rows),
    }


def write_csv(path: Path, rows: list[dict[str, Any]]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", newline="", encoding="utf-8") as handle:
        writer = csv.DictWriter(handle, fieldnames=list(rows[0]))
        writer.writeheader(); writer.writerows(rows)


def run(queue_path: Path, candidates_dir: Path, data_path: Path, output: Path) -> None:
    output.mkdir(parents=True, exist_ok=False)
    queue = json.loads(queue_path.read_text(encoding="utf-8"))
    if queue.get("status") != "AWAITING_CPU_BLIND_VALIDATION":
        raise ValueError("queue is not awaiting CPU validation")
    if queue.get("automatic_promotion") is not False or queue.get("order_permission") is not False:
        raise ValueError("queue permissions do not fail closed")
    packages: list[dict[str, Any]] = []
    for candidate_id in queue["candidate_packages"]:
        package = json.loads((candidates_dir / f"{candidate_id}.json").read_text(encoding="utf-8"))
        if package["candidate_id"] != candidate_id:
            raise ValueError("candidate package ID mismatch")
        packages.append(package)

    prices, times, time_column = load_prices(data_path)
    starts = window_starts(len(prices))
    definitions = [(PARENT_ID, PARENT_PARAMETERS)] + [
        (package["candidate_id"], package["parameters"]) for package in packages
    ]
    path_rows: list[dict[str, Any]] = []
    for candidate_id, parameters in definitions:
        for window, start in enumerate(starts):
            path = prices[start:start + WINDOW_BARS]
            flow = flow_proxy(path)
            for seed in SEEDS:
                result = run_avellaneda_stoikov_path(
                    path, parameters=simulator_parameters(parameters), seed=seed,
                    flow_imbalance=flow,
                )
                path_rows.append({
                    "candidate_id": candidate_id, "window": window, "seed": seed,
                    "start": str(times[start]), "end": str(times[start + WINDOW_BARS - 1]),
                    "return": result["return"], "max_drawdown": result["max_drawdown"],
                    "turnover": result["turnover"], "fills": result["fills"],
                    "terminal_inventory": result["terminal_inventory"],
                    "max_absolute_inventory": result["max_absolute_inventory"],
                    "max_inventory": int(parameters["max_inventory"]),
                    "inventory_limit_hits": result["inventory_limit_hits"],
                    "adverse_selection_loss": result["adverse_selection_loss"],
                })
    metrics = {candidate_id: summarize([row for row in path_rows if row["candidate_id"] == candidate_id])
               for candidate_id, _ in definitions}
    parent = metrics[PARENT_ID]
    decisions = [{"candidate_id": package["candidate_id"],
                  "parameters": package["parameters"], "metrics": metrics[package["candidate_id"]],
                  "assessment": assess_market_maker(metrics[package["candidate_id"]], parent)}
                 for package in packages]
    report_body = {
        "schema_version": "emergenzix-as-cpu-price-path-validation-v1",
        "evidence_scope": "REAL_PRICE_PATH_WITH_SYNTHETIC_FILL_MODEL",
        "not_a_l2_backtest": True,
        "queue_export_id": queue["export_id"],
        "data": {"path": str(data_path), "sha256": file_sha256(data_path),
                 "rows": len(prices), "time_column": time_column,
                 "first": str(times[0]), "last": str(times[-1])},
        "design": {"window_count": WINDOW_COUNT, "window_bars": WINDOW_BARS,
                   "seeds_per_window": len(SEEDS), "seeds": list(SEEDS),
                   "market_fill_decay_kappa": MARKET_FILL_DECAY_KAPPA,
                   "market_base_intensity": MARKET_BASE_INTENSITY,
                   "fill_model": "synthetic-bernoulli-exponential-distance-v1"},
        "parent": {"candidate_id": PARENT_ID, "parameters": PARENT_PARAMETERS,
                   "metrics": parent},
        "candidates": decisions,
        "automatic_promotion": False,
        "order_permission": False,
    }
    report = {**report_body, "report_id": canonical_sha256(report_body)}
    atomic_json(output / "report.json", report)
    write_csv(output / "path-results.csv", path_rows)
    summary_rows = [{"candidate_id": PARENT_ID, **parent, "status": "PARENT"}] + [
        {"candidate_id": row["candidate_id"], **row["metrics"],
         "status": row["assessment"]["status"]} for row in decisions
    ]
    write_csv(output / "summary.csv", summary_rows)
    atomic_json(output / "state.json", {"status": "COMPLETED", "report_id": report["report_id"],
        "supported_count": sum(row["assessment"]["status"] == "CPU_BLIND_SUPPORTED" for row in decisions),
        "candidate_count": len(decisions), "automatic_promotion": False, "order_permission": False})


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--queue", type=Path, required=True)
    parser.add_argument("--candidates", type=Path, required=True)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args(); run(args.queue, args.candidates, args.data, args.output)


if __name__ == "__main__": main()
