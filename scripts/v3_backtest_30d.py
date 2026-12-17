"""30-day simplified V3 historical backtest (research only, no orders).

Signals: DF-2 trend/wave + DF-4 DVL V2/E/web/'3x15m' grades computed causally per 4h bar.
Trades: long-only; A/B entry at next 4h open; hard stop at nearest web support *0.99;
ATR trailing (ratchet-only); 50% dynamic harvest at V2 high + bull/extreme-hot; exit on
E bearish + V down or stop. Fees+slippage 7 bps per side; funding excluded.
No historical order-book depth: DVL depth feature is omitted (confidence/limitations apply).
Factor anchors are static current manual configs (lookahead caveat).

Variants:
  baseline: A risk 8%, B risk 2%, ATR trail 2.5x
  adaptive: trend strength (|EMA200 slope|/20bars) strong>=1.0, moderate>=0.5, weak<0.5
            -> A risk 8/5/2%, B 2/1.5/0.5%, trail 2.5/2.0/1.5x
"""
from __future__ import annotations

import json
import math
import os
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.wave_filter import compute_series  # noqa: E402
from emergenzix_api.duel_value_filter import analyze_dvl  # noqa: E402

BASE = "https://fapi.binance.com"
PROXY = os.environ.get("IRON_HORIZON_PROXY") or "http://127.0.0.1:7890"
OUT = ROOT / "data/research/v3-backtest-30d.json"
SYMBOLS = ["WDCUSDT", "STXXUSDT", "BTCUSDT", "ETHUSDT"]


def get(client, path, params):
    r = client.get(BASE + path, params=params)
    r.raise_for_status()
    return r.json()


def fetch_klines(client, symbol, interval, start_ms, end_ms):
    out = []
    cur = start_ms
    step = 4 * 3600 * 1000 if interval == "4h" else 900_000
    while cur < end_ms:
        data = get(client, "/fapi/v1/klines", {"symbol": symbol, "interval": interval,
                                              "startTime": cur, "endTime": end_ms, "limit": 1500})
        if not data:
            break
        out.extend(data)
        last = int(data[-1][0])
        if last + step <= cur:
            break
        cur = last + step
        time.sleep(0.05)
    # dedupe / sort
    rows = {}
    for x in out:
        rows[int(x[0])] = x
    return [rows[k] for k in sorted(rows)]


def rows_ohlc(raw):
    return [{"t": int(x[0]), "open": float(x[1]), "high": float(x[2]), "low": float(x[3]),
             "close": float(x[5]) if False else float(x[4]), "volume": float(x[5]),
             "quote_volume": float(x[7]) if len(x) > 7 else 0.0,
             "taker_buy_quote": float(x[10]) if len(x) > 10 else 0.0} for x in raw]


def atr14(rows):
    out = []
    trs = []
    prev = None
    for r in rows:
        h, l, c = float(r["high"]), float(r["low"]), float(r["close"])
        tr = h - l if prev is None else max(h - l, abs(h - prev), abs(l - prev))
        trs.append(tr)
        out.append(sum(trs[-14:]) / min(len(trs), 14))
        prev = c
    return out


def wave_state(pct_b, wave_z):
    if pct_b is None:
        return "warmup"
    if pct_b > 1.0 or (wave_z is not None and wave_z > 2.0):
        return "extreme_hot"
    if pct_b > 0.8 or (wave_z is not None and wave_z > 1.5):
        return "hot"
    if pct_b < 0.0 or (wave_z is not None and wave_z < -2.0):
        return "extreme_cold"
    if pct_b < 0.2 or (wave_z is not None and wave_z < -1.5):
        return "cold"
    return "normal"


def trend_state(slope):
    if slope is None:
        return "unknown"
    return "up" if slope > 0.5 else ("down" if slope < -0.5 else "range")


def strength_bucket(slope):
    if slope is None:
        return "weak"
    a = abs(float(slope))
    return "strong" if a >= 1.0 else ("moderate" if a >= 0.5 else "weak")


