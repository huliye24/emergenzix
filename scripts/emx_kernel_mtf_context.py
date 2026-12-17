"""Fetch and log a 1D/4h/15m/5m analysis snapshot (no orders)."""
from __future__ import annotations

import argparse
import json
import sys
from datetime import UTC, datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))

import httpx  # noqa: E402
from v3_backtest_30d import fetch_klines  # noqa: E402
from emx_kernel.mtf_context import build_mtf_context  # noqa: E402


def _conv(raw):
    return [{"t": int(x[0]), "open": float(x[1]), "high": float(x[2]),
             "low": float(x[3]), "close": float(x[4])} for x in raw]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--as-of", required=True)
    ap.add_argument("--symbol", default="BTCUSDT")
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    as_of = datetime.fromisoformat(args.as_of.replace("Z", "+00:00")).astimezone(UTC)
    end_ms = int(as_of.timestamp() * 1000)

    def get(interval: str, days: int) -> list[dict]:
        start_ms = int((as_of - timedelta(days=days)).timestamp() * 1000)
        with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
            return _conv(fetch_klines(c, args.symbol, interval, start_ms, end_ms))

    daily = get("1d", 450)
    h4 = get("4h", 120)
    m15 = get("15m", 20)
    m5 = get("5m", 8)
    ctx = build_mtf_context(daily=daily, four_h=h4, fifteen_m=m15, five_m=m5)
    ctx.update({"symbol": args.symbol, "as_of": as_of.isoformat()})
    Path(args.out).write_text(json.dumps(ctx, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(ctx, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
