#!/usr/bin/env python3
"""PAPER ablation of the archived high-yield short engine and web overlays."""

from __future__ import annotations

import argparse
import json
import statistics
from pathlib import Path

import analyze_market_trace_cycles as trace
import run_market_trace_compound_web as compound
import run_market_trace_downward_web as web


COST = .0015


def completed_atr(rows):
    values = [None] * len(rows)
    previous = current = None
    history = []
    for start in range(0, len(rows) - 15, 16):
        block = rows[start:start + 16]
        high, low = max(row["high"] for row in block), min(row["low"] for row in block)
        tr = (max(high - low, abs(high - previous), abs(low - previous))
              if previous is not None else high - low)
        history.append(tr)
        if len(history) == 14:
            current = sum(history) / 14
        elif len(history) > 14:
            current = (13 * current + tr) / 14
        for index in range(start + 16, min(start + 32, len(rows))):
            values[index] = current
        previous = block[-1]["close"]
    return values


def detect_actions(rows, start_ms, end_ms):
    state, last_start, actions = "WAIT_FOR_RESET", -1000, []
    for index in range(100, len(rows) - 2):
        row = rows[index]
        if not start_ms <= row["open_ms"] < end_ms:
            continue
        if any(item.get("oi_fallback_previous_5m", False)
               for item in rows[index - 4:index + 1]):
            continue
        delta15s = [rows[j]["oi_eth"] - rows[j - 1]["oi_eth"]
                    for j in range(index - 96, index)]
        z15 = compound.robust_z(delta15s, row["oi_eth"] - rows[index - 1]["oi_eth"])
        sell_x = row["spot_sell_usdt"] / statistics.median(
            item["spot_sell_usdt"] for item in rows[index - 96:index])
        delta1hs = [rows[j]["oi_eth"] - rows[j - 4]["oi_eth"]
                    for j in range(index - 96, index)]
        z1h = compound.robust_z(delta1hs, row["oi_eth"] - rows[index - 4]["oi_eth"])
        recent = rows[index - 3:index + 1]
        perp_sell = sum(item["perp_sell_usdt"] for item in recent)
        perp_buy = sum(item["perp_buy_usdt"] for item in recent)
        sell_share = perp_sell / (perp_sell + perp_buy)
        reset = z15 <= -20 and sell_x >= 8
        start = (z1h >= 1.4 and sell_share >= .52
                 and row["close"] <= .997 * max(item["high"] for item in rows[index - 16:index]))
        if reset:
            if state == "SHORT":
                actions.append({"kind": "EXIT", "bar": index, "execution": index + 2})
            state = "WAITING"
        elif start and state in {"WAITING", "SHORT"} and index - last_start >= 8:
            actions.append({"kind": "ENTRY", "bar": index, "execution": index + 2,
                            "z": z1h})
            state, last_start = "SHORT", index
    return [action for action in actions
            if action["execution"] < len(rows)
            and rows[action["execution"]]["open_ms"] < end_ms]


