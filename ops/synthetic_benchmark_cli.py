#!/usr/bin/env python3
"""Import and deterministically sample the EAMI synthetic market database."""

from __future__ import annotations

import argparse
import gzip
import json
import sys
from pathlib import Path

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(REPOSITORY_ROOT / "backend"))

from emergenzix_api.synthetic_benchmark_store import SyntheticBenchmarkStore  # noqa: E402


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--database", type=Path, required=True)
    commands = parser.add_subparsers(dest="command", required=True)
    import_parser = commands.add_parser("import")
    import_parser.add_argument("--source", type=Path, required=True)
    import_parser.add_argument("--batch-id", required=True)
    commands.add_parser("stats")
    sample_parser = commands.add_parser("sample")
    sample_parser.add_argument("--count", type=int, required=True)
    sample_parser.add_argument("--random-seed", type=int, required=True)
    sample_parser.add_argument("--profile", action="append", default=[])
    sample_parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    store = SyntheticBenchmarkStore(args.database)
    if args.command == "import":
        result = store.import_jsonl_gzip(args.source, batch_id=args.batch_id)
    elif args.command == "stats":
        result = store.stats()
    else:
        sample = store.sample(
            count=args.count, random_seed=args.random_seed, profiles=args.profile,
        )
        args.output.parent.mkdir(parents=True, exist_ok=True)
        with gzip.open(args.output, "wt", encoding="utf-8", newline="\n") as stream:
            for episode in sample.pop("episodes"):
                stream.write(json.dumps(episode, separators=(",", ":")) + "\n")
        manifest = args.output.with_suffix(args.output.suffix + ".manifest.json")
        manifest.write_text(json.dumps(sample, ensure_ascii=False, indent=2), encoding="utf-8")
        result = {**sample, "output": str(args.output), "manifest": str(manifest)}
    print(json.dumps(result, ensure_ascii=False, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
