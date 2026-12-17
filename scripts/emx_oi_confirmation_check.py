"""Readiness check for OI confirmation; reads append-only ledger, no network/orders."""
from __future__ import annotations

import argparse
import json
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emx_kernel.longterm.oi_confirmation import oi_change_pct  # noqa: E402
from emx_kernel.ledger import EventLedger  # noqa: E402


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--ledger", default=str(ROOT / "data/research/emx-derivatives-ledger.jsonl"))
    args = ap.parse_args()
    ledger = EventLedger(args.ledger)
    by = defaultdict(list)
    for ev in ledger.events:
        if ev.kind == "DERIVATIVE_SNAPSHOT":
            by[ev.payload["symbol"]].append(ev.payload)
    result = {}
    for symbol, snaps in sorted(by.items()):
        snaps.sort(key=lambda s: int(s["ts"]))
        if len(snaps) >= 4:
            change = oi_change_pct(snaps[-1], snaps[-4])
        else:
            change = None
        result[symbol] = {
            "snapshots": len(snaps), "enough_for_15m_confirmation": len(snaps) >= 4,
            "latest_ts": snaps[-1]["ts"] if snaps else None,
            "latest_oi_change_pct": round(change, 6) if change is not None else None,
        }
    print(json.dumps(result, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
