#!/usr/bin/env python3
"""Run the archived high-yield engine as a causal long-only PAPER mirror."""

from __future__ import annotations

import argparse
import json
import statistics
from pathlib import Path

import analyze_market_trace_cycles as trace
import backtest_market_trace_profit_roll as roll
from run_market_trace_high_yield_web_ablation import COST, completed_atr


RESEARCH_MAINTENANCE_MARGIN_RATE = .005


def blended_entry(quantity, entry, add_quantity, add_price):
    """Return Binance-style net-position average entry after a same-side fill."""
    total = quantity + add_quantity
    return 0.0 if total == 0 else (
        quantity * entry + add_quantity * add_price) / total


def binance_cross_snapshot(wallet_balance, quantity, entry_price, mark_price,
                           leverage, maintenance_margin_rate):
    """Build a research USD-M cross-account snapshot for one long symbol."""
    unrealized = quantity * (mark_price - entry_price)
    margin_balance = wallet_balance + unrealized
    notional = quantity * mark_price
    initial_margin = notional / leverage if quantity else 0.0
    maintenance_margin = notional * maintenance_margin_rate
    available_raw = margin_balance - initial_margin
    liquidation_price = (max(0.0, (quantity * entry_price - wallet_balance)
                             / (quantity * (1 - maintenance_margin_rate)))
                         if quantity else 0.0)
    return {
        "net_quantity": quantity,
        "blended_entry_price": entry_price if quantity else 0.0,
        "wallet_balance": wallet_balance,
        "unrealized_pnl": unrealized,
        "margin_balance": margin_balance,
        "initial_margin": initial_margin,
        "available_balance_raw": available_raw,
        "available_balance": max(0.0, available_raw),
        "maintenance_margin": maintenance_margin,
        "liquidation_price_estimate": liquidation_price,
        "liquidation_buffer": margin_balance - maintenance_margin,
        "configured_leverage": leverage,
    }


def detect_actions(rows, start_ms, end_ms):
    """Mirror the frozen short scanner without tuning its thresholds."""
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
        z15 = robust_z(delta15s, row["oi_eth"] - rows[index - 1]["oi_eth"])
        buy_x = row["spot_buy_usdt"] / statistics.median(
            item["spot_buy_usdt"] for item in rows[index - 96:index])
        delta1hs = [rows[j]["oi_eth"] - rows[j - 4]["oi_eth"]
                    for j in range(index - 96, index)]
        z1h = robust_z(delta1hs, row["oi_eth"] - rows[index - 4]["oi_eth"])
        recent = rows[index - 3:index + 1]
        perp_buy = sum(item["perp_buy_usdt"] for item in recent)
        perp_sell = sum(item["perp_sell_usdt"] for item in recent)
        buy_share = perp_buy / (perp_buy + perp_sell)
        reset = z15 <= -20 and buy_x >= 8
        start = (z1h >= 1.4 and buy_share >= .52
                 and row["close"] >= 1.003 * min(
                     item["low"] for item in rows[index - 16:index]))
        if reset:
            if state == "LONG":
                actions.append({"kind": "EXIT", "bar": index,
                                "execution": index + 2})
            state = "WAITING"
        elif start and state in {"WAITING", "LONG"} and index - last_start >= 8:
            actions.append({"kind": "ENTRY", "bar": index,
                            "execution": index + 2, "z": z1h})
            state, last_start = "LONG", index
    return [action for action in actions
            if action["execution"] < len(rows)
            and rows[action["execution"]]["open_ms"] < end_ms]


def detect_bullish_trace_actions(rows, start_ms, end_ms):
    """Turn each independently observed strong bullish trace into one later entry."""
    bullish = {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE",
               "DELEVERAGING_RISE_CANDIDATE"}
    enriched = trace.enrich(rows)
    index_by_time = {row["open_ms"]: index for index, row in enumerate(rows)}
    actions = []
    for event in trace.event_points(enriched):
        if not start_ms <= event["open_ms"] < end_ms:
            continue
        if (event["trace_regime"] not in bullish
                or event["return_percent"] <= 0
                or event["strength_score"] < 3):
            continue
        index = index_by_time[event["open_ms"]]
        execution = index + 2
        if execution >= len(rows) or rows[execution]["open_ms"] >= end_ms:
            continue
        actions.append({"kind": "ENTRY", "bar": index, "execution": execution,
                        "signal_ms": event["open_ms"],
                        "trace_regime": event["trace_regime"],
                        "strength_score": event["strength_score"],
                        "spot_buy_share": event["spot_taker_buy_share"],
                        "oi_change_percent": event["oi_change_percent"],
                        "signal_price": event["price"]})
    return actions