def build_signals(symbol, rows4, raw15, hist, funding_map, anchor, start_ms, end_ms):
    """Return per-4h-bar signal rows inside [start_ms,end_ms) (causal only)."""
    closes15 = {int(x[0]): float(x[4]) for x in raw15}
    rows = rows_ohlc(rows4)
    # map histories sorted by timestamp
    def pref(hist_list, ts):
        return [x for x in hist_list if int(x.get("timestamp") or 0) <= ts]
    oi = sorted(hist.get("oi") or [], key=lambda x: int(x.get("timestamp") or 0))
    tp = sorted(hist.get("top_pos") or [], key=lambda x: int(x.get("timestamp") or 0))
    ta = sorted(hist.get("top_acct") or [], key=lambda x: int(x.get("timestamp") or 0))
    gl = sorted(hist.get("global") or [], key=lambda x: int(x.get("timestamp") or 0))
    out = []
    prev_v = {}
    for i in range(3, len(rows)):
        if len(rows) < 20:
            break
        if rows[i]["t"] < start_ms or rows[i]["t"] >= end_ms:
            continue
        ts_close = rows[i]["t"] + 4 * 3600 * 1000
        base = compute_series(rows[:i + 1], trend_period=200, bb_window=20)
        slope = base.get("trend_slope_pct")
        trend = trend_state(slope)
        ws = wave_state(base["pct_b"][-1], base["wave_z"][-1])
        # 3x15m confirmation: last 4 completed 15m closes at/just before 4h close
        cs = [closes15.get(ts_close - k * 900_000) for k in (4, 3, 2, 1)]
        confirm = "missing"
        if all(c is not None for c in cs):
            diffs = [cs[j] - cs[j - 1] for j in range(1, 4)]
            confirm = "up" if all(d > 0 for d in diffs) else ("down" if all(d < 0 for d in diffs) else "mixed")
        fr = None
        for fts, rate in funding_map:
            if fts <= ts_close:
                fr = rate
            else:
                break
        dvl = analyze_dvl(rows[:i + 1], oi_hist=pref(oi, ts_close), top_pos_hist=pref(tp, ts_close),
                          top_acct_hist=pref(ta, ts_close), global_hist=pref(gl, ts_close),
                          funding_rate=fr, depth=None, factor_anchor=anchor,
                          previous_v_mid=prev_v.get("v_mid"), market_state={"trend": trend, "wave": ws},
                          intraday_confirm=confirm)
        v2 = dvl.get("v2") or {}
        if v2.get("mid") is not None:
            prev_v = {"v_mid": v2.get("mid")}
        out.append({
            "i": i, "t": rows[i]["t"], "close": rows[i]["close"], "grade": dvl.get("entry_grade"),
            "e_state": dvl.get("e_state"), "e_slope": dvl.get("e_slope"), "e_direction": dvl.get("e_direction"),
            "wave": ws, "trend": trend, "slope": slope,
            "strength": strength_bucket(slope), "web": dvl.get("web") or {},
            "short_grade": dvl.get("short_entry_grade"),
            "v2_low": v2.get("low"), "v2_high": v2.get("high"), "v_state": v2.get("v_state"),
            "price_position": v2.get("price_position"), "confirm": confirm,
            "v2": v2,
        })
    return out, rows


