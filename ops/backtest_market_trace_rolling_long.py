#!/usr/bin/env python3
"""PAPER comparison of per-lot rolling stops under 5x/10x/20x margin caps."""

from __future__ import annotations

import argparse
import json
from datetime import datetime, timedelta, timezone
from pathlib import Path

import analyze_market_trace_cycles as trace
import backtest_market_trace_dynamic_long as base


FILL_COST = .0015
STRUCTURE_RISK = .10
CAMPAIGN_DRAWDOWN = .10
BEIJING = timezone(timedelta(hours=8))


def rolling_stop(old_stop, best_price, atr4h, entry):
    """A long stop only rises; after crossing cost it becomes locked profit."""
    candidate = best_price - 2 * atr4h
    return max(old_stop, candidate)


def advance_stop(lot, *, atr4h, event, scheme):
    """Advance at most one pre-break-even state per completed 15m bar."""
    if scheme == "control_hold":
        return lot["stop"]
    if scheme == "control_immediate_atr_2":
        return rolling_stop(lot["stop"], lot["best"], atr4h, lot["entry"])
    r_value = lot["initial_risk"]
    mfe = (lot["best"] - lot["entry"]) / r_value
    cost_line = lot["entry"] * (1 + 2 * FILL_COST)
    if lot["stage"] == 0 and mfe >= .75:
        lot["stage"] = 1
        return max(lot["stop"], lot["entry"] - .5 * r_value)
    if lot["stage"] == 1 and mfe >= 1.25:
        lot["stage"] = 2
        return max(lot["stop"], cost_line)
    if lot["stage"] == 2 and mfe >= 2.0:
        lot["stage"] = 3
        return max(lot["stop"], lot["entry"] + .5 * r_value)
    if lot["stage"] < 3:
        return lot["stop"]
    if scheme == "r_ladder_a2":
        locked_r = max(.5, int(mfe) - 1.5)
        return max(lot["stop"], lot["entry"] + locked_r * r_value)
    if scheme.startswith("atr_after_2r_"):
        multiple = float(scheme.rsplit("_", 1)[1])
        return max(lot["stop"], lot["best"] - multiple * atr4h)
    if scheme == "mfe_lock_40":
        return max(lot["stop"], cost_line + .40 * max(0.0, lot["best"] - cost_line))
    if scheme == "trace_adaptive":
        regime = event["trace_regime"] if event else "NONE"
        if regime in {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE"} and event["strength_score"] >= 3:
            multiple = 1.5
        elif regime in {"BEARISH_BUILD_CANDIDATE", "SPOT_SELL_IMPULSE"}:
            multiple = .75
        elif regime in {"DELEVERAGING_RISE_CANDIDATE", "HIGH_TURNOVER_MIXED"}:
            multiple = 1.0
        else:
            multiple = 1.25
        return max(lot["stop"], lot["best"] - multiple * atr4h)
    raise ValueError(f"unknown stop scheme: {scheme}")


def risk_budget(equity, lots):
    locked = sum(max(0.0, lot["stop"] - lot["entry"]) * lot["quantity"] for lot in lots)
    open_risk = sum(max(0.0, lot["entry"] - lot["stop"]) * lot["quantity"] for lot in lots)
    return max(0.0, equity * STRUCTURE_RISK + locked - open_risk), locked, open_risk


def run(rows, *, leverage, trade_start_ms, scheme="control_immediate_atr_2",
        initial_equity=1000.0):
    enriched = trace.enrich(rows)
    contexts = base.contexts(enriched)
    events = {e["open_ms"]: e for e in trace.event_points(enriched)}
    wallet = peak = initial_equity
    lots, fills, closed = [], [], []
    pending_signal, pending_allowed = 0, None
    next_tranche = 0
    breach_active = False
    best_4h_close = None
    last_4h = None
    max_drawdown = max_notional = max_effective_leverage = 0.0
    min_free_margin = initial_equity
    maximum_mfe_r = 0.0
    stage_transitions = {"S0_to_S1": 0, "S1_to_S2": 0, "S2_to_S3": 0}

    def equity(price):
        return wallet + sum((price - lot["entry"]) * lot["quantity"] for lot in lots)

    def close_lot(lot, quantity, price, at, reason):
        nonlocal wallet
        quantity = min(quantity, lot["quantity"])
        if quantity <= 0:
            return
        gross = (price - lot["entry"]) * quantity
        fee = price * quantity * FILL_COST
        entry_fee = lot["entry"] * quantity * FILL_COST
        wallet += gross - fee
        lot["quantity"] -= quantity
        closed.append({"tranche": lot["kind"], "entry_ms": lot["entry_ms"],
                       "exit_ms": at, "entry": lot["entry"], "exit": price,
                       "quantity": quantity, "net_pnl": gross - entry_fee - fee,
                       "reason": reason})
        fills.append({"at_ms": at, "action": "SELL_LONG", "tranche": lot["kind"],
                      "price": price, "quantity": quantity, "fee": fee, "reason": reason})
        if lot["quantity"] <= 1e-12:
            lots.remove(lot)

    def close_all(price, at, reason):
        for lot in reversed(lots.copy()):
            close_lot(lot, lot["quantity"], price, at, reason)

    def open_lot(notional, price, stop, at, tranche):
        nonlocal wallet
        if notional <= 0:
            return
        quantity, fee = notional / price, notional * FILL_COST
        wallet -= fee
        kind = chr(65 + min(tranche, 25))
        lots.append({"kind": kind, "tranche": tranche, "entry_ms": at,
                     "entry": price, "quantity": quantity, "stop": stop,
                     "best": price, "initial_risk": price - stop, "stage": 0})
        fills.append({"at_ms": at, "action": "BUY_LONG", "tranche": kind,
                      "price": price, "notional": notional, "quantity": quantity,
                      "fee": fee, "stop": stop,
                      "reason": "initial_A" if tranche == 0 else "floating_profit_add"})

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

        if pending_allowed is not None and lots and scheme != "control_hold":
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

        if pending_signal == 1 and ctx:
            e = equity(price)
            shock = 2 * ctx["atr4h"] / price + FILL_COST
            allowed_by_drawdown = max(0.0, e - peak * (1 - CAMPAIGN_DRAWDOWN)) / shock
            current_notional = sum(l["quantity"] for l in lots) * price
            stop = min(ctx["support"] * (1 - FILL_COST), price - ctx["atr4h"])
            budget, _, _ = risk_budget(e, lots)
            risk_cap = budget / ((price - stop) / price) if stop < price else 0.0
            leverage_cap = max(0.0, e * leverage * .95 - current_notional)
            requested = min(max(0.0, allowed_by_drawdown - current_notional),
                            risk_cap, leverage_cap)
            if not lots:
                open_lot(requested, price, stop, at, 0)
                next_tranche = 1
            elif equity(price) > wallet:
                open_lot(requested, price, stop, at, next_tranche)
                if requested > 0:
                    next_tranche += 1
        pending_signal = 0

        for lot in lots.copy():
            if row["low"] <= lot["stop"]:
                close_lot(lot, lot["quantity"], min(price, lot["stop"]), at,
                          "independent_rolling_stop")

        adverse_equity = equity(row["low"])
        adverse_notional = sum(l["quantity"] for l in lots) * row["low"]
        min_free_margin = min(min_free_margin, adverse_equity - adverse_notional / leverage)
        max_drawdown = max(max_drawdown, 1 - adverse_equity / peak)
        close_equity = equity(row["close"])
        peak = max(peak, close_equity)
        max_drawdown = max(max_drawdown, 1 - close_equity / peak)
        close_notional = sum(l["quantity"] for l in lots) * row["close"]
        max_notional = max(max_notional, close_notional)
        max_effective_leverage = max(max_effective_leverage,
                                     close_notional / close_equity if close_equity > 0 else float("inf"))

        if lots and contexts[i]:
            for lot in lots:
                lot["best"] = max(lot["best"], row["high"])
                maximum_mfe_r = max(
                    maximum_mfe_r,
                    (lot["best"] - lot["entry"]) / lot["initial_risk"])
                old_stage = lot["stage"]
                lot["stop"] = advance_stop(
                    lot, atr4h=contexts[i]["atr4h"], event=events.get(at), scheme=scheme)
                if lot["stage"] > old_stage:
                    stage_transitions[f"S{old_stage}_to_S{lot['stage']}"] += 1
            shock = 2 * contexts[i]["atr4h"] / row["close"] + FILL_COST
            pending_allowed = (None if scheme == "control_hold" else
                               max(0.0, close_equity - peak * (1 - CAMPAIGN_DRAWDOWN)) / shock)
        else:
            next_tranche, breach_active, best_4h_close, last_4h = 0, False, None, None
        pending_signal = 1 if base.event_signal(events.get(at), contexts[i]) == 1 else 0

    if lots:
        close_all(enriched[-1]["close"], enriched[-1]["open_ms"] + trace.STEP,
                  "end_of_test")
    total_cost = sum(f["fee"] for f in fills)
    locked_stop_events = sum(t["reason"] == "independent_rolling_stop"
                             and t["exit"] > t["entry"] * (1 + 2 * FILL_COST) for t in closed)
    return {"scheme": scheme, "leverage_cap": leverage, "initial_equity": initial_equity,
            "final_equity": wallet, "net_return_percent": (wallet / initial_equity - 1) * 100,
            "maximum_intrabar_drawdown_percent": max_drawdown * 100,
            "maximum_open_notional": max_notional,
            "maximum_effective_leverage": max_effective_leverage,
            "minimum_free_margin": min_free_margin,
            "total_cost": total_cost, "entries": sum(f["action"] == "BUY_LONG" for f in fills),
            "floating_profit_additions": sum(f.get("reason") == "floating_profit_add" for f in fills),
            "profitable_rolling_stop_exits": locked_stop_events,
            "maximum_mfe_r": maximum_mfe_r,
            "stage_transitions": stage_transitions,
            "fills": fills, "closed_trades": closed}


def stamp(ms):
    return datetime.fromtimestamp(ms / 1000, timezone.utc).astimezone(BEIJING).strftime("%m-%d %H:%M")


def render(report):
    lines = ["# ETHUSDT 逐仓滚动止盈与波动率杠杆对比", "",
             "**PAPER_RESEARCH；同一市场痕迹趋势，不授予订单权限。**", "",
             "| 杠杆上限 | 期末权益 | 收益率 | 最大回撤 | 最大名义仓位 | 最大实际杠杆 | 最低可用保证金 | 浮盈加仓 | 止盈退出 | 成本 |",
             "| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"]
    for r in report["results"]:
        lines.append(f"| {r['leverage_cap']}× | {r['final_equity']:.2f}U | {r['net_return_percent']:+.2f}% | "
                     f"{r['maximum_intrabar_drawdown_percent']:.2f}% | {r['maximum_open_notional']:.2f}U | "
                     f"{r['maximum_effective_leverage']:.2f}× | {r['minimum_free_margin']:.2f}U | "
                     f"{r['floating_profit_additions']} | {r['profitable_rolling_stop_exits']} | {r['total_cost']:.2f}U |")
    returns = {round(r["net_return_percent"], 10) for r in report["results"]}
    comparison = ("三档收益相同：波动率风险上限先约束了名义仓位，5倍已足够。"
                  if len(returns) == 1 else
                  f"最高收益档：{max(report['results'], key=lambda x: x['net_return_percent'])['leverage_cap']}×。")
    lines += ["", comparison, "",
              "滚动止损为每仓最高价减2倍已完成4小时ATR，且只能上移；越过入场价及往返成本后记为止盈。", "",
              "未模拟资金费率、维持保证金阶梯和真实强平价格；规则尚未经过独立样本外冻结。", ""]
    return "\n".join(lines)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--data", type=Path, required=True)
    p.add_argument("--start", required=True); p.add_argument("--end", required=True)
    p.add_argument("--json-output", type=Path, required=True)
    p.add_argument("--markdown-output", type=Path, required=True)
    a = p.parse_args()
    rows, manifest = trace.load_verified(a.data)
    start, end = trace.parse_ms(a.start), trace.parse_ms(a.end)
    selected = [r for r in rows if start - 15 * 86_400_000 <= r["open_ms"] < end]
    results = [run(selected, leverage=x, trade_start_ms=start) for x in (5, 10, 20)]
    report = {"protocol": "market-trace-per-lot-rolling-long-v1", "mode": "PAPER_RESEARCH",
              "symbol": manifest["symbol"], "source_dataset_sha256": manifest["data_sha256"],
              "start": a.start, "end_exclusive": a.end,
              "rules": {"structure_risk_fraction": STRUCTURE_RISK,
                        "campaign_drawdown_fraction": CAMPAIGN_DRAWDOWN,
                        "rolling_stop": "per-lot max(old stop, best price - 2x completed 4h ATR)",
                        "locked_profit_reused_as_risk_budget": True,
                        "reductions": "A 5%, B 10%, C 15%, +5pp per tranche per new breach",
                        "execution_delay": "one 15m bar", "fill_cost_each_side": FILL_COST},
              "results": results,
              "limitations": ["Funding, maintenance tiers and liquidation price are omitted.",
                              "Rules are not independently out-of-sample."],
              "automatic_promotion": False, "position_permission": False, "order_permission": False}
    a.json_output.parent.mkdir(parents=True, exist_ok=True)
    a.markdown_output.parent.mkdir(parents=True, exist_ok=True)
    a.json_output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    a.markdown_output.write_text(render(report), encoding="utf-8")
    print(json.dumps([{k: v for k, v in r.items() if k not in {"fills", "closed_trades"}} for r in results]))


if __name__ == "__main__":
    main()
