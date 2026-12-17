"""30-day V3 long+short historical backtest (research only).

Reuses data/signal builder from v3_backtest_30d. Adds short mirror:
  A short: trend down + E bearish + E slope falling + wave normal/hot + 3x15m down
  B short: trend down/range + inside V2 + V down/flat + E weak + web below resistance + 3x15m down
  entry next 4h open; stop nearest resistance*1.01; ATR trailing (ratchet down);
  50% harvest at V2 low + bearish/extreme-cold; exit on E bull + V up or stop.
Runs modes long/short/both x baseline/adaptive.
"""
from __future__ import annotations

import json
import math
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from v3_backtest_30d import (BASE, PROXY, SYMBOLS, fetch_klines, build_signals, atr14)  # noqa: E402
from emergenzix_api.wave_filter import compute_series  # noqa: E402
from emergenzix_api.duel_value_filter import analyze_dvl  # noqa: E402

OUT = ROOT / "data/research/v3-backtest-30d-both.json"
SLIP = 0.0007


def get(c, path, params):
    r = c.get(BASE + path, params=params)
    r.raise_for_status()
    return r.json()


def risk_for(variant, grade, strength, side):
    if variant == "adaptive":
        if grade == "A":
            return {"strong": 0.08, "moderate": 0.05, "weak": 0.02}.get(strength, 0.02)
        return {"strong": 0.02, "moderate": 0.015, "weak": 0.005}.get(strength, 0.005)
    return 0.08 if grade == "A" else 0.02


def simulate(signal_rows, rows, variant, mode, start_ms, end_ms, step=0.01):
    cash = 1000.0
    qty = 0.0
    side = 0
    entry = stop = None
    extreme = None
    v2_target = None
    harvested = False
    pending = None
    trades = []
    curve = []
    atr = atr14(rows)
    by_i = {s["i"]: s for s in signal_rows}
    for i in range(3, len(rows)):
        r = rows[i]
        if r["t"] < start_ms:
            continue
        if r["t"] >= end_ms:
            break
        # exit if stop hit (intrabar) before new entry handling
        if qty > 0:
            if side == 1 and float(r["low"]) <= stop:
                fill = min(float(r["open"]), stop) * (1 - SLIP)
                cash += qty * fill
                trades.append({"type": "stop", "side": "long", "price": fill, "qty": qty, "i": i})
                qty = 0.0; side = 0; entry = stop = extreme = None; v2_target = None; harvested = False; pending = None
            elif side == -1 and float(r["high"]) >= stop:
                fill = max(float(r["open"]), stop) * (1 + SLIP)
                cash -= qty * fill
                trades.append({"type": "stop", "side": "short", "price": fill, "qty": qty, "i": i})
                qty = 0.0; side = 0; entry = stop = extreme = None; v2_target = None; harvested = False; pending = None
        # entry at this open (signal from prior bar)
        if qty <= 0 and pending is not None:
            entry_raw = float(r["open"]); raw_stop = float(pending["stop"])
            if (pending["side"] == 1 and entry_raw > raw_stop) or (pending["side"] == -1 and raw_stop > entry_raw):
                d = entry_raw - raw_stop if pending["side"] == 1 else raw_stop - entry_raw
                risk = risk_for(variant, pending["grade"], pending["strength"], pending["side"])
                q = math.floor((cash * risk / d) / step + 1e-9) * step
                notional = q * entry_raw
                if q > 0 and notional >= 5 and notional <= cash * 10:
                    if pending["side"] == 1:
                        fill = entry_raw * (1 + SLIP); cash -= q * fill; side = 1
                    else:
                        fill = entry_raw * (1 - SLIP); cash += q * fill; side = -1
                    qty = round(q, 6); entry = fill; stop = raw_stop; extreme = float(r["high"]) if side == 1 else float(r["low"])
                    v2_target = pending["target"]; harvested = False
                    trades.append({"type": "entry", "side": "long" if side == 1 else "short",
                                   "grade": pending["grade"], "price": fill, "qty": qty, "stop": stop, "i": i})
            pending = None
        # manage position on this bar
        if qty > 0:
            sig = by_i.get(i) or {}
            if side == 1:
                extreme = max(extreme or 0.0, float(r["high"]))
                k = ({"strong": 2.5, "moderate": 2.0, "weak": 1.5}.get(str(sig.get("strength") or "weak"), 1.5)
                     if variant == "adaptive" else 2.5)
                cand = extreme - k * atr[i]
                if cand > stop and cand < float(r["close"]):
                    stop = cand
                if (not harvested and v2_target and float(r["high"]) >= v2_target
                        and (sig.get("e_state") in ("bullish", "extreme_bull") or sig.get("wave") == "extreme_hot")):
                    sell_q = round(math.floor(qty * 0.5 / step) * step, 6)
                    if sell_q > 0:
                        fill = float(r["close"]) * (1 - SLIP); cash += sell_q * fill; qty = round(qty - sell_q, 6)
                        harvested = True; stop = max(stop, entry)
                        trades.append({"type": "harvest", "side": "long", "price": fill, "qty": sell_q, "i": i})
                if qty > 0 and sig.get("e_state") in ("bearish", "extreme_bear") and sig.get("v_state") == "down":
                    fill = float(r["close"]) * (1 - SLIP); cash += qty * fill
                    trades.append({"type": "bear_exit", "side": "long", "price": fill, "qty": qty, "i": i})
                    qty = 0.0; side = 0; entry = stop = extreme = None; harvested = False
            else:
                extreme = min(extreme if extreme is not None else 1e18, float(r["low"]))
                k = ({"strong": 2.5, "moderate": 2.0, "weak": 1.5}.get(str(sig.get("strength") or "weak"), 1.5)
                     if variant == "adaptive" else 2.5)
                cand = extreme + k * atr[i]
                if cand < stop and cand > float(r["close"]):
                    stop = cand
                if (not harvested and v2_target and float(r["low"]) <= v2_target
                        and (sig.get("e_state") in ("bearish", "extreme_bear") or sig.get("wave") == "extreme_cold")):
                    buy_q = round(math.floor(qty * 0.5 / step) * step, 6)
                    if buy_q > 0:
                        fill = float(r["close"]) * (1 + SLIP); cash -= buy_q * fill; qty = round(qty - buy_q, 6)
                        harvested = True; stop = min(stop, entry)
                        trades.append({"type": "harvest", "side": "short", "price": fill, "qty": buy_q, "i": i})
                if qty > 0 and sig.get("e_state") in ("bullish", "extreme_bull") and sig.get("v_state") == "up":
                    fill = float(r["close"]) * (1 + SLIP); cash -= qty * fill
                    trades.append({"type": "bull_exit", "side": "short", "price": fill, "qty": qty, "i": i})
                    qty = 0.0; side = 0; entry = stop = extreme = None; harvested = False
        # new signal at this close for next open
        if qty <= 0 and pending is None and i in by_i:
            sig = by_i[i]
            cands = []
            if mode in ("long", "both") and sig.get("grade") in ("A", "B"):
                sup = (sig.get("web") or {}).get("nearest_support")
                if sup and 0 < float(sup) < float(r["close"]):
                    cands.append({"side": 1, "stop": round(float(sup) * 0.99, 2), "grade": sig["grade"],
                                  "strength": sig.get("strength"), "target": sig.get("v2_high")})
            if mode in ("short", "both") and sig.get("short_grade") in ("A", "B"):
                res = (sig.get("web") or {}).get("nearest_resistance")
                if res and float(res) > float(r["close"]):
                    cands.append({"side": -1, "stop": round(float(res) * 1.01, 2), "grade": sig["short_grade"],
                                  "strength": sig.get("strength"), "target": sig.get("v2_low")})
            if cands:
                cands.sort(key=lambda x: (0 if x["grade"] == "A" else 1, 0 if x["side"] == 1 else 1))
                pending = cands[0]
        curve.append({"i": i, "equity": round(cash + side * qty * float(r["close"]), 4)})
    if qty > 0:
        fill = float(rows[-1]["close"]) * (1 - SLIP if side == 1 else 1 + SLIP)
        cash += qty * fill * (1 if side == 1 else -1)
        qty = 0.0
    peak = 1000.0; maxdd = 0.0
    for x in curve:
        peak = max(peak, x["equity"])
        maxdd = max(maxdd, (peak - x["equity"]) / peak if peak > 0 else 0)
    entries = [t for t in trades if t["type"] == "entry"]
    return {"variant": variant, "mode": mode, "final_equity": round(cash, 2),
            "total_return_pct": round((cash / 1000 - 1) * 100, 2), "max_dd_pct": round(maxdd * 100, 2),
            "entries": len(entries), "long_entries": sum(1 for t in entries if t["side"] == "long"),
            "short_entries": sum(1 for t in entries if t["side"] == "short"),
            "harvests": len([t for t in trades if t["type"] == "harvest"]),
            "trades": trades}


