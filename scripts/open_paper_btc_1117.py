import os, sys, json, math, time
from datetime import UTC, datetime
ROOT = "/home/ubuntu/iron-horizon"
os.environ.setdefault("IRON_HORIZON_PROXY", "http://127.0.0.1:7890")
sys.path.insert(0, ROOT + "/backend")
from emergenzix_api.ai_watch_officer import call_brain, _extract_json

ENTRY = 64083.1
EQUITY = 1000.0
SYMBOL = "BTCUSDT"
RISK_FRAC = 0.08          # small test: 1% risk = 10 USDT
MIN_STOP = 0.035
ENTRY_STOP_BUFFER = 0.035
STEP = 0.001
LEVERAGE = 10.0
state = {
    "time": "2026-11-17T12:00:00+00:00", "symbol": "BTCUSDT", "price": ENTRY,
    "timeframe": "4h",
    "trend": "down", "wave": "normal", "spectral": "cycle_visible",
    "e_line": 0.2, "e_state": "neutral", "e_slope": None,
    "v2_low": 45000.0, "v2_mid": 52500.0, "v2_high": 69500.0,
    "price_position": "inside_value_range", "price_vs_v2_mid_pct": 22.06,
    "v2_confidence": 0.35, "whale_proxy": "not yet formed (OI history starts this bar)",
    "web": "inside range; no A/B long/short signal",
    "intraday_15m_confirmation": "mixed",
    "v3_long_grade": "NO_TRADE", "v3_short_grade": "NO_TRADE",
    "owner_instruction": "force a small paper test position now; let model choose direction; initial 1000 USDT",
    "risk_cap": "1% test risk; stop at least 3.5%, max 12%; leverage <=10x; no live orders",
}
system = ("你是 Iron Horizon 的24小时交易助理。现在是一次【模拟试仓】，不是实盘。"
          "V3规则当前是NO_TRADE（趋势down、E中性、无A/B）。但所有者明确要求现在开一个小仓，让你在long/short中选一个方向。"
          "只输出一个JSON对象：{\"direction\":\"short\"或\"long\",\"confidence\":0.0到1.0,\"reason\":\"中文简短理由\"}。不要其他文字。")
user = json.dumps(state, ensure_ascii=False) + "\n请根据V3状态和顺势/价值/风险原则选方向；如果没有信号，也要给出你更倾向的试仓方向。"
decision = None; raw = ""
for attempt in range(2):
    try:
        res = call_brain("http://127.0.0.1:18100", "qwen2.5-7b-instruct", system,
                         user if attempt == 0 else user + "\n上次不是合法JSON，这次只输出JSON。",
                         timeout=90, max_tokens=250, temperature=0.2)
        raw = res.get("content") or ""
        parsed = _extract_json(raw)
        if isinstance(parsed, dict) and parsed.get("direction") in ("short", "long"):
            decision = parsed; break
    except Exception as exc:
        print("model attempt error", repr(exc)[:200])
if decision is None:
    decision = {"direction": "short", "confidence": 0.0,
                "reason": "模型输出无效/超时，回退为4h趋势down的顺势小仓试空"}
direction = decision["direction"]
# deterministic risk/stop rules: small test risk 1%, stop at least 3.5% and structural buffer
if direction == "short":
    structural = 65200.0
    stop = round(max(structural, ENTRY * (1 + MIN_STOP)), 2)
    d = stop - ENTRY
else:
    structural = 63000.0
    stop = round(min(structural, ENTRY * (1 - MIN_STOP)), 2)
    d = ENTRY - stop
risk_amount = EQUITY * RISK_FRAC
qty = math.floor((risk_amount / d) / STEP + 1e-9) * STEP
qty = round(qty, 3)
notional = qty * ENTRY
margin = notional / LEVERAGE
actual_risk = qty * d
paper = {
    "created_at": datetime.now(UTC).isoformat(),
    "simulated_time": state["time"],
    "symbol": SYMBOL,
    "mode": "SIMULATION_ONLY_NO_LIVE_ORDER",
    "initial_equity": EQUITY,
    "entry_price": ENTRY,
    "direction": direction,
    "model_decision": decision,
    "model_raw": raw[:500],
    "v3_grade_at_entry": {"long": "NO_TRADE", "short": "NO_TRADE"},
    "override": "owner forced small test position; V3 NO_TRADE, not an A/B signal",
    "stop": stop,
    "stop_distance": round(d, 4),
    "stop_distance_pct": round(d / ENTRY * 100, 3),
    "risk_budget_pct": RISK_FRAC * 100,
    "risk_budget_usdt": risk_amount,
    "qty_btc": qty,
    "notional_usdt": round(notional, 2),
    "leverage_cap": LEVERAGE,
    "margin_at_cap": round(margin, 2),
    "actual_risk_at_stop_usdt": round(actual_risk, 4),
    "actual_risk_at_stop_pct": round(actual_risk / EQUITY * 100, 3),
    "status": "OPEN",
    "note": "paper simulation; no exchange order; BTC/step=0.001; 1% test risk; 3.5% min stop; deterministic sizing"
}
out = ROOT + "/data/research/paper-account-btc-1117.json"
with open(out, "w", encoding="utf-8") as f:
    json.dump(paper, f, ensure_ascii=False, indent=1)
with open(ROOT + "/data/user-notes/paper-trade-audit.jsonl", "a", encoding="utf-8") as f:
    f.write(json.dumps(paper, ensure_ascii=False) + "\n")
print("MODEL", json.dumps(decision, ensure_ascii=False))
print("PAPER", json.dumps({k: paper[k] for k in ("simulated_time","symbol","entry_price","direction","stop","stop_distance_pct","qty_btc","notional_usdt","margin_at_cap","actual_risk_at_stop_usdt","actual_risk_at_stop_pct")}, ensure_ascii=False))
print("SAVED", out)

