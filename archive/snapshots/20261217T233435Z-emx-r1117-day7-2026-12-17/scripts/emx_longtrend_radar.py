"""Scan the long-term radar on historical 1D/4h data (no orders)."""
from __future__ import annotations

import argparse
import json
import sys
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_kernel.longterm.scanner import scan_radar  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
import httpx  # noqa: E402


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    ap.add_argument("--start", default="2020-01-01")
    ap.add_argument("--end", default="2024-12-31")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-longtrend-radar"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    start = datetime.fromisoformat(args.start).replace(tzinfo=UTC)
    end = datetime.fromisoformat(args.end).replace(tzinfo=UTC)
    start_ms, end_ms = int(start.timestamp() * 1000), int(end.timestamp() * 1000)
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    summaries = {}
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        for symbol in [s.strip() for s in args.symbols.split(",") if s.strip()]:
            h4 = fetch_klines(c, symbol, "4h", start_ms, end_ms)
            d1 = fetch_klines(c, symbol, "1d", start_ms, end_ms)
            r = scan_radar(h4, d1, symbol=symbol)
            summaries[symbol] = r.stats
            with (out / f"{symbol}-candidates.jsonl").open("w", encoding="utf-8") as f:
                for x in r.candidates:
                    f.write(json.dumps(x, ensure_ascii=False) + "\n")
            print(symbol, json.dumps(r.stats, ensure_ascii=False), flush=True)
    (out / "summary.json").write_text(json.dumps(summaries, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