def detect_web_confirmed_bullish_actions(rows, start_ms, end_ms):
    """Second-pass bullish nodes through breakout and accepted-support web states."""
    enriched = trace.enrich(rows)
    events = {event["open_ms"]: event for event in trace.event_points(enriched)}
    acceptances, _ = roll.upward_web_sequences(enriched, events)
    index_by_time = {row["open_ms"]: index for index, row in enumerate(rows)}
    actions = []
    for at, accepted in sorted(acceptances.items()):
        if not start_ms <= at < end_ms or accepted["strength_score"] < 3:
            continue
        index = index_by_time[at]
        execution = index + 2
        if execution >= len(rows) or rows[execution]["open_ms"] >= end_ms:
            continue
        actions.append({"kind": "ENTRY", "bar": index, "execution": execution,
                        "signal_ms": at, "trace_regime": accepted["trace_regime"],
                        "strength_score": accepted["strength_score"],
                        "spot_buy_share": accepted["spot_buy_share"],
                        "signal_price": accepted["acceptance_price"],
                        "web_support": accepted["support"],
                        "resistance": accepted["resistance"]})
    return actions


def detect_web_distribution_gated_actions(rows, start_ms, end_ms, *, emit_exits=False,
                                          macro_cycle=False):
    """Allow accepted supports only while causal long distribution is inactive."""
    enriched = trace.enrich(rows)
    events = {event["open_ms"]: event for event in trace.event_points(enriched)}
    acceptances, _ = roll.upward_web_sequences(enriched, events)
    index_by_time = {row["open_ms"]: index for index, row in enumerate(rows)}
    warning = None
    terminal_absorption_at = None
    macro_exit_emitted = False
    distribution = False
    actions = []
    for index, row in enumerate(enriched):
        at = row["open_ms"]
        if not start_ms <= at < end_ms:
            continue
        event = events.get(at)
        if macro_cycle and index >= 96:
            spot_share_now = row["spot_buy_usdt"] / row["spot_quote"]
            efficiency = row["return_pct"] / max(1e-12, row["spot_ratio"])
            recent_high = max(item["high"] for item in enriched[index - 96:index])
            if (row["close"] >= .98 * recent_high and row["spot_ratio"] >= 5
                    and spot_share_now >= .55 and 0 < efficiency <= .10):
                terminal_absorption_at = at
        if event:
            direct_distribution = (event["return_percent"] <= -1
                                   and event["oi_change_percent"] <= -1
                                   and event["spot_taker_buy_share"] <= .45)
            unwind_warning = (0 <= event["return_percent"] <= 1
                              and event["oi_change_percent"] <= -.5)
            if direct_distribution:
                newly_confirmed = not distribution
                distribution = True
                warning = None
                is_macro = (macro_cycle and terminal_absorption_at is not None
                            and at - terminal_absorption_at <= 8 * 3_600_000)
                if (emit_exits and (newly_confirmed or (is_macro and not macro_exit_emitted))
                        and index + 2 < len(rows)):
                    actions.append({"kind": "EXIT" if is_macro else "REDUCE_LOCAL",
                                    "bar": index,
                                    "execution": index + 2, "signal_ms": at,
                                    "exit_reason": ("MACRO_TOP_DISTRIBUTION" if is_macro
                                                    else "LOCAL_WAVE_DISTRIBUTION")})
                    macro_exit_emitted = macro_exit_emitted or is_macro
            elif unwind_warning:
                warning = {"at": at, "price": row["close"]}
        if warning is not None:
            spot_share = row["spot_buy_usdt"] / row["spot_quote"]
            if (at - warning["at"] <= trace.FOUR_HOURS
                    and row["close"] < warning["price"] * .995
                    and row["close"] < row["open"] and spot_share <= .45):
                newly_confirmed = not distribution
                distribution = True
                warning = None
                is_macro = (macro_cycle and terminal_absorption_at is not None
                            and at - terminal_absorption_at <= 8 * 3_600_000)
                if (emit_exits and (newly_confirmed or (is_macro and not macro_exit_emitted))
                        and index + 2 < len(rows)):
                    actions.append({"kind": "EXIT" if is_macro else "REDUCE_LOCAL",
                                    "bar": index,
                                    "execution": index + 2, "signal_ms": at,
                                    "exit_reason": ("MACRO_TOP_DISTRIBUTION" if is_macro
                                                    else "LOCAL_WAVE_DISTRIBUTION")})
                    macro_exit_emitted = macro_exit_emitted or is_macro
            elif at - warning["at"] > trace.FOUR_HOURS:
                warning = None
        accepted = acceptances.get(at)
        if not accepted or accepted["strength_score"] < 3:
            continue
        restart = (accepted["strength_score"] >= 4
                   and accepted["trace_regime"] in {
                       "LEVERAGED_RISE", "DELEVERAGING_RISE_CANDIDATE"})
        if distribution and not restart:
            continue
        if restart:
            distribution = False
            terminal_absorption_at = None
            macro_exit_emitted = False
        execution = index + 2
        if execution >= len(rows) or rows[execution]["open_ms"] >= end_ms:
            continue
        actions.append({"kind": "ENTRY", "bar": index, "execution": execution,
                        "signal_ms": at, "trace_regime": accepted["trace_regime"],
                        "strength_score": accepted["strength_score"],
                        "spot_buy_share": accepted["spot_buy_share"],
                        "signal_price": accepted["acceptance_price"],
                        "web_support": accepted["support"],
                        "resistance": accepted["resistance"],
                        "distribution_gate": "PASS_RESTART" if restart else "PASS"})
    return actions


