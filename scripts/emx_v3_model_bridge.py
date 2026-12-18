"""Shadow model bridge for the legacy V3 live WDC/STXX system.

Read-only live account + V3 snapshot + guarded model advisory -> shadow execution
plan. This script has NO order methods and never places/cancels/modifies orders.
"""
from __future__ import annotations

import argparse
import json
import os
import sys
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.ai_watch_officer import _extract_json, call_brain  # noqa: E402
from emergenzix_api.binance_algo_orders import BinanceAlgoClient  # noqa: E402
from emergenzix_api.model_guard import ask_guarded  # noqa: E402
from emergenzix_api.v3_executor import plan_symbol  # noqa: E402

SYMBOLS = ("WDCUSDT", "STXXUSDT")
ENTRY_ACTIONS = ("ENTRY_A_CANDIDATE", "ENTRY_A_SHADOW_PLAN", "ENTRY_A_NEEDS_STOP")


def _get(client: BinanceAlgoClient, path: str, params: dict | None = None) -> Any:
    code, body = client._request("GET", path, params or {})
    if code != 200:
        raise RuntimeError(f"GET {path} HTTP {code}")
    return body


def _positions(client: BinanceAlgoClient) -> dict[str, float]:
    body = _get(client, "/fapi/v2/positionRisk")
    return {p["symbol"]: float(p.get("positionAmt", 0) or 0)
            for p in body if p.get("symbol") in SYMBOLS}


def _stops(client: BinanceAlgoClient) -> dict[str, list[dict[str, Any]]]:
    raw = _get(client, "/fapi/v1/openAlgoOrders")
    out: dict[str, list[dict[str, Any]]] = {s: [] for s in SYMBOLS}
    for o in raw if isinstance(raw, list) else []:
        if o.get("symbol") in out:
            out[o["symbol"]].append(o)
    return out


def _context(snapshot: dict[str, Any], symbol: str, position_amt: float,
             wallet: float, stop: float | None) -> dict[str, Any]:
    row = snapshot.get("symbols", {}).get(symbol, {})
    dvl = row.get("dvl") or {}
    v2 = dvl.get("v2") or {}
    v3_action = (row.get("v3_action") or {}).get("action")
    setup = v3_action in ENTRY_ACTIONS
    return {
        "time": datetime.now(UTC).isoformat(), "price": row.get("last_close"),
        "4h_trend": (row.get("trend") or {}).get("state"),
        "trend": (row.get("trend") or {}).get("state"),
        "wave": (row.get("wave") or {}).get("state"),
        "E": dvl.get("e_line"), "e_state": dvl.get("e_state"),
        "v_state": v2.get("v_state"), "v2_low": v2.get("low"),
        "v2_mid": v2.get("mid"), "v2_high": v2.get("high"),
        "short_grade": dvl.get("short_entry_grade"),
        "long_grade": dvl.get("entry_grade"),
        "setup": setup,
        "position": {"symbol": symbol, "side": "LONG" if position_amt > 0 else "SHORT",
                     "qty": abs(position_amt), "stop": stop,
                     "v3_action": v3_action},
        "account_equity": wallet,
        "rules": ("Legacy V3 live WDC/STXX. Follow V3 action + deterministic risk. "
                  "Model is advisory only and cannot set size/leverage/stop or cancel hard stops. "
                  "No averaging down. Output HOLD/ENTER/ADD/REDUCE/EXIT/HIGH_RISK."),
    }


