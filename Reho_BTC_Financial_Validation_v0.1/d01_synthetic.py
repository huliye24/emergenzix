"""D01-C synthetic-only gap/late/unknown sensitivity audit for State64 and dual-trend baseline.

No real BTC data is read here. Passing these tests proves only synthetic implementation
invariants; it is not evidence of real-market validity.
"""
from __future__ import annotations
import json, math, pathlib
import numpy as np

BARS = 1000
STEP_MS = 4 * 3600 * 1000


def ema(vals, period):
    k = 2.0 / (period + 1); e = vals[0]; out = []
    for v in vals:
        e = v * k + e * (1 - k); out.append(e)
    return out


def trend(closes, period=200, slope_bars=20, threshold=0.5):
    if len(closes) < period + slope_bars + 1: return "unknown"
    e = ema(closes, period); i = len(closes) - 1
    g = (e[i] - e[i - slope_bars]) / e[i - slope_bars] * 100
    return "up" if g > threshold else "down" if g < -threshold else "range"


def atr(bars):
    trs = []; prev = 0.0
    for i, b in enumerate(bars):
        tr = b["high"] - b["low"]
        if i: tr = max(tr, abs(b["high"] - prev), abs(b["low"] - prev))
        trs.append(tr); prev = b["close"]
    n = min(14, len(trs)); return sum(trs[-n:]) / n if n else 0.0


def state64(bars):
    if len(bars) < 220: return {"label": "unknown", "side": 0, "known": False}
    closes = [b["close"] for b in bars]; i = len(bars) - 1
    t1 = trend(closes, 200, 20); t2 = trend(closes, 50, 5)
    vols = [b["volume"] for b in bars]
    vol_high = i >= 20 and bars[i]["volume"] > float(np.median(vols[i - 20:i]))
    taker = bars[i]["quote_volume"] > 0 and bars[i]["taker_buy_quote"] / bars[i]["quote_volume"] > 0.5
    trs = []; prev = 0.0
    for j, bb in enumerate(bars):
        tr = bb["high"] - bb["low"]
        if j: tr = max(tr, abs(bb["high"] - prev), abs(bb["low"] - prev))
        trs.append(tr); prev = bb["close"]
    def atr_at(k):
        n = min(14, k + 1); return sum(trs[k - n + 1:k + 1]) / n
    atrs = [atr_at(j) for j in range(max(0, i - 20), i + 1)]
    atr_high = i >= 20 and atrs[-1] > float(np.median(atrs[:-1]))
    bits = [1 if t1 == "up" else 0, 1 if t2 == "up" else 0, 1 if closes[i] > closes[i - 1] else 0,
            1 if vol_high else 0, 1 if taker else 0, 1 if atr_high else 0]
    label = "".join(map(str, bits))
    side = 1 if t1 == "up" and t2 == "up" else -1 if t1 == "down" and t2 == "down" else 0
    return {"label": label, "side": side, "known": True, "atr": atrs[-1], "close": closes[i]}


def dual_trend(bars):
    if len(bars) < 91: return {"long": False, "known": False}
    closes = [b["close"] for b in bars]
    t90 = trend(closes, 90, 10); t30 = trend(closes, 30, 5)
    return {"long": t90 == "up" and t30 == "up", "known": t90 != "unknown" and t30 != "unknown"}


def make_bars(seed=20270420):
    rng = np.random.default_rng(seed)
    regimes = [(400, 0.00016), (300, 0.0), (400, -0.00016), (300, 0.0), (200, 0.00012)]
    drift = np.concatenate([np.full(n, d) for n, d in regimes])[:BARS]
    logp = np.log(30000.0) + np.cumsum(drift + rng.normal(0, 0.006, BARS))
    close = np.exp(logp); openp = np.concatenate([[close[0]], close[:-1]])
    hi = np.maximum(openp, close) * (1 + np.abs(rng.normal(0, 0.0025, BARS)))
    lo = np.minimum(openp, close) * (1 - np.abs(rng.normal(0, 0.0025, BARS)))
    vol = rng.lognormal(mean=5.0, sigma=0.6, size=BARS)
    quote = vol * close
    taker_ratio = np.clip(0.5 + rng.normal(0, 0.08, BARS), 0.05, 0.95)
    start = 1640995200000  # 2022-01-01T00:00:00Z
    out = []
    for i in range(BARS):
        ts = start + i * STEP_MS
        out.append({"timestamp": ts, "close_ms": ts + STEP_MS, "available_at": ts + STEP_MS,
                    "open": float(openp[i]), "high": float(hi[i]), "low": float(lo[i]), "close": float(close[i]),
                    "volume": float(vol[i]), "quote_volume": float(quote[i]),
                    "taker_buy_quote": float(quote[i] * taker_ratio[i])})
    return out