def replay(rows, actions, *, start_ms, end_ms, risk_grade=False, web_exit=False):
    enriched = trace.enrich(rows)
    trace_events = {event["open_ms"]: event for event in trace.event_points(enriched)}
    accepts, sequences = web.downward_web(enriched, trace_events)
    accepted_times = sorted(accepts)
    false_exec = {sequence["end_ms"] + trace.STEP for sequence in sequences
                  if sequence.get("outcome") == "FALSE_BREAK"}
    atr = completed_atr(rows)
    scheduled = {}
    for action in actions:
        scheduled.setdefault(action["execution"], []).append(action)
    first = next(index for index, row in enumerate(rows) if row["open_ms"] >= start_ms)
    last = next(index for index, row in enumerate(rows) if row["open_ms"] >= end_ms)
    cash = peak = 1000.0
    positions, fills, closed, ledger = [], [], [], []
    maximum_dd = 0.0
    minimum_free = 1000.0
    maximum_notional = 0.0
    exposed = web_exits = rejected = 0

    def equity(price):
        return cash + sum(position["qty"] * (position["entry"] - price)
                          for position in positions)

    def close(position, price, at, reason):
        nonlocal cash
        gross = position["qty"] * (position["entry"] - price)
        fee = COST * position["qty"] * price
        cash += gross - fee
        closed.append({"entry_ms": position["entry_ms"], "exit_ms": at,
                       "entry": position["entry"], "exit": price,
                       "quantity": position["qty"], "leverage": position["leverage"],
                       "net_pnl": gross - position["entry_fee"] - fee, "reason": reason})
        fills.append({"at_ms": at, "action": "BUY_TO_CLOSE", "price": price,
                      "quantity": position["qty"], "fee": fee, "reason": reason})
        positions.remove(position)

    for index in range(first, last + 1):
        row, at, price = rows[index], rows[index]["open_ms"], rows[index]["open"]
        for position in positions.copy():
            if price >= position["stop"]:
                close(position, price, at, "STOP_GAP")
        for action in scheduled.get(index, []):
            if action["kind"] == "EXIT":
                for position in positions.copy():
                    close(position, price, at, "TRACE_EXIT")
            elif atr[index] is not None:
                current_equity = equity(price)
                stop = max(item["high"] for item in rows[index - 24:index]) + atr[index]
                distance = max(0.0, (stop - price) / price)
                leverage = next((level for level in (20, 10, 5)
                                 if 1 / level >= distance + .01), 5)
                confirmed = any(at - trace.FOUR_HOURS <= seen + trace.STEP <= at
                                for seen in accepted_times)
                risk_fraction = .10
                if risk_grade:
                    risk_fraction *= 1.25 if confirmed else 1.0
                used_margin = sum(position["notional"] / position["leverage"]
                                  for position in positions)
                notional = min(current_equity * risk_fraction / (distance + 2 * COST),
                               max(0.0, .75 * current_equity - used_margin) * leverage)
                if notional <= 1:
                    rejected += 1
                    continue
                quantity, fee = notional / price, COST * notional
                cash -= fee
                positions.append({"entry_ms": at, "entry": price, "stop": stop,
                                  "qty": quantity, "notional": notional,
                                  "leverage": leverage, "entry_fee": fee,
                                  "web_confirmed": confirmed})
                fills.append({"at_ms": at, "action": "SELL_SHORT", "price": price,
                              "notional": notional, "stop": stop, "fee": fee,
                              "leverage": leverage, "web_confirmed": confirmed})
        if web_exit and at in false_exec and positions:
            close(max(positions, key=lambda position: position["entry_ms"]),
                  price, at, "WEB_BREAK_HIGH_COST_EXIT")
            web_exits += 1
        for position in positions.copy():
            if row["high"] >= position["stop"]:
                close(position, position["stop"], at, "STOP")
        adverse = equity(row["high"])
        used_margin = sum(position["qty"] * row["high"] / position["leverage"]
                          for position in positions)
        minimum_free = min(minimum_free, adverse - used_margin)
        close_equity = equity(row["close"])
        peak = max(peak, close_equity)
        maximum_dd = max(maximum_dd, 1 - adverse / peak, 1 - close_equity / peak)
        maximum_notional = max(maximum_notional,
                               sum(position["qty"] * row["close"] for position in positions))
        exposed += bool(positions)
        ledger.append({"open_ms": at, "equity": close_equity,
                       "open_positions": len(positions)})
    if positions:
        at, price = rows[last]["open_ms"], rows[last]["open"]
        for position in positions.copy():
            close(position, price, at, "WINDOW_END")
    return {"risk_grade": risk_grade, "web_exit": web_exit,
            "initial_equity": 1000.0, "final_equity": cash,
            "net_return_percent": (cash / 1000 - 1) * 100,
            "maximum_intrabar_drawdown_percent": maximum_dd * 100,
            "peak_equity": peak, "final_profit_giveback_usdt": peak - cash,
            "minimum_free_margin": minimum_free,
            "maximum_open_notional": maximum_notional,
            "exposure_percent": exposed / (last - first + 1) * 100,
            "entries": sum(fill["action"] == "SELL_SHORT" for fill in fills),
            "web_confirmed_entries": sum(fill.get("web_confirmed", False) for fill in fills),
            "web_break_exits": web_exits, "rejected_entries": rejected,
            "cost": sum(fill["fee"] for fill in fills), "fills": fills,
            "closed_trades": closed, "ledger_15m": ledger}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--start", required=True)
    parser.add_argument("--end", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    rows, manifest = trace.load_verified(args.data)
    start, end = trace.parse_ms(args.start), trace.parse_ms(args.end)
    selected = [row for row in rows if start - 15 * 86_400_000 <= row["open_ms"] <= end]
    actions = detect_actions(selected, start, end)
    results = [replay(selected, actions, start_ms=start, end_ms=end,
                      risk_grade=risk_grade, web_exit=web_exit)
               for risk_grade, web_exit in ((False, False), (True, False),
                                             (False, True), (True, True))]
    report = {"protocol": "market-trace-high-yield-web-ablation-v1",
              "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"],
              "source_dataset_sha256": manifest["data_sha256"],
              "start": args.start, "end_exclusive": args.end,
              "detected_actions": len(actions), "results": results,
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n",
                           encoding="utf-8")
    hidden = {"fills", "closed_trades", "ledger_15m"}
    print(json.dumps([{key: value for key, value in result.items() if key not in hidden}
                      for result in results]))


if __name__ == "__main__":
    main()
