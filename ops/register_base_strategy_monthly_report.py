#!/usr/bin/env python3
"""Register every row of an EAMI base-strategy matrix in research memory."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(REPOSITORY_ROOT / "backend"))

from emergenzix_api.research_memory import ResearchMemory  # noqa: E402


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--engine-version", required=True)
    args = parser.parse_args()
    report = json.loads(args.report.read_text(encoding="utf-8"))
    memory = ResearchMemory(args.root)
    records = []
    period = report["evaluation_start"][:7].replace("-", "")
    for row in report["strategies"]:
        strategy_id = row["strategy_id"]
        records.append(memory.record_simulation(
            run_id=f"eami-base-{period}-{strategy_id}",
            run_kind="BASE_CATALOG_MONTHLY_MATRIX",
            engine="Emergenzix deterministic backtesting",
            engine_version=args.engine_version,
            artifact_paths=[args.report],
            parameters={
                "symbol": report["symbol"], "timeframe": report["timeframe"],
                "evaluation_start": report["evaluation_start"],
                "evaluation_end_exclusive": report["evaluation_end_exclusive"],
                "fee_bps_per_side": report["fee_bps_per_side"],
                "slippage_bps_per_side": report["slippage_bps_per_side"],
                "adapter_parameters": row.get("parameters", {}),
            },
            metrics=row.get("metrics", {}), status=row["status"],
            notes=row.get("reason", "completed fixed monthly simulation"),
            strategy_id=strategy_id, strategy_version="1.0.0",
            dataset_ref=report["dataset_sha256"],
            initial_cash=report["initial_cash"],
        ))
    print(json.dumps({
        "registered": len(records),
        "completed": sum(record["status"] == "COMPLETED" for record in records),
        "not_run": sum(record["status"] == "NOT_RUN" for record in records),
        "verification": memory.verify(),
    }, ensure_ascii=False, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
