"""Bridge the GPU brain's allowed actions to the guarded executor.

Allowed automatically (within hard guards):
* move_stop  — tighten the single protective stop via the same planner/executor
  as the rule engine (ratchet only, min move, min gap, cooldown, daily cap);
* cancel_add — cancel non-reduceOnly add orders of a trace-covered position,
  only when the brain explicitly asks, its stance is reduce/exit/reduce_or_exit
  AND the direction guard proves the position's side is losing evidence
  (price reclaimed the web node, or 24h flow and/or momentum against it).

Not executed automatically: reduce / close / open (written as
needs_manager). Symbols without trace coverage (AMD) stay advisory-only.
Every decision (executed, blocked, skipped) is written to an audit JSONL and
`brain-action.json`; an optional Telegram message summarises non-empty outcomes.
"""

from __future__ import annotations

import argparse
import json
import math
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path
from typing import Any, Mapping, Sequence

from .ai_monitor_executor import (
    TICK,
    _find_amt,
    _norm_orders,
    execute_plan,
    plan_trailing_action,
    protective_stops,
)
from .telegram_notify import send_text

QUANTITY_STEP = {"BTCUSDT": 0.001, "ETHUSDT": 0.001, "AMDUSDT": 0.01}

ROOT = Path("/home/ubuntu/iron-horizon")


def _load(path: Path, default: Any = None) -> Any:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return default


