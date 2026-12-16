"""Deterministic 24/7 execution of the manager's stated price levels.

The manager's daily note can carry hard levels (e.g. AMD: above 504.91 = trend
reversal -> stay flat; below 371 = alert). This module checks live mark prices
against `data/user-notes/manager-levels.json` on every run and executes the
configured action without asking the LLM, so a fast move is not missed when the
manager is away.

Actions:
  close_and_cancel_adds : market reduceOnly close of the whole position and
                          cancel all non-reduceOnly add orders; latches
  close                 : market reduceOnly close only
  cancel_adds           : cancel add orders only
  alert                 : Telegram alert only
Also keeps protective stop coverage: if a configured symbol's position qty
exceeds its protective stop qty by >10% (e.g. Turtle add filled), a
reduceOnly STOP_MARKET for the gap is placed at the farthest existing stop
trigger (or skipped if no stop exists to anchor to).

Latching: each (symbol, condition, level, action) fires once until the state
file is cleared by the manager (new levels file => new state). All decisions
and order responses go to `manager-levels-audit-YYYY-MM.jsonl` and
`manager-levels-action.json`; executed actions are sent to Telegram.
"""

from __future__ import annotations

import argparse
import json
import sys
import time
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

from .ai_monitor_executor import (
    _find_amt,
    _fmt_qty,
    _fmt_trigger,
    _norm_orders,
    protective_stops,
)
from .telegram_notify import send_text

ROOT = Path("/home/ubuntu/iron-horizon")
DEFAULT_LEVELS = ROOT / "data" / "user-notes" / "manager-levels.json"


def _load(path: Path, default: Any = None) -> Any:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return default


def _save(path: Path, payload: Mapping[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(payload, indent=1, ensure_ascii=False), encoding="utf-8")


def _audit(audit_path: Path, record: Mapping[str, Any]) -> None:
    audit_path.parent.mkdir(parents=True, exist_ok=True)
    with audit_path.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps(dict(record), ensure_ascii=False, sort_keys=True) + "\n")


def check_rules(rules: Sequence[Mapping[str, Any]], mark: float, symbol: str) -> list[dict[str, Any]]:
    matched = []
    for rule in rules:
        if str(rule.get("symbol")) != symbol:
            continue
        try:
            level = float(rule.get("level"))
        except (TypeError, ValueError):
            continue
        condition = str(rule.get("if") or rule.get("condition") or "").lower()
        triggered = (mark >= level) if condition == "above" else (
            mark <= level if condition == "below" else False
        )
        if triggered:
            matched.append(dict(rule))
    return matched


def _rule_key(symbol: str, rule: Mapping[str, Any]) -> str:
    return f"{symbol}:{rule.get('if') or rule.get('condition')}:{rule.get('level')}:{rule.get('action')}"


def _add_orders(orders: Sequence[Mapping[str, Any]], side: int) -> list[dict[str, Any]]:
    add_side = "SELL" if side < 0 else "BUY"
    return [
        order for order in _norm_orders(orders)
        if order["type"].upper() == "STOP_MARKET" and order["side"] == add_side
        and not order["reduceOnly"]
    ]


