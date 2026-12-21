#!/usr/bin/env python3
"""Candidate v2: State64-confirmed Donchian breakout with trailing exit.

Research only. Causal features, next-bar/trading costs included. This is a
separate hypothesis from the old State64 ladder; it does not tune the old
strategy's parameters.
"""
from __future__ import annotations

import argparse
import json
import math
from datetime import UTC, datetime
from pathlib import Path

import state64_ladder_backtest as base

CAPITAL = 29.5
RISK_BUDGET = 7.45
TRANCHE_RISK = 5.0
MAX_TRANCHES = 1
GLOBAL_LOSS_CAP = 6.90
INITIAL_ATR = 2.5
TRAIL_ATR = 2.0


def breakout_features(h4: list[dict]) -> list[dict | None]:
    out: list[dict | None] = []
    for i in range(len(h4)):
        if i < 20:
            out.append(None)
            continue
        previous = h4[i - 20:i]
        out.append({
            "prior_high": max(row["high"] for row in previous),
            "prior_low": min(row["low"] for row in previous),
        })
    return out


def entry_qualified(state: dict, bar: dict, breakout: dict | None) -> bool:
    if breakout is None:
        return False
    bits = state["bits"]
    side = state["side"]
    if side > 0:
        return (bits[2] == 1 and bits[3] == 1 and bits[4] == 1
                and bits[5] == 0 and bar["close"] > breakout["prior_high"])
    if side < 0:
        return (bits[2] == 0 and bits[3] == 1 and bits[4] == 0
                and bits[5] == 0 and bar["close"] < breakout["prior_low"])
    return False


def state_stats(trades: list[dict]) -> dict:
    out: dict[str, dict] = {}
    for trade in trades:
        label = trade.get("entry_state", "?")
        row = out.setdefault(label, {"trades": 0, "wins": 0, "net_pnl": 0.0})
        row["trades"] += 1
        row["wins"] += 1 if trade["pnl"] > 0 else 0
        row["net_pnl"] = round(row["net_pnl"] + trade["pnl"], 8)
    for row in out.values():
        row["win_rate_pct"] = round(row["wins"] / row["trades"] * 100, 2) if row["trades"] else 0.0
    return out


