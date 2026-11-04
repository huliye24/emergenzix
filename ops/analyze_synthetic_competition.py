#!/usr/bin/env python3
"""Build a scenario matrix from immutable synthetic competition records."""

from __future__ import annotations

import argparse
import gzip
import json
import statistics
from collections import defaultdict
from pathlib import Path


def _metrics(values: list[tuple[float, float]]) -> dict[str, float | int]:
    returns = [item[0] for item in values]
    drawdowns = [item[1] for item in values]
    return {
        "episodes": len(values),
        "profitable_rate_pct": round(100 * sum(value > 0 for value in returns) / len(returns), 6),
        "mean_return_pct": round(statistics.fmean(returns), 6),
        "median_return_pct": round(statistics.median(returns), 6),
        "worst_return_pct": round(min(returns), 6),
        "mean_max_drawdown_pct": round(statistics.fmean(drawdowns), 6),
        "worst_max_drawdown_pct": round(max(drawdowns), 6),
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--results", type=Path, required=True)
    parser.add_argument("--summary", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    summary = json.loads(args.summary.read_text(encoding="utf-8"))
    grouped: dict[str, dict[str, list[tuple[float, float]]]] = defaultdict(lambda: defaultdict(list))
    records = 0
    with gzip.open(args.results, "rt", encoding="utf-8") as stream:
        for line in stream:
            row = json.loads(line)
            grouped[row["strategy_id"]][row["profile"]].append((
                float(row["metrics"]["total_return_pct"]),
                float(row["metrics"]["max_drawdown_pct"]),
            ))
            records += 1
    matrix = {
        strategy_id: {
            profile: _metrics(values)
            for profile, values in sorted(profiles.items())
        }
        for strategy_id, profiles in grouped.items()
    }
    output = {
        "protocol": "eami-synthetic-competition-scenario-matrix/v1",
        "source_summary_sha256": summary["summary_sha256"],
        "records": records,
        "strategies": len(matrix),
        "scenario_matrix": matrix,
        "automatic_promotion": False,
        "order_permission": False,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(output, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps({"records": records, "strategies": len(matrix), "output": str(args.output)}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