def process_symbol(
    *, symbol: str, rules: Sequence[Mapping[str, Any]], mark: float, amt: float,
    adapter: Any, state: dict[str, Any], now: datetime, execute: bool,
    audit_path: Path, notes: list[str],
) -> dict[str, Any]:
    side = -1 if amt < 0 else (1 if amt > 0 else 0)
    qty = abs(amt)
    result: dict[str, Any] = {"symbol": symbol, "mark": mark, "amt": amt,
                              "triggered": [], "coverage_topup": None}
    if qty <= 0:
        return result
    matched = check_rules(rules, mark, symbol)
    for rule in matched:
        key = _rule_key(symbol, rule)
        if state.get(key, {}).get("triggered_at"):
            continue
        action = str(rule.get("action") or "alert")
        detail: dict[str, Any] = {"rule": rule, "action": action, "executed": False}
        if execute and side != 0:
            if action in ("close_and_cancel_adds", "close"):
                order_side = "BUY" if side < 0 else "SELL"
                code, body = adapter.place_market_order(
                    symbol=symbol, side=order_side, quantity=_fmt_qty(symbol, qty),
                    reduce_only=True,
                )
                detail.update({"order_code": code, "order_response": body})
                time.sleep(1.2)
                _c, pos_body = adapter.position(symbol)
                fresh_amt = _find_amt(pos_body, symbol) if _c == 200 else None
                detail["position_after"] = fresh_amt
                detail["closed"] = fresh_amt is not None and abs(fresh_amt) < 1e-9
                if detail["closed"]:
                    notes.append(f"🚨 {symbol} 经理价位 {rule.get('if')} {rule.get('level')}："
                                 f"已市价平仓（{qty} 币）")
            if action in ("close_and_cancel_adds", "cancel_adds"):
                code, orders_body = adapter.open_algo_orders(symbol)
                if code == 200 and isinstance(orders_body, list):
                    cancelled = []
                    for order in _add_orders(orders_body, side):
                        c_code, c_body = adapter.cancel_algo_order(
                            symbol=symbol, algo_id=str(order["algoId"]))
                        cancelled.append({"algoId": order["algoId"], "trigger": order["trigger"],
                                          "code": c_code, "body": c_body})
                    detail["cancelled_adds"] = cancelled
                    if cancelled:
                        notes.append(f"🚨 {symbol}：已撤销 {len(cancelled)} 张加仓单")
                    if action == "close_and_cancel_adds":
                        state[f"{symbol}:stay_flat"] = now.isoformat()
            if action == "alert":
                notes.append(f"⚠️ {symbol} 触发经理价位 {rule.get('if')} {rule.get('level')}"
                             f"（现价 {mark}）")
        detail["executed"] = bool(execute) and (
            action == "alert" or bool(detail.get("closed")) or bool(detail.get("cancelled_adds"))
        )
        if execute:
            state[key] = {"triggered_at": now.isoformat(), "mark": mark, "action": action}
        result["triggered"].append(detail)
        _audit(audit_path, {"at": now.isoformat(), "symbol": symbol, **detail,
                            "dry_run": not execute})

    # protective stop coverage top-up (position grew, e.g. Turtle add filled)
    if not state.get(f"{symbol}:stay_flat"):
        code, orders_body = adapter.open_algo_orders(symbol)
        if code == 200 and isinstance(orders_body, list):
            stops = protective_stops(orders_body, side)
            total_stop = sum(stop["qty"] for stop in stops)
            if stops and total_stop < qty * 0.9:
                gap = round(qty - total_stop, 6)
                trigger = max(stop["trigger"] for stop in stops) if side < 0 else min(
                    stop["trigger"] for stop in stops)
                order_side = "BUY" if side < 0 else "SELL"
                topup = {"gap": gap, "trigger": trigger, "side": order_side, "executed": False}
                if execute:
                    code, body = adapter.place_stop_market(
                        symbol=symbol, side=order_side, quantity=_fmt_qty(symbol, gap),
                        trigger_price=_fmt_trigger(symbol, trigger), reduce_only=True,
                        working_type="MARK_PRICE",
                    )
                    topup.update({"order_code": code, "order_response": body})
                    if code == 200:
                        topup["executed"] = True
                        notes.append(f"🛡️ {symbol} 加仓后补保护止损 {_fmt_qty(symbol, gap)}"
                                     f" @ {_fmt_trigger(symbol, trigger)}")
                    _audit(audit_path, {"at": now.isoformat(), "symbol": symbol,
                                        "action": "coverage_topup", **topup,
                                        "dry_run": not execute})
                result["coverage_topup"] = topup
    return result


def run_levels(
    *, root: Path = ROOT, levels_path: Path | None = None, execute: bool = True,
    notify: bool = True, now: datetime | None = None,
) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    levels_path = levels_path or root / "data" / "user-notes" / "manager-levels.json"
    config = _load(levels_path)
    base = root / "data" / "ai-monitor"
    summary: dict[str, Any] = {"at": now.isoformat(), "execute": execute,
                               "configured": config is not None, "symbols": {}}
    if not config:
        summary["error"] = "manager-levels.json not configured"
        _save(base / "latest" / "manager-levels-action.json", summary)
        return summary
    rules = config.get("rules") or []
    symbols = sorted({str(rule.get("symbol")) for rule in rules if rule.get("symbol")})
    state_path = base / "latest" / "manager-levels-state.json"
    state = _load(state_path, {}) or {}
    audit_path = base / "latest" / f"manager-levels-audit-{now.strftime('%Y-%m')}.jsonl"
    adapter = None
    if rules:
        from .binance_algo_orders import BinanceAlgoClient
        adapter = BinanceAlgoClient()
    notes: list[str] = []
    for symbol in symbols:
        if adapter is None:
            break
        code, price_body = adapter.mark_price(symbol)
        if code != 200:
            summary["symbols"][symbol] = {"error": "mark price failed"}
            continue
        mark = float(price_body.get("price") or 0)
        code, position_body = adapter.position(symbol)
        amt = _find_amt(position_body, symbol) if code == 200 else 0.0
        summary["symbols"][symbol] = process_symbol(
            symbol=symbol, rules=rules, mark=mark, amt=amt, adapter=adapter,
            state=state, now=now, execute=execute, audit_path=audit_path, notes=notes,
        )
    _save(state_path, state)
    _save(base / "latest" / "manager-levels-action.json", summary)
    if notify and notes and execute:
        send_text("🎯 <b>经理价位自动执行</b>\n" + "\n".join(f"• {line}" for line in notes),
                  root=root)
    return summary


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=ROOT)
    parser.add_argument("--levels", type=Path, default=None)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--no-notify", action="store_true")
    parser.add_argument("--now", default=None)
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    if hasattr(sys.stdout, "reconfigure"):
        try:
            sys.stdout.reconfigure(encoding="utf-8")
        except (ValueError, OSError):
            pass
    args = parse_args(argv)
    now = datetime.fromisoformat(args.now).astimezone(UTC) if args.now else None
    summary = run_levels(
        root=args.root, levels_path=args.levels, execute=not args.dry_run,
        notify=not args.no_notify, now=now,
    )
    print(json.dumps(summary, indent=1, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
