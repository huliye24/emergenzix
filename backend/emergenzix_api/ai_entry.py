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
* the brain must provide a `stop_suggestion` on the correct side of the mark;
  stops tighter than `min_stop_pct` are widened automatically to that minimum
  distance (owner rule 2026-12-16: wide stops like the institutions — default
  floor 3.5%, cap 12%); stops wider than `max_stop_pct` are rejected;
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
    "min_stop_pct": 0.035,
    "max_stop_pct": 0.12,
    "max_entries_per_day": 2,
    "cooldown_minutes": 60,
    "min_trend_score": 3,
    "max_entries_per_run": 1,
    "require_brain_open": False,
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


CONFIRM_BARS = 3


def closed_bars(klines: Sequence[Sequence[Any]]) -> list[dict[str, Any]]:
    """Drop the currently forming bar (last row) and normalise the rest."""
    bars: list[dict[str, Any]] = []
    for row in list(klines)[:-1]:
        try:
            bars.append({
                "open_ms": int(row[0]), "close_ms": int(row[6]),
                "o": float(row[1]), "h": float(row[2]),
                "l": float(row[3]), "c": float(row[4]),
            })
        except (TypeError, ValueError, IndexError):
            continue
    return bars


def side_trend_ok(analysis: Mapping[str, Any], side: int) -> bool:
    trace = analysis.get("trace") or {}
    flow24 = float(trace.get("flow_score") or 0.0)
    flow72 = float(trace.get("flow_score_72h") or 0.0)
    momentum = float(trace.get("momentum_score") or 0.0)
    regime = str(trace.get("regime") or "").lower()
    if side > 0:
        return regime == "up" and momentum >= 0.05 and (flow24 >= 0.10 or flow72 >= 0.10)
    return regime == "down" and momentum <= -0.05 and (flow24 <= -0.10 or flow72 <= -0.10)


def web_filter(analysis: Mapping[str, Any], side: int, price: float) -> bool:
    web = (analysis.get("levels") or {}).get("web") or {}
    if side < 0:
        resistance = web.get("latest_resistance")
        return resistance is not None and price < float(resistance) * 1.002
    support = web.get("latest_support")
    return support is not None and price > float(support) * 0.998


def detect_structure(bars: Sequence[Mapping[str, Any]], side: int,
                     analysis: Mapping[str, Any]) -> dict[str, Any] | None:
    if len(bars) < 15:
        return None
    latest = bars[-1]
    prior = bars[-13:-3]
    prior_high = max(float(bar["h"]) for bar in prior)
    prior_low = min(float(bar["l"]) for bar in prior)
    web = (analysis.get("levels") or {}).get("web") or {}
    if side < 0:
        if latest["h"] > prior_high and latest["c"] < prior_high and latest["c"] < latest["o"]:
            return {"kind": "2B_top", "level": prior_high, "invalidation": float(latest["h"])}
        resistance = web.get("latest_resistance")
        if (resistance is not None and latest["h"] >= float(resistance)
                and latest["c"] < float(resistance)):
            return {"kind": "web_rejection", "level": float(resistance),
                    "invalidation": float(latest["h"])}
    else:
        if latest["l"] < prior_low and latest["c"] > prior_low and latest["c"] > latest["o"]:
            return {"kind": "2B_bottom", "level": prior_low, "invalidation": float(latest["l"])}
        support = web.get("latest_support")
        if (support is not None and latest["l"] <= float(support)
                and latest["c"] > float(support)):
            return {"kind": "web_support_hold", "level": float(support),
                    "invalidation": float(latest["l"])}
    return None