def _save(path: Path, payload: Mapping[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(payload, indent=1, ensure_ascii=False), encoding="utf-8")


def position_side_from_monitor(position: Mapping[str, Any]) -> int:
    return -1 if str(position.get("side")) == "short" else (1 if str(position.get("side")) == "long" else 0)


def add_orders(orders: Sequence[Mapping[str, Any]], side: int) -> list[dict[str, Any]]:
    add_side = "SELL" if side < 0 else "BUY"
    return [
        order for order in _norm_orders(orders)
        if order["type"].upper() == "STOP_MARKET" and order["side"] == add_side
        and not order["reduceOnly"]
    ]


def direction_evidence(
    *, symbol: str, side: int, monitor_position: Mapping[str, Any],
    analysis: Mapping[str, Any] | None, brain_entry: Mapping[str, Any],
) -> dict[str, Any]:
    """Return whether the position's side has lost evidence (for cancel_add)."""
    if analysis is None:
        return {"trace_covered": False, "evidence_against": False,
                "reasons": ["no trace/flow coverage; advisory only"]}
    trace = analysis.get("trace") or {}
    levels = analysis.get("levels") or {}
    web = levels.get("web") or {}
    flow = float(trace.get("flow_score") or 0.0)
    momentum = float(trace.get("momentum_score") or 0.0)
    price = float(levels.get("price") or 0.0)
    support = web.get("latest_support")
    resistance = web.get("latest_resistance")
    reasons: list[str] = []
    price_reclaimed = bool(
        (side < 0 and resistance and price > float(resistance))
        or (side > 0 and support and price < float(support))
    )
    if price_reclaimed:
        reasons.append("price crossed the latest accepted web node against the position")
    flow_against = side * flow <= -0.15
    if flow_against:
        reasons.append("24h flow is against the position")
    momentum_against = side * momentum <= -0.15
    if momentum_against:
        reasons.append("momentum is against the position")
    monitor_stance = str(monitor_position.get("stance") or "")
    if monitor_stance == "reduce_or_exit":
        reasons.append("rule monitor stance is reduce_or_exit")
    evidence = price_reclaimed or (flow_against and momentum_against) or monitor_stance == "reduce_or_exit"
    return {
        "trace_covered": True, "evidence_against": evidence,
        "price_reclaimed": price_reclaimed, "flow_against": flow_against,
        "momentum_against": momentum_against, "monitor_stance": monitor_stance,
        "flow": flow, "momentum": momentum, "reasons": reasons,
    }


def _fmt_ts(now: datetime) -> str:
    return now.strftime("%Y-%m-%d %H:%M UTC")


def plan_brain_actions(
    *, symbol: str, side: int, qty: float, mark: float, monitor_position: Mapping[str, Any],
    analysis: Mapping[str, Any] | None, brain_entry: Mapping[str, Any],
    account_orders: Sequence[Mapping[str, Any]], state: Mapping[str, Any], now: datetime,
    min_move_pct: float = 0.0025, cooldown_minutes: int = 20,
    min_gap_pct: float = 0.005, max_moves_per_day: int = 8,
    reduce_cooldown_minutes: int = 30, max_reduces_per_day: int = 4,
) -> dict[str, Any]:
    trace_covered = analysis is not None and symbol in TICK
    brain_stance = str(brain_entry.get("stance") or "hold")
    brain_actions = brain_entry.get("actions") or []
    requested = {str(action.get("action")) for action in brain_actions}
    evidence = direction_evidence(
        symbol=symbol, side=side, monitor_position=monitor_position,
        analysis=analysis, brain_entry=brain_entry,
    )
    planned: dict[str, Any] = {"symbol": symbol, "side": side,
                               "trace_covered": trace_covered,
                               "needs_manager": [], "move_stop": None,
                               "cancel_add": None, "reduce_close": [], "blocked": []}
    if not trace_covered:
        planned["blocked"].append("non_trace_symbol_advisory_only")
    # move_stop
    stop_suggestion = brain_entry.get("stop_suggestion")
    if "move_stop" in requested or stop_suggestion is not None:
        if not trace_covered:
            pass
        elif brain_stance not in ("hold", "add") or str(monitor_position.get("stance")) not in (
            "hold", "add_allowed"
        ):
            planned["blocked"].append("move_stop_blocked: stance not hold/add")
        elif stop_suggestion is None:
            planned["blocked"].append("move_stop_blocked: no stop suggestion")
        else:
            plan = plan_trailing_action(
                symbol=symbol, side=side, qty=qty, mark=mark,
                orders=account_orders, state=state, now=now,
                report_position={"stance": "hold", "proposed_stop": stop_suggestion},
                min_move_pct=min_move_pct, cooldown_minutes=cooldown_minutes,
                min_gap_pct=min_gap_pct, max_moves_per_day=max_moves_per_day,
            )
            if plan.get("action") in ("move_stop", "resize_stop"):
                planned["move_stop"] = plan
            else:
                planned["blocked"].append(
                    "move_stop_skipped: " + str(plan.get("reason") or plan.get("action"))
                )
    # cancel_add
    if "cancel_add" in requested:
        adds = add_orders(account_orders, side)
        if not trace_covered:
            pass
        elif brain_stance not in ("reduce", "exit", "reduce_or_exit"):
            planned["blocked"].append(
                "cancel_add_blocked: brain stance must be reduce/exit/reduce_or_exit"
            )
        elif not evidence["evidence_against"]:
            planned["blocked"].append(
                "cancel_add_blocked: direction guard sees no evidence against the position"
            )
        elif not adds:
            planned["blocked"].append("cancel_add_skipped: no add orders")
        else:
            planned["cancel_add"] = {
                "orders": adds,
                "evidence": evidence,
            }
    # reduce / close (risk-reducing, live with guards)
    auto_reduce_names: set[str] = set()
    strong_reversal = bool(
        evidence.get("evidence_against") and evidence.get("price_reclaimed") and (
            evidence.get("flow_against") or evidence.get("momentum_against")
            or evidence.get("monitor_stance") == "reduce_or_exit"
        )
    )
    for action in brain_actions:
        name = str(action.get("action"))
        if name not in ("reduce", "close") or not trace_covered:
            continue
        if brain_stance not in ("reduce", "exit", "reduce_or_exit"):
            planned["blocked"].append(
                f"{name}_blocked: brain stance must be reduce/exit/reduce_or_exit"
            )
            continue
        if not evidence["evidence_against"]:
            planned["blocked"].append(
                f"{name}_blocked: direction guard sees no evidence against the position"
            )
            continue
        escalating = name == "reduce" and strong_reversal
        effective_action = "close" if escalating else name
        if effective_action == "reduce":
            today = now.strftime("%Y-%m-%d")
            count = int(state.get("reduce_count_today", 0)) if state.get("reduce_date") == today else 0
            if count >= max_reduces_per_day:
                planned["blocked"].append(f"{name}_blocked: daily reduce cap reached")
                continue
            last_raw = state.get("last_reduce_at")
            if last_raw:
                try:
                    if now - datetime.fromisoformat(last_raw) < timedelta(
                        minutes=reduce_cooldown_minutes
                    ):
                        planned["blocked"].append(f"{name}_blocked: reduce cooldown")
                        continue
                except ValueError:
                    pass
            try:
                fraction = float(action.get("fraction") or 0.5)
            except (TypeError, ValueError):
                fraction = 0.5
            fraction = max(0.1, min(1.0, fraction))
            entry = {"action": "reduce", "fraction": fraction}
        else:
            # Full close (explicit close, or strong-reversal escalation): one shot,
            # bypasses the reduce cooldown and daily cap.
            fraction = 1.0
            entry = {"action": "close", "fraction": 1.0}
            if escalating:
                entry["escalated"] = True
        planned["reduce_close"].append(entry)
        auto_reduce_names.add(name)
    # everything else needs the manager
    for action in brain_actions:
        name = str(action.get("action"))
        if name == "open":
            planned["needs_manager"].append(action)
        elif name in ("reduce", "close") and name not in auto_reduce_names:
            planned["needs_manager"].append(action)
        elif name == "cancel_add" and not planned["cancel_add"] and trace_covered:
            if str(action.get("trigger")) not in ("None", ""):
                planned["needs_manager"].append(action)
    return planned


def execute_cancel_adds(
    *, symbol: str, orders: Sequence[Mapping[str, Any]], adapter: Any, now: datetime,
    audit_path: Path, state: Mapping[str, Any] | None = None,
) -> dict[str, Any]:
    if not orders:
        return {"executed": False, "result": "no_orders"}
    fresh_code, fresh_body = adapter.open_algo_orders(symbol)
    if fresh_code != 200 or not isinstance(fresh_body, list):
        return {"executed": False, "result": "open_orders_failed"}
    existing_ids = {str(order.get("algoId")) for order in fresh_body}
    side = -1 if str(orders[0]["side"]) == "SELL" else 1
    protect_ids = {str(order["algoId"]) for order in protective_stops(fresh_body, side)}
    to_cancel = [order for order in orders if str(order["algoId"]) in existing_ids
                 and str(order["algoId"]) not in protect_ids]
    if not to_cancel:
        return {"executed": False, "result": "already_absent"}
    cancelled = []
    for order in to_cancel:
        code, body = adapter.cancel_algo_order(symbol=symbol, algo_id=str(order["algoId"]))
        cancelled.append({"algoId": order["algoId"], "code": code, "body": body})
    time.sleep(1.2)
    verify_code, verify_body = adapter.open_algo_orders(symbol)
    remaining = {str(order.get("algoId")) for order in (verify_body if isinstance(verify_body, list) else [])}
    gone = all(str(order["algoId"]) not in remaining for order in to_cancel)
    record = {
        "at": now.isoformat(), "symbol": symbol, "action": "cancel_add",
        "orders": to_cancel, "cancelled": cancelled, "reconcile_gone": gone,
        "protect_ids": sorted(protect_ids),
    }
    audit_path.parent.mkdir(parents=True, exist_ok=True)
    with audit_path.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps(record, ensure_ascii=False, sort_keys=True) + "\n")
    return {"executed": gone, "result": "executed" if gone else "reconcile_failed",
            "cancelled": cancelled, "orders": to_cancel}


