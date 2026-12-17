"""H2: long-horizon trend with 1D-flip exit only (no 4h-flip exit).

Fresh holdout: 2025-01-01 onward was not used by H1 (2020-2024).
Research only; no orders/no engine.
"""
from __future__ import annotations

import argparse
import json
import sys
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_kernel.longterm.research import LongTermConfig, run_h1  # noqa: E402
from emx_longtrend_h1 import fetch_funding, fetch_klines  # noqa: E402

import httpx  # noqa: E402


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    ap.add_argument("--start", default="2020-01-01")
    ap.add_argument("--end", default="2026-12-15")
    ap.add_argument("--holdout-start", default="2025-01-01")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-longtrend-h2"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    start = datetime.fromisoformat(args.start).replace(tzinfo=UTC)
    end = datetime.fromisoformat(args.end).replace(tzinfo=UTC)
    hold = datetime.fromisoformat(args.holdout_start).replace(tzinfo=UTC)
    start_ms, end_ms, split_ts = (int(start.timestamp() * 1000), int(end.timestamp() * 1000),
                                  int(hold.timestamp() * 1000))
    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)
    summary = {"window": [args.start, args.end], "holdout_start": args.holdout_start,
               "hypothesis": "1D trend filter + 4h breakout; exit on 1D flip only, hard stop and trailing",
               "window": [args.start, args.end], "symbols": {}}
    cfg = LongTermConfig(exit_on_4h_flip=False, exit_on_1d_flip=True)
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        for symbol in [s.strip() for s in args.symbols.split(",") if s.strip()]:
            h4 = fetch_klines(c, symbol, "4h", start_ms, end_ms)
            d1 = fetch_klines(c, symbol, "1d", start_ms, end_ms)
            funding = fetch_funding(c, symbol, start_ms, end_ms)
            r = run_h1(h4, d1, funding=funding, config=cfg, symbol=symbol, split_ts=split_ts)
            summary["symbols"][symbol] = {"data": r["data"], "metrics": r["metrics"],
                                          "development": r["development"], "test": r["test"]}
            with (out_dir / f"{symbol}-trades.jsonl").open("w", encoding="utf-8") as f:
                for t in r["trades"]:
                    f.write(json.dumps(t, ensure_ascii=False) + "\n")
            print(symbol, json.dumps({"test": r["test"]}, ensure_ascii=False), flush=True)
    (out_dir / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