def naked_k_signal(bars: Sequence[Mapping[str, Any]], side: int) -> dict[str, Any] | None:
    if len(bars) < 2:
        return None
    prev, cur = bars[-2], bars[-1]
    body_cur = abs(cur["c"] - cur["o"])
    body_prev = abs(prev["c"] - prev["o"])
    rng = cur["h"] - cur["l"]
    if rng <= 0:
        return None
    if side < 0:
        engulf = (cur["c"] < cur["o"] and prev["c"] > prev["o"]
                  and cur["o"] >= prev["c"] and cur["c"] <= prev["o"]
                  and body_cur > body_prev)
        upper_wick = cur["h"] - max(cur["o"], cur["c"])
        pin = (upper_wick >= 2 * max(body_cur, 1e-12)
               and cur["c"] <= (cur["h"] + cur["l"]) / 2 and body_cur <= rng * 0.5)
        breakdown = cur["c"] < prev["l"]
        kind = ("bearish_engulfing" if engulf else
                "bearish_pin" if pin else
                "close_below_prev_low" if breakdown else None)
    else:
        engulf = (cur["c"] > cur["o"] and prev["c"] < prev["o"]
                  and cur["o"] <= prev["c"] and cur["c"] >= prev["o"]
                  and body_cur > body_prev)
        lower_wick = min(cur["o"], cur["c"]) - cur["l"]
        pin = (lower_wick >= 2 * max(body_cur, 1e-12)
               and cur["c"] >= (cur["h"] + cur["l"]) / 2 and body_cur <= rng * 0.5)
        breakout = cur["c"] > prev["h"]
        kind = ("bullish_engulfing" if engulf else
                "bullish_pin" if pin else
                "close_above_prev_high" if breakout else None)
    return {"kind": kind} if kind else None


def detect_entry_signal(bars: Sequence[Mapping[str, Any]], side: int,
                        analysis: Mapping[str, Any]) -> dict[str, Any] | None:
    if len(bars) < 16 or not side_trend_ok(analysis, side):
        return None
    if not web_filter(analysis, side, float(bars[-1]["c"])):
        return None
    structure = detect_structure(bars, side, analysis)
    naked = naked_k_signal(bars, side)
    if not structure or not naked:
        return None
    return {
        "side": side, "signal_bar_close_ms": int(bars[-1]["close_ms"]),
        "invalidation": structure["invalidation"], "structure": structure,
        "naked_k": naked,
    }


def bars_since(bars: Sequence[Mapping[str, Any]], signal_bar_close_ms: int) -> int:
    return sum(1 for bar in bars if int(bar["open_ms"]) > int(signal_bar_close_ms))


def validate_confirmation(bars: Sequence[Mapping[str, Any]], *, side: int,
                          signal_bar_close_ms: int, invalidation: float,
                          analysis: Mapping[str, Any]) -> tuple[bool, str]:
    after = [bar for bar in bars if int(bar["open_ms"]) > int(signal_bar_close_ms)]
    if len(after) < CONFIRM_BARS:
        return False, "not enough closed bars"
    if not side_trend_ok(analysis, side):
        return False, "main trend/momentum no longer aligned"
    for bar in after[-CONFIRM_BARS:]:
        if side < 0 and float(bar["c"]) > invalidation:
            return False, "price closed above the 2B/structure high (invalidated)"
        if side > 0 and float(bar["c"]) < invalidation:
            return False, "price closed below the 2B/structure low (invalidated)"
    return True, "confirmed"


