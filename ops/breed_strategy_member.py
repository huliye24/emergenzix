#!/usr/bin/env python3
"""Create a deterministic two-parent strategy-member proposal."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(REPOSITORY_ROOT / "backend"))

from emergenzix_api.research_memory import ResearchMemory  # noqa: E402
from emergenzix_api.strategy_breeding import breed_member_proposal  # noqa: E402


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--research-root", type=Path, required=True)
    parser.add_argument("--parent-a", required=True)
    parser.add_argument("--parent-b", required=True)
    parser.add_argument("--child-member-id", required=True)
    parser.add_argument("--child-strategy-id", required=True)
    parser.add_argument("--child-strategy-version", required=True)
    parser.add_argument("--random-seed", type=int, required=True)
    mutation = parser.add_mutually_exclusive_group()
    mutation.add_argument("--mutation-json", default="{}")
    mutation.add_argument("--mutation-file", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--register", action="store_true")
    args = parser.parse_args()
    memory = ResearchMemory(args.research_root)
    mutation_overrides = (
        json.loads(args.mutation_file.read_text(encoding="utf-8"))
        if args.mutation_file else json.loads(args.mutation_json)
    )
    proposal = breed_member_proposal(
        parent_a=memory.get_population_member(args.parent_a),
        parent_b=memory.get_population_member(args.parent_b),
        child_member_id=args.child_member_id,
        child_strategy_id=args.child_strategy_id,
        child_strategy_version=args.child_strategy_version,
        random_seed=args.random_seed,
        mutation_overrides=mutation_overrides,
    )
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(proposal, ensure_ascii=False, indent=2), encoding="utf-8")
    result = {"proposal": proposal, "registered": False}
    if args.register:
        registration = dict(proposal)
        for field in ("proposal_sha256", "review_required", "automatic_promotion", "order_permission"):
            registration.pop(field, None)
        result["member"] = memory.register_population_member(registration)
        result["registered"] = True
    print(json.dumps(result, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
