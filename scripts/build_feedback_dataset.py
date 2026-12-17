"""Build feedback/ML decision dataset for 4h V3 BTC/WDC/STXX/ETH.

For every 4h bar:
- record all features (trend, wave, E, E slope, V2, web, 3x15m confirm, grades);
- record forward labels for both long/short candidates from next 4h open,
  using a standardized R = 3.5% of entry and 24h horizon;
- label both NO_TRADE and A/B rows (no survivorship bias).
15m OI/E/V history is not available for this period; 15m decision logging will be added separately.
"""
from __future__ import annotations

import json
import sys
from datetime import UTC, datetime, timedelta
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from v3_backtest_30d import fetch_klines, get, build_signals  # noqa: E402
from emergenzix_api.feedback import forward_labels, append_jsonl  # noqa: E402

FEATURE_START = datetime(2026, 11, 17, 12, tzinfo=UTC)
FEATURE_END = datetime(2026, 12, 17, 8, tzinfo=UTC)
DATA_END = FEATURE_END + timedelta(days=7)
SYMBOLS = ["WDCUSDT", "STXXUSDT", "BTCUSDT", "ETHUSDT"]
FEE_BPS = 7.0
HORIZON_BARS = 30  # 5 days on 4h (main label for swing trade)
HORIZON_24H_BARS = 6


def atr14(rows):
    out = []; trs = []; prev = None
    for r in rows:
        h, l, c = float(r["high"]), float(r["low"]), float(r["close"])
        tr = h - l if prev is None else max(h - l, abs(h - prev), abs(l - prev))
        trs.append(tr); out.append(sum(trs[-14:]) / min(len(trs), 14)); prev = c
    return out


