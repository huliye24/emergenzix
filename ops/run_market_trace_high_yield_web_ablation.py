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
RESEARCH_MAINTENANCE_MARGIN_RATE = .005


def short_cross_snapshot(wallet, quantity, entry, mark, leverage):
    unrealized = quantity * (entry - mark)
    margin_balance = wallet + unrealized
    notional = quantity * mark
    initial_margin = notional / leverage if quantity else 0.0
    maintenance_margin = notional * RESEARCH_MAINTENANCE_MARGIN_RATE
    liquidation_price = ((wallet + quantity * entry)
                         / (quantity * (1 + RESEARCH_MAINTENANCE_MARGIN_RATE))
                         if quantity else 0.0)
    raw = margin_balance - initial_margin
    return {"net_quantity": quantity,
            "blended_entry_price": entry if quantity else 0.0,
            "wallet_balance": wallet, "unrealized_pnl": unrealized,
            "margin_balance": margin_balance, "initial_margin": initial_margin,
            "available_balance_raw": raw, "available_balance": max(0.0, raw),
            "maintenance_margin": maintenance_margin,
            "liquidation_price_estimate": liquidation_price,
            "liquidation_buffer": margin_balance - maintenance_margin,
            "configured_leverage": leverage}


def short_stop_out_equity(cash, positions):
    return cash + sum(
        position["qty"] * (position["entry"] - position["stop"])
        - COST * position["qty"] * position["stop"]
        for position in positions)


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


def completed_4h_range_volatility(rows):
    """Causal median of the last six completed 4h range percentages."""
    values = [None] * len(rows)
    history = []
    previous_close = None
    for start in range(0, len(rows) - 15, 16):
        block = rows[start:start + 16]
        denominator = previous_close or block[0]["open"]
        history.append((max(row["high"] for row in block)
                        - min(row["low"] for row in block)) / denominator)
        current = statistics.median(history[-6:])
        for index in range(start + 16, min(start + 32, len(rows))):
            values[index] = current
        previous_close = block[-1]["close"]
    return values


def squeeze_reset_bars(rows):
    """Return causal bars where a crowded short attack is squeezed upward."""
    resets = set()
    for index in range(20, len(rows)):
        attack = rows[index - 20:index - 4]
        recent = rows[index - 3:index + 1]
        attacked = any(
            attack[end]["close"] <= .997 * attack[end - 4]["close"]
            and attack[end]["oi_eth"] >= 1.002 * attack[end - 4]["oi_eth"]
            for end in range(4, len(attack)))
        perp_buy = sum(row["perp_buy_usdt"] for row in recent)
        perp_total = perp_buy + sum(row["perp_sell_usdt"] for row in recent)
        spot_buy = sum(row["spot_buy_usdt"] for row in recent)
        spot_total = spot_buy + sum(row["spot_sell_usdt"] for row in recent)
        squeezed = (recent[-1]["close"] >= 1.005 * recent[0]["open"]
                    and recent[-1]["oi_eth"] <= .999 * rows[index - 4]["oi_eth"]
                    and perp_buy / perp_total >= .53
                    and spot_buy / spot_total <= .53)
        if attacked and squeezed and (not resets or index - max(resets) >= 16):
            resets.add(index)
    return resets


def crowded_short_tail_bars(rows):
    """Detect crowded short buildup before a squeeze, using only causal data."""
    crowded = set()
    for index in range(100, len(rows)):
        recent = rows[index - 3:index + 1]
        price_change = recent[-1]["close"] / recent[0]["open"] - 1
        oi_change = recent[-1]["oi_eth"] / rows[index - 4]["oi_eth"] - 1
        history = [(rows[end]["oi_eth"] / rows[end - 4]["oi_eth"] - 1)
                   for end in range(index - 96, index)]
        concentration = compound.robust_z(history, oi_change)
        sell = sum(row["perp_sell_usdt"] for row in recent)
        buy = sum(row["perp_buy_usdt"] for row in recent)
        poor_damage = price_change <= 0 and abs(price_change) <= 1.25 * oi_change
        if (oi_change >= .003 and concentration >= 2
                and sell / (sell + buy) >= .52 and poor_damage
                and (not crowded or index - max(crowded) >= 16)):
            crowded.add(index)
    return crowded


