"""Guarded auto-trailing executor for the AI position monitor.

Only one action is automated: replacing the single protective STOP_MARKET
order of a trace-covered position (BTC/ETH)

* to a tighter trigger from the monitor's ``proposed_stop`` (web node +/- V4h
  buffer), ratchet only (short stop moves down, long stop moves up);
* or, when the position size changed (Turtle add filled) but no tighter
  trigger is available, to the same trigger with the fresh position quantity.

Guards: stance must be hold/add_allowed, the trigger must be materially
tighter (min move), the stop must stay away from the mark (min gap), the old
stop must not be near the mark, cooldown between trigger moves, daily move
cap, exactly one protective stop order. Execution keeps protection continuous:
place the new stop first, verify it, then cancel the old one (revert the new
one if the old cancel fails), reconcile open orders and log an append-only
audit record. Never loosens a stop; never touches add orders or AMD ladders.
"""

from __future__ import annotations

import argparse
import json
import sys
from datetime import UTC, datetime, timedelta
from pathlib import Path
from typing import Any, Mapping, Sequence

TICK = {"BTCUSDT": 0.1, "ETHUSDT": 0.01, "AMDUSDT": 0.01}
QTY_FORMAT = {"BTCUSDT": 3, "ETHUSDT": 3, "AMDUSDT": 2}


def _norm_orders(orders: Sequence[Mapping[str, Any]]) -> list[dict[str, Any]]:
    result = []
    for order in orders:
        result.append({
            "algoId": order.get("algoId"),
            "clientAlgoId": order.get("clientAlgoId"),
            "type": str(order.get("orderType", order.get("type", ""))),
            "side": str(order.get("side", "")).upper(),
            "qty": float(order.get("quantity", order.get("qty", 0)) or 0),
            "trigger": float(order.get("triggerPrice", order.get("trigger", 0)) or 0),
            "reduceOnly": bool(order.get("reduceOnly")),
            "status": order.get("algoStatus", order.get("status")),
        })
    return result


def protective_stops(orders: Sequence[Mapping[str, Any]], side: int) -> list[dict[str, Any]]:
    protective_side = "BUY" if side < 0 else "SELL"
    return [
        order for order in _norm_orders(orders)
        if order["type"].upper() == "STOP_MARKET"
        and order["side"] == protective_side
        and order["reduceOnly"]
    ]


def plan_trailing_action(
    *, symbol: str, side: int, qty: float, mark: float, orders: Sequence[Mapping[str, Any]],
    report_position: Mapping[str, Any], state: Mapping[str, Any], now: datetime,
    min_move_pct: float = 0.0025, cooldown_minutes: int = 20,
    min_gap_pct: float = 0.005, max_moves_per_day: int = 8, tick: float | None = None,
) -> dict[str, Any]:
    tick = tick or TICK.get(symbol, 0.1)
    orders = [order for order in orders if order.get("symbol") in (None, symbol)]
    stops = protective_stops(orders, side)
    if len(stops) != 1:
        return {"action": "skip", "reason": "requires_exactly_one_protective_stop",
                "protective_stops": len(stops)}
    current = stops[0]
    if str(report_position.get("stance")) not in ("hold", "add_allowed"):
        return {"action": "skip", "reason": "stance_not_hold"}
    if qty <= 0 or mark <= 0 or current["trigger"] <= 0:
        return {"action": "skip", "reason": "invalid_position_or_stop"}

    def guard_trigger_above_mark(trigger: float) -> bool:  # short: stop above mark
        return trigger > mark * (1 + min_gap_pct)

    def guard_current_away() -> bool:
        if side < 0:
            return current["trigger"] > mark * (1 + min_gap_pct)
        return current["trigger"] < mark * (1 - min_gap_pct)

    if not guard_current_away():
        return {"action": "skip", "reason": "current_stop_near_mark"}
    coverage = current["qty"] / qty
    need_resize = abs(coverage - 1.0) > 0.1

    candidate_raw = report_position.get("proposed_stop")
    candidate = (
        round(float(candidate_raw) / tick) * tick
        if candidate_raw is not None else None
    )
    move_valid = False
    move_reason = ""
    if candidate is None:
        move_reason = "no_proposed_stop"
    elif side < 0:
        if not guard_trigger_above_mark(candidate):
            move_reason = "candidate_too_close_to_mark"
        elif candidate >= current["trigger"]:
            move_reason = "not_tighter"
        elif (current["trigger"] - candidate) / current["trigger"] < min_move_pct:
            move_reason = "improvement_below_min_move"
        else:
            move_valid = True
    else:
        if candidate >= mark * (1 - min_gap_pct):
            move_reason = "candidate_too_close_to_mark"
        elif candidate <= current["trigger"]:
            move_reason = "not_tighter"
        elif (candidate - current["trigger"]) / current["trigger"] < min_move_pct:
            move_reason = "improvement_below_min_move"
        else:
            move_valid = True

    if move_valid:
        today = now.strftime("%Y-%m-%d")
        moves_today = state.get("moves_today", 0) if state.get("date") == today else 0
        if moves_today >= max_moves_per_day:
            return {"action": "skip", "reason": "daily_move_cap_reached"}
        last_move = state.get("last_move_at")
        if last_move:
            last_time = datetime.fromisoformat(last_move)
            if now - last_time < timedelta(minutes=cooldown_minutes):
                return {"action": "skip", "reason": "cooldown"}
        return {
            "action": "move_stop",
            "symbol": symbol, "protective_side": "BUY" if side < 0 else "SELL",
            "old_order": current,
            "new": {"trigger": round(candidate, 6), "qty": qty,
                    "position_side": "BOTH", "working_type": "MARK_PRICE",
                    "reduce_only": True},
            "old_trigger": current["trigger"], "new_trigger": round(candidate, 6),
            "coverage": round(coverage, 4),
        }
    if need_resize:
        return {
            "action": "resize_stop",
            "symbol": symbol, "protective_side": "BUY" if side < 0 else "SELL",
            "old_order": current,
            "new": {"trigger": current["trigger"], "qty": qty,
                    "position_side": "BOTH", "working_type": "MARK_PRICE",
                    "reduce_only": True},
            "old_trigger": current["trigger"], "new_trigger": current["trigger"],
            "coverage": round(coverage, 4),
            "move_reason": move_reason,
        }
    return {"action": "skip", "reason": move_reason or "no_change", "coverage": round(coverage, 4)}


