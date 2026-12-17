"""Evaluate radar candidate outcomes on historical 4h data (diagnostic only)."""
from __future__ import annotations

import argparse
import json
import sys
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_kernel.longterm.outcomes import OutcomeConfig, evaluate_candidate, summarize  # noqa: E402
from emx_kernel.longterm.scanner import scan_radar  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
import httpx  # noqa: E402


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    ap.add_argument("--start", default="2020-01-01")
    ap.add_argument("--end", default="2024-12-31")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-longtrend-outcomes"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--target-r", type=float, default=2.0)
    ap.add_argument("--horizon-bars", type=int, default=180)
    ap.add_argument("--fee-bps", type=float, default=7.0)
    args = ap.parse_args()
    start = datetime.fromisoformat(args.start).replace(tzinfo=UTC)
    end = datetime.fromisoformat(args.end).replace(tzinfo=UTC)
    start_ms, end_ms = int(start.timestamp() * 1000), int(end.timestamp() * 1000)
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    summary = {}
    cfg = OutcomeConfig(target_r=args.target_r, horizon_bars=args.horizon_bars, fee_bps=args.fee_bps)
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        for symbol in [s.strip() for s in args.symbols.split(",") if s.strip()]:
            h4 = fetch_klines(c, symbol, "4h", start_ms, end_ms)
            d1 = fetch_klines(c, symbol, "1d", start_ms, end_ms)
            radar = scan_radar(h4, d1, symbol=symbol)
            outcomes = []
            for cand in radar.candidates:
                o = evaluate_candidate(cand, h4, cfg)
                if o is not None:
                    outcomes.append(o)
            summary[symbol] = summarize(outcomes)
            with (out / f"{symbol}-outcomes.jsonl").open("w", encoding="utf-8") as f:
                for o in outcomes:
                    f.write(json.dumps(o, ensure_ascii=False) + "\n")
            print(symbol, json.dumps(summary[symbol], ensure_ascii=False), flush=True)
    (out / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