def detect_convex_stage_actions(rows, start_ms, end_ms):
    """Add causal stage sizing and a deleveraging-top override to web entries."""
    actions = detect_web_distribution_gated_actions(
        rows, start_ms, end_ms, emit_exits=False, macro_cycle=True)
    enriched = trace.enrich(rows)
    events = {event["open_ms"]: event for event in trace.event_points(enriched)}
    index_by_time = {row["open_ms"]: index for index, row in enumerate(rows)}
    entries = sorted((action for action in actions if action["kind"] == "ENTRY"),
                     key=lambda action: action["signal_ms"])
    campaign_start = entries[0]["signal_price"] if entries else None
    expansion_seen = False
    warning = None
    staged = []
    accepted_count = 0
    for action in entries:
        event = events.get(action["signal_ms"])
        # The accepted-support timestamp can trail the originating attack event.
        attack_events = [candidate for at, candidate in events.items()
                         if action["signal_ms"] - 2 * trace.STEP <= at <= action["signal_ms"]]
        origin = next((candidate for candidate in reversed(attack_events)
                       if candidate["trace_regime"] == action["trace_regime"]), event)
        top_deleveraging = (action["trace_regime"] == "DELEVERAGING_RISE_CANDIDATE"
                            and action["strength_score"] >= 5
                            and origin is not None
                            and origin["oi_change_percent"] <= -1)
        if top_deleveraging:
            warning = {"at": origin["open_ms"],
                       "support": rows[index_by_time[origin["open_ms"]]]["low"]}
            continue
        advance = (action["signal_price"] / campaign_start - 1
                   if campaign_start else 0.0)
        if expansion_seen or advance >= .10:
            stage, multiplier = "LATE_PROFIT_ONLY", .375
        elif (action["strength_score"] >= 5
              and action["trace_regime"] == "LEVERAGED_RISE"):
            stage, multiplier, expansion_seen = "MAIN_EXPANSION", 1.75, True
        elif accepted_count == 0:
            stage, multiplier = "DISCOVERY", .50
        elif accepted_count == 1:
            stage, multiplier = "CONFIRMATION", .75
        else:
            stage, multiplier = "PRE_EXPANSION", 1.25
        staged.append({**action, "causal_stage": stage,
                       "stage_risk_multiplier": multiplier})
        accepted_count += 1
    if warning is None:
        return staged
    warning_index = index_by_time[warning["at"]]
    confirmation_index = None
    for index in range(warning_index + 1, min(len(rows), warning_index + 17)):
        row = rows[index]
        spot_share = row["spot_buy_usdt"] / (
            row["spot_buy_usdt"] + row["spot_sell_usdt"])
        if row["close"] / row["open"] - 1 <= -.005 and spot_share <= .45:
            confirmation_index = index
            execution = index + 2
            if execution < len(rows) and rows[execution]["open_ms"] < end_ms:
                staged.append({"kind": "REDUCE_HIGHEST", "bar": index,
                               "execution": execution, "signal_ms": row["open_ms"],
                               "exit_reason": "TOP_SPOT_DISTRIBUTION"})
            break
    if confirmation_index is not None:
        for index in range(confirmation_index + 1, min(len(rows), confirmation_index + 33)):
            row = rows[index]
            spot_share = row["spot_buy_usdt"] / (
                row["spot_buy_usdt"] + row["spot_sell_usdt"])
            if row["close"] < warning["support"] * .995 and spot_share <= .45:
                execution = index + 2
                if execution < len(rows) and rows[execution]["open_ms"] < end_ms:
                    staged.append({"kind": "EXIT", "bar": index,
                                   "execution": execution, "signal_ms": row["open_ms"],
                                   "exit_reason": "TOP_SUPPORT_BREAK"})
                break
    return sorted(staged, key=lambda action: (action["execution"], action["kind"]))