def main():
    end = datetime.now(UTC).replace(microsecond=0); start = end - timedelta(days=30)
    start_ms = int(start.timestamp() * 1000); end_ms = int(end.timestamp() * 1000)
    warm_ms = int((start - timedelta(days=60)).timestamp() * 1000)
    anchors = json.loads((ROOT / "data/research/dvl-value-anchors.json").read_text(encoding="utf-8"))
    steps = {"WDCUSDT": 0.01, "STXXUSDT": 0.01, "BTCUSDT": 0.001, "ETHUSDT": 0.001}
    try:
        with httpx.Client(proxy=PROXY, timeout=25.0) as ce:
            ei = ce.get(BASE + "/fapi/v1/exchangeInfo").json()
        for s in ei.get("symbols", []):
            if s["symbol"] in steps:
                for f in s.get("filters", []):
                    if f.get("filterType") == "LOT_SIZE":
                        steps[s["symbol"]] = float(f["stepSize"])
    except Exception:
        pass
    result = {"generated_at": end.isoformat(), "period": {"start": start.isoformat(), "end": end.isoformat()},
              "steps": steps,
              "assumptions": {"modes": ["long", "short", "both"], "variants": ["baseline", "adaptive"],
                              "stop": "web support/resistance *0.99/1.01", "trail": "ATR ratchet",
                              "harvest": "50% at V2 low/high + extreme", "fees_slippage_bps_side": 7,
                              "no_depth_history": True, "factor_anchors_static": True, "ladder_adds": "not simulated"},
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
            counts = {"A": sum(1 for s in signals if s["grade"] == "A"),
                      "B": sum(1 for s in signals if s["grade"] == "B"),
                      "short_A": sum(1 for s in signals if s.get("short_grade") == "A"),
                      "short_B": sum(1 for s in signals if s.get("short_grade") == "B")}
            res = {"signals": counts, "bars": len(signals), "variants": {}}
            for mode in ("long", "short", "both"):
                for variant in ("baseline", "adaptive"):
                    res["variants"][f"{mode}_{variant}"] = simulate(signals, rows, variant, mode, start_ms, end_ms,
                                                                    step=steps.get(sym, 0.01))
            result["symbols"][sym] = res
            print(sym, "signals", counts, {k: (v["total_return_pct"], v["entries"], v["long_entries"], v["short_entries"]) for k, v in res["variants"].items()}, flush=True)
    OUT.write_text(json.dumps(result, ensure_ascii=False, indent=1), encoding="utf-8")
    print("WROTE", OUT)


if __name__ == "__main__":
    main()

