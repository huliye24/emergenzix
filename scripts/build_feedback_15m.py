"""BTC 15m feedback dataset (2026-11-17..12-17), research only.

Features: 4h V3 state (trend/slope/wave/E/E-slope/V2/web), 15m EMA200/slope,
Donchian20 breakout, ATR/ATR%, 3x5m confirmation, allowed direction.
Labels: forward MFE/MAE in R and 1R/2R hit flags for 4h (16x15m) and 24h (96x15m)
horizons, R=1.5*ATR15m, 7bps/side. Includes all bars, not only signals (no survivorship).
No 15m OI/E history: 15m OI/top is only ~5 days; only price/vol + 4h regime are used.
"""
from __future__ import annotations

import bisect
import json
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend")); sys.path.insert(0, str(ROOT / "scripts"))
from v3_backtest_30d import fetch_klines, get, build_signals  # noqa: E402
from emergenzix_api.feedback import forward_labels, append_jsonl  # noqa: E402

START = datetime(2026, 11, 17, 12, tzinfo=UTC)
END = datetime(2026, 12, 17, 8, tzinfo=UTC)
END_MS = int(END.timestamp() * 1000)
START_MS = int(START.timestamp() * 1000)
WARM4 = int((START - timedelta(days=90)).timestamp() * 1000)
WARM15 = int((START - timedelta(days=3)).timestamp() * 1000)
WARM5 = int((START - timedelta(days=1)).timestamp() * 1000)
FEE = 7.0


def ema(vals, p):
    k = 2 / (p + 1); e = vals[0]; out = []
    for v in vals:
        e = v * k + e * (1 - k); out.append(e)
    return out


def atr(rows, p=14):
    out = []; trs = []; prev = None
    for r in rows:
        tr = r["high"] - r["low"] if prev is None else max(r["high"] - r["low"], abs(r["high"] - prev), abs(r["low"] - prev))
        trs.append(tr); out.append(sum(trs[-p:]) / min(len(trs), p)); prev = r["close"]
    return out


def fetch5(client, start, end):
    out = {}; cur = start
    while cur < end:
        r = client.get("https://fapi.binance.com/fapi/v1/klines", params={"symbol": "BTCUSDT", "interval": "5m",
                                                                         "startTime": cur, "endTime": end, "limit": 1500})
        d = r.json()
        if not d:
            break
        for x in d:
            out[int(x[0])] = x
        cur = int(d[-1][0]) + 300_000
        time.sleep(0.02)
    return [{"t": k, "open": float(out[k][1]), "high": float(out[k][2]), "low": float(out[k][3]), "close": float(out[k][4])}
            for k in sorted(out)]


