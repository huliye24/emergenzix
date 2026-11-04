#!/usr/bin/env python3
"""Register aggregate synthetic-population evidence for each executed strategy."""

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
    parser.add_argument("--summary", type=Path, required=True)
    parser.add_argument("--dataset", type=Path, required=True)
    parser.add_argument("--results", type=Path, required=True)
    parser.add_argument("--engine-version", required=True)
    parser.add_argument("--run-label", default="synthetic-v1-1000")
    parser.add_argument("--run-kind", default="SYNTHETIC_MARKET_STRESS")
    parser.add_argument("--engine", default="EAMI Synthetic Market Generator")
    parser.add_argument("--notes", default="Research evidence only; no calibration or promotion claim.")
    args = parser.parse_args()
    summary = json.loads(args.summary.read_text(encoding="utf-8"))
    memory = ResearchMemory(args.root)
    records = []
    for strategy_id, metrics in summary["strategies"].items():
        records.append(memory.record_simulation(
            run_id=f"{args.run_label}-{strategy_id}",
            run_kind=args.run_kind,
            engine=args.engine,
            engine_version=args.engine_version,
            artifact_paths=[args.summary, args.dataset, args.results],
            parameters={
                "protocol": summary["protocol"], "episodes": summary["episodes"],
                "seed_base": summary["seed_base"], "seed_end": summary["seed_end"],
                "timeframe": summary["timeframe"],
                "warmup_bars": summary["warmup_bars_per_episode"],
                "evaluation_bars": summary["evaluation_bars_per_episode"],
                "profile_counts": summary["profile_counts"],
            },
            metrics=metrics, status="COMPLETED",
            notes=args.notes,
            strategy_id=strategy_id, strategy_version="1.0.0",
            dataset_ref=summary["dataset_sha256"],
            initial_cash=summary["initial_cash"],
        ))
    print(json.dumps({
        "registered": len(records), "verification": memory.verify(),
        "order_permission": False, "automatic_promotion": False,
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