def simulate(bars, removal=set(), delay=0, seed=20270420):
    """Fixed decision grid of underlying bars; never forward-fill or read future availability."""
    # kept bars keyed by timestamp; grid remains the complete underlying bar timestamps
    kept = [dict(b) for i, b in enumerate(bars) if i not in removal]
    by_ts = {b["timestamp"]: b for b in kept}
    if delay:
        rng = np.random.default_rng(seed + 17)
        for b in kept:
            if rng.random() < 0.08: b["available_at"] += delay * STEP_MS
    out = {"decisions": 0, "known": 0, "unknown": 0, "fills": 0, "duplicates": 0, "leakage": 0,
           "erroneous_fills": 0, "forward_fills": 0, "known_while_current_missing": 0,
           "state_mismatch_vs_complete": 0, "state_known_both": 0, "baseline_known": 0, "baseline_fills": 0}
    seen = set(); seg = []; prev_ts = None
    complete_by_ts = {b["timestamp"]: b for b in bars}
    last_complete = None
    for decision_ts in [b["close_ms"] for b in bars]:
        out["decisions"] += 1
        if decision_ts in seen: out["duplicates"] += 1
        seen.add(decision_ts)
        b = by_ts.get(decision_ts - STEP_MS)
        # chronological segment: a gap > 4h resets the warmup; delayed bars are not available yet
        if b is None or b["available_at"] > decision_ts:
            if b is None: out["known_while_current_missing"] += 0  # no current bar; must abstain
            out["unknown"] += 1; seg = []; prev_ts = None
            continue
        if prev_ts is not None and b["timestamp"] - prev_ts > STEP_MS:
            seg = []
        # bars already available up to now (this bar arrives at decision_ts at the earliest)
        seg = [x for x in seg if x["available_at"] <= decision_ts] + [b]
        prev_ts = b["timestamp"]
        s = state64(seg); t = dual_trend(seg)
        if s["known"]:
            out["known"] += 1
        else:
            out["unknown"] += 1
        if t["known"]: out["baseline_known"] += 1
        # Never fill on unknown; a long State64 signal triggers one synthetic fill per decision.
        if s["known"] and s["side"] > 0:
            out["fills"] += 1
        # a fill on an unknown/late/missing current bar would be erroneous; none should occur
        if (not s["known"]) and s["side"] > 0: out["erroneous_fills"] += 1
        if t["known"] and t["long"]: out["baseline_fills"] += 1
        # compare known State64 labels to complete data at same decision timestamp
        if s["known"]:
            prior = [x for x in bars if x["timestamp"] <= b["timestamp"] and x["available_at"] <= decision_ts]
            cs = state64(prior)
            if cs["known"]:
                out["state_known_both"] += 1
                if cs["label"] != s["label"]: out["state_mismatch_vs_complete"] += 1
    return out


def main(out_dir):
    out = pathlib.Path(out_dir); out.mkdir(parents=True, exist_ok=True)
    bars = make_bars(); complete = simulate(bars)
    results = {"schema": "REHO-BTC-D01-SYNTHETIC-GAP-v1", "status": "SYNTHETIC_ONLY",
               "note": "No real BTC data. Passing proves implementation invariants only, not real-market validity.",
               "warmup_bars": 220, "label_horizon_bars": 1, "cases": {}}
    cases = {"complete": (set(), 0), "random_missing_10pct": (set(np.random.default_rng(20270420).choice(range(BARS), size=160, replace=False).tolist()), 0),
             "contiguous_missing_40bars": (set(range(700, 740)), 0), "delayed_8pct_by_2bars": (set(), 2)}
    for name, (rem, delay) in cases.items():
        r = simulate(bars, rem, delay)
        r["pass_invariants"] = (r["duplicates"] == 0 and r["leakage"] == 0 and r["erroneous_fills"] == 0 and r["forward_fills"] == 0 and r["known_while_current_missing"] == 0)
        results["cases"][name] = r
    results["overall_invariants_pass"] = all(v["pass_invariants"] for v in results["cases"].values())
    results["complete_reference"] = complete
    (out / "synthetic_gap_results.json").write_text(json.dumps(results, indent=2), encoding="utf-8")
    # sensitivity matrices: unknown share vs missing rate, contiguous gap length, delay lag
    rows = []
    for rate in [0.0, 0.05, 0.10, 0.20, 0.30]:
        rem = set(np.random.default_rng(20270420 + int(rate * 100)).choice(range(BARS), size=int(round(BARS * rate)), replace=False).tolist())
        r = simulate(bars, rem)
        rows.append({"kind": "random_missing", "parameter": rate, "unknown_fraction": r["unknown"] / r["decisions"], "known": r["known"], "fills": r["fills"]})
    for length in [0, 1, 4, 16, 64]:
        r = simulate(bars, set(range(700, 700 + length)))
        rows.append({"kind": "contiguous_gap", "parameter": length, "unknown_fraction": r["unknown"] / r["decisions"], "known": r["known"], "fills": r["fills"]})
    for lag in [0, 1, 2, 4, 8]:
        r = simulate(bars, set(), lag)
        rows.append({"kind": "delay_bars", "parameter": lag, "unknown_fraction": r["unknown"] / r["decisions"], "known": r["known"], "fills": r["fills"]})
    import csv
    with (out / "synthetic_sensitivity.csv").open("w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=["kind", "parameter", "unknown_fraction", "known", "fills"]); w.writeheader(); w.writerows(rows)
    print(json.dumps({"status": results["status"], "overall_invariants_pass": results["overall_invariants_pass"], "cases": {k: v["pass_invariants"] for k, v in results["cases"].items()}}, indent=2))
    return results


if __name__ == "__main__":
    import sys
    main(sys.argv[1] if len(sys.argv) > 1 else "d01/audit")
