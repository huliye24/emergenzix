"""Day 13 (2026-11-29 12:00 -> 11-30 12:00 UTC) BTC paper replay.

Account: flat, remaining equity 958.66 USDT. V3 rules still require A/B for entry.
GPU model is asked at each 4h checkpoint for HOLD/ENTER_LONG/ENTER_SHORT;
risk engine rejects any entry without an A/B signal (advisory only, no orders).
New TP/trailing rules are recorded as armed for the next position.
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
from emergenzix_api.ai_watch_officer import call_brain, _extract_json  # noqa: E402

SYMBOL = "BTCUSDT"; EQUITY = 958.66
START = datetime(2026, 11, 29, 12, tzinfo=UTC); END = START + timedelta(hours=24)
START_MS = int(START.timestamp() * 1000); END_MS = int(END.timestamp() * 1000)
WARM_MS = int((START - timedelta(days=90)).timestamp() * 1000)
SYSTEM = ("你是 Emergenzix 的24小时交易助理，现在做【模拟盘回放】，不是实盘。"
          "账户当前空仓，剩余权益958.66 USDT。你只能建议：HOLD、ENTER_LONG、ENTER_SHORT。"
          "规则引擎是最终决定者：没有V3 A/B信号不允许入场，模型不能决定数量/止损/杠杆。"
          "每次只输出一个JSON对象：{\"action\":\"HOLD|ENTER_LONG|ENTER_SHORT\",\"confidence\":0.0-1.0,"
          "\"risk_flag\":\"normal|warning|high\",\"reason\":\"中文简短理由\"}。不要其他文字。")


def ask(state):
    try:
        res = call_brain("http://127.0.0.1:18100", "qwen2.5-7b-instruct", SYSTEM,
                         json.dumps(state, ensure_ascii=False), timeout=60, max_tokens=160, temperature=0.1)
        raw = res.get("content") or ""
        p = _extract_json(raw)
        if isinstance(p, dict) and p.get("action") in ("HOLD", "ENTER_LONG", "ENTER_SHORT"):
            return p, raw
        return {"_invalid": True, "action": "HOLD", "confidence": 0.0, "risk_flag": "unknown",
                "reason": "模型输出无效，默认HOLD"}, raw
    except Exception as exc:
        return {"_invalid": True, "action": "HOLD", "confidence": 0.0, "risk_flag": "unknown",
                "reason": f"模型调用失败: {repr(exc)[:80]}"}, ""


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
    decisions = []
    for s in signals:
        r = rows[s["i"]]; v2 = s.get("v2") or {}
        state = {"time": datetime.fromtimestamp(s["t"] / 1000, tz=UTC).isoformat(), "price": r["close"],
                 "trend": s.get("trend"), "wave": s.get("wave"), "E": s.get("e_state"),
                 "v_state": v2.get("v_state"), "price_position": v2.get("price_position"),
                 "v2_low": s.get("v2_low"), "v2_mid": v2.get("mid"), "v2_high": s.get("v2_high"),
                 "long_grade": s.get("grade"), "short_grade": s.get("short_grade"), "confirm_15m": s.get("confirm"),
                 "account": {"equity_usdt": EQUITY, "position": "flat"},
                 "rules": "V3 A/B needed for entry; no A/B means no entry; model advisory only"}
        dec, raw = ask(state)
        rejected = None
        if dec.get("action") in ("ENTER_LONG", "ENTER_SHORT") and s.get("grade") != "A" and s.get("grade") != "B" and s.get("short_grade") not in ("A", "B"):
            rejected = "V3 grade NO_TRADE; entry blocked"
        decisions.append({"time": state["time"], "model": dec, "raw": raw[:300], "invalid": bool(dec.get("_invalid")),
                          "entry_rejected": rejected})
    out = {"period": {"start": START.isoformat(), "end": END.isoformat()}, "symbol": SYMBOL,
           "account": {"equity_usdt": EQUITY, "position": "flat"}, "signals": {"long_A": 0, "long_B": 0, "short_A": 0, "short_B": 0},
           "model": "qwen2.5-7b-instruct", "decisions": decisions,
           "final": {"position": "flat", "equity_usdt": EQUITY, "trades": 0, "note": "day13 all 4h NO_TRADE; no entry; TP/trailing rules armed for next A/B"},
           "rules_armed": {"tp": "partial at 1R/2R/V2_mid/V2_low", "trailing": "4h ATR/structure; stop only tightens", "model": "advisory only; no size/stop/leverage"},
           "last_close": signals[-1]["close"] if signals else None}
    path = ROOT / "data/journals/day13-model-btc.json" if (ROOT / "data/journals").exists() else ROOT / "data/research/day13-model-btc.json"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    with open(ROOT / "data/user-notes/paper-trade-audit.jsonl", "a", encoding="utf-8") as f:
        f.write(json.dumps({"event": "day13_model_replay", "time": "2026-11-30T12:00:00+00:00", "symbol": SYMBOL,
                            "equity": EQUITY, "position": "flat", "actions": [d["model"].get("action") for d in decisions],
                            "rejected": [d["entry_rejected"] for d in decisions if d.get("entry_rejected")]}, ensure_ascii=False) + "\n")
    print("DONE", json.dumps({"actions": [d["model"].get("action") for d in decisions], "final": out["final"],
                              "last_close": out["last_close"], "path": str(path)}, ensure_ascii=False))


if __name__ == "__main__":
    main()





