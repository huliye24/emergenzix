#!/usr/bin/env python3
"""Write the immutable six-regime 3,000-bar EAMI benchmark suite."""

from __future__ import annotations

import argparse
import gzip
import json
import sys
from pathlib import Path

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(REPOSITORY_ROOT / "backend"))

from emergenzix_api.fixed_regime_benchmark import generate_fixed_suite  # noqa: E402


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seed-base", type=int, default=20261120)
    args = parser.parse_args()
    episodes = generate_fixed_suite(args.seed_base)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with gzip.open(args.output, "wt", encoding="utf-8", newline="\n") as stream:
        for episode in episodes:
            stream.write(json.dumps(episode, separators=(",", ":")) + "\n")
    print(json.dumps({
        "episodes": len(episodes), "bars_per_episode": 3000,
        "profiles": [item["profile"] for item in episodes],
        "order_permission": False,
    }))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
