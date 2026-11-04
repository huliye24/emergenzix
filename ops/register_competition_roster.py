#!/usr/bin/env python3
"""Idempotently register a competition roster and population ancestry."""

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
    parser.add_argument("--manifest", type=Path, required=True)
    args = parser.parse_args()
    payload = json.loads(args.manifest.read_text(encoding="utf-8"))
    memory = ResearchMemory(args.root)
    strategies = [memory.register_strategy_payload(item) for item in payload["strategies"]]
    members = [memory.register_population_member(item) for item in payload["population_members"]]
    print(json.dumps({
        "roster_id": payload["roster_id"], "strategies_registered": len(strategies),
        "members_registered": len(members), "verification": memory.verify(),
        "automatic_promotion": False, "order_permission": False,
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
