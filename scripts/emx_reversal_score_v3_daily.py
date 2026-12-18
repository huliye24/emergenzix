"""Continuous reversal-score study on State64 v3-Daily (research only)."""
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


def clip(x: float) -> float:
    return max(0.0, min(1.0, x))


def summarize(rows):
    n = len(rows)
    if not n:
        return {"n": 0}
    return {"n": n,
            "p_up_3": round(sum(r["up3"] for r in rows) / n, 4),
            "p_up_6": round(sum(r["up6"] for r in rows) / n, 4),
            "avg_ret_6": round(sum(r["ret6"] for r in rows) / n, 6),
            "avg_worst6": round(sum(r["worst6"] for r in rows) / n, 6)}


def bucket(score: float) -> str:
    if score < .2:
        return "0.0-0.2"
    if score < .4:
        return "0.2-0.4"
    if score < .6:
        return "0.4-0.6"
    if score < .8:
        return "0.6-0.8"
    return "0.8-1.0"


def study(daily, start_ms, end_ms, cfg):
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
            continue
        d = tr[i]
        ext = (closes[i] - e200[i]) / atr14[i] if d == "up" else (e200[i] - closes[i]) / atr14[i]
        mom3 = closes[i] - closes[i - 3] if i >= 3 else 0.0
        prior_high = max(closes[i - 20:i])
        prior_low = min(closes[i - 20:i])
        failed = (highs[i] > prior_high and closes[i] < prior_high) if d == "up" else (
            lows[i] < prior_low and closes[i] > prior_low)
        div = False
        if d == "up" and closes[i] > prior_high:
            if last_high_mom is not None and mom3 < last_high_mom:
                div = True
            last_high_mom = mom3
        if d == "down" and closes[i] < prior_low:
            if last_low_mom is not None and mom3 > last_low_mom:
                div = True
            last_low_mom = mom3
        vol_ratio = vols[i] / statistics.median(vols[i - 20:i]) if i >= 20 else 1.0
        atr_ratio = float(atr14[i]) / statistics.median(float(x) for x in atr14[i - 20:i]) if i >= 20 else 1.0
        score = round((
            clip(ext / 3.0) +
            clip(age[i] / 60.0) +
            (1.0 if failed else 0.0) +
            (1.0 if div else 0.0) +
            clip((vol_ratio - 1.0) / 1.0) +
            clip((atr_ratio - 1.0) / 1.0)
        ) / 6.0, 4)
        ent = float(daily[i + 1]["open"])
        c3, c6 = float(daily[i + 3]["close"]), float(daily[i + 6]["close"])
        lows6 = [lows[j] for j in range(i + 1, i + 7)]
        obs.append({"time": int(daily[i]["t"]) + D1_MS, "trend": d.upper(),
                    "score": score, "bucket": bucket(score),
                    "up3": c3 > ent, "up6": c6 > ent,
                    "ret6": c6 / ent - 1, "worst6": min(lows6) / ent - 1})
    return obs


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-reversal-score-v3"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    start = int(datetime(2021, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    crypto_fetch = int(datetime(2020, 1, 1, tzinfo=UTC).timestamp() * 1000)
    cfg = LongTermConfig()
    symbols = [("BTCUSDT", "crypto"), ("ETHUSDT", "crypto"), ("WDC", "us_equity"),
               ("STX", "us_equity"), ("GC=F", "gold_future"), ("^FTSE", "uk_index"),
               ("HSBA.L", "uk_equity"), ("6E=F", "fx_future")]
    obs_all = []
    with httpx.Client(proxy=args.proxy, timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        for symbol, cls in symbols:
            daily = (fetch_klines(c, symbol, "1d", crypto_fetch, end) if cls == "crypto"
                     else fetch(c, symbol, "1d", "20y")["rows"])
            for o in study(daily, start, end, cfg):
                o["symbol"] = symbol
                o["class"] = cls
                obs_all.append(o)
    groups = {}
    for trend in ("UP", "DOWN"):
        group = [r for r in obs_all if r["trend"] == trend]
        groups[trend] = {b: summarize([r for r in group if r["bucket"] == b]) for b in
                         ("0.0-0.2", "0.2-0.4", "0.4-0.6", "0.6-0.8", "0.8-1.0")}
    split = {}
    for name, lo, hi in (("train_2021_2023", 2021, 2024), ("test_2024_2026", 2024, 2027)):
        part = [r for r in obs_all if lo <= datetime.fromtimestamp(r["time"] / 1000, tz=UTC).year < hi]
        split[name] = {t: {b: summarize([r for r in part if r["trend"] == t and r["bucket"] == b])
                           for b in ("0.0-0.2", "0.2-0.4", "0.4-0.6", "0.6-0.8", "0.8-1.0")}
                       for t in ("UP", "DOWN")}
    out = {"window": ["2021-01-01", "2026-12-18"], "groups": groups, "split": split,
           "observations": len(obs_all)}
    Path(args.out_dir).mkdir(parents=True, exist_ok=True)
    (Path(args.out_dir) / "summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(out, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
