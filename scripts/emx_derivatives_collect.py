"""Forward collector for Binance USD-M derivatives snapshots (no orders)."""
from __future__ import annotations

import argparse
import json
import sys
import time
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emx_kernel.ledger import EventLedger  # noqa: E402
from emx_kernel.longterm.derivatives import (  # noqa: E402
    append_backfill, append_snapshot, backfill_history, fetch_snapshot,
)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    ap.add_argument("--ledger", default=str(ROOT / "data/research/emx-derivatives-ledger.jsonl"))
    ap.add_argument("--interval", type=int, default=300)
    ap.add_argument("--depth-limit", type=int, default=100)
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--once", action="store_true")
    ap.add_argument("--backfill", action="store_true")
    ap.add_argument("--backfill-period", default="5m")
    args = ap.parse_args()
    ledger = EventLedger(args.ledger)
    symbols = [s.strip() for s in args.symbols.split(",") if s.strip()]
    with httpx.Client(proxy=args.proxy, timeout=30.0) as client:
        if args.backfill:
            ts = int(datetime.now(UTC).timestamp() * 1000)
            for symbol in symbols:
                rows = backfill_history(client, symbol, period=args.backfill_period, limit=500)
                append_backfill(ledger, rows, ts)
                print(symbol, "backfill", [r.get("kind") for r in rows], flush=True)
        while True:
            ts = int(datetime.now(UTC).timestamp() * 1000)
            for symbol in symbols:
                try:
                    snap = fetch_snapshot(client, symbol, ts=ts, depth_limit=args.depth_limit)
                    append_snapshot(ledger, snap)
                    print(symbol, json.dumps({
                        "ts": ts, "basis_pct": snap["basis_pct"],
                        "oi": snap["open_interest"]["openInterest"],
                        "errors": len(snap["errors"]),
                        "depth_imbalance": snap["depth_metrics"]["imbalance"],
                    }, ensure_ascii=False), flush=True)
                except Exception as exc:
                    ledger.append(ts=ts, kind="DERIVATIVE_COLLECT_ERROR",
                                  payload={"symbol": symbol, "error": repr(exc)[:300]})
                    print(symbol, "ERROR", repr(exc)[:160], flush=True)
            if args.once:
                return 0
            time.sleep(max(30, args.interval))


if __name__ == "__main__":
    raise SystemExit(main())
