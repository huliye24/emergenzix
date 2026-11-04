#!/usr/bin/env python3
"""Evaluate descendants against retained parents and classic controls."""

from __future__ import annotations

import argparse
import hashlib
import json
import sys
from pathlib import Path

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(REPOSITORY_ROOT / "backend"))

from emergenzix_api.eami_evolution_gate import assess_fixed_regime_candidate  # noqa: E402
from emergenzix_api.research_memory import ResearchMemory  # noqa: E402


PARENTS = {
    "eami-g2-flow-drawdown-guard": "eami-g1-flow-persistence",
    "eami-g2-range-reversion-guard": "eami-g1-range-shield",
    "eami-g2-dual-horizon-consensus": "eami-g1-cost-aware",
    "nemt-v45": "nemt-v4b",
    "nemt-v46": "nemt-v4b",
}


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--run-id", required=True)
    parser.add_argument("--summary", type=Path, action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--research-root", type=Path)
    args = parser.parse_args()
    summaries = [json.loads(path.read_text(encoding="utf-8")) for path in args.summary]
    assessments = [
        assess_fixed_regime_candidate(
            candidate=candidate, parent=parent, summaries=summaries,
        )
        for candidate, parent in PARENTS.items()
    ]
    report = {
        "protocol": "eami-fixed-six-regime-ancestry/v1",
        "run_id": args.run_id, "rounds": len(summaries),
        "classic_references": [
            "base-turtle-trend", "base-dual-ma-trend",
            "classic-macd-12-26-9", "classic-bollinger-mean-reversion",
        ],
        "assessments": assessments,
        "parent_retention": "Parents remain immutable and reusable regardless of descendant outcome.",
        "automatic_stage_change": False, "order_permission": False,
    }
    report["report_sha256"] = hashlib.sha256(json.dumps(
        report, sort_keys=True, separators=(",", ":"),
    ).encode()).hexdigest()
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    if args.research_root:
        ResearchMemory(args.research_root).record_simulation(
            run_id=args.run_id, run_kind="FIXED_REGIME_ANCESTRY_ASSESSMENT",
            engine="EAMI Fixed Six Regime Gate", engine_version="1.0.0",
            artifact_paths=[*args.summary, args.output],
            parameters={"regimes": 6, "bars_per_regime": 3000},
            metrics={"assessments": assessments}, status="COMPLETED",
            notes="Parent-retaining research ancestry assessment; no automatic stage or order permission.",
        )
    print(json.dumps(report, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