def _fmt_trigger(symbol: str, trigger: float) -> str:
    tick = TICK.get(symbol, 0.1)
    decimals = 1 if tick >= 0.1 else (2 if tick >= 0.01 else 4)
    return f"{trigger:.{decimals}f}"


def _fmt_qty(symbol: str, qty: float) -> str:
    return f"{qty:.{QTY_FORMAT.get(symbol, 3)}f}"


def _find_amt(position_body: Any, symbol: str) -> float:
    rows = position_body if isinstance(position_body, list) else [position_body]
    for row in rows:
        if isinstance(row, dict) and row.get("symbol") == symbol:
            return float(row.get("positionAmt") or 0)
    return 0.0


def _find_mark(mark_body: Any) -> float:
    if isinstance(mark_body, dict) and mark_body.get("price"):
        return float(mark_body["price"])
    return 0.0


def execute_plan(
    plan: Mapping[str, Any], adapter: Any, *, state: dict[str, Any], now: datetime,
    audit_path: Path, min_gap_pct: float = 0.005, min_move_pct: float = 0.0025,
) -> dict[str, Any]:
    if plan.get("action") == "skip":
        return {"executed": False, "result": "skip", "reason": plan.get("reason")}
    symbol = str(plan["symbol"])
    side = -1 if plan["protective_side"] == "BUY" else 1
    old = plan["old_order"]
    new = plan["new"]
    audit: dict[str, Any] = {"at": now.isoformat(), "symbol": symbol,
                             "action": plan["action"], "old": old, "new": new,
                             "steps": []}

    def finish(result: str, executed: bool, extra: dict[str, Any] | None = None) -> dict[str, Any]:
        audit["result"] = result
        audit.update(extra or {})
        audit_path.parent.mkdir(parents=True, exist_ok=True)
        with audit_path.open("a", encoding="utf-8") as handle:
            handle.write(json.dumps(audit, ensure_ascii=False, sort_keys=True) + "\n")
        return {"executed": executed, "result": result, **(extra or {})}

    code, mark_body = adapter.mark_price(symbol)
    mark = _find_mark(mark_body) if code == 200 else 0.0
    if mark <= 0:
        audit["steps"].append({"mark_price": code, "body": mark_body})
        return finish("mark_price_failed", False)
    code, position_body = adapter.position(symbol)
    fresh_qty = abs(_find_amt(position_body, symbol)) if code == 200 else 0.0
    fresh_amt = _find_amt(position_body, symbol) if code == 200 else 0.0
    if fresh_qty <= 0 or (fresh_amt > 0) != (side > 0):
        audit["steps"].append({"position": "changed"})
        return finish("position_changed", False)
    new_qty = fresh_qty  # always cover the full fresh position with the single stop
    new_trigger = float(new["trigger"])
    current_trigger = float(old["trigger"])
    if side < 0:
        if current_trigger <= mark * (1 + min_gap_pct):
            return finish("current_stop_near_mark", False)
        if new_trigger <= mark * (1 + min_gap_pct):
            return finish("candidate_too_close_to_mark", False)
        if plan["action"] == "move_stop":
            if new_trigger >= current_trigger or (
                current_trigger - new_trigger
            ) / current_trigger < min_move_pct:
                return finish("stale_or_small_move", False)
    else:
        if current_trigger >= mark * (1 - min_gap_pct):
            return finish("current_stop_near_mark", False)
        if new_trigger >= mark * (1 - min_gap_pct):
            return finish("candidate_too_close_to_mark", False)
        if plan["action"] == "move_stop":
            if new_trigger <= current_trigger or (
                new_trigger - current_trigger
            ) / current_trigger < min_move_pct:
                return finish("stale_or_small_move", False)

    code, orders_body = adapter.open_algo_orders(symbol)
    if code != 200 or not isinstance(orders_body, list):
        return finish("open_orders_failed", False)
    stops = protective_stops(orders_body, side)
    current = next((order for order in stops if order["algoId"] == old["algoId"]), None)
    if current is None:
        already = [order for order in stops
                   if abs(order["trigger"] - new_trigger) < 1e-9
                   and abs(order["qty"] - new_qty) < 1e-9]
        if len(stops) == 1 and already:
            return finish("already_applied", False)
        return finish("old_stop_not_found", False)
    if len(stops) != 1:
        return finish("multiple_protective_stops", False)
    if abs(current["trigger"] - current_trigger) > 1e-9:
        return finish("old_stop_trigger_changed", False)

    trigger_text = _fmt_trigger(symbol, new_trigger)
    qty_text = _fmt_qty(symbol, new_qty)
    client_id = (
        f"ih-{symbol}-{int(round(new_trigger / TICK.get(symbol, 0.1)))}"
        f"-{int(round(new_qty * 1000))}"
    )[:36]
    existing_new = [
        order for order in _norm_orders(orders_body)
        if order.get("clientAlgoId") == client_id
        and str(order["algoId"]) != str(old["algoId"])
        and order["type"].upper() == "STOP_MARKET" and order["side"] == plan["protective_side"]
    ]
    if existing_new:
        new_id = existing_new[0]["algoId"]
    else:
        code, body = adapter.place_stop_market(
            symbol=symbol, side=plan["protective_side"], quantity=qty_text,
            trigger_price=trigger_text, reduce_only=True, working_type="MARK_PRICE",
            client_algo_id=client_id,
        )
        audit["steps"].append({"place": code, "body": body})
        if code != 200:
            return finish("place_failed", False, {"place_response": body})
        new_id = body.get("algoId") if isinstance(body, dict) else None
        if not new_id:
            return finish("place_missing_algo_id", False, {"place_response": body})

    code, verify_body = adapter.open_algo_orders(symbol)
    verified = isinstance(verify_body, list) and any(
        str(order.get("algoId")) == str(new_id) for order in verify_body
    )
    audit["steps"].append({"verify_new": code, "verified": verified})
    if not verified:
        adapter.cancel_algo_order(symbol=symbol, algo_id=str(new_id))
        return finish("new_stop_not_verified", False)

    code, cancel_body = adapter.cancel_algo_order(symbol=symbol, algo_id=str(old["algoId"]))
    audit["steps"].append({"cancel_old": code, "body": cancel_body})
    if code != 200:
        code2, cancel_body2 = adapter.cancel_algo_order(
            symbol=symbol, algo_id=str(old["algoId"])
        )
        audit["steps"].append({"cancel_old_retry": code2, "body": cancel_body2})
        if code2 != 200:
            rollback_code, rollback_body = adapter.cancel_algo_order(
                symbol=symbol, algo_id=str(new_id)
            )
            audit["steps"].append({"rollback_new": rollback_code, "body": rollback_body})
            return finish("cancel_old_failed_rolled_back", False)

    code, final_body = adapter.open_algo_orders(symbol)
    final_stops = protective_stops(final_body, side) if code == 200 and isinstance(
        final_body, list
    ) else []
    reconciled = len(final_stops) == 1 and str(final_stops[0]["algoId"]) == str(new_id) \
        and abs(final_stops[0]["trigger"] - new_trigger) < 1e-9 \
        and abs(final_stops[0]["qty"] - new_qty) < 1e-9
    audit["steps"].append({"reconcile": reconciled, "final_stops": final_stops})
    if not reconciled:
        return finish("reconcile_failed", False, {"new_algo_id": new_id})

    today = now.strftime("%Y-%m-%d")
    if state.get("date") != today:
        state.clear()
        state["date"] = today
        state["moves_today"] = 0
    if plan["action"] == "move_stop":
        state["last_move_at"] = now.isoformat()
        state["moves_today"] = int(state.get("moves_today", 0)) + 1
    state["last_algo_id"] = str(new_id)
    state["last_trigger"] = new_trigger
    state["last_move_action"] = plan["action"]
    return finish("executed", True, {"new_algo_id": str(new_id)})


