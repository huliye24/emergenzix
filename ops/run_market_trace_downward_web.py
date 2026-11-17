#!/usr/bin/env python3
"""PAPER backtest of downward web breakdown and accepted-resistance short rolls."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import analyze_market_trace_cycles as trace
import backtest_market_trace_native_stops as native


COST = .0015


def short_stop_value(lot):
    return ((lot["entry"] - lot["stop"]) * lot["quantity"]
            - (lot["entry"] + lot["stop"]) * lot["quantity"] * COST)


def apply_short_zone(lot, zone_high):
    candidate = zone_high * (1 + COST)
    cost_line = lot["entry"] * (1 - 2 * COST)
    if candidate >= lot["stop"]:
        return False
    if lot["stage"] == 0:
        lot["stop"] = max(candidate, lot["entry"] * (1 + COST))
        lot["stage"] = 1
        return True
    if lot["stage"] == 1:
        if candidate >= cost_line:
            lot["stop"] = min(lot["stop"], max(candidate, lot["entry"] * (1 + COST)))
            return False
        lot["stop"] = min(lot["stop"], candidate, cost_line)
        lot["stage"] = 2
        return True
    lot["stop"] = min(lot["stop"], candidate)
    lot["stage"] += 1
    return True


def downward_web(rows, events):
    bearish = {"BEARISH_BUILD_CANDIDATE", "SPOT_SELL_IMPULSE",
               "LONG_LIQUIDATION_CANDIDATE"}
    recent, active, completed, accepted = [], None, [], {}
    for row in rows:
        at, event = row["open_ms"], events.get(row["open_ms"])
        if active is None:
            support = min((prior["low"] for prior in recent[-16:]), default=row["low"])
            if (event and event["trace_regime"] in bearish and event["return_percent"] < 0
                    and row["close"] <= support * 1.015):
                active = {"attack_ms": at, "support": support, "attack_price": row["open"],
                          "state": "DOWN_ATTACK", "breakdown_ms": None,
                          "post_breakdown_high": None, "strength_score": event["strength_score"],
                          "spot_buy_share": event["spot_taker_buy_share"],
                          "trace_regime": event["trace_regime"]}
                if row["close"] < support:
                    active.update(state="BREAKDOWN", breakdown_ms=at,
                                  post_breakdown_high=row["high"])
            recent.append(row); continue
        age = at - active["attack_ms"]
        if active["state"] == "DOWN_ATTACK":
            if row["close"] < active["support"]:
                active.update(state="BREAKDOWN", breakdown_ms=at,
                              post_breakdown_high=row["high"])
            elif row["close"] > active["attack_price"] * 1.01 or age > trace.FOUR_HOURS:
                active.update(outcome="DOWN_REJECTED", end_ms=at); completed.append(active); active = None
        elif active["state"] == "BREAKDOWN":
            active["post_breakdown_high"] = max(active["post_breakdown_high"], row["high"])
            if row["close"] > active["support"] * 1.005:
                active.update(outcome="FALSE_BREAK", end_ms=at); completed.append(active); active = None
            elif at - active["breakdown_ms"] >= 2 * trace.STEP:
                resistance = max(active["support"], active["post_breakdown_high"])
                active.update(outcome="ACCEPTED_RESISTANCE", end_ms=at,
                              resistance=resistance, acceptance_price=row["close"])
                completed.append(active); accepted[at] = active; active = None
        recent.append(row)
    return accepted, completed


def compound_risk_fraction(*, web_confirmed, web_multiplier):
    """Return per-entry equity risk; web confirms sizing, never entry permission."""
    return .10 * (web_multiplier if web_confirmed else 1.0)


def run(rows, *, trade_start_ms, risk_fraction, initial=1000.0,
        compound_web=False, web_multiplier=1.0, external_signal_times=None,
        margin_capacity_fraction=.95, retain_cross_stage_core=False,
        leverage_capacity=10):
    enriched = trace.enrich(rows)
    contexts = native.trend_contexts(enriched)
    events = {event["open_ms"]: event for event in trace.event_points(enriched)}
    accepts, sequences = downward_web(enriched, events)
    wallet = peak = initial
    lots, fills, closed, ledger = [], [], [], []
    pending = None; next_tranche = 0; best4 = stage_best4 = last4 = None
    max_dd = max_notional = 0.0; min_free = min_floor = initial
    exposed_bars = total_bars = 0
    core_retentions = web_break_trims = 0
    false_breaks = {sequence["end_ms"] for sequence in sequences
                    if sequence.get("outcome") == "FALSE_BREAK"}

    def equity(price):
        return wallet + sum((lot["entry"] - price) * lot["quantity"] for lot in lots)

    def risk_ledger():
        values = [short_stop_value(lot) for lot in lots]
        return sum(max(0.0, v) for v in values), sum(max(0.0, -v) for v in values)

    def floor():
        return wallet + sum((lot["entry"] - lot["stop"]) * lot["quantity"]
                            - lot["stop"] * lot["quantity"] * COST for lot in lots)

    def close(lot, price, at, reason):
        nonlocal wallet
        gross = (lot["entry"] - price) * lot["quantity"]
        fee = price * lot["quantity"] * COST
        wallet += gross - fee
        closed.append({"tranche": lot["kind"], "entry": lot["entry"], "exit": price,
                       "entry_ms": lot["entry_ms"], "exit_ms": at,
                       "quantity": lot["quantity"],
                       "net_pnl": gross - lot["entry_fee"] - fee, "reason": reason})
        fills.append({"at_ms": at, "action": "BUY_TO_CLOSE", "tranche": lot["kind"],
                      "price": price, "quantity": lot["quantity"], "fee": fee, "reason": reason})
        lots.remove(lot)

    def select_core(current_price, *, lock_if_profitable=False):
        eligible = [lot for lot in lots if short_stop_value(lot) > 0]
        if not eligible and lock_if_profitable:
            eligible = [lot for lot in lots
                        if (lot["entry"] - current_price) * lot["quantity"]
                        > (lot["entry"] + current_price) * lot["quantity"] * COST]
        if not eligible:
            return None
        core = min(eligible, key=lambda lot: lot["entry_ms"])
        if short_stop_value(core) <= 0:
            core["stop"] = min(core["stop"], core["entry"] * (1 - 2 * COST))
            core["stage"] = max(core["stage"], 2)
        return core

    def open_lot(budget, price, stop, at, tranche):
        nonlocal wallet
        distance = stop - price
        if budget <= 0 or distance <= 0: return False
        current = sum(lot["quantity"] for lot in lots) * price
        notional = min(budget / (distance / price + 2 * COST),
                       max(0.0, equity(price) * leverage_capacity
                           * margin_capacity_fraction - current))
        if notional <= 0: return False
        qty, fee = notional / price, notional * COST
        wallet -= fee
        kind = chr(65 + min(tranche, 25))
        lots.append({"kind": kind, "tranche": tranche, "entry": price, "stop": stop,
                     "quantity": qty, "entry_fee": fee, "entry_ms": at, "stage": 0,
                     "last_review": at, "next_review": at + trace.FOUR_HOURS,
                     "review_interval": trace.FOUR_HOURS, "is_core": False,
                     "allocated": budget})
        fills.append({"at_ms": at, "action": "SELL_SHORT", "tranche": kind,
                      "price": price, "notional": notional, "stop": stop, "fee": fee,
                      "reason": "capital_A_B_C" if tranche < 3 else "down_web_D_plus"})
        return True

    for i, row in enumerate(enriched):
        if row["open_ms"] < trade_start_ms: continue
        at, price = row["open_ms"], row["open"]
        ctx = contexts[i - 1] if i else None
        if lots and ctx and ctx["completed_4h_open_ms"] != last4:
            completed = ctx["completed_4h_close"]
            best4 = min(best4 if best4 is not None else completed, completed)
            stage_best4 = min(stage_best4 if stage_best4 is not None else completed, completed)
            if retain_cross_stage_core and completed >= best4 * 1.15:
                for lot in lots.copy(): close(lot, price, at, "major_trend_reversal")
            elif stage_best4 is not None and completed >= stage_best4 * 1.08:
                core = select_core(price, lock_if_profitable=True) if retain_cross_stage_core else None
                if core is not None:
                    core["is_core"] = True
                    core_retentions += 1
                for lot in sorted(lots.copy(), key=lambda item: item["entry"]):
                    if lot is not core:
                        close(lot, price, at, "stage_end_high_cost_exit")
                stage_best4 = completed
            last4 = ctx["completed_4h_open_ms"]
        if pending:
            locked, open_risk = risk_ledger()
            if compound_web:
                budget = equity(price) * compound_risk_fraction(
                    web_confirmed=pending.get("web_confirmed", False),
                    web_multiplier=web_multiplier)
            elif next_tranche < 3: budget = equity(price) * .10
            else:
                reserved = sum(lot["allocated"] for lot in lots if lot["tranche"] >= 3 and lot["stage"] < 2)
                budget = max(0.0, locked - open_risk - reserved) * risk_fraction
            if (not lots or equity(price) > wallet) and open_lot(
                    budget, price, pending["stop"], at, next_tranche):
                next_tranche += 1
        pending = None
        for lot in lots.copy():
            if row["high"] >= lot["stop"]:
                close(lot, max(price, lot["stop"]), at, "independent_trace_stop")
        if retain_cross_stage_core and at in false_breaks and len(lots) > 1:
            core = select_core(price)
            candidates = [lot for lot in lots if lot is not core]
            if candidates:
                close(max(candidates, key=lambda lot: lot["entry_ms"]),
                      price, at, "web_break_high_cost_exit")
                web_break_trims += 1
        adverse = equity(row["high"])
        notional = sum(lot["quantity"] for lot in lots) * row["high"]
        min_free = min(min_free, adverse - notional / leverage_capacity)
        max_dd = max(max_dd, 1 - adverse / peak)
        close_eq = equity(row["close"]); peak = max(peak, close_eq)
        total_bars += 1
        exposed_bars += bool(lots)
        max_dd = max(max_dd, 1 - close_eq / peak)
        max_notional = max(max_notional, sum(lot["quantity"] for lot in lots) * row["close"])
        for lot in lots:
            if at < lot["next_review"]: continue
            bearish_times = [seen for seen, event in events.items()
                             if lot["last_review"] < seen <= at
                             and event["return_percent"] < 0
                             and event["trace_regime"] in {"BEARISH_BUILD_CANDIDATE",
                                                           "SPOT_SELL_IMPULSE",
                                                           "LONG_LIQUIDATION_CANDIDATE"}]
            if bearish_times:
                latest = max(bearish_times)
                highs = [candidate["high"] for candidate in enriched
                         if latest <= candidate["open_ms"] <= at]
                apply_short_zone(lot, max(highs))
            lot["last_review"] = at; lot["next_review"] += lot.get(
                "review_interval", trace.FOUR_HOURS)
        if retain_cross_stage_core and not any(lot.get("is_core") for lot in lots):
            candidates = [lot for lot in lots if short_stop_value(lot) > 0]
            if candidates:
                core = min(candidates, key=lambda lot: lot["entry_ms"])
                core["is_core"] = True
                core["stop"] = core["entry"] * (1 - 2 * COST)
                core["review_interval"] = 6 * trace.FOUR_HOURS
                core["next_review"] = at + core["review_interval"]
                core_retentions += 1
        min_floor = min(min_floor, floor())
        ledger.append({"open_ms": at, "equity": close_eq, "stop_floor_equity": floor(),
                       "open_lots": len(lots)})
        event = events.get(at)
        external = external_signal_times is not None and at in external_signal_times
        strict = (event and ctx and ctx["return4h"] < 0 and event["strength_score"] >= 3
                  and event["trace_regime"] in {"BEARISH_BUILD_CANDIDATE", "SPOT_SELL_IMPULSE"})
        web = at in accepts and ctx and ctx["return4h"] < 0
        if compound_web and (strict or web or external):
            if web:
                stop = accepts[at]["resistance"] * (1+COST)
            else:
                stop = max(candidate["high"] for candidate in enriched[max(0, i-24):i+1]) * (1+COST)
            pending = {"stop": stop, "web_confirmed": bool(web)}
        elif strict and next_tranche < 3:
            pending = {"stop": max(candidate["high"] for candidate in enriched[max(0, i-3):i+1]) * (1+COST)}
        elif web:
            pending = {"stop": accepts[at]["resistance"] * (1+COST)}
        if not lots:
            next_tranche = 0; best4 = stage_best4 = last4 = None
    if lots:
        at = enriched[-1]["open_ms"] + trace.STEP
        for lot in lots.copy(): close(lot, enriched[-1]["close"], at, "end_of_test")
    return {"risk_fraction": risk_fraction, "initial_equity": initial,
            "final_equity": wallet, "net_return_percent": (wallet/initial-1)*100,
            "maximum_intrabar_drawdown_percent": max_dd*100,
            "peak_equity": peak, "final_profit_giveback_usdt": peak-wallet,
            "minimum_stop_floor_equity": min_floor, "minimum_free_margin": min_free,
            "maximum_open_notional": max_notional,
            "exposure_percent": 100 * exposed_bars / total_bars if total_bars else 0.0,
            "compound_web": compound_web, "web_multiplier": web_multiplier,
            "external_signal_count": len(external_signal_times or ()),
            "margin_capacity_fraction": margin_capacity_fraction,
            "leverage_capacity": leverage_capacity,
            "retain_cross_stage_core": retain_cross_stage_core,
            "core_retentions": core_retentions,
            "web_break_high_cost_exits": web_break_trims,
            "entries": sum(f["action"]=="SELL_SHORT" for f in fills),
            "D_plus_entries": sum(f.get("reason")=="down_web_D_plus" for f in fills),
            "cost": sum(f["fee"] for f in fills), "fills": fills,
            "closed_trades": closed,
            "web_sequences": [s for s in sequences if s["end_ms"] >= trade_start_ms],
            "ledger_15m": ledger}


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--data",type=Path,required=True); p.add_argument("--start",required=True)
    p.add_argument("--end",required=True); p.add_argument("--output",type=Path,required=True)
    a=p.parse_args(); rows,manifest=trace.load_verified(a.data)
    start,end=trace.parse_ms(a.start),trace.parse_ms(a.end)
    selected=[r for r in rows if start-15*86_400_000<=r["open_ms"]<end]
    results=[run(selected,trade_start_ms=start,risk_fraction=f) for f in (.10,.20,.30)]
    results.sort(key=lambda x:x["final_equity"],reverse=True)
    report={"protocol":"market-trace-downward-web-fixed-10x-v1","mode":"PAPER_RESEARCH",
            "symbol":manifest["symbol"],"source_dataset_sha256":manifest["data_sha256"],
            "start":a.start,"end_exclusive":a.end,"results":results,
            "automatic_promotion":False,"position_permission":False,"order_permission":False}
    a.output.parent.mkdir(parents=True,exist_ok=True)
    a.output.write_text(json.dumps(report,indent=2,sort_keys=True)+"\n",encoding="utf-8")
    hidden={"fills","closed_trades","web_sequences","ledger_15m"}
    print(json.dumps([{k:v for k,v in r.items() if k not in hidden} for r in results]))


if __name__=="__main__": main()
