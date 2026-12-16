"""Trend-following entry executor — **disabled by default**.

The owner's directive (2026-12-16): only open in the direction of the trend,
with the trigger decided by market signals + the GPU brain's judgment. This
module turns a brain `open` action into a guarded live entry, but it does
NOTHING unless `data/user-notes/entry-config.json` explicitly sets
`"enabled": true`.

Guards:
* only flat symbols with trace data; only when the brain explicitly emits
  `open` and its stance is not reduce/exit/reduce_or_exit;
* the direction is derived server-side from the trend score: 4 checks per
  side (24h flow sign, 72h flow sign, momentum sign, regime up/down); the
  chosen side needs at least `min_trend_score` (default 3 of 4) and the brain
  never decides the side;
* the brain must provide a `stop_suggestion` on the correct side of the mark,
  with stop distance inside [min_stop_pct, max_stop_pct] (default 0.5%..8%);
* fixed-fractional risk sizing: risk = wallet * risk_pct_per_trade (default
  1%), qty floored to the lot step; rejected if below min notional
  (BTC 50 / ETH 20 / AMD 5) or if the resulting gross notional would exceed
  wallet * max_gross_leverage (3.0) or 3x available;
* 60-minute cooldown, max 2 entries/day, max 1 entry per run;
* execution: market order -> verify position -> place protective STOP_MARKET
  (MARK_PRICE, reduceOnly) -> verify stop coverage; if the stop cannot be
  placed the position is immediately flattened (fail closed); append-only
  audit, Telegram alert.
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
    _fmt_qty,
    _fmt_trigger,
    protective_stops,
)
from .telegram_notify import send_text

ROOT = Path("/home/ubuntu/iron-horizon")
FILTERS = {
    "BTCUSDT": {"step": 0.001, "min_notional": 50.0},
    "ETHUSDT": {"step": 0.001, "min_notional": 20.0},
    "AMDUSDT": {"step": 0.01, "min_notional": 5.0},
}
DEFAULT_CONFIG: dict[str, Any] = {
    "enabled": False,
    "symbols": ["BTCUSDT", "ETHUSDT", "AMDUSDT"],
    "risk_pct_per_trade": 0.01,
    "max_gross_leverage": 3.0,
    "min_stop_pct": 0.005,
    "max_stop_pct": 0.08,
    "max_entries_per_day": 2,
    "cooldown_minutes": 60,
    "min_trend_score": 3,
    "max_entries_per_run": 1,
}


def _load(path: Path, default: Any = None) -> Any:
    try:
        return json.loads(Path(path).read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return default


def _save(path: Path, payload: Mapping[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(payload, indent=1, ensure_ascii=False), encoding="utf-8")


def _audit(audit_path: Path, record: Mapping[str, Any]) -> None:
    audit_path.parent.mkdir(parents=True, exist_ok=True)
    with audit_path.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps(dict(record), ensure_ascii=False, sort_keys=True) + "\n")


def trend_checks(analysis: Mapping[str, Any], side: int) -> dict[str, bool]:
    trace = analysis.get("trace") or {}
    flow24 = float(trace.get("flow_score") or 0.0)
    flow72 = float(trace.get("flow_score_72h") or 0.0)
    momentum = float(trace.get("momentum_score") or 0.0)
    regime = str(trace.get("regime") or "")
    if side > 0:
        return {"flow24": flow24 >= 0.10, "flow72": flow72 >= 0.10,
                "momentum": momentum >= 0.05, "regime": regime == "up"}
    return {"flow24": flow24 <= -0.10, "flow72": flow72 <= -0.10,
            "momentum": momentum <= -0.05, "regime": regime == "down"}


def plan_entry(
    *, symbol: str, mark: float, analysis: Mapping[str, Any] | None,
    brain_entry: Mapping[str, Any], wallet: float, available: float,
    gross_notional: float, state: Mapping[str, Any], now: datetime,
    config: Mapping[str, Any], stay_flat: bool = False,
) -> dict[str, Any]:
    if symbol not in FILTERS:
        return {"action": "skip", "reason": "unsupported_symbol"}
    if analysis is None:
        return {"action": "skip", "reason": "no_trace_data"}
    actions = [str(a.get("action")) for a in (brain_entry.get("actions") or [])]
    if "open" not in actions:
        return {"action": "skip", "reason": "no_open_action"}
    stance = str(brain_entry.get("stance") or "hold")
    if stance in ("reduce", "exit", "reduce_or_exit"):
        return {"action": "blocked", "reason": f"brain stance {stance} does not allow entry"}
    if stay_flat:
        return {"action": "blocked", "reason": "manager stay_flat active"}
    regime = str(((analysis.get("trace") or {}).get("regime") or "")).lower()
    if regime not in ("up", "down"):
        return {"action": "blocked", "reason": f"main trend is {regime or 'unknown'}: stay flat"}
    long_checks = trend_checks(analysis, 1)
    short_checks = trend_checks(analysis, -1)
    long_score = sum(1 for ok in long_checks.values() if ok)
    short_score = sum(1 for ok in short_checks.values() if ok)
    if long_score == short_score:
        return {"action": "blocked", "reason": "trend direction ambiguous",
                "long_score": long_score, "short_score": short_score}
    side = 1 if long_score > short_score else -1
    checks = long_checks if side > 0 else short_checks
    score = long_score if side > 0 else short_score
    if (side > 0 and regime != "up") or (side < 0 and regime != "down"):
        return {"action": "blocked", "side": side,
                "reason": f"counter-trend blocked: main trend is {regime}, "
                          f"entry side is {'long' if side > 0 else 'short'}"}
    if not checks.get("momentum"):
        return {"action": "blocked", "side": side,
                "reason": "momentum not aligned with main trend: wait for the "
                          "pullback/bounce to end",
                "trend_checks": checks}
    min_score = int(config.get("min_trend_score", 3))
    if score < min_score:
        return {"action": "blocked", "side": side,
                "reason": f"trend score {score}/{len(checks)} below {min_score}",
                "trend_checks": checks}
    try:
        stop = float(brain_entry.get("stop_suggestion"))
    except (TypeError, ValueError):
        return {"action": "blocked", "reason": "missing stop suggestion"}
    stop_text = _fmt_trigger(symbol, stop)
    stop = float(stop_text)
    if mark <= 0 or (side > 0 and stop >= mark) or (side < 0 and stop <= mark):
        return {"action": "blocked", "reason": "stop on wrong side of mark"}
    stop_distance = abs(mark - stop)
    stop_pct = stop_distance / mark
    if stop_pct < float(config.get("min_stop_pct", 0.005)) or stop_pct > float(
        config.get("max_stop_pct", 0.08)
    ):
        return {"action": "blocked", "side": side,
                "reason": f"stop distance {stop_pct:.2%} out of range"}
    risk_pct = float(config.get("risk_pct_per_trade", 0.01))
    risk_amount = wallet * risk_pct
    step = FILTERS[symbol]["step"]
    qty = round(math.floor((risk_amount / stop_distance) / step) * step, 8)
    if qty < step:
        return {"action": "blocked", "side": side,
                "reason": "quantity below lot step (risk budget too small for this stop)"}
    notional = qty * mark
    if notional < FILTERS[symbol]["min_notional"]:
        return {"action": "blocked", "side": side,
                "reason": f"notional {notional:.2f} below min {FILTERS[symbol]['min_notional']}"}
    max_gross = wallet * float(config.get("max_gross_leverage", 3.0))
    if gross_notional + notional > max_gross + 1e-9:
        return {"action": "blocked", "side": side,
                "reason": f"gross leverage cap ({gross_notional + notional:.2f} > {max_gross:.2f})"}
    if notional > available * float(config.get("max_gross_leverage", 3.0)):
        return {"action": "blocked", "side": side,
                "reason": "notional exceeds available margin buffer"}
    today = now.strftime("%Y-%m-%d")
    count = int(state.get("entries_count_today", 0)) if state.get("entries_date") == today else 0
    if count >= int(config.get("max_entries_per_day", 2)):
        return {"action": "blocked", "side": side, "reason": "daily entry cap reached"}
    last_raw = state.get("last_entry_at")
    if last_raw:
        try:
            if now - datetime.fromisoformat(last_raw) < timedelta(
                minutes=int(config.get("cooldown_minutes", 60))
            ):
                return {"action": "blocked", "side": side, "reason": "entry cooldown"}
        except ValueError:
            pass
    return {
        "action": "entry", "symbol": symbol, "side": side, "qty": qty,
        "qty_text": _fmt_qty(symbol, qty), "notional": round(notional, 2),
        "risk_amount": round(risk_amount, 4), "risk_pct": risk_pct,
        "stop": stop, "stop_text": stop_text, "stop_pct": round(stop_pct, 4),
        "trend_score": score, "trend_checks": checks,
    }


def execute_entry(
    *, symbol: str, plan: Mapping[str, Any], adapter: Any, now: datetime,
    audit_path: Path, state: dict[str, Any],
) -> dict[str, Any]:
    side = int(plan["side"])
    qty = float(plan["qty"])
    code, pos_body = adapter.position(symbol)
    if code != 200:
        return {"executed": False, "result": "position_read_failed"}
    if abs(_find_amt(pos_body, symbol)) > 1e-12:
        return {"executed": False, "result": "already_in_position"}
    order_side = "BUY" if side > 0 else "SELL"
    code, body = adapter.place_market_order(
        symbol=symbol, side=order_side, quantity=str(plan["qty_text"]), reduce_only=False,
    )
    record: dict[str, Any] = {"at": now.isoformat(), "symbol": symbol, "action": "open",
                              "side": side, "qty": qty, "response": body}
    if code != 200:
        _audit(audit_path, {**record, "result": "order_failed"})
        return {"executed": False, "result": "order_failed", "response": body}
    time.sleep(1.2)
    code2, pos_after = adapter.position(symbol)
    amt = _find_amt(pos_after, symbol) if code2 == 200 else 0.0
    if amt == 0 or (amt > 0) != (side > 0):
        _audit(audit_path, {**record, "result": "position_not_established", "amt": amt})
        return {"executed": False, "result": "position_not_established", "amt": amt}
    filled = abs(amt)
    stop_side = "SELL" if side > 0 else "BUY"
    stop_code, stop_body = adapter.place_stop_market(
        symbol=symbol, side=stop_side, quantity=_fmt_qty(symbol, filled),
        trigger_price=str(plan["stop_text"]), reduce_only=True, working_type="MARK_PRICE",
    )
    if stop_code != 200:
        close_code, close_body = adapter.place_market_order(
            symbol=symbol, side=stop_side, quantity=_fmt_qty(symbol, filled), reduce_only=True,
        )
        time.sleep(1.2)
        code3, pos_final = adapter.position(symbol)
        final_amt = _find_amt(pos_final, symbol) if code3 == 200 else None
        flat = final_amt is not None and abs(final_amt) < 1e-9
        _audit(audit_path, {
            **record, "result": "stop_failed_closed" if flat else "stop_failed_unhedged",
            "stop_response": stop_body, "close_response": close_body, "final_amt": final_amt,
        })
        return {"executed": False,
                "result": "stop_failed_closed" if flat else "stop_failed_unhedged",
                "amt": amt, "stop_response": stop_body}
    time.sleep(1.2)
    v_code, orders = adapter.open_algo_orders(symbol)
    stops = protective_stops(orders, side) if v_code == 200 and isinstance(orders, list) else []
    tolerance = max(FILTERS[symbol]["step"], 1e-9)
    covered = any(
        abs(float(stop["qty"]) - filled) <= tolerance
        and abs(float(stop["trigger"]) - float(plan["stop"])) <= 2 * TICK.get(symbol, 0.01)
        for stop in stops
    )
    record.update({"amt": amt, "stop_response": stop_body, "stop_verified": covered})
    _audit(audit_path, {**record, "result": "executed" if covered else "stop_unverified"})
    if covered:
        today = now.strftime("%Y-%m-%d")
        previous = int(state.get("entries_count_today", 0)) if state.get("entries_date") == today else 0
        state.update({
            "entries_date": today, "entries_count_today": previous + 1,
            "last_entry_at": now.isoformat(), "last_entry_symbol": symbol,
            "last_entry_side": side,
        })
    return {"executed": covered, "result": "executed" if covered else "stop_unverified",
            "quantity": filled, "amt": amt, "stop": plan["stop"], "side": side,
            "quantity_text": _fmt_qty(symbol, filled)}


def run_entry(
    *, root: Path = ROOT, config_path: Path | None = None, execute: bool = True,
    notify: bool = True, now: datetime | None = None,
) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    base = root / "data" / "ai-monitor"
    config_path = config_path or root / "data" / "user-notes" / "entry-config.json"
    config = {**DEFAULT_CONFIG, **(_load(config_path, {}) or {})}
    summary: dict[str, Any] = {"at": now.isoformat(), "enabled": bool(config.get("enabled")),
                               "execute": execute, "symbols": {}}
    if not config.get("enabled"):
        summary["reason"] = "entry_disabled"
        _save(base / "latest" / "entry-action.json", summary)
        return summary
    brain_report = _load(base / "brain" / "brain-report.json", {}) or {}
    if not brain_report.get("ok"):
        summary["reason"] = "brain_not_ok"
        _save(base / "latest" / "entry-action.json", summary)
        return summary
    monitor = _load(base / "latest" / "ai-monitor-report.json", {}) or {}
    brain = brain_report.get("brain") or {}
    brain_symbols = brain.get("symbols") or {}
    monitor_symbols = monitor.get("symbols") or {}
    monitor_positions = monitor.get("positions") or {}
    account = monitor.get("account") or {}
    wallet = float(account.get("wallet") or 0)
    available = float(account.get("available") or 0)
    gross_notional = float(account.get("gross_leverage") or 0) * wallet
    state_path = base / "latest" / "entry-state.json"
    state = _load(state_path, {}) or {}
    levels_state = _load(base / "latest" / "manager-levels-state.json", {}) or {}
    audit_path = base / "latest" / f"entry-audit-{now.strftime('%Y-%m')}.jsonl"
    adapter = None
    if execute:
        from .binance_algo_orders import BinanceAlgoClient
        adapter = BinanceAlgoClient()
    entries_done = 0
    notes: list[str] = []
    for symbol in config.get("symbols") or []:
        if symbol not in brain_symbols:
            continue
        existing = monitor_positions.get(symbol)
        if existing and abs(float(existing.get("qty") or 0)) > 0:
            continue
        analysis = monitor_symbols.get(symbol)
        mark = float(((analysis or {}).get("levels") or {}).get("price") or 0)
        if adapter is not None:
            code, body = adapter.mark_price(symbol)
            if code == 200 and isinstance(body, dict):
                mark = float(body.get("price") or mark)
        plan = plan_entry(
            symbol=symbol, mark=mark, analysis=analysis,
            brain_entry=brain_symbols.get(symbol) or {}, wallet=wallet,
            available=available, gross_notional=gross_notional, state=state,
            now=now, config=config,
            stay_flat=bool(levels_state.get(f"{symbol}:stay_flat")),
        )
        if plan.get("action") == "entry":
            if entries_done >= int(config.get("max_entries_per_run", 1)):
                plan = {**plan, "action": "blocked", "reason": "max entries per run"}
            elif adapter is not None:
                result = execute_entry(
                    symbol=symbol, plan=plan, adapter=adapter, now=now,
                    audit_path=audit_path, state=state,
                )
                plan["execution"] = result
                if result.get("executed"):
                    entries_done += 1
                    gross_notional += float(plan.get("notional") or 0)
                    side_text = "多" if plan["side"] > 0 else "空"
                    notes.append(
                        f"{symbol} 趋势开{side_text} {plan['qty_text']} @市价 ｜ 止损 "
                        f"{plan['stop_text']} ｜ 风险 {plan.get('risk_amount')} USDT"
                        f"（{float(plan.get('risk_pct') or 0) * 100:.1f}%）｜趋势分 "
                        f"{plan['trend_score']}/4"
                    )
        summary["symbols"][symbol] = {"plan": plan}
    _save(state_path, state)
    _save(base / "latest" / "entry-action.json", summary)
    if notify and notes and execute:
        send_text("📈 <b>趋势开仓</b>\n" + "\n".join(f"• {line}" for line in notes), root=root)
    return summary


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=ROOT)
    parser.add_argument("--config", type=Path, default=None)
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
    summary = run_entry(root=args.root, config_path=args.config, execute=not args.dry_run,
                        notify=not args.no_notify, now=now)
    print(json.dumps(summary, indent=1, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