def detect_independent_compound_actions(rows, start_ms, end_ms):
    """Keep each valid pre-top node at full equity-compounding base risk."""
    actions = detect_convex_stage_actions(rows, start_ms, end_ms)
    return [{**action,
             "causal_stage": "INDEPENDENT_COMPOUND_BASE",
             "stage_risk_multiplier": 1.0}
            if action["kind"] == "ENTRY" else action for action in actions]


def detect_reload_reclaim_actions(rows, start_ms, end_ms):
    """Confirm flat/down OI expansion as long reload only after bullish reclaim."""
    enriched = trace.enrich(rows)
    events = {event["open_ms"]: event for event in trace.event_points(enriched)}
    active = None
    actions = []
    for index, row in enumerate(enriched):
        at = row["open_ms"]
        if not start_ms <= at < end_ms:
            continue
        event = events.get(at)
        if active is None:
            if (event and event["oi_change_percent"] >= .5
                    and -.01 <= row["return_pct"] / 100 <= .003
                    and event["spot_taker_buy_share"] <= .50):
                active = {"bar": index, "attack_ms": at, "low": row["low"],
                          "high": row["high"], "oi_change_percent":
                              event["oi_change_percent"]}
            continue
        active["low"] = min(active["low"], row["low"])
        age = at - active["attack_ms"]
        spot_share = row["spot_buy_usdt"] / row["spot_quote"]
        bullish_reclaim = (row["close"] >= active["high"]
                           and row["close"] > row["open"]
                           and spot_share >= .52)
        if bullish_reclaim:
            execution = index + 2
            if execution < len(rows) and rows[execution]["open_ms"] < end_ms:
                reclaim_event = events.get(at)
                strength = max(3, reclaim_event["strength_score"]
                               if reclaim_event else 3)
                actions.append({"kind": "ENTRY", "bar": index,
                                "execution": execution, "signal_ms": at,
                                "trace_regime": "OI_RELOAD_ABSORPTION_RECLAIM",
                                "strength_score": strength,
                                "spot_buy_share": spot_share,
                                "oi_change_percent": active["oi_change_percent"],
                                "signal_price": row["close"],
                                "web_support": active["low"],
                                "resistance": active["high"]})
            active = None
        elif row["close"] < active["low"] * .99 or age > trace.FOUR_HOURS:
            active = None
    return actions


def robust_z(values, value):
    median = statistics.median(values)
    mad = statistics.median(abs(item - median) for item in values)
    return (value - median) / max(1e-12, 1.4826 * mad)