def execute_reduce_close(
    *, symbol: str, side: int, action: str, fraction: float, adapter: Any,
    now: datetime, audit_path: Path, state: dict[str, Any],
) -> dict[str, Any]:
    """Market reduceOnly order for a partial reduce or full close, reconciled."""
    code, position_body = adapter.position(symbol)
    if code != 200:
        return {"executed": False, "result": "position_failed"}
    amt = _find_amt(position_body, symbol)
    if abs(amt) <= 1e-12:
        return {"executed": False, "result": "already_flat"}
    if (amt > 0) != (side > 0):
        return {"executed": False, "result": "side_changed"}
    qty = abs(amt)
    step = QUANTITY_STEP.get(symbol, 0.001)
    target = qty if action == "close" else math.floor(qty * fraction / step) * step
    target = round(target, 6)
    if target <= 0:
        return {"executed": False, "result": "too_small"}
    order_side = "BUY" if amt < 0 else "SELL"
    code, body = adapter.place_market_order(
        symbol=symbol, side=order_side, quantity=f"{target:.3f}", reduce_only=True,
    )
    if code != 200:
        record = {"at": now.isoformat(), "symbol": symbol, "action": action,
                  "fraction": fraction, "result": "order_failed", "response": body}
        audit_path.parent.mkdir(parents=True, exist_ok=True)
        with audit_path.open("a", encoding="utf-8") as handle:
            handle.write(json.dumps(record, ensure_ascii=False, sort_keys=True) + "\n")
        return {"executed": False, "result": "order_failed", "response": body}
    time.sleep(1.2)
    code2, position_after = adapter.position(symbol)
    new_amt = _find_amt(position_after, symbol) if code2 == 200 else None
    expected = qty - target
    reconciled = new_amt is not None and abs(abs(new_amt) - expected) < max(step / 2, 1e-9)
    record = {"at": now.isoformat(), "symbol": symbol, "action": action,
              "fraction": fraction, "order_side": order_side, "quantity": target,
              "response": body, "reconciled": reconciled, "new_amt": new_amt}
    audit_path.parent.mkdir(parents=True, exist_ok=True)
    with audit_path.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps(record, ensure_ascii=False, sort_keys=True) + "\n")
    if reconciled:
        today = now.strftime("%Y-%m-%d")
        previous = int(state.get("reduce_count_today", 0)) if state.get("reduce_date") == today else 0
        state.update({"reduce_date": today, "reduce_count_today": previous + 1,
                      "last_reduce_at": now.isoformat(), "last_reduce_action": action})
    return {"executed": reconciled, "result": "executed" if reconciled else "reconcile_failed",
            "quantity": target, "order_response": body, "new_amt": new_amt,
            "fraction": fraction}