def simulate(signal_rows, rows, variant, start_ms, end_ms):
    step = 0.01
    cash = 1000.0
    qty = 0.0
    entry = None
    stop = None
    high_water = None
    high_v2_high = None
    harvested = False
    pending = None
    trades = []
    equity_curve = []
    atr = atr14(rows)
    by_i = {s["i"]: s for s in signal_rows}
    for i in range(3, len(rows)):
        r = rows[i]
        if r["t"] < start_ms:
            continue
        if r["t"] >= end_ms:
            break
        # 1) pending entry at this open
        if qty <= 0 and pending is not None:
            entry_raw = float(r["open"])
            stop_raw = float(pending["stop"])
            if stop_raw > 0 and entry_raw > stop_raw:
                if variant == "adaptive":
                    risk = {"strong": 0.08, "moderate": 0.05, "weak": 0.02}[pending["strength"]] if pending["grade"] == "A" else {"strong": 0.02, "moderate": 0.015, "weak": 0.005}[pending["strength"]]
                else:
                    risk = 0.08 if pending["grade"] == "A" else 0.02
                risk_amount = cash * risk
                q = math.floor((risk_amount / (entry_raw - stop_raw)) / step + 1e-9) * step
                notional = q * entry_raw
                if q > 0 and notional >= 5 and notional <= cash * 10:
                    fill = entry_raw * 1.0007
                    qty = round(q, 2)
                    cash -= qty * fill
                    entry = fill
                    stop = stop_raw
                    high_water = float(r["high"])
                    high_v2_high = pending["v2_high"]
                    harvested = False
                    trades.append({"type": "entry", "i": i, "t": r["t"], "grade": pending["grade"],
                                   "price": fill, "qty": qty, "stop": stop, "risk_pct": risk})
        # 2) stop check intrabar
        if qty > 0:
            if float(r["low"]) <= stop:
                fill = min(float(r["open"]), stop) * (1 - 0.0007)
                cash += qty * fill
                trades.append({"type": "stop", "i": i, "price": fill, "qty": qty})
                qty = 0.0; entry = None; stop = None; pending = None; high_water = None; harvested = False
            else:
                # trailing stop ratchet after bar
                high_water = max(high_water or 0.0, float(r["high"]))
                if variant == "adaptive":
                    k = {"strong": 2.5, "moderate": 2.0, "weak": 1.5}.get(str((by_i.get(i) or {}).get("strength") or "weak"), 1.5)
                else:
                    k = 2.5
                cand = high_water - k * atr[i]
                if cand > stop and cand < float(r["close"]):
                    stop = cand
                # 3) dynamic harvest: V2 high + bull/extreme or extreme_hot
                sig = by_i.get(i) or {}
                if (not harvested and high_v2_high and float(r["high"]) >= high_v2_high
                        and (sig.get("e_state") in ("bullish", "extreme_bull") or sig.get("wave") == "extreme_hot")):
                    sell_q = round(math.floor(qty * 0.5 / step) * step, 2)
                    if sell_q > 0:
                        fill = float(r["close"]) * (1 - 0.0007)
                        cash += sell_q * fill
                        qty = round(qty - sell_q, 2)
                        harvested = True
                        stop = max(stop, entry)
                        trades.append({"type": "harvest", "i": i, "price": fill, "qty": sell_q, "v2_high": high_v2_high})
                # 4) full exit on E bearish + V down
                if qty > 0 and sig.get("e_state") in ("bearish", "extreme_bear") and (sig.get("v_state") == "down"):
                    fill = float(r["close"]) * (1 - 0.0007)
                    cash += qty * fill
                    trades.append({"type": "bear_exit", "i": i, "price": fill, "qty": qty})
                    qty = 0.0; entry = None; stop = None; high_water = None; harvested = False; pending = None
        # 5) new signal at this close for next open
        if qty <= 0 and pending is None and i in by_i:
            sig = by_i[i]
            if sig.get("grade") in ("A", "B"):
                support = (sig.get("web") or {}).get("nearest_support")
                if support and 0 < float(support) < float(r["close"]):
                    pending = {"stop": round(float(support) * 0.99, 2), "grade": sig["grade"],
                               "strength": sig["strength"], "v2_high": sig.get("v2_high")}
        equity_curve.append({"i": i, "t": r["t"], "equity": round(cash + qty * float(r["close"]), 4),
                             "qty": qty})
    # final mark-to-market
    if qty > 0:
        cash += qty * float(rows[-1]["close"]) * (1 - 0.0007)
        qty = 0.0
    peak = max([1000.0] + [x["equity"] for x in equity_curve])
    maxdd = 0.0
    peak2 = 1000.0
    for x in equity_curve:
        peak2 = max(peak2, x["equity"])
        maxdd = max(maxdd, (peak2 - x["equity"]) / peak2 if peak2 > 0 else 0)
    entries = [t for t in trades if t["type"] == "entry"]
    gross_wins = 0
    return {"variant": variant, "final_equity": round(cash, 2), "total_return_pct": round((cash / 1000 - 1) * 100, 2),
            "max_dd_pct": round(maxdd * 100, 2), "entries": len(entries),
            "harvests": len([t for t in trades if t["type"] == "harvest"]),
            "trades": trades, "equity_curve": equity_curve}


