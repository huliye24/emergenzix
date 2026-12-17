"""Model position watch (advisory only; no orders).

Two layers:
1) deterministic hard-stop/stop-near check on every poll;
2) guarded 7B model call while a position exists, at most 4 calls/day/symbol,
   at 4h checkpoints or when price is near the stop.

The model can only raise a risk alert (REDUCE/EXIT/HIGH_RISK); it cannot place
orders, widen stops, or override the deterministic stop. No live orders.
"""
from __future__ import annotations

import argparse
import json
import math
import sys
import time
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.ai_watch_officer import call_brain, _extract_json  # noqa: E402
from emergenzix_api.model_guard import ask_guarded, MAX_WATCH_CALLS_PER_DAY_PER_SYMBOL  # noqa: E402
from emergenzix_api.model_brake import evaluate_model_brake  # noqa: E402

BASE = "https://fapi.binance.com"


def _log(path: Path, event: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a", encoding="utf-8") as f:
        f.write(json.dumps(event, ensure_ascii=False) + "\n")


def _read_position(account_path: Path) -> dict[str, Any]:
    acct = json.loads(account_path.read_text(encoding="utf-8"))
    side = str(acct.get("position") or "").lower()
    qty = float(acct.get("qty_btc") or 0.0)
    stop = float(acct.get("stop") or 0.0)
    avg = float(acct.get("avg_entry") or acct.get("entry_price") or 0.0)
    if side not in ("long", "short") or qty <= 0:
        return {"active": False}
    return {"active": True, "side": side, "qty": qty, "avg": avg, "stop": stop,
            "symbol": acct.get("symbol", "BTCUSDT"), "account": acct}


def _mark_price(client: httpx.Client, symbol: str) -> float:
    r = client.get(BASE + "/fapi/v1/premiumIndex", params={"symbol": symbol}, timeout=10.0)
    r.raise_for_status()
    return float(r.json()["markPrice"])


def _load_state(path: Path) -> dict[str, Any]:
    if path.exists():
        try:
            return json.loads(path.read_text(encoding="utf-8"))
        except Exception:
            pass
    return {}


def _save_state(path: Path, state: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(state, ensure_ascii=False, indent=1), encoding="utf-8")


def _apply_paper_reduction(account_path: Path, fraction: float, price: float, now: datetime,
                           reason: str, log_path: Path) -> dict[str, Any]:
    """Risk-reducing paper action only; refuses non-paper account paths."""
    if "paper-account" not in str(account_path).lower():
        return {"applied": False, "reason": "not a paper account; live not touched"}
    if fraction <= 0 or price <= 0:
        return {"applied": False, "reason": "invalid reduction"}
    acct = json.loads(account_path.read_text(encoding="utf-8"))
    side = str(acct.get("position") or "").lower()
    qty = float(acct.get("qty_btc") or 0.0)
    avg = float(acct.get("avg_entry") or acct.get("entry_price") or 0.0)
    stop = float(acct.get("stop") or 0.0)
    if side not in ("long", "short") or qty <= 0 or fraction > 1:
        return {"applied": False, "reason": "no active position"}
    close_qty = math.floor(qty * fraction * 1000 + 1e-9) / 1000.0
    close_qty = min(qty, close_qty)
    if close_qty <= 0:
        return {"applied": False, "reason": "quantity below step"}
    pnl = close_qty * (avg - price) if side == "short" else close_qty * (price - avg)
    old_realized = float(acct.get("realized_pnl_usdt") or 0.0)
    realized = round(old_realized + pnl, 2)
    remaining = round(qty - close_qty, 3)
    unrealized = round(remaining * (avg - price) if side == "short" else remaining * (price - avg), 2)
    initial = float(acct.get("initial_equity") or 0.0)
    equity = round(initial + realized + unrealized, 2) if initial > 0 else float(acct.get("paper_equity") or 0.0)
    acct.update({"realized_pnl_usdt": realized, "unrealized_pnl_usdt": unrealized,
                 "paper_equity": equity, "qty_btc": remaining})
    if remaining <= 0:
        acct.update({"status": "ACTIVE_FLAT", "position": "FLAT", "qty_btc": 0.0,
                     "avg_entry": 0.0, "stop": 0.0, "position_display": "空仓",
                     "position_usdt_current": 0.0, "risk_at_stop_usdt": 0.0, "risk_at_stop_pct": 0.0})
    else:
        acct.update({"status": "ACTIVE_" + side.upper(), "position": side,
                     "position_display": ("空 " if side == "short" else "多 ") + format(remaining * price, ",.2f") + " USDT (数量 " + str(remaining) + " BTC)",
                     "position_usdt_current": round(remaining * price, 2),
                     "risk_at_stop_usdt": round(remaining * abs(stop - avg), 2),
                     "risk_at_stop_pct": round(remaining * abs(stop - avg) / equity * 100, 2) if equity > 0 else 0.0})
    acct.setdefault("model_brake_events", []).append({"time": now.isoformat(), "fraction": fraction,
        "close_qty": close_qty, "price": price, "pnl": round(pnl, 2), "remaining": remaining, "reason": reason})
    account_path.write_text(json.dumps(acct, ensure_ascii=False, indent=1), encoding="utf-8")
    ev = {"time": now.isoformat(), "event": "PAPER_MODEL_REDUCE", "side": side, "fraction": fraction,
          "close_qty": close_qty, "price": price, "pnl": round(pnl, 2), "remaining_qty": remaining,
          "equity": equity, "reason": reason}
    _log(log_path, ev)
    return {"applied": True, **ev}


def run_once(args, state: dict[str, Any], client: httpx.Client) -> tuple[int, dict[str, Any]]:
    now = datetime.now(UTC)
    day = now.strftime("%Y-%m-%d")
    if state.get("date") != day:
        state = {"date": day, "calls": {}, "last_call_ts": {}, "near_logged": False}
    acct = _read_position(Path(args.account))
    result = {"time": now.isoformat(), "position": acct.get("active", False)}
    if not acct.get("active"):
        result["action"] = "FLAT_NO_WATCH"
        state["brake_done"] = {}
        return 0, state
    try:
        price = _mark_price(client, acct["symbol"])
    except Exception as exc:
        _log(Path(args.log), {"time": now.isoformat(), "event": "PRICE_ERROR", "error": repr(exc)})
        result["error"] = repr(exc)
        return 1, state
    side, stop, avg = acct["side"], acct["stop"], acct["avg"]
    breached = (side == "short" and price >= stop) or (side == "long" and price <= stop)
    near = (side == "short" and price >= stop * (1 - args.near_pct)) or (side == "long" and price <= stop * (1 + args.near_pct))
    result.update({"price": price, "side": side, "stop": stop, "near_stop": near, "stop_breached": breached})
    if breached:
        _log(Path(args.log), {"time": now.isoformat(), "event": "STOP_BREACH_ALERT", "price": price,
                              "side": side, "stop": stop, "qty": acct["qty"],
                              "note": "risk engine/hard stop; model cannot override; no order placed by watcher"})
        result["action"] = "STOP_BREACH_ALERT"
    elif near:
        _log(Path(args.log), {"time": now.isoformat(), "event": "NEAR_STOP_ALERT", "price": price,
                              "side": side, "stop": stop, "distance_pct": round(abs(price - stop) / price * 100, 3)})
        result["action"] = "NEAR_STOP_ALERT"
    calls = int((state.get("calls") or {}).get(acct["symbol"], 0))
    last_ts = (state.get("last_call_ts") or {}).get(acct["symbol"])
    since = None
    if last_ts:
        try:
            since = (now - datetime.fromisoformat(last_ts)).total_seconds()
        except Exception:
            since = None
    enough_time = since is None or since >= args.model_interval
    near_due = near and (since is None or since >= args.near_model_interval)
    if calls < MAX_WATCH_CALLS_PER_DAY_PER_SYMBOL and (enough_time or near_due):
        gstate = {"time": now.isoformat(), "price": price, "position": {
            "side": side, "qty_btc": acct["qty"], "avg": avg, "stop": stop},
            "rules": "model advisory only; hard stop deterministic; cannot place orders"}
        res = ask_guarded(gstate, call_brain=call_brain, kind="watch", setup=False, has_position=True,
                          calls_today=calls, symbol_calls_today=calls, position_side=side, price=price,
                          stop=stop, risk_allows_add=False, url=args.model_url, timeout=30,
                          extract_json=_extract_json)
        state.setdefault("calls", {})[acct["symbol"]] = calls + 1
        state.setdefault("last_call_ts", {})[acct["symbol"]] = now.isoformat()
        val = res.get("validation") or {}
        _log(Path(args.log), {"time": now.isoformat(), "event": "MODEL_WATCH", "price": price,
                              "model_action": val.get("model_action"), "effective_action": val.get("effective_action"),
                              "confidence": (val.get("clean") or {}).get("confidence"),
                              "risk_flag": val.get("risk_flag"), "overridden": val.get("overridden"),
                              "advisory_only": True})
        result["model"] = val
        if val.get("effective_action") in ("EXIT", "REDUCE", "HIGH_RISK", "RISK_BLOCK_NEW_ADDS", "RISK_EXIT_STOP"):
            _log(Path(args.log), {"time": now.isoformat(), "event": "MODEL_RISK_ALERT",
                                  "effective_action": val.get("effective_action"), "price": price,
                                  "note": "model risk alert; paper risk brake may reduce; live never auto"})
            result["action"] = "MODEL_RISK_ALERT"
            key = f"{side}:{avg:.2f}:{acct['account'].get('position_entry_time','')}"
            already = bool((state.get("brake_done") or {}).get(key))
            brake = evaluate_model_brake(val.get("effective_action"), (val.get("clean") or {}).get("confidence"),
                                         already_reduced=already)
            _log(Path(args.log), {"time": now.isoformat(), "event": "MODEL_BRAKE_EVAL",
                                  "effective_action": val.get("effective_action"), "confidence": brake["confidence"],
                                  "reduce_fraction": brake["reduce_fraction"], "block_adds": brake["block_adds"],
                                  "applied": brake["applied"], "reason": brake["reason"], "paper_only": True})
            if brake["applied"] and brake["reduce_fraction"] > 0 and args.paper_risk_brake:
                applied = _apply_paper_reduction(Path(args.account), brake["reduce_fraction"], price, now,
                                                 brake["reason"], Path(args.log))
                if applied.get("applied"):
                    state.setdefault("brake_done", {})[key] = True
                    result["action"] = "PAPER_MODEL_REDUCE"
                    result["brake"] = applied
                else:
                    _log(Path(args.log), {"time": now.isoformat(), "event": "PAPER_BRAKE_SKIPPED",
                                          "reason": applied.get("reason")})
    _save_state(Path(args.state), state)
    return (1 if breached else 0), state


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--account", default=str(ROOT / "data/research/paper-account-btc-v4-restart-1117.json"))
    ap.add_argument("--log", default=str(ROOT / "data/research/model-watch.jsonl"))
    ap.add_argument("--state", default=str(ROOT / "data/research/model-watch-state.json"))
    ap.add_argument("--interval", type=int, default=60)
    ap.add_argument("--model-interval", type=int, default=900,
                    help="seconds between model watches (default 15m, 24/7 while position exists)")
    ap.add_argument("--near-model-interval", type=int, default=300,
                    help="seconds between model watches when price is near stop (default 5m)")
    ap.add_argument("--near-pct", type=float, default=0.01)
    ap.add_argument("--model-url", default="http://127.0.0.1:18100")
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--no-paper-risk-brake", action="store_true",
                    help="disable model REDUCE/EXIT paper-only risk reduction")
    ap.add_argument("--once", action="store_true")
    args = ap.parse_args()
    args.paper_risk_brake = not args.no_paper_risk_brake
    state = _load_state(Path(args.state))
    with httpx.Client(proxy=args.proxy, timeout=20.0) as client:
        while True:
            code, state = run_once(args, state, client)
            if args.once:
                return code
            time.sleep(max(5, args.interval))


if __name__ == "__main__":
    raise SystemExit(main())
