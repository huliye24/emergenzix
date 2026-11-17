#!/usr/bin/env python3
"""Costed PAPER backtest for causal market-trace dynamic long sizing."""

from __future__ import annotations

import argparse
import json
from datetime import datetime, timedelta, timezone
from pathlib import Path

import analyze_market_trace_cycles as trace


FILL_COST = .0015
RISK_FRACTION = .01
BEIJING = timezone(timedelta(hours=8))


def contexts(rows):
    bars = trace.four_hour_bars(rows)
    completed, result = [], []
    by_end = {b["open_ms"] + trace.FOUR_HOURS: b for b in bars}
    for row in rows:
        if row["open_ms"] in by_end:
            completed.append(by_end[row["open_ms"]])
        if len(completed) < 15:
            result.append(None)
            continue
        prior = completed[-15]["close"]
        true_ranges = []
        for bar in completed[-14:]:
            true_ranges.append(max(bar["high"] - bar["low"],
                                   abs(bar["high"] - prior), abs(bar["low"] - prior)))
            prior = bar["close"]
        result.append({"atr4h": sum(true_ranges) / 14,
                       "support": min(b["low"] for b in completed[-6:]),
                       "return4h": completed[-1]["close"] / completed[-2]["close"] - 1})
    return result


def event_signal(event, context):
    if not event or not context or event["strength_score"] < 3:
        return 0
    if event["trace_regime"] in {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE"} and context["return4h"] > 0:
        return 1
    if event["trace_regime"] in {"BEARISH_BUILD_CANDIDATE", "SPOT_SELL_IMPULSE"} and context["return4h"] < 0:
        return -1
    return 0


def run(rows, *, drawdown_target, trade_start_ms, initial_equity=1000.0):
    enriched = trace.enrich(rows)
    context = contexts(enriched)
    events = {e["open_ms"]: e for e in trace.event_points(enriched)}
    wallet = peak = initial_equity
    max_drawdown = max_notional = 0.0
    lots, fills, closed = [], [], []
    pending_signal, pending_target = 0, None

    def equity(price):
        return wallet + sum((price - lot["entry"]) * lot["quantity"] for lot in lots)

    def close_quantity(quantity, price, at, reason):
        nonlocal wallet
        remaining = quantity
        for lot in reversed(lots.copy()):
            take = min(remaining, lot["quantity"])
            if take <= 0:
                continue
            gross = (price - lot["entry"]) * take
            fee = price * take * FILL_COST
            wallet += gross - fee
            lot["quantity"] -= take
            entry_fee = lot["entry"] * take * FILL_COST
            closed.append({"entry_ms": lot["entry_ms"], "exit_ms": at,
                           "entry": lot["entry"], "exit": price, "quantity": take,
                           "net_pnl": gross - entry_fee - fee, "reason": reason})
            fills.append({"at_ms": at, "action": "SELL_LONG", "price": price,
                          "quantity": take, "fee": fee, "reason": reason})
            remaining -= take
            if lot["quantity"] <= 1e-12:
                lots.remove(lot)
            if remaining <= 1e-12:
                break

    def open_lot(notional, price, stop, at, reason):
        nonlocal wallet
        if notional <= 0:
            return
        quantity, fee = notional / price, notional * FILL_COST
        wallet -= fee
        lots.append({"entry_ms": at, "entry": price, "quantity": quantity, "stop": stop})
        fills.append({"at_ms": at, "action": "BUY_LONG", "price": price,
                      "quantity": quantity, "notional": notional, "fee": fee,
                      "stop": stop, "reason": reason})

    for i, row in enumerate(enriched):
        if row["open_ms"] < trade_start_ms:
            continue
        price, at = row["open"], row["open_ms"]
        ctx = context[i - 1] if i else None
        if pending_target is not None and lots:
            current = sum(l["quantity"] for l in lots) * price
            if current > pending_target:
                close_quantity((current - pending_target) / price, price, at,
                               "dynamic_drawdown_reduction")
        pending_target = None
        if pending_signal == -1 and lots:
            close_quantity(sum(l["quantity"] for l in lots), price, at,
                           "opposite_market_trace")
        elif pending_signal == 1 and ctx:
            e = equity(price)
            shock = 2 * ctx["atr4h"] / price + FILL_COST
            allowed = max(0.0, e - peak * (1 - drawdown_target)) / shock
            current = sum(l["quantity"] for l in lots) * price
            stop = min(ctx["support"] * (1 - FILL_COST), price - ctx["atr4h"])
            risk_cap = e * RISK_FRACTION / ((price - stop) / price)
            if not lots:
                open_lot(min(allowed, risk_cap), price, stop, at,
                         "initial_market_trace_long")
            elif equity(price) > wallet:
                open_lot(min(max(0.0, allowed - current), risk_cap), price, stop, at,
                         "profitable_same_direction_add")
        pending_signal = 0
        max_notional = max(max_notional, sum(l["quantity"] for l in lots) * price)

        for lot in lots.copy():
            if row["low"] <= lot["stop"]:
                close_quantity(lot["quantity"], min(price, lot["stop"]), at,
                               "structure_stop")
        adverse = equity(row["low"])
        max_drawdown = max(max_drawdown, 1 - adverse / peak)
        close_equity = equity(row["close"])
        peak = max(peak, close_equity)
        max_drawdown = max(max_drawdown, 1 - close_equity / peak)
        if lots and context[i]:
            shock = 2 * context[i]["atr4h"] / row["close"] + FILL_COST
            pending_target = max(0.0, close_equity - peak * (1 - drawdown_target)) / shock
        pending_signal = event_signal(events.get(at), context[i])

    if lots:
        close_quantity(sum(l["quantity"] for l in lots), enriched[-1]["close"],
                       enriched[-1]["open_ms"] + trace.STEP, "end_of_test")
    total_fees = sum(f["fee"] for f in fills)
    return {"drawdown_target": drawdown_target, "initial_equity": initial_equity,
            "final_equity": wallet, "net_return_percent": (wallet / initial_equity - 1) * 100,
            "maximum_intrabar_drawdown_percent": max_drawdown * 100,
            "maximum_open_notional": max_notional,
            "margin_at_5x": max_notional / 5, "margin_at_10x": max_notional / 10,
            "margin_at_20x": max_notional / 20, "total_fees_and_slippage": total_fees,
            "closed_lot_fragments": len(closed),
            "winning_fragment_fraction": sum(t["net_pnl"] > 0 for t in closed) / len(closed) if closed else 0,
            "long_entries": sum(f["action"] == "BUY_LONG" for f in fills),
            "profitable_additions": sum(f.get("reason") == "profitable_same_direction_add" for f in fills),
            "fills": fills, "closed_trades": closed}


def stamp(ms):
    return datetime.fromtimestamp(ms / 1000, timezone.utc).astimezone(BEIJING).strftime("%m-%d %H:%M")


def render(report):
    lines = ["# ETHUSDT 市场痕迹动态多仓回测", "",
             "**PAPER_RESEARCH；不是实盘收益或下单许可。**", "",
             "信号使用完成的15分钟K线并顺延15分钟成交；每笔结构止损风险为当时权益1%。", "",
             "| 战役回撤目标 | 期末权益 | 净收益 | 最大不利回撤 | 最大名义仓位 | 10倍所需保证金 | 加仓次数 | 成本 |",
             "| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"]
    for r in report["results"]:
        lines.append(f"| {r['drawdown_target']:.0%} | {r['final_equity']:.2f}U | {r['net_return_percent']:+.2f}% | "
                     f"{r['maximum_intrabar_drawdown_percent']:.2f}% | {r['maximum_open_notional']:.2f}U | "
                     f"{r['margin_at_10x']:.2f}U | {r['profitable_additions']} | {r['total_fees_and_slippage']:.2f}U |")
    main = report["results"][1]
    lines += ["", "## 10%回撤目标成交记录", "",
              "| 时间 | 动作 | 价格 | 名义/数量 | 原因 |", "| --- | --- | ---: | ---: | --- |"]
    for f in main["fills"]:
        size = f"{f['notional']:.2f}U" if "notional" in f else f"{f['quantity']:.6f} ETH"
        lines.append(f"| {stamp(f['at_ms'])} | {f['action']} | {f['price']:.2f} | {size} | {f['reason']} |")
    lines += ["", "## 限制", "",
              "未计资金费率和交易所强平阶梯；15分钟K线不能恢复K线内部成交顺序；信号规则是在该历史区间已可见后冻结，尚不是样本外结果。", ""]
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
    if len([r for r in rows if start <= r["open_ms"] < end]) != (end - start) // trace.STEP:
        raise ValueError("requested interval is incomplete")
    selected = [r for r in rows if start - 15 * 86_400_000 <= r["open_ms"] < end]
    results = [run(selected, drawdown_target=d, trade_start_ms=start) for d in (.05, .10, .15)]
    report = {"protocol": "market-trace-dynamic-long-backtest-v1", "mode": "PAPER_RESEARCH",
              "symbol": manifest["symbol"], "source_dataset_sha256": manifest["data_sha256"],
              "start": a.start, "end_exclusive": a.end,
              "rules": {"direction": "LONG_ONLY", "signal_execution_delay_bars": 1,
                        "risk_fraction_per_new_lot": RISK_FRACTION,
                        "shock": "2x completed 4h ATR / price + 0.15% buffer",
                        "structure_stop": "min(previous six completed 4h low - 0.15%, entry - 1x 4h ATR)",
                        "fill_cost_fraction_each_side": FILL_COST,
                        "add": "only with floating profit and a new same-direction market trace",
                        "reduce": "every 15m to high-water drawdown-derived allowed notional, newest lot first"},
              "results": results,
              "limitations": ["Funding and liquidation tiers are omitted.",
                              "Rules are not out-of-sample for this interval.",
                              "Intrabar event ordering is unknown."],
              "automatic_promotion": False, "position_permission": False, "order_permission": False}
    a.json_output.parent.mkdir(parents=True, exist_ok=True)
    a.markdown_output.parent.mkdir(parents=True, exist_ok=True)
    a.json_output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    a.markdown_output.write_text(render(report), encoding="utf-8")
    print(json.dumps([{k: v for k, v in r.items() if k not in {"fills", "closed_trades"}} for r in results]))


if __name__ == "__main__":
    main()
