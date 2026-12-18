"""Calendar-aware State64 v3 daily study for crypto, stocks and gold futures."""
from __future__ import annotations

import argparse
import json
import statistics
import sys
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_kernel.longterm.research import D1_MS, LongTermConfig, _trends, atr  # noqa: E402
from emergenzix_api.state64_v3_daily import encode_state  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402


def build(daily: list[dict], start_ms: int, end_ms: int) -> dict:
    daily = [r for r in daily if start_ms <= int(r["t"]) + D1_MS <= end_ms]
    closes = [float(r["close"]) for r in daily]
    cfg200 = LongTermConfig(ema_period=200, slope_bars=20, threshold=0.5)
    cfg50 = LongTermConfig(ema_period=50, slope_bars=5, threshold=0.5)
    t200 = _trends(closes, cfg200)
    t50 = _trends(closes, cfg50)
    atr14 = atr(daily, 14)
    states = {f"{i:06b}": {"n": 0, "up3": 0, "up6": 0, "ret3": 0.0, "ret6": 0.0} for i in range(64)}
    valid = 0

    def label_at(i: int) -> str:
        vol_high = i >= 20 and float(daily[i]["volume"]) > statistics.median(float(x["volume"]) for x in daily[i - 20:i])
        atr_high = i >= 20 and float(atr14[i]) > statistics.median(float(x) for x in atr14[i - 20:i])
        return encode_state([
            1 if t200[i] == "up" else 0,
            1 if t50[i] == "up" else 0,
            1 if i and closes[i] > closes[i - 1] else 0,
            1 if vol_high else 0,
            1 if float(daily[i]["close"]) > (float(daily[i]["high"]) + float(daily[i]["low"])) / 2 else 0,
            1 if atr_high else 0,
        ])["label"]

    for i in range(20, len(daily)):
        st = label_at(i)
        if i + 6 >= len(daily):
            continue
        ent = float(daily[i + 1]["open"])
        if ent <= 0:
            continue
        c3, c6 = float(daily[i + 3]["close"]), float(daily[i + 6]["close"])
        s = states[st]
        s["n"] += 1
        s["up3"] += int(c3 > ent)
        s["up6"] += int(c6 > ent)
        s["ret3"] += c3 / ent - 1
        s["ret6"] += c6 / ent - 1
        valid += 1
    rows = []
    for label, s in states.items():
        n = s["n"]
        rows.append({"label": label, "n": n,
                     "p_up_3": round(s["up3"] / n, 4) if n else None,
                     "p_up_6": round(s["up6"] / n, 4) if n else None,
                     "avg_ret_3": round(s["ret3"] / n, 6) if n else None,
                     "avg_ret_6": round(s["ret6"] / n, 6) if n else None})
    rows.sort(key=lambda x: (-x["n"], x["label"]))
    current = None
    if len(daily) > 120:
        i = len(daily) - 1
        st = label_at(i)
        current = {"label": st, "date": int(daily[i]["t"]), "close": float(daily[i]["close"]),
                   "state_n": states[st]["n"]}
    return {"bars": len(daily), "valid": valid, "states": rows,
            "nonempty": sum(x["n"] > 0 for x in rows), "current": current}


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-state64-v3-daily"))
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
        for symbol, kind in (("BTCUSDT", "crypto"), ("ETHUSDT", "crypto"), ("SOLUSDT", "crypto"),
                             ("BNBUSDT", "crypto"), ("WDCUSDT", "crypto"), ("STXXUSDT", "crypto"),
                             ("WDC", "yahoo"), ("STX", "yahoo"), ("GC=F", "yahoo")):
            if kind == "crypto":
                daily = fetch_klines(c, symbol, "1d", start_ms, end_ms)
            else:
                daily = fetch(c, symbol, "1d", "5y")["rows"]
            r = build(daily, start_ms, end_ms)
            r.update({"symbol": symbol, "kind": kind})
            results[symbol] = r
            print(json.dumps({"symbol": symbol, "bars": r["bars"], "valid": r["valid"],
                              "nonempty": r["nonempty"]}, ensure_ascii=False), flush=True)
    (out / "summary.json").write_text(json.dumps(results, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
