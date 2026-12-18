"""State64 v2 on Yahoo stock/futures data (research only, no orders).

1h bars are aggregated into fixed 4h UTC buckets; stocks therefore have session
gaps. GC=F is a continuous front-month series, not a contract-level series.
"""
from __future__ import annotations

import argparse
import json
import statistics
import sys
import time
from bisect import bisect_right
from collections import defaultdict
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_kernel.longterm.research import D1_MS, H4_MS, LongTermConfig, _trends, atr  # noqa: E402
from emergenzix_api.state64_v2 import encode_state  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402


def _bars_4h(rows_1h: list[dict], now_ms: int) -> list[dict]:
    buckets: dict[int, dict] = {}
    for r in rows_1h:
        b = (int(r["t"]) // H4_MS) * H4_MS
        if b + H4_MS > now_ms:
            continue
        x = buckets.setdefault(b, {"t": b, "open": r["open"], "high": r["high"],
                                   "low": r["low"], "close": r["close"], "volume": 0.0,
                                   "n": 0})
        x["high"] = max(x["high"], r["high"])
        x["low"] = min(x["low"], r["low"])
        x["close"] = r["close"]
        x["volume"] += r["volume"]
        x["n"] += 1
    return [buckets[k] for k in sorted(buckets)]


def _state_bars(h4: list[dict], d1: list[dict], cfg: LongTermConfig) -> tuple[list[dict], list[dict]]:
    h_closes = [float(r["close"]) for r in h4]
    tr4 = _trends(h_closes, cfg)
    tr1 = _trends([float(r["close"]) for r in d1], cfg)
    d1_end = [int(r["t"]) + D1_MS for r in d1]
    atr4 = atr(h4, cfg.atr_period)
    vols = [float(r["volume"]) for r in h4]
    out = []
    for i, r in enumerate(h4):
        close_time = int(r["t"]) + H4_MS
        j = bisect_right(d1_end, close_time) - 1
        dtr = tr1[j] if j >= 0 else "unknown"
        bits = [
            1 if dtr == "up" else 0,
            1 if tr4[i] == "up" else 0,
            1 if i > 0 and h_closes[i] > h_closes[i - 1] else 0,
            1 if i >= 20 and vols[i] > statistics.median(vols[i - 20:i]) else 0,
            1 if float(r["close"]) > (float(r["high"]) + float(r["low"])) / 2 else 0,
            1 if i >= 20 and float(atr4[i]) > statistics.median(float(x) for x in atr4[i - 20:i]) else 0,
        ]
        out.append({**r, **encode_state(bits)})
    return out, tr4


def summarize(symbol: str, states: list[dict]) -> dict[str, Any]:
    stats = {f"{i:06b}": {"n": 0, "up3": 0, "up6": 0, "ret3": 0.0, "ret6": 0.0} for i in range(64)}
    for i in range(max(20, 0), len(states) - 6):
        s = states[i]
        st = stats[s["label"]]
        ent = float(states[i + 1]["open"])
        if ent <= 0:
            continue
        c3 = float(states[i + 3]["close"])
        c6 = float(states[i + 6]["close"])
        st["n"] += 1
        st["up3"] += int(c3 > ent)
        st["up6"] += int(c6 > ent)
        st["ret3"] += c3 / ent - 1
        st["ret6"] += c6 / ent - 1
    rows = []
    for label, s in stats.items():
        n = s["n"]
        rows.append({"label": label, "n": n,
                     "p_up_3": round(s["up3"] / n, 4) if n else None,
                     "p_up_6": round(s["up6"] / n, 4) if n else None,
                     "avg_ret_3": round(s["ret3"] / n, 6) if n else None,
                     "avg_ret_6": round(s["ret6"] / n, 6) if n else None})
    rows.sort(key=lambda x: (-x["n"], x["label"]))
    return {"symbol": symbol, "states": rows,
            "current": states[-1] if states else None}


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="WDC,STX,GC=F")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-state64-v2-yahoo"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    now_ms = int(datetime.now(UTC).timestamp() * 1000)
    cfg = LongTermConfig()
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    results = {}
    with httpx.Client(proxy=args.proxy, timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        for symbol in [s.strip() for s in args.symbols.split(",") if s.strip()]:
            d1d = fetch(c, symbol, "1d", "5y")
            h1d = fetch(c, symbol, "1h", "730d")
            h4 = _bars_4h(h1d["rows"], now_ms)
            state_bars, _ = _state_bars(h4, d1d["rows"], cfg)
            summary = summarize(symbol, state_bars)
            summary.update({"source": "Yahoo Finance chart API", "source_exchange": h1d["exchange"],
                            "source_timezone": h1d["timezone"],
                            "bars_1d": len(d1d["rows"]), "bars_1h": len(h1d["rows"]),
                            "bars_4h": len(state_bars), "valid": sum(x["n"] for x in summary["states"])})
            results[symbol] = summary
            print(json.dumps({k: summary[k] for k in ("symbol", "bars_1d", "bars_1h", "bars_4h", "valid")},
                             ensure_ascii=False), flush=True)
    (out / "summary.json").write_text(json.dumps(results, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
