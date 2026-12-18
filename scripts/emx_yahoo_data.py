"""Fetch and validate Yahoo Finance stock/futures OHLCV for research.

Research-only adapter. Raw vendor data stays on the research host; this script
writes a compact quality summary. No orders. No Binance fallback.
"""
from __future__ import annotations

import argparse
import json
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

import httpx

ROOT = Path(__file__).resolve().parents[1]
BASE = "https://query1.finance.yahoo.com/v8/finance/chart/"
HEADERS = {"User-Agent": "Mozilla/5.0"}


def fetch(client: httpx.Client, symbol: str, interval: str, range_: str) -> dict[str, Any]:
    r = client.get(BASE + symbol, params={"interval": interval, "range": range_})
    r.raise_for_status()
    body = r.json()
    result = (body.get("chart") or {}).get("result") or []
    if not result:
        raise RuntimeError(f"Yahoo returned no result for {symbol} {interval}: {body.get('chart', {}).get('error')}")
    res = result[0]
    ts = res.get("timestamp") or []
    q = (res.get("indicators") or {}).get("quote") or [{}]
    q = q[0]
    rows = []
    for i, t in enumerate(ts):
        try:
            o, h, l, c = float(q["open"][i]), float(q["high"][i]), float(q["low"][i]), float(q["close"][i])
            v = float(q["volume"][i] or 0)
        except (KeyError, TypeError, ValueError, IndexError):
            continue
        rows.append({"t": int(t) * 1000, "open": o, "high": h, "low": l, "close": c, "volume": v})
    rows.sort(key=lambda x: x["t"])
    meta = res.get("meta") or {}
    return {"symbol": symbol, "interval": interval, "range": range_,
            "exchange": meta.get("exchangeName"), "timezone": meta.get("exchangeTimezoneName"),
            "currency": meta.get("currency"), "rows": rows}


def quality(data: dict[str, Any]) -> dict[str, Any]:
    rows = data["rows"]
    ts = [r["t"] for r in rows]
    gaps = [((b - a) / 3600000.0) for a, b in zip(ts, ts[1:]) if b > a]
    return {
        "symbol": data["symbol"], "interval": data["interval"], "range": data["range"],
        "exchange": data["exchange"], "timezone": data["timezone"], "currency": data["currency"],
        "bars": len(rows), "first": datetime.fromtimestamp(ts[0] / 1000, tz=UTC).isoformat() if ts else None,
        "last": datetime.fromtimestamp(ts[-1] / 1000, tz=UTC).isoformat() if ts else None,
        "duplicate_timestamps": len(ts) - len(set(ts)),
        "max_gap_hours": round(max(gaps), 2) if gaps else None,
        "gaps_over_4h": sum(1 for g in gaps if g > 4.0),
        "zero_volume_bars": sum(1 for r in rows if r["volume"] == 0),
        "source": "Yahoo Finance chart API; vendor terms apply; not an exchange-certified feed",
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="WDC,STX,GC=F")
    ap.add_argument("--out-dir", default=str(ROOT / "data/research/yahoo-ohlcv"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    summaries = []
    with httpx.Client(proxy=args.proxy, timeout=30.0, headers=HEADERS) as c:
        for symbol in [s.strip() for s in args.symbols.split(",") if s.strip()]:
            for interval, range_ in (("1d", "5y"), ("1h", "730d")):
                try:
                    data = fetch(c, symbol, interval, range_)
                    (out / f"{symbol.replace('=', '_')}-{interval}.json").write_text(
                        json.dumps(data, ensure_ascii=False), encoding="utf-8")
                    q = quality(data)
                except Exception as exc:
                    q = {"symbol": symbol, "interval": interval, "error": repr(exc)[:300]}
                summaries.append(q)
                print(json.dumps(q, ensure_ascii=False), flush=True)
    (out / "validation.json").write_text(json.dumps(summaries, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
