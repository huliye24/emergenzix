"""Run H1 long-horizon research on BTC/ETH (research only; no orders)."""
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
from emx_kernel.longterm.research import LongTermConfig, run_h1  # noqa: E402

BASE = "https://fapi.binance.com"
STEP = {"1d": 86400000, "4h": 14400000, "15m": 900000, "5m": 300000}


def _get(c, path, params):
    r = c.get(BASE + path, params=params, timeout=30.0)
    r.raise_for_status()
    return r.json()


def fetch_klines(c, symbol, interval, start_ms, end_ms):
    out = {}
    cur = start_ms
    step = STEP[interval]
    while cur < end_ms:
        data = _get(c, "/fapi/v1/klines", {"symbol": symbol, "interval": interval,
                                           "startTime": cur, "endTime": end_ms, "limit": 1500})
        if not data:
            break
        for x in data:
            out[int(x[0])] = x
        nxt = int(data[-1][0]) + step
        if nxt <= cur:
            break
        cur = nxt
        time.sleep(0.03)
    rows = []
    for k in sorted(out):
        x = out[k]
        rows.append({"t": int(x[0]), "open": float(x[1]), "high": float(x[2]),
                     "low": float(x[3]), "close": float(x[4]), "volume": float(x[5]),
                     "quote_volume": float(x[7]) if len(x) > 7 else 0.0,
                     "taker_buy_base": float(x[9]) if len(x) > 9 else 0.0,
                     "taker_buy_quote": float(x[10]) if len(x) > 10 else 0.0})
    return rows


def fetch_funding(c, symbol, start_ms, end_ms):
    out = {}
    cur = start_ms
    while cur < end_ms:
        data = _get(c, "/fapi/v1/fundingRate", {"symbol": symbol, "startTime": cur,
                                                "endTime": end_ms, "limit": 1000})
        if not data:
            break
        for x in data:
            out[int(x["fundingTime"])] = {"t": int(x["fundingTime"]),
                                          "rate": float(x["fundingRate"])}
        nxt = int(data[-1]["fundingTime"]) + 1
        if nxt <= cur:
            break
        cur = nxt
        time.sleep(0.03)
    return [out[k] for k in sorted(out)]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    ap.add_argument("--start", default="2019-01-01")
    ap.add_argument("--end", default="2026-12-15")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-longtrend-h1"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--fee-bps", type=float, default=7.0)
    ap.add_argument("--risk-pct", type=float, default=2.0)
    ap.add_argument("--dev-fraction", type=float, default=0.70)
    ap.add_argument("--no-funding", action="store_true")
    ap.add_argument("--cost-multiplier", type=float, default=1.0)
    args = ap.parse_args()
    start = datetime.fromisoformat(args.start).replace(tzinfo=UTC)
    end = datetime.fromisoformat(args.end).replace(tzinfo=UTC)
    start_ms, end_ms = int(start.timestamp() * 1000), int(end.timestamp() * 1000)
    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)
    summary = {"window": [args.start, args.end], "config": {
        "fee_bps": args.fee_bps * args.cost_multiplier, "risk_pct": args.risk_pct,
        "dev_fraction": args.dev_fraction, "funding": not args.no_funding,
        "cost_multiplier": args.cost_multiplier}, "symbols": {}}
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        for symbol in [s.strip() for s in args.symbols.split(",") if s.strip()]:
            h4 = fetch_klines(c, symbol, "4h", start_ms, end_ms)
            d1 = fetch_klines(c, symbol, "1d", start_ms, end_ms)
            funding = [] if args.no_funding else fetch_funding(c, symbol, start_ms, end_ms)
            cfg = LongTermConfig(fee_bps=args.fee_bps * args.cost_multiplier,
                                 risk_pct=args.risk_pct, dev_fraction=args.dev_fraction)
            result = run_h1(h4, d1, funding=funding, config=cfg, symbol=symbol)
            summary["symbols"][symbol] = {
                "data": result["data"],
                "metrics": result["metrics"],
                "development": result["development"],
                "test": result["test"],
                "split_ts": result["split_ts"],
                "funding_points": len(funding),
                "open_position": result["open_position"],
            }
            trades_path = out_dir / f"{symbol}-trades.jsonl"
            with trades_path.open("w", encoding="utf-8") as f:
                for t in result["trades"]:
                    f.write(json.dumps(t, ensure_ascii=False) + "\n")
            print(symbol, json.dumps({"data": result["data"],
                                      "metrics": result["metrics"],
                                      "test": result["test"]}, ensure_ascii=False), flush=True)
    (out_dir / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