def web_structure_stop(accepts, accepted_times, at, price, role="ATTACK"):
    """Return a causal resistance stop for a macro base or local attack lot."""
    if role not in {"BASE", "ATTACK"}:
        raise ValueError("unknown position role")
    lookback = 3 * 86_400_000 if role == "BASE" else 86_400_000
    minimum_strength = 4 if role == "BASE" else 3
    candidates = [seen for seen in accepted_times
                  if at - lookback <= seen + trace.STEP <= at
                  and accepts[seen]["strength_score"] >= minimum_strength
                  and accepts[seen]["resistance"] * (1 + COST) > price]
    if not candidates:
        return None
    selected = (max(candidates, key=lambda seen: accepts[seen]["resistance"])
                if role == "BASE" else max(candidates))
    return accepts[selected]["resistance"] * (1 + COST)


def retail_short_tail_stop(rows, index, percentile=.85):
    """Estimate a public-data retail short liquidation tail proxy."""
    weighted = []
    for cursor in range(max(1, index - 96), index):
        row, previous = rows[cursor], rows[cursor - 1]
        oi_increase = row["oi_eth"] - previous["oi_eth"]
        perp_total = row["perp_buy_usdt"] + row["perp_sell_usdt"]
        sell_share = row["perp_sell_usdt"] / perp_total
        if oi_increase <= 0 or row["close"] >= row["open"] or sell_share < .52:
            continue
        weight = oi_increase * (sell_share - .5)
        for leverage in (10, 20, 50):
            liquidation = row["close"] * (
                1 + 1 / leverage - RESEARCH_MAINTENANCE_MARGIN_RATE - 2 * COST)
            weighted.append((liquidation, weight))
    if not weighted:
        return None
    weighted.sort()
    threshold = percentile * sum(weight for _, weight in weighted)
    cumulative = 0.0
    for price, weight in weighted:
        cumulative += weight
        if cumulative >= threshold:
            return price * (1 + COST)
    return weighted[-1][0] * (1 + COST)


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


