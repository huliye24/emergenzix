"""Deterministic partial take-profit on trend pullbacks when the position has profit.

Owner rule (2026-12-16): "如果出现趋势回调，而我们账面有盈余，那么可以适度平仓一部分，
积累小胜" — when an open position is in unrealized profit and price retraces from its best
favorable level, take a modest fraction (default 25%) off, repeated only after price makes
a new favorable extreme (so the same pullback never slices the position repeatedly).

Runs every 5 minutes inside the monitor wrapper, independent of the LLM. Only market
reduceOnly orders on existing positions; never opens risk, never touches protective stops
(the stop qty may temporarily exceed the remaining position and is resized by the rule
executor on the next cycle, which is safe because the stop is reduceOnly).

Config: data/user-notes/profit-take-config.json
  enabled, symbols, min_profit_pct (default 1.0), pullback_pct (0.4),
  progress_step_pct (0.5), reduce_fraction (0.25)
State:  data/ai-monitor/latest/profit-take-state.json
Audit:  data/ai-monitor/latest/profit-take-audit-YYYY-MM.jsonl
Summary:data/ai-monitor/latest/profit-take-action.json
"""

from __future__ import annotations

import argparse
import json
import math
import sys
import time
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

from .ai_monitor_executor import _find_amt, _fmt_qty
from .telegram_notify import send_text

