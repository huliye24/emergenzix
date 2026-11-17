#!/usr/bin/env python3
"""Profit-funded market-trace roll: A/B/C risk capital, D+ locked-profit only."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import analyze_market_trace_cycles as trace
import backtest_market_trace_native_stops as native


FILL_COST = .0015
INITIAL_RISK_FRACTION = .10
FIXED_LEVERAGE = 10


def web_reclaim_sequences(rows, events):
    """Causal attack -> absorption -> reclaim/break state sequences."""
    bearish = {"LONG_LIQUIDATION_CANDIDATE", "BEARISH_BUILD_CANDIDATE",
               "SPOT_SELL_IMPULSE"}
    bullish = {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE",
               "DELEVERAGING_RISE_CANDIDATE"}
    active = None
    completed = []
    reclaims = {}
    recent_rows = []
    for row in rows:
        at = row["open_ms"]
        event = events.get(at)
        if active is None:
            if event and event["trace_regime"] in bearish and event["return_percent"] < 0:
                perp_share = row["perp_buy_usdt"] / row["perp_quote"]
                pressure = (max(0.0, .5 - event["spot_taker_buy_share"]) * row["spot_ratio"]
                            + max(0.0, .5 - perp_share) * row["perp_ratio"]
                            + abs(event["oi_change_percent"]) / 100)
                active = {"attack_ms": at, "attack_price": row["open"],
                          "attack_low": row["low"], "attack_pressure": pressure,
                          "prior_resistance": max(
                              (prior["high"] for prior in recent_rows[-16:]),
                              default=row["high"]),
                          "state": "ATTACK", "absorption_ms": None}
            recent_rows.append(row)
            continue
        active["attack_low"] = min(active["attack_low"], row["low"])
        damage = max(0.0, (active["attack_price"] - active["attack_low"])
                     / active["attack_price"])
        recovery = ((row["close"] - active["attack_low"])
                    / max(1e-12, active["attack_price"] - active["attack_low"]))
        age = at - active["attack_ms"]
        if active["state"] == "ATTACK" and age >= 2 * trace.STEP:
            spot_share = row["spot_buy_usdt"] / row["spot_quote"]
            if recovery >= .35 and spot_share >= .50:
                active["state"] = "ABSORBED"
                active["absorption_ms"] = at
        if active["state"] == "ABSORBED" and event and row["close"] >= active["attack_price"]:
            if event["trace_regime"] in bullish and event["return_percent"] > 0:
                active.update({"outcome": "RECLAIM", "end_ms": at,
                               "reclaim_price": row["close"],
                               "damage_percent": damage * 100,
                               "resilience": active["attack_pressure"] / max(.001, damage)})
                completed.append(active)
                reclaims[at] = active
                active = None
                recent_rows.append(row)
                continue
        if row["close"] < active["attack_low"] * .99 or age > 8 * 3_600_000:
            active.update({"outcome": "BREAK", "end_ms": at,
                           "damage_percent": damage * 100,
                           "resilience": active["attack_pressure"] / max(.001, damage)})
            completed.append(active)
            active = None
        recent_rows.append(row)
    return reclaims, completed


def upward_web_sequences(rows, events):
    """Causal upward attack -> breakout -> accepted-support/false-break state."""
    bullish = {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE",
               "DELEVERAGING_RISE_CANDIDATE"}
    recent_rows = []
    active = None
    completed = []
    acceptances = {}
    for row in rows:
        at = row["open_ms"]
        event = events.get(at)
        if active is None:
            resistance = max((prior["high"] for prior in recent_rows[-16:]),
                             default=row["high"])
            near_resistance = row["close"] >= resistance * .985
            if (event and event["trace_regime"] in bullish
                    and event["return_percent"] > 0 and near_resistance):
                active = {"attack_ms": at, "attack_price": row["open"],
                          "resistance": resistance, "state": "UP_ATTACK",
                          "strength_score": event["strength_score"],
                          "spot_buy_share": event["spot_taker_buy_share"],
                          "trace_regime": event["trace_regime"],
                          "breakout_ms": None, "post_breakout_low": None}
                if row["close"] > resistance:
                    active["state"] = "BREAKOUT"
                    active["breakout_ms"] = at
                    active["post_breakout_low"] = row["low"]
            recent_rows.append(row)
            continue
        age = at - active["attack_ms"]
        if active["state"] == "UP_ATTACK":
            if row["close"] > active["resistance"]:
                active["state"] = "BREAKOUT"
                active["breakout_ms"] = at
                active["post_breakout_low"] = row["low"]
            elif row["close"] < active["attack_price"] * .99 or age > trace.FOUR_HOURS:
                active.update({"outcome": "UP_REJECTED", "end_ms": at})
                completed.append(active)
                active = None
        elif active["state"] == "BREAKOUT":
            active["post_breakout_low"] = min(active["post_breakout_low"], row["low"])
            if row["close"] < active["resistance"] * .995:
                active.update({"outcome": "FALSE_BREAK", "end_ms": at})
                completed.append(active)
                active = None
            elif at - active["breakout_ms"] >= 2 * trace.STEP:
                support = min(active["resistance"], active["post_breakout_low"])
                active.update({"outcome": "ACCEPTED_SUPPORT", "end_ms": at,
                               "support": support, "acceptance_price": row["close"]})
                completed.append(active)
                acceptances[at] = active
                active = None
        recent_rows.append(row)
    return acceptances, completed


def lot_stop_value(lot):
    gross = (lot["stop"] - lot["entry"]) * lot["quantity"]
    round_trip_cost = (lot["entry"] + lot["stop"]) * lot["quantity"] * FILL_COST
    return gross - round_trip_cost


def risk_ledger(lots):
    values = [lot_stop_value(lot) for lot in lots]
    locked = sum(max(0.0, value) for value in values)
    open_risk = sum(max(0.0, -value) for value in values)
    return locked, open_risk


def run(rows, *, leverage, trade_start_ms, initial_equity=1000.0,
        trend_end_retrace=.03, trace_zone_quiet_ms=3_600_000,
        stop_review_cycle_ms=None, core_fraction=0.0, core_policy="fixed",
        d_plus_entry_policy="strict", web_risk_fraction=.10):
    enriched = trace.enrich(rows)
    contexts = native.trend_contexts(enriched)
    events = {e["open_ms"]: e for e in trace.event_points(enriched)}
    web_reclaims, web_sequences = web_reclaim_sequences(enriched, events)
    up_web_acceptances, up_web_sequences = upward_web_sequences(enriched, events)
    wallet = peak = initial_equity
    lots, fills, closed, ledger, stop_reviews = [], [], [], [], []
    core_conversions, core_decisions = [], []
    pending_entry = None
    next_tranche = 0
    cluster = None
    best_4h_close = None
    last_4h = None
    max_dd = max_notional = max_profit_giveback = 0.0
    min_floor = min_free_margin = initial_equity
    max_locked = max_open_risk = 0.0
    self_funded_at_ms = None
    minimum_floor_after_self_funded = None
    campaigns = []
    current_campaign = None
    last_add_pivot_price = None
    last_add_pivot_ms = None

    def equity(price):
        return wallet + sum((price - lot["entry"]) * lot["quantity"] for lot in lots)

    def stop_floor():
        return wallet + sum((lot["stop"] - lot["entry"]) * lot["quantity"]
                            - lot["stop"] * lot["quantity"] * FILL_COST for lot in lots)

    def close_lot(lot, price, at, reason, quantity=None):
        nonlocal wallet
        qty = lot["quantity"] if quantity is None else min(quantity, lot["quantity"])
        if qty <= 0:
            return
        fraction = qty / lot["quantity"]
        gross = (price - lot["entry"]) * qty
        fee = price * qty * FILL_COST
        entry_fee = lot["entry_fee"] * fraction
        wallet += gross - fee
        closed.append({"tranche": lot["kind"], "entry_ms": lot["entry_ms"],
                       "exit_ms": at, "entry": lot["entry"], "exit": price,
                       "quantity": qty, "net_pnl": gross - entry_fee - fee,
                       "reason": reason})
        fills.append({"at_ms": at, "action": "SELL_LONG", "tranche": lot["kind"],
                      "price": price, "quantity": qty, "fee": fee, "reason": reason})
        lot["quantity"] -= qty
        lot["entry_fee"] -= entry_fee
        if lot["quantity"] <= 1e-12:
            lots.remove(lot)

    def close_all(price, at, reason):
        for lot in sorted(lots.copy(), key=lambda item: item["entry"], reverse=True):
            close_lot(lot, price, at, reason)

    def convert_or_close(lot, price, at, reason, current_low):
        cost_line = lot["entry"] * (1 + 2 * FILL_COST)
        recent_events = [event for seen_at, event in events.items()
                         if at - trace.FOUR_HOURS < seen_at <= at]
        latest_event = max(recent_events, key=lambda event: event["open_ms"]) if recent_events else None
        chosen_fraction = core_fraction
        if core_policy == "trace_adaptive":
            if latest_event and latest_event["trace_regime"] in {
                    "LEVERAGED_RISE", "SPOT_BUY_IMPULSE"}:
                chosen_fraction = 1.0
            elif latest_event and latest_event["trace_regime"] == "DELEVERAGING_RISE_CANDIDATE":
                chosen_fraction = 1.0
            else:
                chosen_fraction = 0.0
        candidate_for_core = (not lot.get("is_core", False)
                              and lot["tranche"] < 2 and lot["stage"] >= 2
                              and price > cost_line)
        decision_record = None
        if core_policy == "trace_adaptive" and candidate_for_core:
            decision_record = {
                "at_ms": at, "tranche": lot["kind"], "entry": lot["entry"],
                "chosen_fraction": chosen_fraction,
                "decision": "retain" if chosen_fraction > 0 else "exit_all",
                "rejection_reason": None,
                "trace_regime": latest_event["trace_regime"] if latest_event else None,
                "trace_open_ms": latest_event["open_ms"] if latest_event else None,
                "trace_spot_buy_share": latest_event["spot_taker_buy_share"] if latest_event else None,
                "trace_oi_change_percent": latest_event["oi_change_percent"] if latest_event else None,
            }
            core_decisions.append(decision_record)
        eligible = (chosen_fraction > 0 and not lot.get("is_core", False)
                    and lot["tranche"] < 2 and lot["stage"] >= 2
                    and price > cost_line)
        if not eligible:
            if decision_record is not None and chosen_fraction <= 0:
                decision_record["rejection_reason"] = "trace_did_not_authorize_retention"
            close_lot(lot, price, at, reason)
            return
        structure_rows = [candidate_row for candidate_row in enriched
                          if at - trace.FOUR_HOURS < candidate_row["open_ms"] <= at]
        structure_stop = min(candidate_row["low"] for candidate_row in structure_rows) * (1 - FILL_COST)
        new_stop = max(cost_line, structure_stop)
        if current_low <= new_stop or new_stop >= price:
            if decision_record is not None:
                decision_record["decision"] = "exit_all"
                decision_record["rejection_reason"] = "new_core_stop_already_breached"
            close_lot(lot, price, at, reason)
            return
        retained = lot["quantity"] * chosen_fraction
        close_lot(lot, price, at, f"{reason}_reduce_to_core", lot["quantity"] - retained)
        old_stop = lot["stop"]
        lot["stop"] = new_stop
        lot["is_core"] = True
        lot["last_stop_review_ms"] = at
        lot["next_stop_review_ms"] = at + stop_review_cycle_ms
        core_conversions.append({"at_ms": at, "tranche": lot["kind"],
                                 "entry": lot["entry"], "retained_fraction": chosen_fraction,
                                 "core_policy": core_policy,
                                 "trace_regime": latest_event["trace_regime"] if latest_event else None,
                                 "trace_open_ms": latest_event["open_ms"] if latest_event else None,
                                 "trace_spot_buy_share": latest_event["spot_taker_buy_share"] if latest_event else None,
                                 "trace_oi_change_percent": latest_event["oi_change_percent"] if latest_event else None,
                                 "old_stop": old_stop, "new_stop": new_stop,
                                 "retained_quantity": retained})

    def open_lot(risk_budget, price, stop, at, tranche):
        nonlocal wallet, current_campaign
        distance = price - stop
        if risk_budget <= 0 or distance <= 0:
            return False
        e = equity(price)
        current = sum(l["quantity"] for l in lots) * price
        risk_notional = risk_budget / (distance / price + 2 * FILL_COST)
        margin_headroom = max(0.0, e * leverage * .95 - current)
        notional = min(risk_notional, margin_headroom)
        if notional <= 0:
            return False
        qty, fee = notional / price, notional * FILL_COST
        if not lots:
            current_campaign = {"campaign": len(campaigns) + 1, "start_ms": at,
                                "start_price": price,
                                "start_equity": equity(price), "peak_equity": equity(price),
                                "minimum_stop_floor": equity(price),
                                "self_funded_at_ms": None,
                                "minimum_floor_after_self_funded": None,
                                "entries": 0}
        wallet -= fee
        kind = chr(65 + min(tranche, 25))
        lots.append({"kind": kind, "tranche": tranche, "entry_ms": at,
                     "entry": price, "quantity": qty, "stop": stop,
                     "stage": 0, "entry_fee": fee,
                     "allocated_risk_budget": risk_budget,
                     "is_core": False,
                     "last_stop_review_ms": at,
                     "next_stop_review_ms": (at + stop_review_cycle_ms
                                             if stop_review_cycle_ms else None)})
        fills.append({"at_ms": at, "action": "BUY_LONG", "tranche": kind,
                      "price": price, "notional": notional, "quantity": qty,
                      "stop": stop, "fee": fee,
                      "reason": "capital_risk_A_B_C" if tranche < 3 else "locked_profit_funded_D_plus"})
        current_campaign["entries"] += 1
        return True

    for i, row in enumerate(enriched):
        if row["open_ms"] < trade_start_ms:
            continue
        at, price = row["open_ms"], row["open"]
        ctx = contexts[i - 1] if i else None
        trend_ended_now = False

        if lots and ctx and ctx["completed_4h_open_ms"] != last_4h:
            if (trend_end_retrace is not None and best_4h_close is not None
                    and ctx["completed_4h_close"] <= best_4h_close * (1 - trend_end_retrace)):
                for wave_lot in sorted(lots.copy(), key=lambda item: item["entry"], reverse=True):
                    convert_or_close(wave_lot, price, at, "confirmed_4h_trend_end", row["low"])
                trend_ended_now = True
            best_4h_close = max(best_4h_close or ctx["completed_4h_close"],
                                ctx["completed_4h_close"])
            last_4h = ctx["completed_4h_open_ms"]

        if trend_ended_now:
            pending_entry = None
        if pending_entry:
            if lots and all(lot.get("is_core", False) for lot in lots):
                next_tranche = 0
            stop = pending_entry["zone_low"] * (1 - FILL_COST)
            locked, open_risk = risk_ledger(lots)
            if next_tranche < 3:
                budget = equity(price) * INITIAL_RISK_FRACTION
            else:
                reserved = 0.0
                if d_plus_entry_policy in {"risk_isolated_grid", "web_reclaim", "up_web"}:
                    reserved = sum(lot.get("allocated_risk_budget", 0.0) for lot in lots
                                   if lot["tranche"] >= 3 and lot["stage"] < 2)
                available_profit_budget = max(0.0, locked - open_risk - reserved)
                budget_fraction = 1.0
                if d_plus_entry_policy == "pivot_ladder":
                    score = pending_entry["strength_score"]
                    budget_fraction = .25 if score <= 2 else .50 if score == 3 else .75
                    if pending_entry["spot_buy_share"] >= .55:
                        budget_fraction = min(1.0, budget_fraction + .25)
                elif d_plus_entry_policy == "risk_isolated_grid":
                    score = pending_entry["strength_score"]
                    share = pending_entry["spot_buy_share"]
                    regime = pending_entry["trace_regime"]
                    if regime == "DELEVERAGING_RISE_CANDIDATE":
                        budget_fraction = .20
                    elif score >= 4 and share >= .60:
                        budget_fraction = .60
                    elif score >= 3 and share >= .55:
                        budget_fraction = .40
                    else:
                        budget_fraction = .20
                    if (current_campaign and pending_entry["pivot_price"]
                            >= current_campaign["start_price"] * 1.15):
                        budget_fraction *= .50
                elif d_plus_entry_policy in {"web_reclaim", "up_web"}:
                    budget_fraction = web_risk_fraction
                budget = available_profit_budget * budget_fraction
            if (not lots or equity(price) > wallet) and open_lot(
                    budget, price, stop, at, next_tranche):
                last_add_pivot_price = pending_entry["pivot_price"]
                last_add_pivot_ms = pending_entry["signal_ms"]
                next_tranche += 1
        pending_entry = None

        for lot in sorted(lots.copy(), key=lambda item: item["entry"], reverse=True):
            if row["low"] <= lot["stop"]:
                convert_or_close(lot, min(price, lot["stop"]), at,
                                 "independent_trace_stop", row["low"])

        adverse_equity = equity(row["low"])
        adverse_notional = sum(l["quantity"] for l in lots) * row["low"]
        min_free_margin = min(min_free_margin, adverse_equity - adverse_notional / leverage)
        max_dd = max(max_dd, 1 - adverse_equity / peak)
        close_equity = equity(row["close"])
        peak = max(peak, close_equity)
        max_dd = max(max_dd, 1 - close_equity / peak)
        max_profit_giveback = max(max_profit_giveback, peak - close_equity)
        max_notional = max(max_notional, sum(l["quantity"] for l in lots) * row["close"])

        event = events.get(at)
        bullish_trace = (event and event["return_percent"] > 0
                         and event["strength_score"] >= 3)
        if bullish_trace and stop_review_cycle_ms is None:
            if cluster is None or at - cluster["last_ms"] > trace_zone_quiet_ms:
                cluster = {"last_ms": at, "low": row["low"]}
            else:
                cluster["last_ms"] = at
                cluster["low"] = min(cluster["low"], row["low"])
        if (stop_review_cycle_ms is None and cluster is not None
                and at - cluster["last_ms"] >= trace_zone_quiet_ms):
            zone = cluster
            cluster = None
            for lot in lots:
                if zone["last_ms"] > lot["entry_ms"]:
                    native.apply_confirmed_zone(lot, zone["low"])

        if stop_review_cycle_ms is not None:
            for lot in lots:
                if at < lot["next_stop_review_ms"]:
                    continue
                window_start = lot["last_stop_review_ms"]
                supportive = [seen_at for seen_at, seen_event in events.items()
                              if window_start < seen_at <= at
                              and seen_event["return_percent"] > 0
                              and seen_event["trace_regime"] in {
                                  "LEVERAGED_RISE", "SPOT_BUY_IMPULSE",
                                  "DELEVERAGING_RISE_CANDIDATE"}]
                old_stop = lot["stop"]
                candidate = None
                latest_support = max(supportive) if supportive else None
                if latest_support is not None:
                    structure_rows = [candidate_row for candidate_row in enriched
                                      if latest_support <= candidate_row["open_ms"] <= at]
                    candidate = min(candidate_row["low"] for candidate_row in structure_rows)
                    native.apply_confirmed_zone(lot, candidate)
                stop_reviews.append({
                    "at_ms": at, "tranche": lot["kind"],
                    "window_start_ms": window_start,
                    "cycle_hours": stop_review_cycle_ms / 3_600_000,
                    "latest_support_trace_ms": latest_support,
                    "candidate_structure_low": candidate,
                    "old_stop": old_stop, "new_stop": lot["stop"],
                    "advanced": lot["stop"] > old_stop,
                    "stage_after_review": lot["stage"],
                })
                lot["last_stop_review_ms"] = at
                while lot["next_stop_review_ms"] <= at:
                    lot["next_stop_review_ms"] += stop_review_cycle_ms

        locked, open_risk = risk_ledger(lots)
        floor = stop_floor()
        min_floor = min(min_floor, floor)
        max_locked = max(max_locked, locked)
        max_open_risk = max(max_open_risk, open_risk)
        if self_funded_at_ms is None and locked > open_risk and floor >= initial_equity:
            self_funded_at_ms = at
        if self_funded_at_ms is not None:
            minimum_floor_after_self_funded = (floor if minimum_floor_after_self_funded is None
                                               else min(minimum_floor_after_self_funded, floor))
        ledger.append({"open_ms": at, "equity": close_equity, "peak_equity": peak,
                       "locked_profit": locked, "open_stop_risk": open_risk,
                       "stop_floor_equity": floor, "open_lots": len(lots)})
        if current_campaign is not None:
            current_campaign["peak_equity"] = max(current_campaign["peak_equity"], close_equity)
            current_campaign["minimum_stop_floor"] = min(current_campaign["minimum_stop_floor"], floor)
            if (current_campaign["self_funded_at_ms"] is None and locked > open_risk
                    and floor >= current_campaign["start_equity"]):
                current_campaign["self_funded_at_ms"] = at
            if current_campaign["self_funded_at_ms"] is not None:
                value = current_campaign["minimum_floor_after_self_funded"]
                current_campaign["minimum_floor_after_self_funded"] = floor if value is None else min(value, floor)
        if current_campaign is not None and not lots:
            current_campaign.update({"end_ms": at, "end_equity": wallet,
                                     "return_percent": (wallet / current_campaign["start_equity"] - 1) * 100,
                                     "profit_giveback": current_campaign["peak_equity"] - wallet,
                                     "principal_safe_after_self_funded": (
                                         current_campaign["minimum_floor_after_self_funded"] is not None
                                         and current_campaign["minimum_floor_after_self_funded"]
                                         >= current_campaign["start_equity"])})
            campaigns.append(current_campaign)
            current_campaign = None

        strict_signal = (event and ctx and ctx["return4h"] > 0
                        and event["strength_score"] >= 3
                        and event["trace_regime"] in {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE"})
        strict_entry = strict_signal and (next_tranche < 3 or d_plus_entry_policy == "strict")
        ladder_entry = (d_plus_entry_policy in {"pivot_ladder", "risk_isolated_grid"}
                        and next_tranche >= 3
                        and event and ctx and ctx["return4h"] > 0
                        and event["strength_score"] >= 2
                        and event["trace_regime"] in {
                            "LEVERAGED_RISE", "SPOT_BUY_IMPULSE",
                            "DELEVERAGING_RISE_CANDIDATE"}
                        and (last_add_pivot_price is None or row["close"] > last_add_pivot_price)
                        and (last_add_pivot_ms is None or at - last_add_pivot_ms >= 3_600_000))
        if ladder_entry and d_plus_entry_policy == "risk_isolated_grid":
            prior_adds = [lot for lot in lots if lot["tranche"] >= 3]
            ladder_entry = not prior_adds or max(prior_adds, key=lambda lot: lot["entry_ms"])["stage"] >= 1
        web_entry = (d_plus_entry_policy == "web_reclaim" and next_tranche >= 3
                     and at in web_reclaims and ctx and ctx["return4h"] > 0)
        web_sequence = web_reclaims.get(at)
        if web_entry:
            support = web_sequence["attack_low"] * (1 - FILL_COST)
            risk_distance = max(1e-12, row["close"] - support)
            resistance = web_sequence["prior_resistance"]
            reward_risk = ((resistance - row["close"]) / risk_distance
                           if resistance > row["close"] else None)
            web_entry = reward_risk is None or reward_risk >= 1.0
        up_web_entry = (d_plus_entry_policy == "up_web" and next_tranche >= 3
                        and at in up_web_acceptances and ctx and ctx["return4h"] > 0)
        if strict_entry or ladder_entry or web_entry or up_web_entry:
            signal_event = event
            if web_entry:
                signal_event = events[web_reclaims[at]["end_ms"]]
            elif up_web_entry:
                up_sequence = up_web_acceptances[at]
                signal_event = {"strength_score": up_sequence["strength_score"],
                                "spot_taker_buy_share": up_sequence["spot_buy_share"],
                                "trace_regime": up_sequence["trace_regime"]}
            zone_low = (web_sequence["attack_low"] if web_entry else
                        up_web_acceptances[at]["support"] if up_web_entry else
                        min(r["low"] for r in enriched[max(0, i - 3):i + 1]))
            pending_entry = {"zone_low": zone_low}
            pending_entry.update({"strength_score": signal_event["strength_score"],
                                  "spot_buy_share": signal_event["spot_taker_buy_share"],
                                  "trace_regime": signal_event["trace_regime"],
                                  "pivot_price": row["close"], "signal_ms": at})
        if not lots:
            next_tranche, best_4h_close, last_4h = 0, None, None
            last_add_pivot_price, last_add_pivot_ms = None, None

    if lots:
        close_all(enriched[-1]["close"], enriched[-1]["open_ms"] + trace.STEP,
                  "end_of_test")
        if current_campaign is not None:
            current_campaign.update({"end_ms": enriched[-1]["open_ms"] + trace.STEP,
                                     "end_equity": wallet,
                                     "return_percent": (wallet / current_campaign["start_equity"] - 1) * 100,
                                     "profit_giveback": current_campaign["peak_equity"] - wallet,
                                     "principal_safe_after_self_funded": (
                                         current_campaign["minimum_floor_after_self_funded"] is not None
                                         and current_campaign["minimum_floor_after_self_funded"]
                                         >= current_campaign["start_equity"])})
            campaigns.append(current_campaign)
    return {"leverage": leverage, "trend_end_retrace": trend_end_retrace,
            "trace_zone_quiet_ms": trace_zone_quiet_ms,
            "stop_review_cycle_ms": stop_review_cycle_ms,
            "core_fraction": core_fraction,
            "core_policy": core_policy,
            "d_plus_entry_policy": d_plus_entry_policy,
            "web_risk_fraction": web_risk_fraction,
            "web_sequences": [sequence for sequence in web_sequences
                              if sequence["end_ms"] >= trade_start_ms],
            "up_web_sequences": [sequence for sequence in up_web_sequences
                                 if sequence["end_ms"] >= trade_start_ms],
            "initial_equity": initial_equity,
            "final_equity": wallet, "net_return_percent": (wallet / initial_equity - 1) * 100,
            "maximum_intrabar_drawdown_percent": max_dd * 100,
            "maximum_profit_giveback_usdt": max_profit_giveback,
            "maximum_open_notional": max_notional, "minimum_free_margin": min_free_margin,
            "minimum_stop_floor_equity": min_floor, "maximum_locked_profit": max_locked,
            "maximum_open_stop_risk": max_open_risk,
            "peak_equity": peak, "final_profit_giveback_usdt": peak - wallet,
            "self_funded_at_ms": self_funded_at_ms,
            "minimum_floor_after_self_funded": minimum_floor_after_self_funded,
            "principal_safe_after_self_funded": (minimum_floor_after_self_funded is not None
                                                  and minimum_floor_after_self_funded >= initial_equity),
            "campaign_count": len(campaigns),
            "self_funded_campaigns": sum(c["self_funded_at_ms"] is not None for c in campaigns),
            "principal_safe_self_funded_campaigns": sum(
                c["principal_safe_after_self_funded"] for c in campaigns),
            "entries": sum(f["action"] == "BUY_LONG" for f in fills),
            "D_plus_entries": sum(f.get("reason") == "locked_profit_funded_D_plus" for f in fills),
            "cost": sum(f["fee"] for f in fills), "fills": fills,
            "closed_trades": closed, "campaigns": campaigns,
            "stop_reviews": stop_reviews, "core_conversions": core_conversions,
            "core_decisions": core_decisions,
            "ledger_15m": ledger}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--data", type=Path, required=True)
    p.add_argument("--start", required=True); p.add_argument("--end", required=True)
    p.add_argument("--output", type=Path, required=True)
    a = p.parse_args()
    rows, manifest = trace.load_verified(a.data)
    start, end = trace.parse_ms(a.start), trace.parse_ms(a.end)
    selected = [r for r in rows if start - 15 * 86_400_000 <= r["open_ms"] < end]
    results = [run(selected, leverage=FIXED_LEVERAGE, trade_start_ms=start)]
    report = {"protocol": "market-trace-profit-funded-roll-v2-fixed-10x",
              "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"],
              "source_dataset_sha256": manifest["data_sha256"],
              "start": a.start, "end_exclusive": a.end,
              "rules": {"A_B_C_each_risk_fraction": INITIAL_RISK_FRACTION,
                        "fixed_leverage": FIXED_LEVERAGE,
                        "D_plus_budget": "max(0, locked_profit-open_stop_risk)",
                        "per_lot_trace_stops": True, "atr_used": False,
                        "execution_delay_bars": 1, "fill_cost_each_side": FILL_COST},
              "results": results, "automatic_promotion": False,
              "position_permission": False, "order_permission": False}
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(json.dumps([{k: v for k, v in r.items()
                       if k not in {"fills", "closed_trades", "campaigns", "stop_reviews", "core_conversions", "core_decisions", "ledger_15m"}}
                      for r in results]))


if __name__ == "__main__":
    main()
