"""State64 v3-Daily change-layer study across representative vessels (research only)."""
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
from emx_kernel.longterm.research import D1_MS, LongTermConfig, _trends, atr, ema  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402


def summarize(rows):
    n = len(rows)
    if not n:
        return {"n": 0}
    return {"n": n,
            "p_up_3": round(sum(r["up3"] for r in rows) / n, 4),
            "p_up_6": round(sum(r["up6"] for r in rows) / n, 4),
            "p_down_6": round(sum(not r["up6"] for r in rows) / n, 4),
            "avg_ret_3": round(sum(r["ret3"] for r in rows) / n, 6),
            "avg_ret_6": round(sum(r["ret6"] for r in rows) / n, 6),
            "avg_worst6": round(sum(r["worst6"] for r in rows) / n, 6)}


def study(name, daily, start_ms, end_ms, cfg):
    daily = [r for r in daily if int(r["t"]) + D1_MS <= end_ms]
    closes = [float(r["close"]) for r in daily]
    highs = [float(r["high"]) for r in daily]
    lows = [float(r["low"]) for r in daily]
    vols = [float(r["volume"]) for r in daily]
    e200 = ema(closes, cfg.ema_period)
    atr14 = atr(daily, cfg.atr_period)
    tr = _trends(closes, cfg)
    age = [0] * len(daily)
    for i in range(1, len(daily)):
        if tr[i] in ("up", "down") and tr[i] == tr[i - 1]:
            age[i] = age[i - 1] + 1
        elif tr[i] in ("up", "down"):
            age[i] = 1
    last_high_mom = last_low_mom = None
    obs = []
    for i in range(max(cfg.ema_period, 20), len(daily) - 6):
        if int(daily[i]["t"]) + D1_MS < start_ms:
            continue
        if tr[i] not in ("up", "down"):
            change = "NEUTRAL"
        else:
            d = tr[i]
            ext = (closes[i] - e200[i]) / atr14[i] if d == "up" else (e200[i] - closes[i]) / atr14[i]
            mom3 = closes[i] - closes[i - 3] if i >= 3 else 0.0
            prior_high = max(closes[i - 20:i])
            prior_low = min(closes[i - 20:i])
            failed_up = d == "up" and highs[i] > prior_high and closes[i] < prior_high
            failed_dn = d == "down" and lows[i] < prior_low and closes[i] > prior_low
            bear_div = bull_div = False
            if closes[i] > prior_high:
                if last_high_mom is not None and mom3 < last_high_mom:
                    bear_div = True
                last_high_mom = mom3
            if closes[i] < prior_low:
                if last_low_mom is not None and mom3 > last_low_mom:
                    bull_div = True
                last_low_mom = mom3
            vol_spike = vols[i] > 1.5 * statistics.median(vols[i - 20:i])
            vol_high = float(atr14[i]) > statistics.median(float(x) for x in atr14[i - 20:i])
            if d == "up":
                old = ext >= 2.5 or failed_up or bear_div or (vol_spike and vol_high)
                change = "OLD_YANG" if old else "YOUNG_YANG"
            else:
                old = ext >= 2.5 or failed_dn or bull_div or (vol_spike and vol_high)
                change = "OLD_YIN" if old else "YOUNG_YIN"
        ent = float(daily[i + 1]["open"])
        if ent <= 0:
            continue
        c3, c6 = float(daily[i + 3]["close"]), float(daily[i + 6]["close"])
        lows6 = [lows[j] for j in range(i + 1, i + 7)]
        obs.append({"time": int(daily[i]["t"]) + D1_MS, "change": change,
                    "ret3": c3 / ent - 1, "ret6": c6 / ent - 1,
                    "up3": c3 > ent, "up6": c6 > ent, "worst6": min(lows6) / ent - 1})
    return obs


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--start", default="2021-01-01")
    ap.add_argument("--end", default="2026-12-18")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-reversal-v3-daily"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    start_ms = int(datetime.fromisoformat(args.start).replace(tzinfo=UTC).timestamp() * 1000)
    end_ms = int(datetime.fromisoformat(args.end).replace(tzinfo=UTC).timestamp() * 1000)
    crypto_fetch = int(datetime(2020, 1, 1, tzinfo=UTC).timestamp() * 1000)
    cfg = LongTermConfig()
    symbols = [
        ("BTCUSDT", "crypto"), ("ETHUSDT", "crypto"),
        ("WDC", "us_equity"), ("STX", "us_equity"), ("GC=F", "gold_future"),
        ("^FTSE", "uk_index"), ("HSBA.L", "uk_equity"), ("6E=F", "fx_future"),
    ]
    results = {}
    obs_all = []
    with httpx.Client(proxy=args.proxy, timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        for symbol, cls in symbols:
            if cls == "crypto":
                daily = fetch_klines(c, symbol, "1d", crypto_fetch, end_ms)
            else:
                daily = fetch(c, symbol, "1d", "20y")["rows"]
            obs = study(symbol, daily, start_ms, end_ms, cfg)
            groups = {lab: summarize([r for r in obs if r["change"] == lab])
                      for lab in ("YOUNG_YANG", "OLD_YANG", "YOUNG_YIN", "OLD_YIN", "NEUTRAL")}
            results[symbol] = {"class": cls, "groups": groups}
            for o in obs:
                o["symbol"] = symbol
                o["class"] = cls
            obs_all.extend(obs)
            print(json.dumps({"symbol": symbol, "groups": groups}, ensure_ascii=False), flush=True)
    pooled = {lab: summarize([r for r in obs_all if r["change"] == lab]) for lab in
              ("YOUNG_YANG", "OLD_YANG", "YOUNG_YIN", "OLD_YIN", "NEUTRAL")}
    by_class = {}
    for cls in sorted({r["class"] for r in obs_all}):
        by_class[cls] = {lab: summarize([r for r in obs_all if r["class"] == cls and r["change"] == lab])
                         for lab in ("YOUNG_YANG", "OLD_YANG", "YOUNG_YIN", "OLD_YIN", "NEUTRAL")}
    out = {"window": [args.start, args.end], "assets": results, "pooled": pooled, "by_class": by_class}
    Path(args.out_dir).mkdir(parents=True, exist_ok=True)
    (Path(args.out_dir) / "summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps({"pooled": pooled}, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