ROOT = Path("/home/ubuntu/iron-horizon")
QTY_STEP = {"BTCUSDT": 0.001, "ETHUSDT": 0.001, "AMDUSDT": 0.01}
DEFAULT_CONFIG: dict[str, Any] = {
    "enabled": False,
    "symbols": ["BTCUSDT", "ETHUSDT", "AMDUSDT"],
    "min_profit_pct": 1.0,
    "pullback_pct": 0.4,
    "progress_step_pct": 0.5,
    "reduce_fraction": 0.25,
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


def profit_pct(side: int, entry: float, mark: float) -> float:
    if entry <= 0 or mark <= 0:
        return 0.0
    return ((mark - entry) / entry * 100) if side > 0 else ((entry - mark) / entry * 100)


def evaluate_position(
    *, side: int, entry: float, mark: float, qty: float, state: Mapping[str, Any],
    now: datetime, config: Mapping[str, Any],
) -> dict[str, Any]:
    """Return action hold/trigger/skip with reason; updates nothing (caller persists state)."""
    symbol_step = float(config.get("_step", 0.001))
    if entry <= 0 or mark <= 0:
        return {"action": "skip", "reason": "no price"}
    saved_entry = state.get("entry")
    saved_side = state.get("side")
    if saved_entry != entry or saved_side != side:
        state.clear()
        state.update({"entry": entry, "side": side})
    favorable = state.get("favorable")
    if side > 0:
        favorable = mark if favorable is None else max(float(favorable), mark)
        pullback = (favorable - mark) / entry * 100
    else:
        favorable = mark if favorable is None else min(float(favorable), mark)
        pullback = (mark - favorable) / entry * 100
    state["favorable"] = favorable
    state["updated_at"] = now.isoformat()
    pnl = profit_pct(side, entry, mark)
    min_profit = float(config.get("min_profit_pct", 1.0))
    pullback_min = float(config.get("pullback_pct", 0.4))
    progress = float(config.get("progress_step_pct", 0.5))
    fraction = float(config.get("reduce_fraction", 0.25))
    fraction = min(1.0, max(0.05, fraction))
    info = {"action": "hold", "side": side, "entry": entry, "mark": mark,
            "favorable": favorable, "profit_pct": round(pnl, 3),
            "pullback_pct": round(pullback, 3)}
    if pnl < min_profit:
        info["reason"] = f"profit {pnl:.2f}% below min {min_profit:.2f}%"
        return info
    if pullback < pullback_min:
        info["reason"] = f"pullback {pullback:.2f}% below min {pullback_min:.2f}%"
        return info
    last_tp = state.get("last_tp_favorable")
    if last_tp is not None:
        if side > 0 and favorable < float(last_tp) * (1 + progress / 100):
            info["reason"] = "no new favorable high since last partial take"
            return info
        if side < 0 and favorable > float(last_tp) * (1 - progress / 100):
            info["reason"] = "no new favorable low since last partial take"
            return info
    step = symbol_step
    raw = qty * fraction
    target = math.floor(raw / step) * step
    target = round(target, 8)
    if target < step:
        if qty - step >= step:
            target = step
        else:
            info["action"] = "skip"
            info["reason"] = "position too small for a partial take"
            return info
    target = round(min(target, qty - step), 8)
    if target < step:
        info["action"] = "skip"
        info["reason"] = "remaining position would be below lot step"
        return info
    info.update({"action": "trigger", "reason": "pullback with unrealized profit",
                 "reduce_qty": target, "fraction": round(target / qty, 4),
                 "profit_pct": round(pnl, 3), "pullback_pct": round(pullback, 3)})
    return info


def run_profit_take(
    *, root: Path = ROOT, config_path: Path | None = None, dry_run: bool = False,
    notify: bool = True, now: datetime | None = None,
) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    base = root / "data" / "ai-monitor"
    config_path = config_path or root / "data" / "user-notes" / "profit-take-config.json"
    config = {**DEFAULT_CONFIG, **(_load(config_path, {}) or {})}
    summary: dict[str, Any] = {"at": now.isoformat(), "enabled": bool(config.get("enabled")),
                               "execute": not dry_run, "symbols": {}}
    if not config.get("enabled"):
        summary["reason"] = "disabled"
        _save(base / "latest" / "profit-take-action.json", summary)
        return summary
    monitor = _load(base / "latest" / "ai-monitor-report.json", {}) or {}
    positions = monitor.get("positions") or {}
    state_path = base / "latest" / "profit-take-state.json"
    state = _load(state_path, {}) or {}
    audit_path = base / "latest" / f"profit-take-audit-{now.strftime('%Y-%m')}.jsonl"
    adapter = None
    if not dry_run:
        from .binance_algo_orders import BinanceAlgoClient
        adapter = BinanceAlgoClient()
    notes: list[str] = []
    for symbol, position in positions.items():
        if symbol not in (config.get("symbols") or []):
            continue
        side = -1 if str(position.get("side")) == "short" else 1
        entry = float(position.get("entry") or 0)
        mark = float(position.get("mark") or 0)
        qty = abs(float(position.get("qty") or 0))
        step = QTY_STEP.get(symbol, 0.001)
        if adapter is not None:
            code, body = adapter.mark_price(symbol)
            if code == 200 and isinstance(body, dict):
                mark = float(body.get("price") or mark)
            code, pos_body = adapter.position(symbol)
            if code == 200:
                amt = _find_amt(pos_body, symbol)
                if amt == 0 or (amt > 0) != (side > 0):
                    state.pop(symbol, None)
                    continue
                qty = abs(amt)
        sym_state = state.setdefault(symbol, {})
        plan = evaluate_position(
            side=side, entry=entry, mark=mark, qty=qty, state=sym_state, now=now,
            config={**config, "_step": step},
        )
        record = {"plan": plan, "executed": False}
        if plan.get("action") == "trigger" and adapter is not None:
            target = float(plan["reduce_qty"])
            order_side = "SELL" if side > 0 else "BUY"
            code, body = adapter.place_market_order(
                symbol=symbol, side=order_side, quantity=_fmt_qty(symbol, target),
                reduce_only=True,
            )
            time.sleep(1.2)
            code2, pos_after = adapter.position(symbol)
            amt_after = _find_amt(pos_after, symbol) if code2 == 200 else None
            expected = qty - target
            ok = (code == 200 and amt_after is not None
                  and abs(abs(amt_after) - expected) < max(step / 2, 1e-9))
            record.update({"executed": bool(ok), "order_code": code, "response": body,
                           "amt_after": amt_after, "result": "executed" if ok else "reconcile_failed"})
            _audit(audit_path, {"at": now.isoformat(), "symbol": symbol, "side": side,
                                "entry": entry, "mark": mark, "favorable": plan["favorable"],
                                "profit_pct": plan["profit_pct"], "pullback_pct": plan["pullback_pct"],
                                "reduce_qty": target, "order_side": order_side,
                                "order_code": code, "amt_after": amt_after,
                                "result": record["result"]})
            if ok:
                sym_state["last_tp_favorable"] = plan["favorable"]
                sym_state["last_tp_at"] = now.isoformat()
                side_text = "多单" if side > 0 else "空单"
                notes.append(
                    f"{symbol} {side_text} 部分止盈 {_fmt_qty(symbol, target)}"
                    f"（{plan['fraction'] * 100:.0f}%）@ {mark:.1f}，浮盈 {plan['profit_pct']:.2f}%，"
                    f"回调 {plan['pullback_pct']:.2f}%，剩余 {_fmt_qty(symbol, max(qty - target, 0))}"
                )
        summary["symbols"][symbol] = record
    _save(state_path, state)
    _save(base / "latest" / "profit-take-action.json", summary)
    if notify and notes and not dry_run:
        send_text("💰 <b>部分止盈（趋势回调）</b>\n" + "\n".join(f"• {line}" for line in notes),
                  root=root)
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
    summary = run_profit_take(root=args.root, config_path=args.config,
                              dry_run=args.dry_run, notify=not args.no_notify, now=now)
    print(json.dumps(summary, indent=1, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
