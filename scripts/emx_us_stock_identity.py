"""WDC/STX stock-identity (vessel profile) study from 20-year daily data."""
from __future__ import annotations

import argparse
import json
import math
import statistics
import sys
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_state64_v3_daily import build  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402


def returns(rows):
    out = []
    for i in range(1, len(rows)):
        if float(rows[i - 1]["close"]) > 0:
            out.append((int(rows[i]["t"]), float(rows[i]["close"]) / float(rows[i - 1]["close"]) - 1))
    return out


def profile(name, rows, start_ms, end_ms, spx_ret):
    r = build(rows, start_ms, end_ms)
    daily = [x for x in rows if start_ms <= int(x["t"]) + 86400000 <= end_ms]
    rets = [float(daily[i]["close"]) / float(daily[i - 1]["close"]) - 1
            for i in range(1, len(daily)) if float(daily[i - 1]["close"]) > 0]
    mean = statistics.mean(rets) if rets else 0.0
    vol = statistics.pstdev(rets) * math.sqrt(252) if len(rets) > 1 else 0.0
    equity = 1.0
    peak = 1.0
    maxdd = 0.0
    for x in rets:
        equity *= 1 + x
        peak = max(peak, equity)
        maxdd = max(maxdd, (peak - equity) / peak)
    # beta/correlation against S&P 500 aligned by timestamp
    spx = dict(spx_ret)
    pairs = [(t, x, spx[t]) for t, x in returns(rows) if t in spx]
    if len(pairs) > 2:
        xs = [p[1] for p in pairs]
        ys = [p[2] for p in pairs]
        mb = statistics.mean(xs)
        ms = statistics.mean(ys)
        cov = sum((a - mb) * (b - ms) for a, b in zip(xs, ys)) / len(pairs)
        v = sum((b - ms) ** 2 for b in ys) / len(pairs)
        beta = cov / v if v else None
        corr = cov / (statistics.pstdev(xs) * statistics.pstdev(ys)) if statistics.pstdev(xs) and statistics.pstdev(ys) else None
    else:
        beta = corr = None
    atr14 = []
    if len(daily) > 14:
        tr = []
        prev = None
        for x in daily:
            h, l, c = float(x["high"]), float(x["low"]), float(x["close"])
            tr.append(h - l if prev is None else max(h - l, abs(h - prev), abs(l - prev)))
            prev = c
        atr14 = [sum(tr[max(0, i - 13):i + 1]) / min(14, i + 1) for i in range(len(tr))]
    atr_pct = statistics.median(a / float(x["close"]) for a, x in zip(atr14, daily) if float(x["close"]) > 0) if atr14 else None
    counts = [x["n"] for x in r["states"]]
    total = sum(counts) or 1
    entropy = -sum((n / total) * math.log(n / total) for n in counts if n > 0) / math.log(64) if counts else None
    return {
        "name": name, "bars": r["bars"], "valid": r["valid"],
        "current_state": (r.get("current") or {}).get("label"),
        "current_state_n": (r.get("current") or {}).get("state_n"),
        "ann_vol": round(vol, 4), "mean_daily_ret": round(mean, 6),
        "max_drawdown": round(maxdd, 4), "median_atr_pct": round(atr_pct, 4) if atr_pct is not None else None,
        "beta_to_spx": round(beta, 3) if beta is not None else None,
        "corr_to_spx": round(corr, 3) if corr is not None else None,
        "median_volume": round(statistics.median(float(x["volume"]) for x in daily), 1) if daily else None,
        "state_entropy": round(entropy, 4) if entropy is not None else None,
        "top_states": r["states"][:5],
        "states_observed": r["nonempty"],
    }, r


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default=str(ROOT / "outputs" / "emx-us-stock-identity"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    args = ap.parse_args()
    start = int(datetime(2006, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    with httpx.Client(proxy=args.proxy, timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        wdc = fetch(c, "WDC", "1d", "20y")["rows"]
        stx = fetch(c, "STX", "1d", "20y")["rows"]
        spx = fetch(c, "^GSPC", "1d", "20y")["rows"]
    spx_ret = returns(spx)
    wp, wr = profile("WDC", wdc, start, end, spx_ret)
    sp, sr = profile("STX", stx, start, end, spx_ret)
    # compare state probability vectors
    by_w = {x["label"]: x for x in wr["states"]}
    by_s = {x["label"]: x for x in sr["states"]}
    common = [l for l in by_w if by_w[l]["p_up_6"] is not None and by_s[l]["p_up_6"] is not None]
    xs = [by_w[l]["p_up_6"] for l in common]
    ys = [by_s[l]["p_up_6"] for l in common]
    if len(xs) > 2:
        mx, my = statistics.mean(xs), statistics.mean(ys)
        cov = sum((a - mx) * (b - my) for a, b in zip(xs, ys)) / len(xs)
        vx = sum((a - mx) ** 2 for a in xs)
        vy = sum((b - my) ** 2 for b in ys)
        corr = cov / math.sqrt((vx / len(xs)) * (vy / len(ys))) if vx and vy else None
    else:
        corr = None
    out = {"window": ["2006-01-01", "2026-12-18"], "wdc": wp, "stx": sp,
           "compare": {"common_states": len(common), "state_p_up_6_corr": round(corr, 3) if corr is not None else None,
                       "wdc_current": wp["current_state"], "stx_current": sp["current_state"],
                       "wdc_identity": "US storage / cyclical / beta-sensitive"}}
    Path(args.out).mkdir(parents=True, exist_ok=True)
    (Path(args.out) / "summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(out, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