def main():
    end = datetime.now(UTC).replace(microsecond=0)
    start = end - timedelta(days=30)
    start_ms = int(start.timestamp() * 1000); end_ms = int(end.timestamp() * 1000)
    warm_ms = int((start - timedelta(days=60)).timestamp() * 1000)
    anchors = json.loads((ROOT / "data/research/dvl-value-anchors.json").read_text(encoding="utf-8"))
    result = {"generated_at": end.isoformat(), "period": {"start": start.isoformat(), "end": end.isoformat()},
              "assumptions": {"long_only": True, "entry": "next 4h open after A/B grade",
                              "stop": "nearest web support * 0.99; ATR trailing ratchet",
                              "harvest": "50% at V2 high + bull/extreme hot; remainder trail",
                              "fees_slippage_bps_per_side": 7, "funding": "excluded",
                              "depth_history": "unavailable -> omitted (DVL confidence lower)",
                              "factor_anchors": "static current manual configs (lookahead caveat)",
                              "ladder_adds": "simplified run: not simulated (A/B initial entries only)"},
              "symbols": {}}
    with httpx.Client(proxy=PROXY, timeout=30.0) as c:
        for sym in SYMBOLS:
            raw4 = fetch_klines(c, sym, "4h", warm_ms, end_ms)
            raw15 = fetch_klines(c, sym, "15m", start_ms - 4 * 3600 * 1000, end_ms)
            hist = {}
            for key, path in (("oi", "/futures/data/openInterestHist"),
                              ("top_pos", "/futures/data/topLongShortPositionRatio"),
                              ("top_acct", "/futures/data/topLongShortAccountRatio"),
                              ("global", "/futures/data/globalLongShortAccountRatio")):
                try:
                    hist[key] = get(c, path, {"symbol": sym, "period": "4h", "limit": 500})
                except Exception:
                    hist[key] = []
            funding = []
            try:
                rawf = get(c, "/fapi/v1/fundingRate", {"symbol": sym, "startTime": start_ms, "endTime": end_ms, "limit": 1000})
                funding = sorted([(int(x["fundingTime"]), float(x["fundingRate"])) for x in rawf])
            except Exception:
                pass
            signals, rows = build_signals(sym, raw4, raw15, hist, funding, anchors.get(sym), start_ms, end_ms)
            # keep only signal bars in the last 30d for analysis, but rows full for traces
            res = {"signals": {g: sum(1 for s in signals if s["grade"] == g) for g in ("A", "B", "NO_TRADE")},
                   "bars": len(signals), "variants": {}}
            for variant in ("baseline", "adaptive"):
                res["variants"][variant] = simulate(signals, rows, variant, start_ms, end_ms)
            result["symbols"][sym] = res
            print(sym, "bars", len(signals), "signals", res["signals"],
                  "baseline", res["variants"]["baseline"]["total_return_pct"], res["variants"]["baseline"]["entries"],
                  "adaptive", res["variants"]["adaptive"]["total_return_pct"], res["variants"]["adaptive"]["entries"], flush=True)
    OUT.write_text(json.dumps(result, ensure_ascii=False, indent=1), encoding="utf-8")
    print("WROTE", OUT)


if __name__ == "__main__":
    main()
