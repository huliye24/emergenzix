"""Deterministic partial take-profit: pullback rule + "whales are closing" rule.

Owner rules (2026-12-16):
1. "如果出现趋势回调，而我们账面有盈余，那么可以适度平仓一部分，积累小胜"
   -> pullback rule: profit >= min_profit_pct (1.0%) and price retraced
      >= pullback_pct (0.4%) from the best favorable level; repeat only after a
      new favorable extreme >= progress_step_pct (0.5%).
2. "如果庄家开始平仓，那么我们也要开始平仓，当然我们会比他们慢一点"
   -> whale-exit rule: from the latest 15m trace, at least `whale_min_evidences`
      (default 2) of: top-trader position ratio moving against our side
      (long: down, short: up), top-trader account ratio moving against our side,
      OI falling; with unrealized profit >= whale_min_profit_pct (0.3%).
      When detected it takes a slice (default 25%) at most once per new closed
      15m trace bar, so we follow the big players slowly instead of dumping at once.

Only market reduceOnly orders on existing positions; never opens risk and never
modifies protective stops (reduceOnly stops larger than the remaining position
are safe; the rule executor resizes them on the next cycle).

Config: data/user-notes/profit-take-config.json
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
    "whale_lookback_bars": 8,
    "whale_top_position_change_pct": 0.5,
    "whale_top_account_change_pct": 2.0,
    "whale_oi_change_pct": 0.3,
    "whale_min_profit_pct": 0.3,
    "whale_reduce_fraction": 0.25,
    "whale_min_evidences": 2,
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


def _target_qty(qty: float, fraction: float, step: float) -> float | None:
    fraction = min(1.0, max(0.05, fraction))
    raw = qty * fraction
    target = round(math.floor(raw / step) * step, 8)
    if target < step:
        if qty - step >= step:
            target = step
        else:
            return None
    target = round(min(target, qty - step), 8)
    return target if target >= step else None


def load_recent_trace(root: Path, symbol: str, lookback: int) -> list[dict[str, Any]]:
    directory = root / "data" / "trace-15m" / symbol
    files = sorted(directory.glob("bars-*.jsonl"))[-2:]
    rows: list[dict[str, Any]] = []
    for path in files:
        try:
            for line in path.read_text(encoding="utf-8").splitlines():
                if line.strip():
                    rows.append(json.loads(line))
        except OSError:
            continue
    rows.sort(key=lambda r: int(r["open_ms"]))
    rows = [r for r in rows
            if r.get("open_interest") is not None
            and r.get("top_position_long_short_ratio") is not None]
    return rows[-(lookback + 1):]


def detect_whale_exit(*, side: int, rows: Sequence[Mapping[str, Any]],
                      config: Mapping[str, Any]) -> dict[str, Any]:
    lookback = int(config.get("whale_lookback_bars", 8))
    window = list(rows)[-(lookback + 1):]
    if len(window) < 2:
        return {"detected": False, "evidences": [], "bar_ms": None,
                "reason": "not enough trace bars"}
    first, last = window[0], window[-1]
    try:
        oi_chg = (float(last["open_interest"]) / float(first["open_interest"]) - 1) * 100
        top_pos_chg = ((float(last["top_position_long_short_ratio"])
                        / float(first["top_position_long_short_ratio"]) - 1) * 100)
    except (TypeError, ValueError, ZeroDivisionError):
        return {"detected": False, "evidences": [], "bar_ms": None,
                "reason": "invalid trace values"}
    top_acct_chg = None
    if first.get("top_account_long_short_ratio") and last.get("top_account_long_short_ratio"):
        try:
            top_acct_chg = ((float(last["top_account_long_short_ratio"])
                             / float(first["top_account_long_short_ratio"]) - 1) * 100)
        except (TypeError, ValueError, ZeroDivisionError):
            top_acct_chg = None
    evidences: list[str] = []
    if side * top_pos_chg <= -float(config.get("whale_top_position_change_pct", 0.5)):
        evidences.append("top positions reducing our side")
    if top_acct_chg is not None and side * top_acct_chg <= -float(
        config.get("whale_top_account_change_pct", 2.0)
    ):
        evidences.append("top accounts reducing our side")
    if oi_chg <= -float(config.get("whale_oi_change_pct", 0.3)):
        evidences.append("open interest falling (positions closing)")
    detected = len(evidences) >= int(config.get("whale_min_evidences", 2))
    return {"detected": detected, "evidences": evidences, "bar_ms": int(last["open_ms"]),
            "lookback": len(window) - 1, "oi_change_pct": round(oi_chg, 3),
            "top_position_change_pct": round(top_pos_chg, 3),
            "top_account_change_pct": round(top_acct_chg, 3) if top_acct_chg is not None else None,
            "reason": "whale exit confirmed" if detected else "insufficient evidence"}


def evaluate_position(
    *, side: int, entry: float, mark: float, qty: float, state: dict[str, Any],
    now: datetime, config: Mapping[str, Any], whale: Mapping[str, Any] | None = None,
) -> dict[str, Any]:
    """Return action hold/trigger/skip with reason; updates `state` in place (caller persists)."""
    step = float(config.get("_step", 0.001))
    if entry <= 0 or mark <= 0:
        return {"action": "skip", "reason": "no price"}
    saved_entry = state.get("entry")
    saved_side = state.get("side")
    if saved_entry != entry or saved_side != side:
        keep_whale = state.get("last_whale_tp_bar_ms")
        state.clear()
        state.update({"entry": entry, "side": side})
        if keep_whale is not None:
            state["last_whale_tp_bar_ms"] = keep_whale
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
    fraction_cfg = float(config.get("reduce_fraction", 0.25))
    info = {"action": "hold", "side": side, "entry": entry, "mark": mark,
            "favorable": favorable, "profit_pct": round(pnl, 3),
            "pullback_pct": round(pullback, 3), "whale": dict(whale) if whale else None}
    # pullback eligibility
    pullback_ok = pnl >= min_profit and pullback >= pullback_min
    progress_ok = True
    last_tp = state.get("last_tp_favorable")
    if pullback_ok and last_tp is not None:
        if side > 0 and favorable < float(last_tp) * (1 + progress / 100):
            progress_ok = False
        elif side < 0 and favorable > float(last_tp) * (1 - progress / 100):
            progress_ok = False
    # whale-exit eligibility
    whale = whale or {}
    whale_min_profit = float(config.get("whale_min_profit_pct", 0.3))
    whale_ok = (bool(whale.get("detected")) and pnl >= whale_min_profit
                and whale.get("bar_ms") is not None
                and whale.get("bar_ms") != state.get("last_whale_tp_bar_ms"))
    if not (pullback_ok and progress_ok) and not whale_ok:
        reasons = []
        if pnl < min_profit:
            reasons.append(f"profit {pnl:.2f}% below min {min_profit:.2f}%")
        if pullback < pullback_min:
            reasons.append(f"pullback {pullback:.2f}% below min {pullback_min:.2f}%")
        if pullback_ok and not progress_ok:
            reasons.append("no new favorable extreme since last partial take")
        if not whale_ok:
            reasons.append("whale exit not confirmed")
        info["reason"] = "; ".join(reasons) or "no trigger"
        return info
    if whale_ok and not (pullback_ok and progress_ok):
        fraction = float(config.get("whale_reduce_fraction", fraction_cfg))
        trigger_kind = "whale_exit"
    else:
        fraction = fraction_cfg
        trigger_kind = "pullback"
    target = _target_qty(qty, fraction, step)
    if target is None:
        info["action"] = "skip"
        info["reason"] = "position too small for a partial take"
        return info
    info.update({"action": "trigger", "trigger_kind": trigger_kind,
                 "reason": ("whale exit detected, following slowly" if trigger_kind == "whale_exit"
                            else "pullback with unrealized profit"),
                 "reduce_qty": target, "fraction": round(target / qty, 4)})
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
        trace_rows = load_recent_trace(root, symbol, int(config.get("whale_lookback_bars", 8)))
        whale = detect_whale_exit(side=side, rows=trace_rows, config=config)
        sym_state = state.setdefault(symbol, {})
        plan = evaluate_position(
            side=side, entry=entry, mark=mark, qty=qty, state=sym_state, now=now,
            config={**config, "_step": step}, whale=whale,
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
                           "amt_after": amt_after,
                           "result": "executed" if ok else "reconcile_failed"})
            _audit(audit_path, {"at": now.isoformat(), "symbol": symbol, "side": side,
                                "entry": entry, "mark": mark, "favorable": plan["favorable"],
                                "profit_pct": plan["profit_pct"], "pullback_pct": plan["pullback_pct"],
                                "trigger_kind": plan.get("trigger_kind"),
                                "reduce_qty": target, "order_side": order_side,
                                "order_code": code, "amt_after": amt_after,
                                "whale": plan.get("whale"), "result": record["result"]})
            if ok:
                if plan.get("trigger_kind") == "whale_exit" and whale.get("bar_ms") is not None:
                    sym_state["last_whale_tp_bar_ms"] = whale["bar_ms"]
                sym_state["last_tp_favorable"] = plan["favorable"]
                sym_state["last_tp_at"] = now.isoformat()
                side_text = "多单" if side > 0 else "空单"
                extra = ""
                if plan.get("trigger_kind") == "whale_exit" and whale:
                    extra = " ｜ 庄家平仓信号: " + ", ".join(whale.get("evidences") or [])
                notes.append(
                    f"{symbol} {side_text} 部分止盈 {_fmt_qty(symbol, target)}"
                    f"（{plan['fraction'] * 100:.0f}%）@ {mark:.1f}，浮盈 {plan['profit_pct']:.2f}%，"
                    f"回调 {plan['pullback_pct']:.2f}%，剩余 {_fmt_qty(symbol, max(qty - target, 0))}"
                    f" [{plan.get('trigger_kind')}]{extra}"
                )
        summary["symbols"][symbol] = record
    _save(state_path, state)
    _save(base / "latest" / "profit-take-action.json", summary)
    if notify and notes and not dry_run:
        send_text("💰 <b>部分止盈（趋势回调 / 庄家平仓）</b>\n"
                  + "\n".join(f"• {line}" for line in notes), root=root)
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