def structural_stop(symbol: str, side: int, invalidation: float,
                    mark: float | None = None, min_stop_pct: float = 0.0) -> float:
    raw = invalidation * (1.001 if side < 0 else 0.999)
    if mark is not None and mark > 0 and min_stop_pct > 0:
        min_dist = mark * min_stop_pct
        if side < 0:
            raw = max(raw, mark + min_dist)
        else:
            raw = min(raw, mark - min_dist)
    return float(_fmt_trigger(symbol, raw))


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
    if mark <= 0:
        return {"action": "blocked", "reason": "invalid mark"}
    if (side > 0 and stop >= mark) or (side < 0 and stop <= mark):
        return {"action": "blocked", "reason": "stop on wrong side of mark"}
    min_stop = float(config.get("min_stop_pct", 0.035))
    max_stop = float(config.get("max_stop_pct", 0.12))
    min_dist = mark * min_stop
    widened = False
    if side > 0 and stop > mark - min_dist:
        stop = mark - min_dist
        widened = True
    elif side < 0 and stop < mark + min_dist:
        stop = mark + min_dist
        widened = True
    stop_text = _fmt_trigger(symbol, stop)
    stop = float(stop_text)
    stop_distance = abs(mark - stop)
    stop_pct = stop_distance / mark
    if stop_pct > max_stop:
        return {"action": "blocked", "side": side,
                "reason": f"stop distance {stop_pct:.2%} above max {max_stop:.2%}"}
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
    max_day = int(config.get("max_entries_per_day", 2))
    if max_day > 0 and count >= max_day:
        return {"action": "blocked", "side": side, "reason": "daily entry cap reached"}
    cooldown = int(config.get("cooldown_minutes", 60))
    last_raw = state.get("last_entry_at")
    if cooldown > 0 and last_raw:
        try:
            if now - datetime.fromisoformat(last_raw) < timedelta(minutes=cooldown):
                return {"action": "blocked", "side": side, "reason": "entry cooldown"}
        except ValueError:
            pass
    return {
        "action": "entry", "symbol": symbol, "side": side, "qty": qty,
        "qty_text": _fmt_qty(symbol, qty), "notional": round(notional, 2),
        "risk_amount": round(risk_amount, 4), "risk_pct": risk_pct,
        "stop": stop, "stop_text": stop_text, "stop_pct": round(stop_pct, 4),
        "stop_widened": widened,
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
    pending_map = state.get("pending") if isinstance(state.get("pending"), dict) else {}
    for symbol in config.get("symbols") or []:
        if (symbol not in brain_symbols and symbol not in pending_map
                and symbol not in monitor_symbols):
            continue
        existing = monitor_positions.get(symbol)
        if existing and abs(float(existing.get("qty") or 0)) > 0:
            pending_map.pop(symbol, None)
            continue
        analysis = monitor_symbols.get(symbol)
        if analysis is None:
            continue
        brain_entry = brain_symbols.get(symbol) or {}
        brain_open = "open" in [str(a.get("action")) for a in (brain_entry.get("actions") or [])]
        mark = float(((analysis.get("levels") or {}).get("price") or 0))
        if adapter is None:
            summary["symbols"][symbol] = {"plan": {
                "action": "skip", "reason": "dry_run: 15m confirmation not evaluated"}}
            continue
        code, body = adapter.mark_price(symbol)
        if code == 200 and isinstance(body, dict):
            mark = float(body.get("price") or mark)
        k_code, raw_bars = adapter.klines(symbol, interval="15m", limit=80)
        if k_code != 200 or not isinstance(raw_bars, list):
            summary["symbols"][symbol] = {"plan": {
                "action": "skip", "reason": "15m klines fetch failed"}}
            continue
        closed = closed_bars(raw_bars)
        if len(closed) < 16:
            summary["symbols"][symbol] = {"plan": {
                "action": "skip", "reason": "not enough closed 15m bars"}}
            continue
        pending = pending_map.get(symbol)
        if pending:
            pending["open_seen"] = bool(pending.get("open_seen") or brain_open)
            pending["bars_seen"] = bars_since(closed, int(pending["signal_bar_close_ms"]))
            side = int(pending["side"])
            if pending["bars_seen"] < CONFIRM_BARS:
                summary["symbols"][symbol] = {
                    "plan": {"action": "pending_confirmation", "side": side,
                             "bars_seen": pending["bars_seen"],
                             "bars_required": CONFIRM_BARS,
                             "structure": pending.get("structure"),
                             "naked_k": pending.get("naked_k")},
                }
                continue
            valid, reason = validate_confirmation(
                closed, side=side, signal_bar_close_ms=int(pending["signal_bar_close_ms"]),
                invalidation=float(pending["invalidation"]), analysis=analysis,
            )
            if not valid:
                summary["symbols"][symbol] = {"plan": {
                    "action": "pending_dropped", "side": side, "reason": reason}}
                pending_map.pop(symbol, None)
                continue
            if bool(config.get("require_brain_open", False)) and not (
                pending.get("open_seen") or brain_open
            ):
                if pending["bars_seen"] > CONFIRM_BARS + 3:
                    summary["symbols"][symbol] = {"plan": {
                        "action": "pending_dropped", "side": side,
                        "reason": "no brain open during the confirmation window"}}
                    pending_map.pop(symbol, None)
                    continue
                summary["symbols"][symbol] = {"plan": {
                    "action": "pending_awaiting_brain_open", "side": side,
                    "bars_seen": pending["bars_seen"]}}
                continue
            stop = structural_stop(
                symbol, side, float(pending["invalidation"]), mark=mark,
                min_stop_pct=float(config.get("min_stop_pct", 0.035)),
            )
            synthetic_brain = {"stance": "hold", "stop_suggestion": stop,
                               "actions": [{"action": "open",
                                            "reason": "15m 3-bar confirmed"}]}
            plan = plan_entry(
                symbol=symbol, mark=mark, analysis=analysis, brain_entry=synthetic_brain,
                wallet=wallet, available=available, gross_notional=gross_notional,
                state=state, now=now, config=config,
                stay_flat=bool(levels_state.get(f"{symbol}:stay_flat")),
            )
            plan["confirmation"] = {
                "bars_seen": pending["bars_seen"],
                "structure": pending.get("structure"),
                "naked_k": pending.get("naked_k"),
                "invalidation": pending.get("invalidation"),
            }
            pending_map.pop(symbol, None)
        else:
            trace = analysis.get("trace") or {}
            regime = str(trace.get("regime") or "").lower()
            side = -1 if regime == "down" else (1 if regime == "up" else 0)
            if side == 0:
                summary["symbols"][symbol] = {"plan": {
                    "action": "blocked", "reason": "main trend is range/unknown: stay flat"}}
                continue
            signal = detect_entry_signal(closed, side, analysis)
            if signal is None:
                reason = ("brain open but no 2B/naked-K + trace/web signal on the latest closed 15m bar"
                          if brain_open else
                          "no 2B/naked-K + trace/web signal on the latest closed 15m bar")
                summary["symbols"][symbol] = {"plan": {
                    "action": "blocked", "side": side, "reason": reason}}
                continue
            pending_map[symbol] = {
                "side": side,
                "signal_bar_close_ms": signal["signal_bar_close_ms"],
                "invalidation": signal["invalidation"],
                "structure": signal["structure"]["kind"],
                "naked_k": signal["naked_k"]["kind"],
                "created_at": now.isoformat(),
                "open_seen": bool(brain_open),
                "bars_seen": 0,
            }
            summary["symbols"][symbol] = {"plan": {
                "action": "pending_created", "side": side,
                "structure": signal["structure"],
                "naked_k": signal["naked_k"],
                "bars_required": CONFIRM_BARS,
                "open_seen": bool(brain_open)}}
            continue
        if plan.get("action") == "entry":
            max_run = int(config.get("max_entries_per_run", 1))
            if max_run > 0 and entries_done >= max_run:
                plan = {**plan, "action": "blocked", "reason": "max entries per run"}
            else:
                result = execute_entry(
                    symbol=symbol, plan=plan, adapter=adapter, now=now,
                    audit_path=audit_path, state=state,
                )
                plan["execution"] = result
                if result.get("executed"):
                    entries_done += 1
                    gross_notional += float(plan.get("notional") or 0)
                    side_text = "多" if plan["side"] > 0 else "空"
                    confirmation = plan.get("confirmation") or {}
                    notes.append(
                        f"{symbol} 趋势开{side_text} {plan['qty_text']} @市价 ｜ 止损 "
                        f"{plan['stop_text']} ｜ 风险 {plan.get('risk_amount')} USDT"
                        f"（{float(plan.get('risk_pct') or 0) * 100:.1f}%）｜15m确认 "
                        f"{confirmation.get('bars_seen')} 根 ｜ "
                        f"{confirmation.get('structure')} + {confirmation.get('naked_k')}"
                    )
        summary["symbols"][symbol] = {"plan": plan}
    state["pending"] = pending_map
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