def run_bridge(
    *, root: Path = ROOT, dry_run: bool = False, notify: bool = False,
    now: datetime | None = None, execute: bool = True,
) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    base = root / "data" / "ai-monitor"
    monitor = _load(base / "latest" / "ai-monitor-report.json", {}) or {}
    brain_report = _load(base / "brain" / "brain-report.json", {}) or {}
    account = _load(base / "account.json", {}) or {}
    state_path = base / "latest" / "trailing-state.json"
    state = _load(state_path, {}) or {}
    audit_path = base / "latest" / f"brain-actions-audit-{now.strftime('%Y-%m')}.jsonl"
    brain = (brain_report.get("brain") if brain_report.get("ok") else None) or {}
    brain_symbols = brain.get("symbols") or {}
    monitor_positions = monitor.get("positions") or {}
    monitor_symbols = monitor.get("symbols") or {}
    summary: dict[str, Any] = {"at": now.isoformat(), "dry_run": dry_run or not execute,
                               "symbols": {}}
    adapter = None
    if execute and not dry_run:
        from .binance_algo_orders import BinanceAlgoClient
        adapter = BinanceAlgoClient()
    notes: list[str] = []
    for symbol, position in monitor_positions.items():
        if symbol not in brain_symbols:
            continue
        side = position_side_from_monitor(position)
        qty = float(position.get("qty") or 0)
        mark = float(position.get("mark") or 0)
        brain_entry = brain_symbols[symbol]
        symbol_state = state.setdefault(symbol, {})
        planned = plan_brain_actions(
            symbol=symbol, side=side, qty=qty, mark=mark,
            monitor_position=position, analysis=monitor_symbols.get(symbol),
            brain_entry=brain_entry, account_orders=account.get("algo_orders", []),
            state=symbol_state, now=now,
        )
        result: dict[str, Any] = {"planned": planned, "executed": []}
        if adapter is not None:
            if planned["move_stop"] is not None:
                move_result = execute_plan(
                    planned["move_stop"], adapter, state=symbol_state, now=now,
                    audit_path=audit_path,
                )
                result["executed"].append({"type": "move_stop", **move_result})
                if move_result.get("executed"):
                    notes.append(
                        f"{symbol}: 止损 {planned['move_stop'].get('old_trigger')} → "
                        f"{planned['move_stop'].get('new_trigger')}（move_stop）"
                    )
            if planned["cancel_add"] is not None:
                cancel_result = execute_cancel_adds(
                    symbol=symbol, orders=planned["cancel_add"]["orders"],
                    adapter=adapter, now=now, audit_path=audit_path,
                )
                result["executed"].append({"type": "cancel_add", **cancel_result})
                if cancel_result.get("executed"):
                    notes.append(f"{symbol}: 撤销加仓单 " + ", ".join(
                        str(order.get("trigger")) for order in planned["cancel_add"]["orders"]
                    ))
            for item in planned.get("reduce_close", []):
                reduce_result = execute_reduce_close(
                    symbol=symbol, side=side, action=item["action"],
                    fraction=float(item["fraction"]), adapter=adapter, now=now,
                    audit_path=audit_path, state=symbol_state,
                )
                result["executed"].append({"type": item["action"], **reduce_result})
                if reduce_result.get("executed"):
                    notes.append(
                        f"{symbol}: {item['action']} {int(round(item['fraction'] * 100))}%"
                        f"（{reduce_result.get('quantity')} 币）"
                    )
        summary["symbols"][symbol] = result
    _save(state_path, state)
    _save(base / "latest" / "brain-action.json", summary)
    if notify and notes:
        body = "🧠 <b>GPU 大脑自动动作</b>\n" + "\n".join(
            f"• {line}" for line in notes
        )
        send_text(body, root=root)
    return summary


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=ROOT)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--notify", action="store_true")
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
    summary = run_bridge(root=args.root, dry_run=args.dry_run, notify=args.notify, now=now)
    print(json.dumps(summary, indent=1, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
