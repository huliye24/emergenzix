"""V3 deterministic shadow execution planner.

Reads V3 snapshot + real positions + open algo orders. Produces action/size/stop
suggestions with safety checks. It NEVER submits orders (mode=SHADOW_ONLY).
"""

from __future__ import annotations

import math
from typing import Any, Mapping, Sequence


def _orders_list(body: Any) -> list[Mapping[str, Any]]:
    if isinstance(body, list):
        return body
    if isinstance(body, dict):
        return body.get("orders") or body.get("data") or []
    return []


def verify_stop(open_algo_orders: Sequence[Mapping[str, Any]] | Any, *, side: str = "SELL",
                expected_stop: float | None, position_amt: float) -> dict[str, Any]:
    orders = _orders_list(open_algo_orders)
    if position_amt <= 0:
        return {"required": False, "ok": True, "reason": "flat"}
    if expected_stop is None:
        return {"required": True, "ok": False, "reason": "no expected stop price"}
    matched = []
    for o in orders:
        try:
            otype = str(o.get("orderType") or o.get("type") or "").upper()
            oside = str(o.get("side") or "").upper()
            trig = float(o.get("triggerPrice") or o.get("stopPrice") or 0)
            qty = float(o.get("quantity") or o.get("origQty") or 0)
            status = str(o.get("algoStatus") or o.get("status") or "NEW").upper()
            if otype != "STOP_MARKET" or oside != side.upper() or status != "NEW":
                continue
            if abs(trig - expected_stop) > 0.02:
                continue
            if qty + 1e-9 < position_amt:
                continue
            matched.append(o)
        except (TypeError, ValueError):
            continue
    return {"required": True, "ok": bool(matched), "matched": len(matched),
            "expected_stop": expected_stop, "reason": "stop_ok" if matched else "missing_or_qty_mismatch"}


def plan_symbol(symbol: str, row: Mapping[str, Any], *, position_amt: float = 0.0,
                open_algo_orders: Sequence[Mapping[str, Any]] | Any = None,
                wallet: float = 0.0, risk_frac: float = 0.08, leverage: float = 10.0,
                min_notional: float = 5.0) -> dict[str, Any]:
    dvl = row.get("dvl") or {}
    v2 = dvl.get("v2") or {}
    web = dvl.get("web") or {}
    act = row.get("v3_action") or {}
    action = act.get("action") or ("HOLD_NO_ADD" if position_amt > 0 else "NO_TRADE_WAIT")
    price = float(row.get("last_close") or 0.0)
    # expected hard stop from existing plan (WDC/STXX); for other symbols require a stop in dvl/web
    hard_stops = {"WDCUSDT": 295.50, "STXXUSDT": 485.00, "BTCUSDT": None, "ETHUSDT": None}
    expected_stop = hard_stops.get(symbol.upper())
    stop_check = verify_stop(open_algo_orders, expected_stop=expected_stop, position_amt=position_amt)
    out: dict[str, Any] = {"symbol": symbol, "v3_action": action, "entry_grade": dvl.get("entry_grade"),
                           "position_amt": position_amt, "price": price,
                           "stop_check": stop_check, "mode": "SHADOW_ONLY", "order": None, "notes": []}
    if position_amt > 0:
        if action == "HOLD_NO_ADD":
            out["suggested_action"] = "HOLD_VERIFIED_STOP" if stop_check["ok"] else "STOP_REPAIR_REQUIRED"
            out["notes"].append("持有中且NO_TRADE：不加仓；硬止损核对" + ("通过" if stop_check["ok"] else "失败"))
        elif action == "HARVEST_FLOATING_REVIEW":
            out["suggested_action"] = "HARVEST_REVIEW"
            out["notes"].append("价格高于V2区间/过热：复核收割浮动层、保留底仓；先核对止损")
        elif action in ("REDUCE_OR_EXIT_REVIEW", "RISK_REDUCE_IMMEDIATE"):
            out["suggested_action"] = action
            out["notes"].append("E/V偏空或异常：按V2减仓/风控计划复核；不补仓")
        else:
            out["suggested_action"] = "HOLD_REVIEW"
        return out
    # flat: only A grade can produce a size suggestion
    if action == "ENTRY_A_CANDIDATE":
        support = web.get("nearest_support")
        stop = round(float(support) * 0.99, 2) if support and 0 < float(support) < price else None
        if stop is None:
            out["suggested_action"] = "ENTRY_A_NEEDS_STOP"
            out["notes"].append("A级但缺少可用蛛网止损参考：需人工/结构止损后再计算数量")
            return out
        d = price - stop
        if d <= 0 or wallet <= 0:
            out["suggested_action"] = "ENTRY_A_BLOCKED"
            out["notes"].append("价格/止损/权益无效")
            return out
        raw = wallet * risk_frac / d
        qty = math.floor(raw / 0.01 + 1e-9) * 0.01
        notional = qty * price
        if qty <= 0 or notional < min_notional:
            out["suggested_action"] = "ENTRY_A_BLOCKED_MIN_SIZE"
            out["notes"].append(f"数量{round(qty,2)}/名义{round(notional,2)}低于最小限制")
            return out
        if notional > wallet * 10:
            out["suggested_action"] = "ENTRY_A_BLOCKED_GROSS"
            out["notes"].append("名义超过10x权益")
            return out
        out["suggested_action"] = "ENTRY_A_SHADOW_PLAN"
        out["order"] = {"side": "BUY", "type": "SHADOW", "qty": round(qty, 2), "price": price,
                        "stop": stop, "risk_amount": round(qty * d, 4),
                        "notional": round(notional, 2), "margin_at_leverage": round(notional / leverage, 2)}
        out["notes"].append("A级影子计划；需执行器/风控与人工确认，禁止自动下单")
    elif action in ("WATCH_B_CANDIDATE",):
        out["suggested_action"] = "WATCH_B_ONLY"
        out["notes"].append("B级只观察/小仓回踩，不直接加满")
    else:
        out["suggested_action"] = "NO_TRADE_WAIT"
        out["notes"].append("V3 NO_TRADE：等待A/B信号，不追高不抄底")
    return out


def plan_snapshot(snapshot: Mapping[str, Any], positions: Mapping[str, float], *,
                  orders_by_symbol: Mapping[str, Any], wallet: float,
                  risk_frac: float = 0.08, leverage: float = 10.0, min_notional: float = 5.0) -> dict[str, Any]:
    symbols = {}
    for sym, row in (snapshot.get("symbols") or {}).items():
        if not isinstance(row, Mapping):
            continue
        symbols[sym] = plan_symbol(sym, row, position_amt=float(positions.get(sym, 0.0)),
                                   open_algo_orders=orders_by_symbol.get(sym), wallet=wallet,
                                   risk_frac=risk_frac, leverage=leverage, min_notional=min_notional)
    return {"generated_at": snapshot.get("generated_at"), "mode": "SHADOW_ONLY",
            "execution_allowed": False, "wallet": wallet, "symbols": symbols}