def _load_state(path: Path) -> dict[str, Any]:
    if path.exists():
        return json.loads(path.read_text(encoding="utf-8"))
    return {}


def _position_side_from_report(position: Mapping[str, Any]) -> int:
    side = str(position.get("side", "")).lower()
    return -1 if side == "short" else (1 if side == "long" else 0)


def main(argv: Sequence[str] | None = None) -> int:
    if hasattr(sys.stdout, "reconfigure"):
        try:
            sys.stdout.reconfigure(encoding="utf-8")
        except (ValueError, OSError):
            pass
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--account-json", type=Path, required=True)
    parser.add_argument("--state-file", type=Path, required=True)
    parser.add_argument("--audit-file", type=Path, required=True)
    parser.add_argument("--execute", action="store_true")
    parser.add_argument("--min-move-pct", type=float, default=0.25, help="percent")
    parser.add_argument("--cooldown-minutes", type=int, default=20)
    parser.add_argument("--min-gap-pct", type=float, default=0.5, help="percent")
    parser.add_argument("--max-moves-per-day", type=int, default=8)
    parser.add_argument("--now", default=None)
    args = parser.parse_args(argv)
    now = datetime.fromisoformat(args.now).astimezone(UTC) if args.now else datetime.now(UTC)
    report = json.loads(args.report.read_text(encoding="utf-8"))
    account = json.loads(args.account_json.read_text(encoding="utf-8"))
    state_file = args.state_file
    states = _load_state(state_file)
    adapter = None
    if args.execute:
        from .binance_algo_orders import BinanceAlgoClient
        adapter = BinanceAlgoClient()
    results: dict[str, Any] = {}
    for symbol, position in report.get("positions", {}).items():
        if symbol not in TICK:
            results[symbol] = {"action": "skip", "reason": "not_auto_trailed_symbol"}
            continue
        side = _position_side_from_report(position)
        qty = float(position.get("qty") or 0)
        mark = float(position.get("mark") or 0)
        symbol_state = states.setdefault(symbol, {})
        plan = plan_trailing_action(
            symbol=symbol, side=side, qty=qty, mark=mark,
            orders=account.get("algo_orders", []), report_position=position,
            state=symbol_state, now=now,
            min_move_pct=args.min_move_pct / 100, cooldown_minutes=args.cooldown_minutes,
            min_gap_pct=args.min_gap_pct / 100, max_moves_per_day=args.max_moves_per_day,
        )
        if not args.execute or plan["action"] == "skip":
            results[symbol] = plan
            continue
        result = execute_plan(
            plan, adapter, state=symbol_state, now=now, audit_path=args.audit_file,
            min_gap_pct=args.min_gap_pct / 100, min_move_pct=args.min_move_pct / 100,
        )
        results[symbol] = {**plan, **result}
        audit_path = args.audit_file
        audit_path.parent.mkdir(parents=True, exist_ok=True)
        with audit_path.open("a", encoding="utf-8") as handle:
            handle.write(json.dumps({
                "at": now.isoformat(), "symbol": symbol, "action": plan["action"],
                "result": result.get("result"), "executed": result.get("executed"),
                "old_trigger": plan.get("old_trigger"), "new_trigger": plan.get("new_trigger"),
                "new_algo_id": result.get("new_algo_id"),
            }, ensure_ascii=False, sort_keys=True) + "\n")
    state_file.parent.mkdir(parents=True, exist_ok=True)
    state_file.write_text(json.dumps(states, indent=1, sort_keys=True), encoding="utf-8")
    summary = {
        "at": now.isoformat(), "mode": "execute" if args.execute else "dry_run",
        "results": results,
    }
    summary_path = args.state_file.parent / "trailing-action.json"
    summary_path.parent.mkdir(parents=True, exist_ok=True)
    summary_path.write_text(json.dumps(summary, indent=1, ensure_ascii=False), encoding="utf-8")
    print(json.dumps(summary, indent=1, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