def main():
    start_ms = int(FEATURE_START.timestamp() * 1000)
    end_ms = int(FEATURE_END.timestamp() * 1000)
    data_end_ms = int(DATA_END.timestamp() * 1000)
    warm_ms = int((FEATURE_START - timedelta(days=90)).timestamp() * 1000)
    anchors = json.loads((ROOT / "data/research/dvl-value-anchors.json").read_text(encoding="utf-8"))
    out_dir = ROOT / "data/research/feedback"
    out_dir.mkdir(parents=True, exist_ok=True)
    jsonl = out_dir / "decisions_4h.jsonl"
    if jsonl.exists():
        jsonl.unlink()
    all_records = []
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0) as c:
        for sym in SYMBOLS:
            raw4 = fetch_klines(c, sym, "4h", warm_ms, data_end_ms)
            raw15 = fetch_klines(c, sym, "15m", int((FEATURE_START - timedelta(hours=4)).timestamp() * 1000), data_end_ms)
            hist = {}
            for key, path in (("oi", "/futures/data/openInterestHist"),
                              ("top_pos", "/futures/data/topLongShortPositionRatio"),
                              ("top_acct", "/futures/data/topLongShortAccountRatio"),
                              ("global", "/futures/data/globalLongShortAccountRatio")):
                hist[key] = get(c, path, {"symbol": sym, "period": "4h", "limit": 500})
            rawf = get(c, "/fapi/v1/fundingRate", {"symbol": sym,
                                                   "startTime": int((FEATURE_START - timedelta(days=2)).timestamp() * 1000),
                                                   "endTime": data_end_ms, "limit": 1000})
            funding = sorted([(int(x["fundingTime"]), float(x["fundingRate"])) for x in rawf])
            signals, rows = build_signals(sym, raw4, raw15, hist, funding, anchors.get(sym), start_ms, end_ms)
            atr = atr14(rows)
            records = []
            for s in signals:
                entry_idx = s["i"] + 1
                if entry_idx >= len(rows):
                    continue
                entry = float(rows[entry_idx]["open"]) or float(s["close"])
                if entry <= 0:
                    continue
                r = entry * 0.035
                ll = forward_labels(rows, entry_idx, "long", entry, entry - r, horizon_bars=HORIZON_BARS, fee_bps=FEE_BPS)
                sl = forward_labels(rows, entry_idx, "short", entry, entry + r, horizon_bars=HORIZON_BARS, fee_bps=FEE_BPS)
                ll24 = forward_labels(rows, entry_idx, "long", entry, entry - r, horizon_bars=HORIZON_24H_BARS, fee_bps=FEE_BPS)
                sl24 = forward_labels(rows, entry_idx, "short", entry, entry + r, horizon_bars=HORIZON_24H_BARS, fee_bps=FEE_BPS)
                v2 = s.get("v2") or {}; web = s.get("web") or {}
                rec = {
                    "recorded_at": datetime.now(UTC).isoformat(),
                    "source": "v3_4h_replay",
                    "symbol": sym,
                    "time": datetime.fromtimestamp(s["t"] / 1000, tz=UTC).isoformat(),
                    "bar_close": s["close"],
                    "features": {
                        "trend": s.get("trend"), "trend_slope_pct": s.get("slope"),
                        "strength": s.get("strength"), "wave": s.get("wave"),
                        "e_state": s.get("e_state"), "e_slope": s.get("e_slope"), "e_direction": s.get("e_direction"),
                        "v2_low": s.get("v2_low"), "v2_mid": v2.get("mid"), "v2_high": s.get("v2_high"),
                        "v_state": v2.get("v_state"), "price_position": s.get("price_position"),
                        "web_state": web.get("web_state"), "nearest_support": web.get("nearest_support"),
                        "nearest_resistance": web.get("nearest_resistance"),
                        "confirm_15m": s.get("confirm"), "atr_4h": round(atr[s["i"]], 4) if s["i"] < len(atr) else None,
                        "atr_pct": round(atr[s["i"]] / s["close"] * 100, 3) if s["i"] < len(atr) and s["close"] else None,
                    },
                    "grades": {"long": s.get("grade"), "short": s.get("short_grade")},
                    "rule_action": "LONG_" + str(s.get("grade")) if s.get("grade") in ("A", "B") else (
                        "SHORT_" + str(s.get("short_grade")) if s.get("short_grade") in ("A", "B") else "NO_TRADE"),
                    "entry_candidate": entry,
                    "label_spec": {"direction": "both", "R": "3.5% entry", "horizon_4h_bars": HORIZON_BARS,
                                   "also_24h_4h_bars": HORIZON_24H_BARS, "fee_bps_side": FEE_BPS},
                    "long_labels": ll,
                    "short_labels": sl,
                    "long_labels_24h": ll24,
                    "short_labels_24h": sl24,
                    "model_action": None,
                }
                records.append(rec)
                append_jsonl(jsonl, rec)
            all_records.extend(records)
            print(sym, "decisions", len(records), flush=True)
    # summary
    def stats(rows, grade_key, label_key):
        vals = [r for r in rows if r.get("grades", {}).get(label_key.split("_")[0]) and r.get(label_key)]
        if not vals:
            return {"n": 0}
        return {"n": len(vals),
                "hit_1R": round(sum(1 for r in vals if r[label_key].get("hit_1R")) / len(vals), 3),
                "hit_2R": round(sum(1 for r in vals if r[label_key].get("hit_2R")) / len(vals), 3),
                "avg_mfe_r": round(sum(float(r[label_key].get("mfe_r") or 0) for r in vals) / len(vals), 3),
                "avg_mae_r": round(sum(float(r[label_key].get("mae_r") or 0) for r in vals) / len(vals), 3)}
    summary = {"generated_at": datetime.now(UTC).isoformat(), "period": {"start": FEATURE_START.isoformat(), "end": FEATURE_END.isoformat()},
               "symbols": {}, "total": len(all_records)}
    for sym in SYMBOLS:
        rows = [r for r in all_records if r["symbol"] == sym]
        summary["symbols"][sym] = {
            "decisions": len(rows),
            "long_A": sum(1 for r in rows if r["grades"].get("long") == "A"),
            "long_B": sum(1 for r in rows if r["grades"].get("long") == "B"),
            "short_A": sum(1 for r in rows if r["grades"].get("short") == "A"),
            "short_B": sum(1 for r in rows if r["grades"].get("short") == "B"),
            "all_long_labels": stats(rows, "long", "long_labels"),
            "all_short_labels": stats(rows, "long", "short_labels"),
        }
    (out_dir / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    print("WROTE", jsonl, "total", len(all_records))
    print(json.dumps(summary, ensure_ascii=False)[:1200])


if __name__ == "__main__":
    main()