def _shadow_action(symbol: str, plan: dict[str, Any], validation: dict[str, Any],
                   position_amt: float) -> dict[str, Any]:
    action = (validation.get("effective_action") or "HOLD").upper()
    out = {"symbol": symbol, "model_action": action, "shadow_order": None,
           "shadow_reason": "no order; shadow mode"}
    if position_amt > 0 and action == "EXIT":
        out["shadow_order"] = {"type": "MARKET", "side": "SELL", "quantity": abs(position_amt),
                               "reduceOnly": True, "reason": "model EXIT; deterministic hard stop remains"}
    elif position_amt > 0 and action == "REDUCE":
        out["shadow_order"] = {"type": "MARKET", "side": "SELL", "quantity": round(abs(position_amt) * 0.5, 8),
                               "reduceOnly": True, "reason": "model REDUCE 50%"}
    elif position_amt == 0 and action in ("ENTER_LONG", "ENTER_SHORT"):
        order = plan.get("order") or {}
        if action == "ENTER_LONG" and order.get("side") == "BUY":
            out["shadow_order"] = {**order, "type": "MARKET", "reason": "V3 A setup + model ENTER_LONG"}
        else:
            out["shadow_reason"] = "model entry blocked: no matching deterministic V3 order"
    elif action == "ADD":
        out["shadow_reason"] = "model ADD not authorized by legacy V3 HOLD_NO_ADD path"
    else:
        out["shadow_reason"] = "no risk-reducing/live action"
    return out


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--snapshot", default=str(ROOT / "data/research/wave-filter-latest.json"))
    ap.add_argument("--out", default=str(ROOT / "data/research/v3-live-model-plan.json"))
    ap.add_argument("--audit", default=str(ROOT / "data/user-notes/v3-live-model-audit.jsonl"))
    ap.add_argument("--model-url", default="http://127.0.0.1:18100")
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--wallet", type=float, default=None)
    args = ap.parse_args()
    if not os.getenv("EMERGENZIX_BINANCE_API_KEY") and not os.getenv("EMERGENZIX_BINANCE_API_KEY_FILE"):
        key_file = ROOT / "secrets" / "api_key"
        if key_file.exists():
            os.environ.setdefault("EMERGENZIX_BINANCE_API_KEY_FILE", str(key_file))
    if not os.getenv("EMERGENZIX_BINANCE_API_SECRET") and not os.getenv("EMERGENZIX_BINANCE_API_SECRET_FILE"):
        secret_file = ROOT / "secrets" / "api_secret"
        if secret_file.exists():
            os.environ.setdefault("EMERGENZIX_BINANCE_API_SECRET_FILE", str(secret_file))
    snapshot = json.loads(Path(args.snapshot).read_text(encoding="utf-8"))
    client = BinanceAlgoClient(proxy=args.proxy)
    positions = _positions(client)
    stops_raw = _stops(client)
    account = _get(client, "/fapi/v2/account")
    wallet = float(account.get("totalWalletBalance") or account.get("availableBalance") or 0.0)
    if args.wallet is not None:
        wallet = args.wallet
    output: dict[str, Any] = {"generated_at": datetime.now(UTC).isoformat(),
                              "mode": "SHADOW_ONLY", "execution_allowed": False,
                              "wallet": wallet, "symbols": {}}
    for symbol in SYMBOLS:
        plan = plan_symbol(symbol, snapshot.get("symbols", {}).get(symbol, {}),
                           position_amt=max(0.0, positions.get(symbol, 0.0)),
                           open_algo_orders=stops_raw.get(symbol, []), wallet=wallet)
        stop = plan.get("stop_check", {}).get("expected_stop")
        context = _context(snapshot, symbol, positions.get(symbol, 0.0), wallet, stop)
        setup = bool(context.get("setup"))
        v3_action = (plan.get("v3_action") or "")
        res = ask_guarded(context, call_brain=call_brain, kind="watch" if positions.get(symbol, 0.0) else "4h",
                          setup=setup, has_position=positions.get(symbol, 0.0) != 0,
                          calls_today=0, symbol_calls_today=0,
                          position_side="long" if positions.get(symbol, 0.0) > 0 else
                          ("short" if positions.get(symbol, 0.0) < 0 else None),
                          price=float(context.get("price") or 0) or None, stop=stop,
                          risk_allows_add=(setup and v3_action in ("HOLD_NO_ADD",)),
                          url=args.model_url, timeout=60, extract_json=_extract_json)
        val = res.get("validation") or {}
        shadow = _shadow_action(symbol, plan, val, positions.get(symbol, 0.0))
        output["symbols"][symbol] = {"v3_plan": plan, "model": val,
                                     "model_called": res.get("called"), "shadow": shadow,
                                     "position_amt": positions.get(symbol, 0.0),
                                     "hard_stop": stop, "v3_action": v3_action}
    Path(args.out).parent.mkdir(parents=True, exist_ok=True)
    Path(args.out).write_text(json.dumps(output, ensure_ascii=False, indent=1), encoding="utf-8")
    with Path(args.audit).open("a", encoding="utf-8") as f:
        f.write(json.dumps(output, ensure_ascii=False) + "\n")
    print(json.dumps(output, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
