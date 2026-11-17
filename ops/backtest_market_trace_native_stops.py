#!/usr/bin/env python3
"""No-ATR per-lot stops built only from causally confirmed market-trace zones."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import analyze_market_trace_cycles as trace


FILL_COST = .0015
RISK_FRACTION = .10
LEVERAGE_CAP = 10
CAMPAIGN_DRAWDOWN = .10
SCHEMES = ("T1_PRICE", "T2_SPOT", "T3_PRICE_OI", "T4_TWO_OF_THREE", "T5_HOLD")


def trend_contexts(rows):
    bars = trace.four_hour_bars(rows)
    completed, result = [], []
    by_end = {b["open_ms"] + trace.FOUR_HOURS: b for b in bars}
    for row in rows:
        if row["open_ms"] in by_end:
            completed.append(by_end[row["open_ms"]])
        result.append(None if len(completed) < 2 else {
            "return4h": completed[-1]["close"] / completed[-2]["close"] - 1,
            "completed_4h_close": completed[-1]["close"],
            "completed_4h_open_ms": completed[-1]["open_ms"],
        })
    return result


def qualifies(event, scheme):
    if not event or scheme == "T5_HOLD":
        return False
    price = event["return_percent"] > 0
    spot = (event["spot_taker_buy_share"] >= .55 or
            (price and event["spot_taker_buy_share"] < .50))
    oi = event["oi_change_percent"] >= .5
    if scheme == "T1_PRICE":
        return price
    if scheme == "T2_SPOT":
        return price and spot
    if scheme == "T3_PRICE_OI":
        return price and oi
    if scheme == "T4_TWO_OF_THREE":
        return sum((price, spot, oi)) >= 2
    raise ValueError(f"unknown scheme: {scheme}")


def apply_confirmed_zone(lot, zone_low):
    """Two distinct higher zones are required before crossing entry cost."""
    zone_stop = zone_low * (1 - FILL_COST)
    cost_line = lot["entry"] * (1 + 2 * FILL_COST)
    if zone_stop <= lot["stop"]:
        return False
    if lot["stage"] == 0:
        lot["stop"] = min(zone_stop, lot["entry"] * (1 - FILL_COST))
        lot["stage"] = 1
        return True
    if lot["stage"] == 1:
        if zone_stop <= cost_line:
            lot["stop"] = max(lot["stop"], min(zone_stop, lot["entry"] * (1 - FILL_COST)))
            return False
        lot["stop"] = max(lot["stop"], zone_stop, cost_line)
        lot["stage"] = 2
        return True
    lot["stop"] = max(lot["stop"], zone_stop)
    lot["stage"] += 1
    return True


def risk_budget(equity, lots):
    locked = sum(max(0.0, l["stop"] - l["entry"]) * l["quantity"] for l in lots)
    open_risk = sum(max(0.0, l["entry"] - l["stop"]) * l["quantity"] for l in lots)
    return max(0.0, equity * RISK_FRACTION + locked - open_risk)


def run(rows, *, scheme, trade_start_ms, initial_equity=1000.0):
    enriched = trace.enrich(rows)
    contexts = trend_contexts(enriched)
    event_map = {e["open_ms"]: e for e in trace.event_points(enriched)}
    wallet = peak = initial_equity
    lots, fills, closed = [], [], []
    pending_entry = None
    pending_allowed = None
    next_tranche = 0
    breach_active = False
    cluster = None
    confirmed_zones = []
    best_4h_close = None
    last_4h = None
    max_dd = max_notional = 0.0
    min_free_margin = initial_equity
    zone_transitions = 0

    def equity(price):
        return wallet + sum((price - l["entry"]) * l["quantity"] for l in lots)

    def close_lot(lot, qty, price, at, reason):
        nonlocal wallet
        qty = min(qty, lot["quantity"])
        if qty <= 0:
            return
        gross = (price - lot["entry"]) * qty
        exit_fee = price * qty * FILL_COST
        entry_fee = lot["entry"] * qty * FILL_COST
        wallet += gross - exit_fee
        lot["quantity"] -= qty
        closed.append({"tranche": lot["kind"], "entry_ms": lot["entry_ms"],
                       "exit_ms": at, "entry": lot["entry"], "exit": price,
                       "quantity": qty, "net_pnl": gross - entry_fee - exit_fee,
                       "reason": reason})
        fills.append({"at_ms": at, "action": "SELL_LONG", "tranche": lot["kind"],
                      "price": price, "quantity": qty, "fee": exit_fee, "reason": reason})
        if lot["quantity"] <= 1e-12:
            lots.remove(lot)

    def close_all(price, at, reason):
        for lot in reversed(lots.copy()):
            close_lot(lot, lot["quantity"], price, at, reason)

    def open_lot(notional, price, stop, at, tranche):
        nonlocal wallet
        if notional <= 0 or stop >= price:
            return False
        qty, fee = notional / price, notional * FILL_COST
        wallet -= fee
        kind = chr(65 + min(tranche, 25))
        lots.append({"kind": kind, "tranche": tranche, "entry_ms": at,
                     "entry": price, "quantity": qty, "stop": stop, "stage": 0})
        fills.append({"at_ms": at, "action": "BUY_LONG", "tranche": kind,
                      "price": price, "notional": notional, "quantity": qty,
                      "fee": fee, "stop": stop,
                      "reason": "initial_A" if tranche == 0 else "locked_profit_add"})
        return True

    for i, row in enumerate(enriched):
        if row["open_ms"] < trade_start_ms:
            continue
        at, price = row["open_ms"], row["open"]
        ctx = contexts[i - 1] if i else None

        if lots and ctx and ctx["completed_4h_open_ms"] != last_4h:
            if best_4h_close is not None and ctx["completed_4h_close"] <= best_4h_close * .97:
                close_all(price, at, "confirmed_4h_trend_end")
            best_4h_close = max(best_4h_close or ctx["completed_4h_close"],
                                ctx["completed_4h_close"])
            last_4h = ctx["completed_4h_open_ms"]

        if pending_allowed is not None and lots and scheme != "T5_HOLD":
            current = sum(l["quantity"] for l in lots) * price
            if current <= pending_allowed:
                breach_active = False
            elif not breach_active:
                for lot in reversed(lots.copy()):
                    fraction = min(.95, .05 * (lot["tranche"] + 1))
                    close_lot(lot, lot["quantity"] * fraction, price, at,
                              f"{lot['kind']}_drawdown_reduce_{fraction:.0%}")
                breach_active = True
        pending_allowed = None

        if pending_entry and ctx:
            e = equity(price)
            stop = pending_entry["zone_low"] * (1 - FILL_COST)
            distance = (price - stop) / price
            current = sum(l["quantity"] for l in lots) * price
            budget = risk_budget(e, lots)
            risk_cap = budget / distance if distance > 0 else 0.0
            leverage_cap = max(0.0, e * LEVERAGE_CAP * .95 - current)
            shock = max(2 * FILL_COST, distance)
            allowed = max(0.0, e - peak * (1 - CAMPAIGN_DRAWDOWN)) / shock
            can_add = (not lots or all(l["stage"] >= 2 for l in lots))
            requested = min(max(0.0, allowed - current), risk_cap, leverage_cap)
            if can_add and open_lot(requested, price, stop, at, next_tranche):
                next_tranche += 1
        pending_entry = None

        for lot in lots.copy():
            if row["low"] <= lot["stop"]:
                close_lot(lot, lot["quantity"], min(price, lot["stop"]), at,
                          "independent_trace_stop")

        adverse_equity = equity(row["low"])
        adverse_notional = sum(l["quantity"] for l in lots) * row["low"]
        min_free_margin = min(min_free_margin,
                              adverse_equity - adverse_notional / LEVERAGE_CAP)
        max_dd = max(max_dd, 1 - adverse_equity / peak)
        close_equity = equity(row["close"])
        peak = max(peak, close_equity)
        max_dd = max(max_dd, 1 - close_equity / peak)
        max_notional = max(max_notional, sum(l["quantity"] for l in lots) * row["close"])

        event = event_map.get(at)
        if qualifies(event, scheme):
            if cluster is None or at - cluster["last_ms"] > 3_600_000:
                if cluster is not None:
                    confirmed_zones.append(cluster)
                cluster = {"last_ms": at, "low": row["low"], "high": row["high"]}
            else:
                cluster["last_ms"] = at
                cluster["low"] = min(cluster["low"], row["low"])
                cluster["high"] = max(cluster["high"], row["high"])
        if cluster is not None and at - cluster["last_ms"] >= 3_600_000:
            confirmed_zones.append(cluster)
            zone = cluster
            cluster = None
            for lot in lots:
                if zone["last_ms"] > lot["entry_ms"] and apply_confirmed_zone(lot, zone["low"]):
                    zone_transitions += 1

        if lots:
            stops = [l["stop"] for l in lots if l["stop"] < row["close"]]
            shock = max(2 * FILL_COST,
                        (row["close"] - min(stops)) / row["close"] if stops else 2 * FILL_COST)
            pending_allowed = (None if scheme == "T5_HOLD" else
                               max(0.0, close_equity - peak * (1 - CAMPAIGN_DRAWDOWN)) / shock)
        else:
            next_tranche, breach_active, best_4h_close, last_4h = 0, False, None, None

        if event and ctx and ctx["return4h"] > 0 and event["strength_score"] >= 3 and event["trace_regime"] in {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE"}:
            zone_low = min(r["low"] for r in enriched[max(0, i - 3):i + 1])
            pending_entry = {"zone_low": zone_low}

    if lots:
        close_all(enriched[-1]["close"], enriched[-1]["open_ms"] + trace.STEP,
                  "end_of_test")
    return {"scheme": scheme, "initial_equity": initial_equity,
            "final_equity": wallet, "net_return_percent": (wallet / initial_equity - 1) * 100,
            "maximum_intrabar_drawdown_percent": max_dd * 100,
            "maximum_open_notional": max_notional, "minimum_free_margin": min_free_margin,
            "entries": sum(f["action"] == "BUY_LONG" for f in fills),
            "additions": sum(f.get("reason") == "locked_profit_add" for f in fills),
            "zone_transitions": zone_transitions,
            "cost": sum(f["fee"] for f in fills), "fills": fills, "closed_trades": closed}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--data", type=Path, required=True)
    p.add_argument("--start", required=True); p.add_argument("--end", required=True)
    p.add_argument("--output", type=Path, required=True)
    a = p.parse_args()
    rows, manifest = trace.load_verified(a.data)
    start, end = trace.parse_ms(a.start), trace.parse_ms(a.end)
    selected = [r for r in rows if start - 15 * 86_400_000 <= r["open_ms"] < end]
    results = [run(selected, scheme=s, trade_start_ms=start) for s in SCHEMES]
    report = {"protocol": "market-trace-native-stop-comparison-v1",
              "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"],
              "source_dataset_sha256": manifest["data_sha256"],
              "start": a.start, "end_exclusive": a.end, "results": results,
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False}
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(json.dumps([{k: v for k, v in r.items() if k not in {"fills", "closed_trades"}} for r in results]))


if __name__ == "__main__":
    main()