def main():
    anchors = json.loads((ROOT / "data/research/dvl-value-anchors.json").read_text(encoding="utf-8"))
    outdir = ROOT / "data/research/feedback"
    outdir.mkdir(parents=True, exist_ok=True)
    out_path = outdir / "decisions_15m_btc.jsonl"
    if out_path.exists():
        out_path.unlink()
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0) as c:
        raw4 = fetch_klines(c, "BTCUSDT", "4h", WARM4, END_MS)
        raw15 = fetch_klines(c, "BTCUSDT", "15m", WARM15, END_MS)
        raw5 = fetch5(c, WARM5, END_MS)
        hist = {}
        for key, path in (("oi", "/futures/data/openInterestHist"),
                          ("top_pos", "/futures/data/topLongShortPositionRatio"),
                          ("top_acct", "/futures/data/topLongShortAccountRatio"),
                          ("global", "/futures/data/globalLongShortAccountRatio")):
            hist[key] = get(c, path, {"symbol": "BTCUSDT", "period": "4h", "limit": 500})
        rawf = get(c, "/fapi/v1/fundingRate", {"symbol": "BTCUSDT",
                                               "startTime": int((START - timedelta(days=2)).timestamp() * 1000),
                                               "endTime": END_MS, "limit": 1000})
        funding = sorted([(int(x["fundingTime"]), float(x["fundingRate"])) for x in rawf])
        sig4, rows4 = build_signals("BTCUSDT", raw4, raw15, hist, funding, anchors.get("BTCUSDT"), START_MS, END_MS)
    rows15 = [{"t": r["t"], "open": float(r["open"]), "high": float(r["high"]), "low": float(r["low"]), "close": float(r["close"]),
               "volume": float(r.get("volume") or 0)} for r in rows4[:0]]  # placeholder
    # rebuild 15m rows from raw15 raw klines
    rows15 = []
    for x in raw15:
        rows15.append({"t": int(x[0]), "open": float(x[1]), "high": float(x[2]), "low": float(x[3]), "close": float(x[4]),
                       "volume": float(x[5])})
    closes = [r["close"] for r in rows15]
    e200 = ema(closes, 200)
    a15 = atr(rows15, 14)
    c5 = {r["t"]: r["close"] for r in raw5}
    # 4h state indexed by close time
    t4close = [s["t"] + 4 * 3600 * 1000 for s in sig4]
    # include pre-period state by using a synthetic state from last known 4h state
    def state4_at(close_ms):
        j = bisect.bisect_right(t4close, close_ms) - 1
        return sig4[j] if j >= 0 else None
    def confirm(close_ms, direction):
        vals = [c5.get(close_ms - k * 300000) for k in (4, 3, 2, 1)]
        if any(v is None for v in vals):
            return False
        diffs = [vals[i] - vals[i - 1] for i in (1, 2, 3)]
        return all(d > 0 for d in diffs) if direction == "long" else all(d < 0 for d in diffs)
    n = 0; stats = {"rows": 0, "long_signals": 0, "short_signals": 0, "up_bars": 0, "down_bars": 0, "range_bars": 0}
    sig_long_hits = []; sig_short_hits = []
    for i, r in enumerate(rows15):
        t = r["t"]; close = r["close"]
        if t < START_MS or t >= END_MS:
            continue
        s4 = state4_at(t + 900_000)
        trend = s4.get("trend") if s4 else "unknown"
        if trend == "up": stats["up_bars"] += 1
        elif trend == "down": stats["down_bars"] += 1
        else: stats["range_bars"] += 1
        prior = closes[max(0, i - 20):i]
        prior_hi = max(prior) if prior else close
        prior_lo = min(prior) if prior else close
        long_sig = bool(trend == "up" and prior and close > prior_hi and close > e200[i] and e200[i] > e200[max(0, i - 20)] and confirm(t + 900_000, "long"))
        short_sig = bool(trend == "down" and prior and close < prior_lo and close < e200[i] and e200[i] < e200[max(0, i - 20)] and confirm(t + 900_000, "short"))
        if long_sig: stats["long_signals"] += 1
        if short_sig: stats["short_signals"] += 1
        entry_idx = i + 1
        if entry_idx >= len(rows15):
            continue
        entry = rows15[entry_idx]["open"]
        R = 1.5 * a15[i]
        if R <= 0:
            continue
        ll = forward_labels(rows15, entry_idx, "long", entry, entry - R, horizon_bars=16, fee_bps=FEE)
        sl = forward_labels(rows15, entry_idx, "short", entry, entry + R, horizon_bars=16, fee_bps=FEE)
        ll24 = forward_labels(rows15, entry_idx, "long", entry, entry - R, horizon_bars=96, fee_bps=FEE)
        sl24 = forward_labels(rows15, entry_idx, "short", entry, entry + R, horizon_bars=96, fee_bps=FEE)
        v2 = (s4 or {}).get("v2") or {}; web = (s4 or {}).get("web") or {}
        rec = {
            "recorded_at": datetime.now(UTC).isoformat(), "source": "v3_15m_replay", "symbol": "BTCUSDT",
            "time": datetime.fromtimestamp(t / 1000, tz=UTC).isoformat(), "bar_close": close,
            "features": {
                "trend_4h": trend, "slope_4h": (s4 or {}).get("slope"), "wave_4h": (s4 or {}).get("wave"),
                "e_state": (s4 or {}).get("e_state"), "e_slope": (s4 or {}).get("e_slope"),
                "v2_low": (s4 or {}).get("v2_low"), "v2_mid": v2.get("mid"), "v2_high": (s4 or {}).get("v2_high"),
                "v_state": v2.get("v_state"), "price_position": (s4 or {}).get("price_position"),
                "web_state": web.get("web_state"), "nearest_support": web.get("nearest_support"),
                "nearest_resistance": web.get("nearest_resistance"),
                "atr_15m": round(a15[i], 4), "atr_pct_15m": round(a15[i] / close * 100, 3) if close else None,
                "ema200_15m": round(e200[i], 2), "ema200_slope_15m": round(e200[i] - e200[max(0, i - 20)], 2),
                "donchian_high": round(prior_hi, 2), "donchian_low": round(prior_lo, 2),
                "confirm_5m_long": confirm(t + 900_000, "long"), "confirm_5m_short": confirm(t + 900_000, "short"),
            },
            "allowed": {"long": trend == "up", "short": trend == "down"},
            "signals": {"long": long_sig, "short": short_sig},
            "entry_candidate": entry,
            "label_spec": {"R": "1.5*ATR15m", "horizon_15m_bars": 16, "also_24h_15m_bars": 96, "fee_bps_side": FEE},
            "long_labels": ll, "short_labels": sl, "long_labels_24h": ll24, "short_labels_24h": sl24,
            "model_action": None,
        }
        append_jsonl(out_path, rec); n += 1
        if long_sig: sig_long_hits.append(ll)
        if short_sig: sig_short_hits.append(sl)
    def stats_hit(vals):
        return {"n": len(vals), "hit_1R": round(sum(1 for x in vals if x.get("hit_1R")) / len(vals), 3) if vals else 0,
                "hit_2R": round(sum(1 for x in vals if x.get("hit_2R")) / len(vals), 3) if vals else 0}
    summary = {"generated_at": datetime.now(UTC).isoformat(), "period": {"start": START.isoformat(), "end": END.isoformat()},
               **stats, "rows": n, "signal_stats": {"long": stats_hit(sig_long_hits), "short": stats_hit(sig_short_hits)},
               "note": "15m OI/E/V2 full history unavailable; 4h V3 state used as regime. Labels from next 15m open; R=1.5*ATR15m; fees 7bps/side."}
    (outdir / "summary_15m_btc.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(summary, ensure_ascii=False), flush=True)

if __name__ == "__main__":
    main()
