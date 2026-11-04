#!/usr/bin/env python3
"""Evaluate one 10-synthetic plus 5-real EAMI evolution cycle."""

from __future__ import annotations

import argparse
import hashlib
import json
import sys
from pathlib import Path

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(REPOSITORY_ROOT / "backend"))

from emergenzix_api.eami_evolution_gate import assess_candidate  # noqa: E402
from emergenzix_api.research_memory import ResearchMemory  # noqa: E402


PARENTS = {
    "eami-g2-flow-drawdown-guard": "eami-g1-flow-persistence",
    "eami-g2-range-reversion-guard": "eami-g1-range-shield",
    "eami-g2-dual-horizon-consensus": "eami-g1-cost-aware",
    "nemt-v45": "nemt-v4b",
    "nemt-v46": "nemt-v4b",
}


def _load(paths: list[Path]) -> list[dict]:
    return [json.loads(path.read_text(encoding="utf-8")) for path in paths]


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cycle-id", required=True)
    parser.add_argument("--synthetic-summary", type=Path, action="append", required=True)
    parser.add_argument("--real-summary", type=Path, action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--research-root", type=Path)
    args = parser.parse_args()
    synthetic, real = _load(args.synthetic_summary), _load(args.real_summary)
    assessments = [
        assess_candidate(
            candidate=candidate, parent=parent,
            synthetic_summaries=synthetic, real_summaries=real,
        )
        for candidate, parent in PARENTS.items()
    ]
    report = {
        "protocol": "eami-strategy-evolution-cycle/v1",
        "cycle_id": args.cycle_id,
        "synthetic_rounds": len(synthetic), "real_rounds": len(real),
        "assessments": assessments,
        "retirement_rule": "Two consecutive PROBATION cycles are required before reviewed retirement.",
        "automatic_stage_change": False, "order_permission": False,
    }
    report["report_sha256"] = hashlib.sha256(json.dumps(
        report, sort_keys=True, separators=(",", ":"),
    ).encode()).hexdigest()
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    if args.research_root:
        memory = ResearchMemory(args.research_root)
        memory.record_simulation(
            run_id=args.cycle_id, run_kind="STRATEGY_EVOLUTION_CYCLE",
            engine="EAMI Evolution Gate", engine_version="1.0.0",
            artifact_paths=[*args.synthetic_summary, *args.real_summary, args.output],
            parameters={"required_synthetic_rounds": 10, "required_real_rounds": 5},
            metrics={"assessments": assessments}, status="COMPLETED",
            notes="Research ancestry recommendation only; no automatic stage or order permission.",
        )
    print(json.dumps(report, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
