"""Confirm the screened TSMOM family on frozen six-state and BTC paths."""

from __future__ import annotations

import argparse
import csv
from datetime import datetime, timedelta, timezone
import gzip
import hashlib
import json
from pathlib import Path
import statistics
from types import SimpleNamespace
from typing import Any

import pyarrow.parquet as pq

from emergenzix_api.stationary_bootstrap import stationary_bootstrap_indices
from emergenzix_api.tsmom_family import run_tsmom_family


SIX_STATE_SHA256 = "ce0bd49d6a6a50924df0236b1d3ad304274042a533c1cff463c5d774d991a007"
BTC_SOURCE_SHA256 = "7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f"
VARIANTS = (
    "tsmom-parent-540-long-cash",
    "tsmom-range-gate-540",
    "tsmom-range-vol15-540",
)
EVALUATION_START = 2161


def _file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _canonical_sha(value: Any) -> str:
    return hashlib.sha256(
        json.dumps(value, sort_keys=True, separators=(",", ":")).encode()
    ).hexdigest()


def _bars(items: list[dict[str, Any]]) -> list[SimpleNamespace]:
    return [SimpleNamespace(
        timestamp=(datetime.fromisoformat(item["timestamp"])
                   if isinstance(item["timestamp"], str) else item["timestamp"]),
        open=float(item["open"]), high=float(item["high"]),
        low=float(item["low"]), close=float(item["close"]),
        volume=float(item.get("volume", item.get("base_volume", 0))),
    ) for item in items]


def _synthetic_btc(source: list[dict[str, Any]], indices: tuple[int, ...]):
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


def _aggregate(rows: list[dict[str, Any]]) -> dict[str, Any]:
    returns = sorted(float(row["total_return_pct"]) for row in rows)
    drawdowns = sorted(float(row["max_drawdown_pct"]) for row in rows)

    def percentile(values: list[float], probability: float) -> float:
        position = (len(values) - 1) * probability
        left = int(position)
        right = min(left + 1, len(values) - 1)
        weight = position - left
        return values[left] * (1 - weight) + values[right] * weight

    return {
        "runs": len(rows),
        "profitable_rate_pct": round(100 * sum(value > 0 for value in returns) / len(returns), 6),
        "mean_return_pct": round(statistics.fmean(returns), 6),
        "median_return_pct": round(percentile(returns, 0.5), 6),
        "p05_return_pct": round(percentile(returns, 0.05), 6),
        "worst_return_pct": round(returns[0], 6),
        "median_max_drawdown_pct": round(percentile(drawdowns, 0.5), 6),
        "p95_max_drawdown_pct": round(percentile(drawdowns, 0.95), 6),
    }


def _evaluate(bars, *, variant: str) -> dict[str, Any]:
    result = run_tsmom_family(
        bars, variant=variant, initial_cash=10_000,
        fee_bps=10, slippage_bps=5,
        evaluation_start_index=EVALUATION_START,
    )
    return {key: result[key] for key in (
        "total_return_pct", "max_drawdown_pct", "fees_paid",
        "slippage_paid", "turnover", "rebalance_count",
        "mean_absolute_exposure",
    )}


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--six-state", type=Path, required=True)
    parser.add_argument("--btc-source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--laboratory", choices=("both", "six-state", "bootstrap"), default="both")
    args = parser.parse_args()
    if _file_sha256(args.six_state) != SIX_STATE_SHA256:
        raise ValueError("six-state input is not the frozen asset")
    if _file_sha256(args.btc_source) != BTC_SOURCE_SHA256:
        raise ValueError("BTC input is not the frozen asset")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    rows: list[dict[str, Any]] = []

    laboratories = []
    if args.laboratory in {"both", "six-state"}:
        laboratories.append("FIXED_SIX_STATE")
        with gzip.open(args.six_state, "rt", encoding="utf-8") as stream:
            episodes = [json.loads(line) for line in stream]
        if len(episodes) != 6 or {item["profile"] for item in episodes} != {
            "BULL_TREND", "BEAR_TREND", "RANGE_LOW_VOL", "VOLATILITY_EXPANSION",
            "CRASH_RECOVERY", "SQUEEZE_REVERSAL",
        }:
            raise ValueError("six-state protocol is incomplete")
        for episode in episodes:
            unsigned = {key: value for key, value in episode.items() if key != "episode_sha256"}
            if _canonical_sha(unsigned) != episode["episode_sha256"]:
                raise ValueError("six-state episode checksum mismatch")
            episode_bars = _bars(episode["bars"])
            for variant in VARIANTS:
                rows.append({
                    "laboratory": "FIXED_SIX_STATE", "path_id": episode["episode_index"],
                    "path_sha256": episode["episode_sha256"], "profile": episode["profile"],
                    "variant": variant, **_evaluate(episode_bars, variant=variant),
                })

    if args.laboratory in {"both", "bootstrap"}:
        laboratories.append("BTC_STATIONARY_BOOTSTRAP")
        source = pq.read_table(args.btc_source).to_pylist()
        if len(source) < 3000:
            raise ValueError("frozen BTC source is too short")
        for path_id in range(256):
            sample = stationary_bootstrap_indices(
                source_length=len(source), output_length=3000,
                mean_block_length=42, seed=20261105003 + path_id,
                source_cutoff_index=len(source) - 1,
            )
            path_bars = _synthetic_btc(source, sample.indices)
            for variant in VARIANTS:
                rows.append({
                    "laboratory": "BTC_STATIONARY_BOOTSTRAP", "path_id": path_id,
                    "path_sha256": sample.manifest_sha256(), "profile": "BTC_RESAMPLED",
                    "variant": variant, **_evaluate(path_bars, variant=variant),
                })

    summary = {
        laboratory: {
            variant: _aggregate([
                row for row in rows
                if row["laboratory"] == laboratory and row["variant"] == variant
            ])
            for variant in VARIANTS
        }
        for laboratory in laboratories
    }
    configuration = {
        "experiment": "TSMOM_FAMILY_CONFIRMATION_V1",
        "execution_mode": "RESEARCH_ONLY", "order_permission": False,
        "automatic_promotion": False, "variants": VARIANTS,
        "evaluation_start_index": EVALUATION_START,
        "fee_bps": 10, "slippage_bps": 5,
        "six_state_sha256": SIX_STATE_SHA256,
        "btc_source_sha256": BTC_SOURCE_SHA256,
        "bootstrap": {"paths": 256, "path_length": 3000,
                      "mean_block_length": 42, "seed_base": 20261105003},
    }
    if args.laboratory != "both":
        configuration["selected_laboratory"] = args.laboratory
    configuration["configuration_sha256"] = _canonical_sha(configuration)
    payload = {"configuration": configuration, "summary": summary}
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    with (output / "run-results.csv").open("w", newline="", encoding="utf-8") as stream:
        writer = csv.DictWriter(stream, fieldnames=list(rows[0]))
        writer.writeheader()
        writer.writerows(rows)
    print(json.dumps({"result_sha256": payload["result_sha256"], "summary": summary}))


if __name__ == "__main__":
    main()