def replay(rows, actions, *, start_ms, end_ms, structure_guard=False,
           profit_budget=False, rolling_budget=False, base_risk_fraction=.10):
    atr = completed_atr(rows)
    scheduled = {}
    for action in actions:
        scheduled.setdefault(action["execution"], []).append(action)
    first = next(i for i, row in enumerate(rows) if row["open_ms"] >= start_ms)
    last = next(i for i, row in enumerate(rows) if row["open_ms"] >= end_ms)
    cash = peak = 1000.0
    net_wallet, net_quantity, net_entry, configured_leverage = 1000.0, 0.0, 0.0, 10
    positions, fills, closed, ledger = [], [], [], []
    maximum_dd, minimum_free, maximum_notional = 0.0, 1000.0, 0.0
    exposed = rejected = structure_rejected = structure_exits = 0
    completed_4h = []
    four_hour_by_end = {bar["open_ms"] + trace.FOUR_HOURS: bar
                        for bar in trace.four_hour_bars(rows)}
    trend_active = not structure_guard
    up_streak = 0
    best_4h_close = latest_support = None
    campaign_start_price = None

    def equity(price):
        return cash + sum(position["qty"] * (price - position["entry"])
                          for position in positions)

    def close(position, price, at, reason):
        nonlocal cash, net_wallet, net_quantity, net_entry
        gross = position["qty"] * (price - position["entry"])
        fee = COST * position["qty"] * price
        cash += gross - fee
        net_wallet += position["qty"] * (price - net_entry) - fee
        net_quantity -= position["qty"]
        if abs(net_quantity) < 1e-12:
            net_quantity, net_entry = 0.0, 0.0
        closed.append({"entry_ms": position["entry_ms"], "exit_ms": at,
                       "entry": position["entry"], "exit": price,
                       "quantity": position["qty"], "leverage": position["leverage"],
                       "net_pnl": gross - position["entry_fee"] - fee,
                       "reason": reason})
        fills.append({"at_ms": at, "action": "SELL_TO_CLOSE", "price": price,
                      "quantity": position["qty"], "fee": fee, "reason": reason})
        positions.remove(position)

    for index in range(first, last + 1):
        row, at, price = rows[index], rows[index]["open_ms"], rows[index]["open"]
        if structure_guard and at in four_hour_by_end:
            completed_4h.append(four_hour_by_end[at])
            if len(completed_4h) >= 2:
                previous, current = completed_4h[-2], completed_4h[-1]
                up_streak = up_streak + 1 if current["close"] > previous["close"] else 0
                best_4h_close = max(best_4h_close or current["close"], current["close"])
                structure_broken = (latest_support is not None
                                    and current["close"] < latest_support * .997)
                trend_decayed = current["close"] <= best_4h_close * .97
                if trend_active and (structure_broken or trend_decayed):
                    ordered = sorted(positions, key=lambda item: item["entry"],
                                     reverse=True)
                    for position in ordered[:(len(ordered) + 1) // 2]:
                        close(position, price, at, "STRUCTURE_DECAY_HIGH_COST_EXIT")
                        structure_exits += 1
                    trend_active = False
                    latest_support = None
                elif not trend_active and up_streak >= 2:
                    trend_active = True
                    best_4h_close = current["close"]
        for position in positions.copy():
            if price <= position["stop"]:
                close(position, price, at, "STOP_GAP")
        for action in scheduled.get(index, []):
            if action["kind"] == "EXIT":
                for position in positions.copy():
                    close(position, price, at,
                          action.get("exit_reason", "TRACE_EXIT"))
            elif action["kind"] == "REDUCE_LOCAL":
                ordered = sorted(positions, key=lambda item: item["entry"], reverse=True)
                for position in ordered[:(len(ordered) + 1) // 2]:
                    close(position, price, at,
                          action.get("exit_reason", "LOCAL_WAVE_DISTRIBUTION"))
            elif action["kind"] == "REDUCE_HIGHEST":
                if positions:
                    close(max(positions, key=lambda item: item["entry"]), price, at,
                          action.get("exit_reason", "TOP_SPOT_DISTRIBUTION"))
            elif atr[index] is not None:
                signal_support = min(item["low"]
                                     for item in rows[action["bar"]:action["execution"]])
                if structure_guard and (not trend_active or (
                        latest_support is not None and price < latest_support * .997)):
                    structure_rejected += 1
                    continue
                current_equity = equity(price)
                if profit_budget or rolling_budget:
                    support = action["web_support"] * (1 - COST)
                    for position in positions:
                        position["stop"] = max(position["stop"], support)
                    stop = support
                else:
                    stop = min(item["low"] for item in rows[index - 24:index]) - atr[index]
                distance = max(0.0, (price - stop) / price)
                leverage = next((level for level in (20, 10, 5)
                                 if 1 / level >= distance + .01), 5)
                used_margin = sum(position["notional"] / position["leverage"]
                                  for position in positions)
                if rolling_budget:
                    campaign_start_price = campaign_start_price or price
                    advance = price / campaign_start_price - 1
                    base_factor = 1.0 if advance < .10 else .50 if advance < .20 else 0.0
                    stop_values = [((position["stop"] - position["entry"])
                                   * position["qty"]
                                   - COST * (position["entry"] + position["stop"])
                                   * position["qty"]) for position in positions]
                    locked = sum(max(0.0, value) for value in stop_values)
                    open_risk = sum(max(0.0, -value) for value in stop_values)
                    net_locked = max(0.0, locked - open_risk)
                    profit_share = (.625 if action["strength_score"] >= 5 else
                                    .50 if action["strength_score"] == 4 else .375)
                    base_budget = current_equity * .10 * base_factor
                    risk_budget = base_budget + profit_share * net_locked
                    quality, stage = profit_share / .50, base_factor
                elif profit_budget:
                    campaign_start_price = campaign_start_price or price
                    quality = (.50 if action["strength_score"] == 3 else
                               .75 if action["strength_score"] == 4 else 1.0)
                    advance = price / campaign_start_price - 1
                    stage = 1.0 if advance < .10 else .75 if advance < .20 else .50
                    stop_values = [((position["stop"] - position["entry"])
                                   * position["qty"]
                                   - COST * (position["entry"] + position["stop"])
                                   * position["qty"]) for position in positions]
                    locked = sum(max(0.0, value) for value in stop_values)
                    open_risk = sum(max(0.0, -value) for value in stop_values)
                    risk_budget = (current_equity * .10 * quality * stage
                                   if len(positions) < 3 else
                                   max(0.0, locked - open_risk) * quality * stage)
                else:
                    quality = stage = 1.0
                    locked = open_risk = 0.0
                    stage = action.get("stage_risk_multiplier", 1.0)
                    risk_budget = current_equity * base_risk_fraction * stage
                notional = min(risk_budget / (distance + 2 * COST),
                               max(0.0, .75 * current_equity - used_margin) * leverage)
                if rolling_budget:
                    existing_floor_free = cash
                    for position in positions:
                        existing_floor_free += ((position["stop"] - position["entry"])
                                                * position["qty"]
                                                - COST * position["stop"]
                                                * position["qty"]
                                                - position["stop"] * position["qty"]
                                                / position["leverage"])
                    stop_ratio = stop / price
                    floor_cost = (COST + distance + COST * stop_ratio
                                  + stop_ratio / leverage)
                    notional = min(notional,
                                   max(0.0, existing_floor_free) / max(1e-12, floor_cost))
                if notional <= 1:
                    rejected += 1
                    continue
                quantity, fee = notional / price, COST * notional
                cash -= fee
                net_wallet -= fee
                net_entry = blended_entry(net_quantity, net_entry, quantity, price)
                net_quantity += quantity
                configured_leverage = leverage
                positions.append({"entry_ms": at, "entry": price, "stop": stop,
                                  "qty": quantity, "notional": notional,
                                  "leverage": leverage, "entry_fee": fee})
                if structure_guard:
                    latest_support = max(latest_support or signal_support, signal_support)
                fills.append({"at_ms": at, "action": "BUY_LONG", "price": price,
                              "notional": notional, "stop": stop, "fee": fee,
                              "leverage": leverage,
                              "trace_regime": action.get("trace_regime"),
                              "strength_score": action.get("strength_score"),
                              "signal_price": action.get("signal_price"),
                              "risk_budget": risk_budget, "quality_factor": quality,
                              "stage_factor": stage, "locked_profit": locked,
                              "causal_stage": action.get("causal_stage"),
                              "open_stop_risk": open_risk,
                              "net_locked_profit": max(0.0, locked - open_risk),
                              "stop_floor_capacity_applied": rolling_budget})
        for position in positions.copy():
            if row["low"] <= position["stop"]:
                close(position, position["stop"], at, "STOP")
        adverse = equity(row["low"])
        used_margin = sum(position["qty"] * row["low"] / position["leverage"]
                          for position in positions)
        minimum_free = min(minimum_free, adverse - used_margin)
        close_equity = equity(row["close"])
        peak = max(peak, close_equity)
        maximum_dd = max(maximum_dd, 1 - adverse / peak, 1 - close_equity / peak)
        maximum_notional = max(maximum_notional,
                               sum(position["qty"] * row["close"] for position in positions))
        exposed += bool(positions)
        stop_values = [((position["stop"] - position["entry"])
                       * position["qty"]
                       - COST * (position["entry"] + position["stop"])
                       * position["qty"]) for position in positions]
        virtual_wallet = cash
        virtual_quantity = sum(position["qty"] for position in positions)
        virtual_unrealized = sum(position["qty"] * (row["close"] - position["entry"])
                                 for position in positions)
        cross = binance_cross_snapshot(
            net_wallet, net_quantity, net_entry, row["close"], configured_leverage,
            RESEARCH_MAINTENANCE_MARGIN_RATE)
        ledger.append({"open_ms": at, "equity": close_equity,
                       "open_positions": len(positions),
                       "locked_profit_L": sum(max(0.0, value) for value in stop_values),
                       "open_risk_O": sum(max(0.0, -value) for value in stop_values),
                       "stop_floor_equity": cash + sum(stop_values),
                       "virtual_lot_ledger": {
                           "wallet_balance": virtual_wallet,
                           "net_quantity": virtual_quantity,
                           "unrealized_pnl": virtual_unrealized,
                           "equity": virtual_wallet + virtual_unrealized,
                           "lots": [{"entry_ms": position["entry_ms"],
                                     "entry_price": position["entry"],
                                     "quantity": position["qty"],
                                     "structure_stop": position["stop"],
                                     "leverage": position["leverage"]}
                                    for position in positions]},
                       "binance_cross_ledger": cross,
                       "ledger_equity_error": ((virtual_wallet + virtual_unrealized)
                                               - cross["margin_balance"])})
    if positions:
        at, price = rows[last]["open_ms"], rows[last]["open"]
        for position in positions.copy():
            close(position, price, at, "WINDOW_END")
    return {"initial_equity": 1000.0, "final_equity": cash,
            "net_return_percent": (cash / 1000 - 1) * 100,
            "maximum_intrabar_drawdown_percent": maximum_dd * 100,
            "peak_equity": peak, "final_profit_giveback_usdt": peak - cash,
            "minimum_free_margin": minimum_free,
            "maximum_open_notional": maximum_notional,
            "exposure_percent": exposed / (last - first + 1) * 100,
            "entries": sum(fill["action"] == "BUY_LONG" for fill in fills),
            "rejected_entries": rejected,
            "structure_rejected_entries": structure_rejected,
            "structure_decay_exits": structure_exits,
            "base_risk_fraction": base_risk_fraction,
            "double_ledger": {
                "maximum_absolute_equity_error": max(
                    abs(item["ledger_equity_error"]) for item in ledger),
                "final_virtual_wallet": cash,
                "final_binance_wallet": net_wallet,
                "minimum_binance_available_balance_raw": min(
                    item["binance_cross_ledger"]["available_balance_raw"]
                    for item in ledger),
                "minimum_liquidation_buffer": min(
                    item["binance_cross_ledger"]["liquidation_buffer"]
                    for item in ledger),
                "maintenance_margin_rate_assumption":
                    RESEARCH_MAINTENANCE_MARGIN_RATE,
                "historical_leverage_bracket_verified": False,
                "funding_included": False,
                "mark_price_source": "15m candle close",
            },
            "cost": sum(fill["fee"] for fill in fills), "fills": fills,
            "closed_trades": closed, "ledger_15m": ledger}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--start", required=True)
    parser.add_argument("--end", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--base-risk-fraction", type=float, default=.10)
    parser.add_argument("--signal-mode", choices=("mirror", "bullish-trace",
                                                   "bullish-trace-structure",
                                                   "bullish-trace-web",
                                                   "long-reload-web-budget",
                                                   "bullish-web-distribution",
                                                   "bullish-web-profit-roll",
                                                   "bullish-web-campaign-exit",
                                                   "bullish-web-macro-cycle",
                                                   "bullish-web-convex-stage",
                                                   "bullish-web-independent-compound"),
                        default="mirror")
    args = parser.parse_args()
    if not 0 < args.base_risk_fraction <= .50:
        parser.error("--base-risk-fraction must be in (0, 0.50]")
    rows, manifest = trace.load_verified(args.data)
    start, end = trace.parse_ms(args.start), trace.parse_ms(args.end)
    selected = [row for row in rows if start - 15 * 86_400_000 <= row["open_ms"] <= end]
    if args.signal_mode == "bullish-web-independent-compound":
        actions = detect_independent_compound_actions(selected, start, end)
    elif args.signal_mode == "bullish-web-convex-stage":
        actions = detect_convex_stage_actions(selected, start, end)
    elif args.signal_mode == "bullish-trace-web":
        actions = detect_web_confirmed_bullish_actions(selected, start, end)
    elif args.signal_mode in {"bullish-web-distribution",
                              "bullish-web-profit-roll",
                              "bullish-web-campaign-exit",
                              "bullish-web-macro-cycle"}:
        actions = detect_web_distribution_gated_actions(
            selected, start, end,
            emit_exits=args.signal_mode in {"bullish-web-campaign-exit",
                                            "bullish-web-macro-cycle"},
            macro_cycle=args.signal_mode == "bullish-web-macro-cycle")
    elif args.signal_mode == "long-reload-web-budget":
        actions = detect_reload_reclaim_actions(selected, start, end)
    elif args.signal_mode in {"bullish-trace", "bullish-trace-structure"}:
        actions = detect_bullish_trace_actions(selected, start, end)
    else:
        actions = detect_actions(selected, start, end)
    result = replay(selected, actions, start_ms=start, end_ms=end,
                    structure_guard=args.signal_mode == "bullish-trace-structure",
                    profit_budget=args.signal_mode == "long-reload-web-budget",
                    rolling_budget=args.signal_mode == "bullish-web-profit-roll",
                    base_risk_fraction=args.base_risk_fraction)
    protocol = ({"bullish-trace": "market-trace-high-yield-long-bullish-nodes-v2",
                 "bullish-trace-structure":
                     "market-trace-high-yield-long-structure-state-v3",
                 "bullish-trace-web":
                     "market-trace-high-yield-long-web-rescan-v4",
                 "long-reload-web-budget":
                     "market-trace-long-reload-profit-budget-v5",
                 "bullish-web-distribution":
                     "market-trace-bullish-web-distribution-gate-v6",
                 "bullish-web-profit-roll":
                     "market-trace-bullish-web-profit-roll-v7",
                 "bullish-web-campaign-exit":
                     "market-trace-bullish-web-campaign-exit-v8",
                 "bullish-web-macro-cycle":
                     "market-trace-bullish-web-macro-cycle-v9",
                 "bullish-web-convex-stage":
                     "market-trace-bullish-web-convex-stage-v12",
                 "bullish-web-independent-compound":
                     "market-trace-bullish-web-independent-compound-v13"}
                .get(args.signal_mode, "market-trace-high-yield-long-v1"))
    report = {"protocol": protocol,
              "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"],
              "source_dataset_sha256": manifest["data_sha256"],
              "start": args.start, "end_exclusive": args.end,
              "signal_mode": args.signal_mode,
              "base_risk_fraction": args.base_risk_fraction,
              "market_trace_nodes": [action for action in actions
                                       if action["kind"] == "ENTRY"],
              "exit_actions": [action for action in actions
                               if action["kind"] != "ENTRY"],
              "detected_actions": len(actions), "result": result,
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n",
                           encoding="utf-8")
    hidden = {"fills", "closed_trades", "ledger_15m"}
    print(json.dumps({key: value for key, value in result.items()
                      if key not in hidden}))


if __name__ == "__main__":
    main()
