"""BTC State64 v2 + reversal/change-layer research (2021-2026 only; no orders).

Static market state S64 stays separate from the change layer. The change layer
uses 4h trend age, ATR extension, failed breakout/breakdown, momentum
divergence and volume/volatility exhaustion. Thresholds are fixed research
parameters, not a live signal.
"""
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
from emx_kernel.longterm.research import D1_MS, H4_MS, LongTermConfig, _trends, atr, ema  # noqa: E402
from emergenzix_api.state64_v2 import decode_state, encode_state  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
import math  # noqa: E402


def wilson(p, n, z=1.96):
    if not n or p is None:
        return None
    d = 1 + z * z / n
    c = (p + z * z / (2 * n)) / d
    m = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n)) / d
    return c - m


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbol", default="BTCUSDT")
    ap.add_argument("--start", default="2020-01-01")
    ap.add_argument("--study-start", default="2021-01-01")
    ap.add_argument("--end", default="2026-12-18")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-btc-reversal-2021-2026"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    start_ms = int(datetime.fromisoformat(args.start).replace(tzinfo=UTC).timestamp() * 1000)
    study_ms = int(datetime.fromisoformat(args.study_start).replace(tzinfo=UTC).timestamp() * 1000)
    end_ms = int(datetime.fromisoformat(args.end).replace(tzinfo=UTC).timestamp() * 1000)
    now_ms = int(datetime.now(UTC).timestamp() * 1000)
    cfg = LongTermConfig()
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        h4 = fetch_klines(c, args.symbol, "4h", start_ms, end_ms)
        d1 = fetch_klines(c, args.symbol, "1d", start_ms, end_ms)
    h4 = [r for r in h4 if int(r["t"]) + H4_MS <= now_ms]
    d1 = [r for r in d1 if int(r["t"]) + D1_MS <= now_ms]
    closes = [float(r["close"]) for r in h4]
    highs = [float(r["high"]) for r in h4]
    lows = [float(r["low"]) for r in h4]
    vols = [float(r["volume"]) for r in h4]
    e200 = ema(closes, cfg.ema_period)
    atr4 = atr(h4, cfg.atr_period)
    tr4 = _trends(closes, cfg)
    d1_closes = [float(r["close"]) for r in d1]
    d1_end = [int(r["t"]) + D1_MS for r in d1]
    tr1 = _trends(d1_closes, cfg)

    def static_state(i: int) -> dict:
        # 1D trend aligned by close time
        j = 0
        t_end = int(h4[i]["t"]) + H4_MS
        # keep a small local binary search for clarity
        lo, hi = 0, len(d1_end)
        while lo < hi:
            mid = (lo + hi) // 2
            if d1_end[mid] <= t_end:
                lo = mid + 1
            else:
                hi = mid
        if lo:
            j = lo - 1
        dtr = tr1[j] if lo else "unknown"
        volume_high = i >= 20 and vols[i] > statistics.median(vols[i - 20:i])
        vol_high = i >= 20 and float(atr4[i]) > statistics.median(float(x) for x in atr4[i - 20:i])
        return encode_state([
            1 if dtr == "up" else 0,
            1 if tr4[i] == "up" else 0,
            1 if i > 0 and closes[i] > closes[i - 1] else 0,
            1 if volume_high else 0,
            1 if float(h4[i]["close"]) > (highs[i] + lows[i]) / 2 else 0,
            1 if vol_high else 0,
        ])

    age = [0] * len(h4)
    for i in range(1, len(h4)):
        if tr4[i] in ("up", "down") and tr4[i] == tr4[i - 1]:
            age[i] = age[i - 1] + 1
        elif tr4[i] in ("up", "down"):
            age[i] = 1
    last_high_mom = None
    last_low_mom = None
    change_rows = []
    for i in range(max(20, cfg.ema_period), len(h4) - 6):
        if int(h4[i]["t"]) + H4_MS < study_ms:
            continue
        st = static_state(i)
        if tr4[i] not in ("up", "down"):
            change = "NEUTRAL"
            old = None
            features = {}
        else:
            direction = tr4[i]
            ext = (closes[i] - e200[i]) / atr4[i] if direction == "up" else (e200[i] - closes[i]) / atr4[i]
            mom3 = closes[i] - closes[i - 3] if i >= 3 else 0.0
            prior_high = max(closes[i - 20:i])
            prior_low = min(closes[i - 20:i])
            failed_breakout = direction == "up" and highs[i] > prior_high and closes[i] < prior_high
            failed_breakdown = direction == "down" and lows[i] < prior_low and closes[i] > prior_low
            bear_div = False
            bull_div = False
            if closes[i] > prior_high:
                if last_high_mom is not None and mom3 < last_high_mom:
                    bear_div = True
                last_high_mom = mom3
            if closes[i] < prior_low:
                if last_low_mom is not None and mom3 > last_low_mom:
                    bull_div = True
                last_low_mom = mom3
            volume_spike = i >= 20 and vols[i] > 1.5 * statistics.median(vols[i - 20:i])
            vol_high = i >= 20 and float(atr4[i]) > statistics.median(float(x) for x in atr4[i - 20:i])
            if direction == "up":
                old = ext >= 2.5 or failed_breakout or bear_div or (volume_spike and vol_high)
                change = "OLD_YANG" if old else "YOUNG_YANG"
            else:
                old = ext >= 2.5 or failed_breakdown or bull_div or (volume_spike and vol_high)
                change = "OLD_YIN" if old else "YOUNG_YIN"
            features = {"direction": direction, "age": age[i], "extension_atr": round(ext, 3),
                        "failed_breakout": failed_breakout, "failed_breakdown": failed_breakdown,
                        "bear_divergence": bear_div, "bull_divergence": bull_div,
                        "volume_spike": volume_spike, "vol_high": vol_high}
        ent = float(h4[i + 1]["open"])
        c3 = float(h4[i + 3]["close"])
        c6 = float(h4[i + 6]["close"])
        lows6 = [lows[k] for k in range(i + 1, i + 7)]
        change_rows.append({
            "time": int(h4[i]["t"]) + H4_MS, "state64": st["label"], "change": change,
            "old": old, "price": closes[i], "feature": features,
            "ret3": c3 / ent - 1, "ret6": c6 / ent - 1,
            "up3": c3 > ent, "up6": c6 > ent, "down3": c3 < ent, "down6": c6 < ent,
            "worst6": min(lows6) / ent - 1,
        })

    def summarize(group):
        n = len(group)
        if not n:
            return {"n": 0}
        p3 = sum(r["up3"] for r in group) / n
        p6 = sum(r["up6"] for r in group) / n
        g = [r for r in group]
        return {
            "n": n,
            "p_up_3": round(p3, 4), "p_up_6": round(p6, 4),
            "avg_ret_3": round(sum(r["ret3"] for r in g) / n, 6),
            "avg_ret_6": round(sum(r["ret6"] for r in g) / n, 6),
            "avg_worst6": round(sum(r["worst6"] for r in g) / n, 6),
            "wilson_lower_up6": round(wilson(p6, n), 4),
        }

    groups = {}
    for label in ("YOUNG_YANG", "OLD_YANG", "YOUNG_YIN", "OLD_YIN", "NEUTRAL"):
        groups[label] = summarize([r for r in change_rows if r["change"] == label])
    # compare old vs young separately by direction; list top state/change pairs by n
    out = {"symbol": args.symbol, "window": [args.study_start, args.end],
           "bars_4h": len(h4), "bars_1d": len(d1), "change_rule": {
               "old": "extension>=2.5 ATR OR failed breakout/breakdown OR momentum divergence OR (volume spike AND high ATR); age is a feature, not an old/young threshold"},
           "groups": groups,
           "last_evaluated": next((r for r in reversed(change_rows) if r["time"] <= now_ms), None)}
    # latest state/change even if no future outcome row (use last closed bar)
    last_i = len(h4) - 1
    if last_i >= max(20, cfg.ema_period):
        try:
            st = static_state(last_i)
            out["current_state"] = st["label"]
        except Exception:
            pass
    Path(args.out_dir).mkdir(parents=True, exist_ok=True)
    (Path(args.out_dir) / "summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    with (Path(args.out_dir) / "observations.csv").open("w", encoding="utf-8") as f:
        f.write("time,state64,change,price,ret3,ret6,up3,up6,down3,down6,worst6\n")
        for r in change_rows:
            f.write(f"{r['time']},{r['state64']},{r['change']},{r['price']},{r['ret3']},{r['ret6']},{int(r['up3'])},{int(r['up6'])},{int(r['down3'])},{int(r['down6'])},{r['worst6']}\n")
    print(json.dumps({"window": out["window"], "bars": len(h4), "groups": groups,
                      "last_evaluated": out.get("last_evaluated"), "current_state": out.get("current_state")},
                     ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
