"""Run the screened TSMOM family through the frozen BTC CPCV tribunal."""

from __future__ import annotations

import argparse
import csv
from datetime import timezone
import hashlib
import json
import math
from pathlib import Path
from types import SimpleNamespace
from typing import Any

import pyarrow.parquet as pq

from emergenzix_api.overfitting_tribunal import judge_candidate_matrix
from emergenzix_api.tsmom_family import run_tsmom_family


EXPECTED_INPUT_SHA256 = "7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f"
VARIANTS = (
    "tsmom-parent-540-long-cash",
    "tsmom-range-gate-540",
    "tsmom-range-vol15-540",
)


def _sha256(payload: bytes) -> str:
    return hashlib.sha256(payload).hexdigest()


def _canonical_sha(value: Any) -> str:
    return _sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode())


def _load_bars(path: Path):
    payload = path.read_bytes()
    digest = _sha256(payload)
    if digest != EXPECTED_INPUT_SHA256:
        raise ValueError("input is not the frozen BTCUSDT asset")
    rows = pq.read_table(path).to_pylist()
    return [SimpleNamespace(
        timestamp=row["timestamp"].astimezone(timezone.utc),
        open=float(row["open"]), high=float(row["high"]),
        low=float(row["low"]), close=float(row["close"]),
        volume=float(row["base_volume"]),
    ) for row in rows], digest


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    bars, input_sha = _load_bars(args.input.resolve())
    matrix: dict[str, list[float]] = {}
    ledger = []
    for variant in VARIANTS:
        result = run_tsmom_family(
            bars, variant=variant, initial_cash=10_000,
            fee_bps=10, slippage_bps=5, evaluation_start_index=2161,
            include_equity_curve=True,
        )
        equity = [float(item["equity"]) for item in result["equity_curve"]]
        matrix[variant] = [math.log(right / left) for left, right in zip(equity, equity[1:])]
        ledger.append({
            "candidate": variant, "observations": len(matrix[variant]),
            "total_return_pct": result["total_return_pct"],
            "max_drawdown_pct": result["max_drawdown_pct"],
            "rebalance_count": result["rebalance_count"],
            "mean_absolute_exposure": result["mean_absolute_exposure"],
        })
    judgement = judge_candidate_matrix(
        matrix, group_count=12, purge_observations=1, embargo_fraction=0.01,
    )
    split_rows = judgement.pop("splits")
    configuration = {
        "experiment": "TSMOM_FAMILY_OVERFITTING_TRIBUNAL_V1",
        "execution_mode": "RESEARCH_ONLY", "order_permission": False,
        "automatic_promotion": False, "input_sha256": input_sha,
        "input_rows": len(bars), "input_first_at": bars[0].timestamp.isoformat(),
        "input_last_at": bars[-1].timestamp.isoformat(), "variants": VARIANTS,
        "common_evaluation_start_index": 2161,
        "groups": 12, "test_groups_per_split": 2,
        "purge_observations": 1, "embargo_fraction": 0.01,
        "thresholds_predeclared": judgement["thresholds"],
        "limitations": [
            "This is a relative selection-stability diagnostic, not proof of profitability",
            "SPA and Reality Check are not implemented",
            "Only the pre-screened parent and two descendants are submitted",
        ],
    }
    configuration["configuration_sha256"] = _canonical_sha(configuration)
    payload = {"configuration": configuration, "candidate_ledger": ledger,
               "judgement": judgement}
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    with (output / "cpcv-splits.csv").open("w", newline="", encoding="utf-8") as stream:
        writer = csv.DictWriter(stream, fieldnames=list(split_rows[0]))
        writer.writeheader()
        writer.writerows(split_rows)
    print(json.dumps({"result_sha256": payload["result_sha256"],
                      "candidate_ledger": ledger, "judgement": judgement}))


if __name__ == "__main__":
    main()