def simulate(data: dict[str, tuple[list[dict], list[dict]]], start_ms: int, end_ms: int,
             allowed_states: set[str] | None = None) -> dict:
    prepared = {}
    for symbol, (h4, d1) in data.items():
        prepared[symbol] = (h4, d1, base.build_features(h4, d1), breakout_features(h4))
    timeline = sorted({row["close_ms"] for h4, _ in data.values() for row in h4
                       if start_ms <= row["close_ms"] <= end_ms})
    bars = {symbol: {row["close_ms"]: row for row in h4} for symbol, (h4, _) in data.items()}
    states = {symbol: {h4[i]["close_ms"]: features[i] for i in range(len(h4))}
              for symbol, (h4, _, features, _) in prepared.items()}
    breaks = {symbol: {h4[i]["close_ms"]: features[i] for i in range(len(h4))}
              for symbol, (h4, _, _, features) in prepared.items()}

    tranches: list[dict] = []
    trades: list[dict] = []
    realized = 0.0
    peak = CAPITAL
    max_dd = 0.0
    halted = False
    halted_at = None
    max_open_risk = 0.0

    def close(t: dict, bar: dict, fill: float, why: str) -> None:
        nonlocal realized
        qty = float(t["qty"])
        fee = abs(qty) * fill * base.FEE
        realized += qty * (fill - float(t["entry"])) - fee
        trades.append({
            **{key: t[key] for key in (
                "symbol", "side", "entry", "stop", "qty", "entry_ms", "entry_state"
            )},
            "exit": fill, "exit_ms": bar["close_ms"], "reason": why,
            "pnl": qty * (fill - t["entry"]) - fee - float(t.get("entry_fee", 0)),
        })

    for ts in timeline:
        # Independent stops and trailing stop management.
        for t in list(tranches):
            bar = bars[t["symbol"]].get(ts)
            if bar is None:
                continue
            side = 1 if t["qty"] > 0 else -1
            if side > 0 and bar["low"] <= t["stop"]:
                fill = min(bar["open"], t["stop"]) if bar["open"] <= t["stop"] else t["stop"]
                close(t, bar, fill * (1 - base.SLIP), "stop")
                tranches.remove(t)
            elif side < 0 and bar["high"] >= t["stop"]:
                fill = max(bar["open"], t["stop"]) if bar["open"] >= t["stop"] else t["stop"]
                close(t, bar, fill * (1 + base.SLIP), "stop")
                tranches.remove(t)
        max_open_risk = max(max_open_risk, sum(
            abs(t["qty"]) * abs(t["entry"] - t["stop"]) for t in tranches
        ))

        # State invalidation and trailing update.
        for t in list(tranches):
            bar = bars[t["symbol"]].get(ts)
            state = states[t["symbol"]].get(ts)
            if bar is None:
                continue
            side = 1 if t["qty"] > 0 else -1
            if not state or state["side"] == 0 or state["side"] != side:
                close(t, bar, bar["close"], "state_exit")
                tranches.remove(t)
                continue
            atr = state["atr"]
            if side > 0:
                t["stop"] = max(t["stop"], bar["close"] - TRAIL_ATR * atr)
            else:
                t["stop"] = min(t["stop"], bar["close"] + TRAIL_ATR * atr)

        # Mark and enforce the cumulative loss governor.
        unrealized = 0.0
        for t in tranches:
            bar = bars[t["symbol"]].get(ts)
            if bar:
                unrealized += t["qty"] * (bar["close"] - t["entry"])
        equity = CAPITAL + realized + unrealized
        peak = max(peak, equity)
        max_dd = max(max_dd, (peak - equity) / peak if peak else 0)
        if equity <= CAPITAL - GLOBAL_LOSS_CAP:
            for t in list(tranches):
                bar = bars[t["symbol"]].get(ts)
                if bar:
                    close(t, bar, bar["close"], "loss_cap")
                tranches.remove(t)
            halted = True
            halted_at = ts
            break

        # New probe: one tranche per symbol, no averaging.
        for symbol in base.SYMBOLS:
            if ts not in bars[symbol] or any(t["symbol"] == symbol for t in tranches):
                continue
            state = states[symbol].get(ts)
            bar = bars[symbol][ts]
            if not state or state["side"] == 0:
                continue
            if allowed_states is not None and state["label"] not in allowed_states:
                continue
            if not entry_qualified(state, bar, breaks[symbol].get(ts)):
                continue
            side = state["side"]
            entry = bar["close"] * (1 + base.SLIP if side > 0 else 1 - base.SLIP)
            stop = entry - side * INITIAL_ATR * state["atr"]
            dist = abs(entry - stop)
            if dist <= 0:
                continue
            qty = math.floor((TRANCHE_RISK / dist) / base.STEP[symbol] + 1e-9) * base.STEP[symbol]
            if qty <= 0:
                continue
            notional = qty * entry
            used_margin = sum(abs(t["qty"]) * t["entry"] / base.LEVERAGE[t["symbol"]]
                              for t in tranches)
            if used_margin + notional / base.LEVERAGE[symbol] > CAPITAL + 1e-9:
                continue
            open_risk = sum(abs(t["qty"]) * abs(t["entry"] - t["stop"]) for t in tranches)
            if open_risk + TRANCHE_RISK > RISK_BUDGET + 1e-9:
                continue
            entry_fee = qty * entry * base.FEE
            realized -= entry_fee
            tranches.append({
                "symbol": symbol, "side": side, "entry": entry, "stop": stop,
                "qty": side * qty, "entry_ms": ts, "entry_fee": entry_fee,
                "entry_state": state["label"], "risk": TRANCHE_RISK,
            })

    for t in list(tranches):
        bar = bars[t["symbol"]].get(timeline[-1]) if timeline else None
        if bar:
            close(t, bar, bar["close"], "end")
        tranches.remove(t)
    final_equity = CAPITAL + realized
    wins = [t for t in trades if t["pnl"] > 0]
    losses = [t for t in trades if t["pnl"] < 0]
    gross_win = sum(t["pnl"] for t in wins)
    gross_loss = -sum(t["pnl"] for t in losses)
    return {
        "capital": CAPITAL, "final_equity": round(final_equity, 4),
        "net_pnl": round(final_equity - CAPITAL, 4),
        "max_drawdown_pct": round(max_dd * 100, 4),
        "trades": len(trades), "wins": len(wins), "losses": len(losses),
        "win_rate_pct": round(len(wins) / len(trades) * 100, 2) if trades else 0.0,
        "profit_factor": round(gross_win / gross_loss, 3) if gross_loss else None,
        "max_open_risk_usdt": round(max_open_risk, 4),
        "halted": halted, "halted_at": halted_at,
        "states": state_stats(trades),
        "trades_detail": trades,
    }


def run(start: str, end: str, out: Path, allowed_states: set[str] | None) -> dict:
    start_ms = int(datetime.fromisoformat(start).replace(tzinfo=UTC).timestamp() * 1000)
    end_ms = int(datetime.fromisoformat(end).replace(tzinfo=UTC).timestamp() * 1000)
    data = {}
    for symbol in base.SYMBOLS:
        data[symbol] = (
            base.fetch_klines(symbol, "4h", start_ms, end_ms),
            base.fetch_klines(symbol, "1d", start_ms, end_ms),
        )
    result = simulate(data, start_ms, end_ms, allowed_states)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(result, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    return result


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--start", default="2022-01-01")
    parser.add_argument("--end", default="2026-12-20")
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    result = run(args.start, args.end, args.out, None)
    print(json.dumps({k: v for k, v in result.items()
                      if k not in ("trades_detail", "states")}, ensure_ascii=False, indent=1))
    print("STATES", json.dumps(result["states"], ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
