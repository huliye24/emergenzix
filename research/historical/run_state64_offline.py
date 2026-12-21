#!/usr/bin/env python3
"""Run the cached State64 breakout research offline on Kairos Testbed."""
from __future__ import annotations

import json
import sys
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path("/data/kairos-testbed")
sys.path.insert(0, str(ROOT / "work/research/historical"))
import state64_breakout_v2 as v2  # noqa: E402

CACHE = ROOT / "cache/state64/state64-cache.json"
OUT = ROOT / "reports"


def main() -> int:
    payload = json.loads(CACHE.read_text(encoding="utf-8"))
    data = {
        symbol: (item["h4"], item["d1"])
        for symbol, item in payload["data"].items()
    }
    runs = {}
    for name, start, end in (
        ("train", "2022-01-01", "2024-12-31"),
        ("oos", "2025-01-01", "2026-12-20"),
    ):
        start_ms = int(datetime.fromisoformat(start).replace(tzinfo=UTC).timestamp() * 1000)
        end_ms = int(datetime.fromisoformat(end).replace(tzinfo=UTC).timestamp() * 1000)
        result = v2.simulate(data, start_ms, end_ms, None)
        runs[name] = result
        print(json.dumps({
            "name": name,
            "trades": result["trades"],
            "wins": result["wins"],
            "losses": result["losses"],
            "net_pnl": result["net_pnl"],
            "profit_factor": result["profit_factor"],
            "halted": result["halted"],
            "states": result["states"],
        }, ensure_ascii=False))
    OUT.mkdir(parents=True, exist_ok=True)
    stamp = datetime.now(UTC).strftime("%Y%m%dT%H%M%SZ")
    path = OUT / f"state64-offline-{stamp}.json"
    path.write_text(json.dumps({
        "run_at": datetime.now(UTC).isoformat(),
        "strategy": "state64_breakout_v2",
        "cache": str(CACHE),
        "cache_start": payload.get("start"),
        "cache_end": payload.get("end"),
        "runs": runs,
    }, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    print("OUT", path)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
