"""BTC 2026-11-17..11-24 model-in-the-loop paper replay (research only, no orders).

Model: local Qwen2.5-7B via vLLM. It advises HOLD/REDUCE/EXIT/ADD at each 4h bar close.
Risk engine is authoritative: model cannot set size/stop/leverage and invalid output -> HOLD.
Initial position: short 0.035 BTC @ 64083.1, stop 66326.01 (same as paper test start).
Risk cap: 8% of 1000 USDT; adds: small fixed 0.007 BTC only if hard-stop loss <=8%.
Baseline: same position, no model, no add/TP, same hard stop.
"""
from __future__ import annotations

import json
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from v3_backtest_30d import fetch_klines, get, build_signals, SYMBOLS  # noqa: E402
from emergenzix_api.ai_watch_officer import call_brain, _extract_json  # noqa: E402

SYMBOL = "BTCUSDT"; START = datetime(2026, 11, 17, 12, tzinfo=UTC); END = datetime(2026, 11, 24, 12, tzinfo=UTC)
START_MS = int(START.timestamp() * 1000); END_MS = int(END.timestamp() * 1000)
WARM_MS = int((START - timedelta(days=90)).timestamp() * 1000)
MODEL_URL = "http://127.0.0.1:18100"; MODEL = "qwen2.5-7b-instruct"
ENTRY = 64083.1; INIT_QTY = 0.035; STOP0 = 66326.01; EQUITY0 = 1000.0; RISK_CAP = 80.0; ADD_QTY = 0.007

SYSTEM = ("你是 Emergenzix 的24小时交易助理，现在做【模拟盘回放】，不是实盘。"
          "你只能给建议：HOLD、REDUCE、EXIT、ADD；不能改数量、止损、杠杆或风险上限。"
          "规则引擎拥有最终决定权；ADD 可能因8%硬止损风险上限被拒绝。"
          "每次只输出一个JSON对象：{\"action\":\"HOLD|REDUCE|EXIT|ADD\",\"confidence\":0.0-1.0,"
          "\"risk_flag\":\"normal|warning|high\",\"reason\":\"中文简短理由\"}。不要其他文字。")


def ask_model(state: dict) -> tuple[dict, str]:
    user = json.dumps(state, ensure_ascii=False)
    try:
        res = call_brain(MODEL_URL, MODEL, SYSTEM, user, timeout=60, max_tokens=180, temperature=0.1)
        raw = res.get("content") or ""
        parsed = _extract_json(raw)
        if isinstance(parsed, dict) and parsed.get("action") in ("HOLD", "REDUCE", "EXIT", "ADD"):
            return parsed, raw
        return {"_invalid": True, "action": "HOLD", "risk_flag": "unknown", "confidence": 0.0,
                "reason": "模型输出非合法JSON/动作，默认HOLD"}, raw
    except Exception as exc:
        return {"_invalid": True, "action": "HOLD", "risk_flag": "unknown", "confidence": 0.0,
                "reason": f"模型调用失败，默认HOLD: {repr(exc)[:80]}"}, ""


