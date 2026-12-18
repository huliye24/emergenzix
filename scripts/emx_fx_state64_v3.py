"""State64 v3-Daily on CME FX futures via Yahoo (research only, no orders)."""
from __future__ import annotations

import argparse
import json
import sys
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_state64_v3_daily import build  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402

SYMBOLS = ["6E=F", "6B=F", "6J=F", "6A=F", "6C=F", "6S=F", "6N=F"]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-state64-v3-fx"))
    ap.add_argument("--start", default="2021-01-01")
    ap.add_argument("--end", default="2026-12-18")
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    start_ms = int(datetime.fromisoformat(args.start).replace(tzinfo=UTC).timestamp() * 1000)
    end_ms = int(datetime.fromisoformat(args.end).replace(tzinfo=UTC).timestamp() * 1000)
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    results = {}
    with httpx.Client(proxy=args.proxy, timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        for symbol in SYMBOLS:
            d = fetch(c, symbol, "1d", "5y")
            r = build(d["rows"], start_ms, end_ms)
            r.update({"symbol": symbol, "kind": "fx_future_continuous",
                      "source": "Yahoo Finance",
                      "exchange": d.get("exchange"), "timezone": d.get("timezone")})
            results[symbol] = r
            print(json.dumps({"symbol": symbol, "bars": r["bars"], "valid": r["valid"],
                              "nonempty": r["nonempty"],
                              "010110": next(x for x in r["states"] if x["label"] == "010110")},
                             ensure_ascii=False), flush=True)
    (out / "summary.json").write_text(json.dumps(results, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