def replay(rows, actions, *, start_ms, end_ms, risk_grade=False, web_exit=False,
           cross_capacity_guard=False, squeeze_reset=False, crowding_game=False,
           crowding_exit_fraction=1.0, crowding_freeze_bars=16,
           crowding_reentry_confirmation=True, principal_floor=None,
           structure_trailing=False, initial_stop_mode="legacy-atr",
           structure_atr_buffer=0.0, base_volatility_multiplier=0.0,
           attack_volatility_multiplier=0.0):
    if structure_atr_buffer < 0:
        raise ValueError("structure ATR buffer cannot be negative")
    if base_volatility_multiplier < 0 or attack_volatility_multiplier < 0:
        raise ValueError("structure volatility multiplier cannot be negative")
    enriched = trace.enrich(rows)
    trace_events = {event["open_ms"]: event for event in trace.event_points(enriched)}
    accepts, sequences = web.downward_web(enriched, trace_events)
    accepted_times = sorted(accepts)
    confirmed_structures = {}
    confirmed_macro_structures = {}
    if structure_trailing:
        for seen, event in accepts.items():
            confirmed_structures.setdefault(seen + trace.FOUR_HOURS, []).append(event)
            confirmed_macro_structures.setdefault(
                seen + 2 * trace.FOUR_HOURS, []).append(event)
    false_exec = {sequence["end_ms"] + trace.STEP for sequence in sequences
                  if sequence.get("outcome") == "FALSE_BREAK"}
    atr = completed_atr(rows)
    range_volatility = completed_4h_range_volatility(rows)
    reset_bars = squeeze_reset_bars(rows) if squeeze_reset else set()
    crowding_bars = crowded_short_tail_bars(rows) if crowding_game else set()
    scheduled = {}
    for action in actions:
        scheduled.setdefault(action["execution"], []).append(action)
    first = next(index for index, row in enumerate(rows) if row["open_ms"] >= start_ms)
    last = next(index for index, row in enumerate(rows) if row["open_ms"] >= end_ms)
    cash = peak = 1000.0
    net_wallet, net_quantity, net_entry, configured_leverage = 1000.0, 0.0, 0.0, 10
    positions, fills, closed, ledger = [], [], [], []
    maximum_dd = 0.0
    maximum_profit_giveback = 0.0
    minimum_current_equity = 1000.0
    minimum_stop_out_equity = 1000.0
    minimum_principal_safety_buffer = 0.0
    principal_erosion_bars = 0
    first_principal_erosion_ms = last_principal_erosion_ms = None
    maximum_principal_erosion = 0.0
    minimum_free = 1000.0
    maximum_notional = 0.0
    exposed = web_exits = rejected = reset_events = reset_exits = frozen_entries = 0
    frozen_until, reset_price = -1, None
    crowding_events = crowding_exits = 0
    principal_gate_rejections = principal_gate_reductions = trailing_stop_moves = 0
    base_entries = attack_entries = base_stop_moves = attack_stop_moves = 0
    retail_tail_entries = retail_tail_dominant_entries = 0

    def equity(price):
        return cash + sum(position["qty"] * (position["entry"] - price)
                          for position in positions)

    def close(position, price, at, reason):
        nonlocal cash, net_wallet, net_quantity, net_entry
        gross = position["qty"] * (position["entry"] - price)
        fee = COST * position["qty"] * price
        cash += gross - fee
        net_wallet += position["qty"] * (net_entry - price) - fee
        net_quantity -= position["qty"]
        if abs(net_quantity) < 1e-12:
            net_quantity, net_entry = 0.0, 0.0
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
        for role, structures, strength, interval in (
                ("ATTACK", confirmed_structures.get(at, []), 4, trace.FOUR_HOURS),
                ("BASE", confirmed_macro_structures.get(at, []), 5,
                 2 * trace.FOUR_HOURS)):
            for structure in structures:
                if structure["strength_score"] < strength:
                    continue
                candidate_stop = structure["resistance"] * (1 + COST)
                if atr[index] is not None:
                    candidate_stop += structure_atr_buffer * atr[index]
                volatility_multiplier = (base_volatility_multiplier
                                         if role == "BASE"
                                         else attack_volatility_multiplier)
                if range_volatility[index] is not None:
                    candidate_stop *= 1 + volatility_multiplier * range_volatility[index]
                if candidate_stop <= price:
                    continue
                for position in positions:
                    if (position["role"] == role
                            and position["entry_ms"] <= structure["end_ms"]
                            and candidate_stop < position["entry"] * (1 - 2 * COST)
                            and candidate_stop < position["stop"]
                            and at - position.get("last_stop_move_ms", 0) >= interval):
                        position["stop"] = candidate_stop
                        position["last_stop_move_ms"] = at
                        trailing_stop_moves += 1
                        base_stop_moves += role == "BASE"
                        attack_stop_moves += role == "ATTACK"
        if index in reset_bars:
            reset_events += 1
            frozen_until, reset_price = max(frozen_until, index + 16), row["close"]
            if len(positions) > 1:
                base = min(positions, key=lambda position: position["entry_ms"])
                for position in sorted(
                        (item for item in positions if item is not base),
                        key=lambda item: (item["entry"], -item["entry_ms"])):
                    close(position, row["close"], at, "SHORT_SQUEEZE_RESET")
                    reset_exits += 1
        if index in crowding_bars and len(positions) > 1:
            crowding_events += 1
            frozen_until = max(frozen_until, index + crowding_freeze_bars)
            reset_price = row["close"] if crowding_reentry_confirmation else None
            base = min(positions, key=lambda position: position["entry_ms"])
            attack_positions = sorted(
                (item for item in positions if item is not base),
                key=lambda item: (item["entry"], -item["entry_ms"]))
            exit_count = min(len(attack_positions), max(
                0, int(len(attack_positions) * crowding_exit_fraction + .999999)))
            for position in attack_positions[:exit_count]:
                close(position, row["close"], at, "CROWDED_SHORT_TAIL")
                crowding_exits += 1
        for action in scheduled.get(index, []):
            if action["kind"] == "EXIT":
                for position in positions.copy():
                    close(position, price, at, "TRACE_EXIT")
            elif initial_stop_mode == "web-structure" or atr[index] is not None:
                if (squeeze_reset or crowding_game) and index < frozen_until:
                    frozen_entries += 1
                    continue
                if (squeeze_reset or crowding_game) and reset_price is not None:
                    recent = rows[index - 3:index + 1]
                    sell = sum(item["perp_sell_usdt"] for item in recent)
                    buy = sum(item["perp_buy_usdt"] for item in recent)
                    renewed = (row["close"] <= .995 * reset_price
                               and row["oi_eth"] >= 1.0025 * rows[index - 4]["oi_eth"]
                               and sell / (sell + buy) >= .52)
                    if not renewed:
                        frozen_entries += 1
                        continue
                    reset_price = None
                current_equity = equity(price)
                role = "BASE" if not positions else "ATTACK"
                if initial_stop_mode in {"web-structure", "web-retail-tail"}:
                    stop = web_structure_stop(
                        accepts, accepted_times, at, price, role=role)
                    if stop is None:
                        rejected += 1
                        continue
                    if initial_stop_mode == "web-retail-tail":
                        retail_stop = retail_short_tail_stop(rows, index)
                        retail_tail_entries += retail_stop is not None
                        if retail_stop is not None and retail_stop > stop:
                            stop = retail_stop
                            retail_tail_dominant_entries += 1
                    if structure_atr_buffer:
                        if atr[index] is None:
                            rejected += 1
                            continue
                        stop += structure_atr_buffer * atr[index]
                    volatility_multiplier = (base_volatility_multiplier
                                             if role == "BASE"
                                             else attack_volatility_multiplier)
                    if volatility_multiplier:
                        if range_volatility[index] is None:
                            rejected += 1
                            continue
                        stop *= 1 + volatility_multiplier * range_volatility[index]
                elif initial_stop_mode == "legacy-atr":
                    stop = max(item["high"] for item in rows[index - 24:index]) + atr[index]
                else:
                    raise ValueError("unknown initial stop mode")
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
                if principal_floor is not None and notional > 0:
                    existing_stop_out = short_stop_out_equity(cash, positions)
                    loss_per_quantity = ((stop - price)
                                         + COST * (price + stop))
                    allowed_quantity = max(
                        0.0, (existing_stop_out - principal_floor) / loss_per_quantity)
                    allowed_notional = allowed_quantity * price
                    if allowed_notional + 1e-9 < notional:
                        principal_gate_reductions += allowed_notional > 1
                        principal_gate_rejections += allowed_notional <= 1
                        notional = allowed_notional
                if notional <= 1:
                    rejected += 1
                    continue
                quantity, fee = notional / price, COST * notional
                if cross_capacity_guard:
                    candidate_quantity = net_quantity + quantity
                    candidate_entry = ((net_quantity * net_entry + quantity * price)
                                       / candidate_quantity)
                    candidate = short_cross_snapshot(
                        net_wallet - fee, candidate_quantity, candidate_entry,
                        price, leverage)
                    if candidate["available_balance_raw"] < 0:
                        rejected += 1
                        continue
                cash -= fee
                net_wallet -= fee
                total_quantity = net_quantity + quantity
                net_entry = ((net_quantity * net_entry + quantity * price)
                             / total_quantity)
                net_quantity = total_quantity
                configured_leverage = leverage
                positions.append({"entry_ms": at, "entry": price, "stop": stop,
                                  "qty": quantity, "notional": notional,
                                  "leverage": leverage, "entry_fee": fee,
                                  "web_confirmed": confirmed, "role": role})
                base_entries += role == "BASE"
                attack_entries += role == "ATTACK"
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
        stop_out_equity = short_stop_out_equity(cash, positions)
        used_margin = sum(position["qty"] * row["high"] / position["leverage"]
                          for position in positions)
        minimum_free = min(minimum_free, adverse - used_margin)
        close_equity = equity(row["close"])
        peak = max(peak, close_equity)
        maximum_dd = max(maximum_dd, 1 - adverse / peak, 1 - close_equity / peak)
        path_equity = min(adverse, close_equity)
        minimum_current_equity = min(minimum_current_equity, path_equity)
        minimum_stop_out_equity = min(minimum_stop_out_equity, stop_out_equity)
        minimum_principal_safety_buffer = min(
            minimum_principal_safety_buffer, stop_out_equity - 1000.0)
        maximum_profit_giveback = max(
            maximum_profit_giveback, peak - max(1000.0, path_equity))
        if path_equity < 1000.0:
            principal_erosion_bars += 1
            first_principal_erosion_ms = first_principal_erosion_ms or at
            last_principal_erosion_ms = at
            maximum_principal_erosion = max(
                maximum_principal_erosion, 1000.0 - path_equity)
        maximum_notional = max(maximum_notional,
                               sum(position["qty"] * row["close"] for position in positions))
        exposed += bool(positions)
        virtual_unrealized = sum(position["qty"] * (position["entry"] - row["close"])
                                 for position in positions)
        cross = short_cross_snapshot(net_wallet, net_quantity, net_entry,
                                     row["close"], configured_leverage)
        ledger.append({"open_ms": at, "equity": close_equity,
                       "open_positions": len(positions),
                       "virtual_lot_ledger": {
                           "wallet_balance": cash,
                           "net_quantity": sum(position["qty"] for position in positions),
                           "unrealized_pnl": virtual_unrealized,
                           "equity": cash + virtual_unrealized},
                       "binance_cross_ledger": cross,
                       "ledger_equity_error": (cash + virtual_unrealized
                                               - cross["margin_balance"])})
    if positions:
        at, price = rows[last]["open_ms"], rows[last]["open"]
        for position in positions.copy():
            close(position, price, at, "WINDOW_END")
    return {"risk_grade": risk_grade, "web_exit": web_exit,
            "cross_capacity_guard": cross_capacity_guard,
            "squeeze_reset": squeeze_reset,
            "crowding_game": crowding_game,
            "crowding_exit_fraction": crowding_exit_fraction,
            "crowding_freeze_bars": crowding_freeze_bars,
            "crowding_reentry_confirmation": crowding_reentry_confirmation,
            "principal_floor": principal_floor,
            "structure_trailing": structure_trailing,
            "initial_stop_mode": initial_stop_mode,
            "structure_atr_buffer": structure_atr_buffer,
            "base_volatility_multiplier": base_volatility_multiplier,
            "attack_volatility_multiplier": attack_volatility_multiplier,
            "initial_equity": 1000.0, "final_equity": cash,
            "net_return_percent": (cash / 1000 - 1) * 100,
            "maximum_intrabar_drawdown_percent": maximum_dd * 100,
            "peak_equity": peak, "final_profit_giveback_usdt": peak - cash,
            "maximum_profit_giveback_usdt": maximum_profit_giveback,
            "minimum_current_equity": minimum_current_equity,
            "minimum_stop_out_equity": minimum_stop_out_equity,
            "minimum_principal_safety_buffer": minimum_principal_safety_buffer,
            "principal_erosion_bars": principal_erosion_bars,
            "first_principal_erosion_ms": first_principal_erosion_ms,
            "last_principal_erosion_ms": last_principal_erosion_ms,
            "maximum_principal_erosion_usdt": maximum_principal_erosion,
            "minimum_free_margin": minimum_free,
            "maximum_open_notional": maximum_notional,
            "exposure_percent": exposed / (last - first + 1) * 100,
            "entries": sum(fill["action"] == "SELL_SHORT" for fill in fills),
            "web_confirmed_entries": sum(fill.get("web_confirmed", False) for fill in fills),
            "web_break_exits": web_exits, "rejected_entries": rejected,
            "squeeze_reset_events": reset_events,
            "squeeze_reset_exits": reset_exits,
            "squeeze_frozen_entries": frozen_entries,
            "crowding_events": crowding_events,
            "crowding_exits": crowding_exits,
            "principal_gate_rejections": principal_gate_rejections,
            "principal_gate_reductions": principal_gate_reductions,
            "trailing_stop_moves": trailing_stop_moves,
            "base_entries": base_entries, "attack_entries": attack_entries,
            "base_stop_moves": base_stop_moves,
            "attack_stop_moves": attack_stop_moves,
            "retail_tail_entries": retail_tail_entries,
            "retail_tail_dominant_entries": retail_tail_dominant_entries,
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
                "mark_price_source": "15m candle close"},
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
                      risk_grade=risk_grade, web_exit=web_exit,
                      cross_capacity_guard=cross_capacity_guard,
                      squeeze_reset=squeeze_reset, crowding_game=crowding_game)
               for risk_grade, web_exit, cross_capacity_guard, squeeze_reset,
               crowding_game in (
                   (False, False, False, False, False),
                   (True, False, False, False, False),
                   (False, True, False, False, False),
                   (True, True, False, False, False),
                   (False, False, True, False, False),
                   (False, False, True, True, False),
                   (False, False, True, False, True))]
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