def main():
    anchors = json.loads((ROOT / "data/research/dvl-value-anchors.json").read_text(encoding="utf-8"))
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0) as c:
        raw4 = fetch_klines(c, SYMBOL, "4h", WARM_MS, END_MS)
        raw15 = fetch_klines(c, SYMBOL, "15m", int((START - timedelta(hours=4)).timestamp() * 1000), END_MS)
        hist = {}
        for key, path in (("oi", "/futures/data/openInterestHist"),
                          ("top_pos", "/futures/data/topLongShortPositionRatio"),
                          ("top_acct", "/futures/data/topLongShortAccountRatio"),
                          ("global", "/futures/data/globalLongShortAccountRatio")):
            hist[key] = get(c, path, {"symbol": SYMBOL, "period": "4h", "limit": 500})
        rawf = get(c, "/fapi/v1/fundingRate", {"symbol": SYMBOL, "startTime": int((START - timedelta(days=2)).timestamp() * 1000),
                                               "endTime": END_MS, "limit": 1000})
        funding = sorted([(int(x["fundingTime"]), float(x["fundingRate"])) for x in rawf])
        signals, rows = build_signals(SYMBOL, raw4, raw15, hist, funding, anchors.get(SYMBOL), START_MS, END_MS)
    sig_by_t = {s["t"]: s for s in signals}
    period = [r for r in rows if START_MS <= r["t"] < END_MS]
    # state
    qty = INIT_QTY; entry = ENTRY; stop = STOP0; realized = 0.0; pending = None
    decisions = []; applied = []; equity_curve = []
    for r in period:
        t = r["t"]
        # execute pending model action from prior bar at this open
        if pending and qty > 0:
            act = pending.get("action")
            px = float(r["open"])
            if act == "EXIT":
                realized += qty * (entry - px); applied.append({"t": t, "action": "EXIT", "px": px, "qty": qty}); qty = 0.0
            elif act == "REDUCE":
                q = round(qty * 0.5, 3)
                if q > 0:
                    realized += q * (entry - px); qty = round(qty - q, 3); applied.append({"t": t, "action": "REDUCE", "px": px, "qty": q})
            elif act == "ADD":
                # risk engine: fixed small add only if total hard-stop loss at existing stop <= 8%
                risk_existing_remaining = qty * (stop - entry)
                new_risk = risk_existing_remaining + ADD_QTY * (stop - px)
                if new_risk <= RISK_CAP:
                    qty = round(qty + ADD_QTY, 3); applied.append({"t": t, "action": "ADD", "px": px, "qty": ADD_QTY})
                else:
                    applied.append({"t": t, "action": "ADD_REJECTED_RISK", "reason": f"hard-stop loss {new_risk:.2f} > 80"})
            pending = None
        # hard stop intrabar (short)
        if qty > 0 and float(r["high"]) >= stop:
            px = max(float(r["open"]), stop)
            realized += qty * (entry - px)
            applied.append({"t": t, "action": "STOP", "px": px, "qty": qty, "realized": round(realized, 4)})
            qty = 0.0; pending = None
        # model decision at this bar close using state available at close
        s = sig_by_t.get(t)
        model_rec = None
        if s:
            v2 = s.get("v2") or {}
            pos = {"side": "short" if qty > 0 else "flat", "qty_btc": qty, "avg": entry, "stop": stop,
                   "risk_at_stop_usdt": round(qty * (stop - entry), 4), "unrealized_pnl_usdt": round(qty * (entry - float(r["close"])), 4),
                   "equity": round(EQUITY0 + realized + qty * (entry - float(r["close"])), 4)} if qty > 0 else {"side": "flat", "qty_btc": 0, "equity": round(EQUITY0 + realized, 4)}
            state = {"time": datetime.fromtimestamp(t / 1000, tz=UTC).isoformat(), "bar_close": float(r["close"]),
                     "trend": s.get("trend"), "wave": s.get("wave"), "E": s.get("e_state"),
                     "v_state": v2.get("v_state"), "price_position": v2.get("price_position"),
                     "v2_low": s.get("v2_low"), "v2_mid": v2.get("mid"), "v2_high": s.get("v2_high"),
                     "long_grade": s.get("grade"), "short_grade": s.get("short_grade"), "confirm_15m": s.get("confirm"),
                     "position": pos, "rules": "max 8% hard-stop risk; stop only tightens; no averaging down; model advisory only"}
            dec, raw = ask_model(state)
            model_rec = {"time": datetime.fromtimestamp(t / 1000, tz=UTC).isoformat(), "model": dec, "raw": raw[:400],
                         "invalid": bool(dec.get("_invalid")), "position": pos}
            decisions.append(model_rec)
            if qty <= 0:
                pending = {"action": "HOLD"}
            else:
                pending = {"action": dec.get("action", "HOLD")}
        mark_equity = EQUITY0 + realized + (qty * (entry - float(r["close"])) if qty > 0 else 0)
        equity_curve.append({"t": t, "qty": qty, "realized": round(realized, 4), "equity": round(mark_equity, 4)})
        # optional progress
        if len(decisions) % 5 == 0:
            print("progress", len(decisions), model_rec.get("model") if model_rec else None, flush=True)
    # final mark
    last_close = float(period[-1]["close"]) if period else 0.0
    final_unreal = qty * (entry - last_close) if qty > 0 else 0.0
    final_equity = round(EQUITY0 + realized + final_unreal, 2)
    valid = sum(1 for d in decisions if not d["invalid"])
    out = {"period": {"start": START.isoformat(), "end": END.isoformat()}, "symbol": SYMBOL,
           "initial": {"qty": INIT_QTY, "entry": ENTRY, "stop": STOP0, "equity": EQUITY0},
           "model": {"name": MODEL, "checkpoints": len(decisions), "valid_json_actions": valid,
                     "invalid": len(decisions) - valid},
           "decisions": decisions, "applied_actions": applied,
           "final": {"qty": qty, "entry": entry, "stop": stop, "realized": round(realized, 4),
                     "unrealized": round(final_unreal, 4), "equity": final_equity,
                     "return_pct": round((final_equity / EQUITY0 - 1) * 100, 2)},
           "equity_curve": equity_curve}
    path = ROOT / "data/research/model-replay-btc-1117.json"
    path.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    print("DONE", json.dumps({"checks": len(decisions), "valid": valid, "final": out["final"], "applied": applied}, ensure_ascii=False), flush=True)


if __name__ == "__main__":
    main()
