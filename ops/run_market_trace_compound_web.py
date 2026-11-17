#!/usr/bin/env python3
"""PAPER comparison: continuous trace entries with web-confirmed risk scaling."""

from __future__ import annotations

import argparse
import json
import statistics
from pathlib import Path

import analyze_market_trace_cycles as trace
import run_market_trace_downward_web as down


def robust_z(values, value):
    median = statistics.median(values)
    mad = statistics.median(abs(item - median) for item in values)
    return (value - median) / (1.4826 * mad) if mad > 0 else 0.0


def continuous_trace_entries(rows, scan_start_ms, end_ms):
    """Causal OI/perp-sell trace scanner; return next-bar-plus-one execution times."""
    state = "WAIT_FOR_RESET"
    last_start = -1000
    executions = set()
    for index in range(100, len(rows) - 2):
        row = rows[index]
        if not scan_start_ms <= row["open_ms"] < end_ms:
            continue
        if any(item.get("oi_fallback_previous_5m", False)
               for item in rows[index - 4:index + 1]):
            continue
        delta15s = [rows[j]["oi_eth"] - rows[j - 1]["oi_eth"]
                    for j in range(index - 96, index)]
        delta15 = row["oi_eth"] - rows[index - 1]["oi_eth"]
        z15 = robust_z(delta15s, delta15)
        spot_sell_x = row["spot_sell_usdt"] / statistics.median(
            item["spot_sell_usdt"] for item in rows[index - 96:index])
        delta1hs = [rows[j]["oi_eth"] - rows[j - 4]["oi_eth"]
                    for j in range(index - 96, index)]
        delta1h = row["oi_eth"] - rows[index - 4]["oi_eth"]
        z1h = robust_z(delta1hs, delta1h)
        recent = rows[index - 3:index + 1]
        perp_sell = sum(item["perp_sell_usdt"] for item in recent)
        perp_buy = sum(item["perp_buy_usdt"] for item in recent)
        sell_share = perp_sell / (perp_sell + perp_buy)
        reset = z15 <= -20 and spot_sell_x >= 8
        start = (z1h >= 1.4 and sell_share >= .52
                 and row["close"] <= .997 * max(item["high"] for item in rows[index - 16:index]))
        if reset:
            state = "WAITING"
        elif start and state in {"WAITING", "SHORT"} and index - last_start >= 8:
            execution = index + 2
            if rows[execution]["open_ms"] < end_ms:
                executions.add(rows[execution]["open_ms"])
            state = "SHORT"
            last_start = index
    return executions


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--start", required=True)
    parser.add_argument("--end", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    rows, manifest = trace.load_verified(args.data)
    start, end = trace.parse_ms(args.start), trace.parse_ms(args.end)
    selected = [row for row in rows if start - 15 * 86_400_000 <= row["open_ms"] < end]
    signals = continuous_trace_entries(selected, start - 86_400_000, end)
    baseline = down.run(selected, trade_start_ms=start, risk_fraction=.10)
    variants = [
        down.run(selected, trade_start_ms=start, risk_fraction=.10,
                 compound_web=True, web_multiplier=multiplier,
                 external_signal_times=signals, margin_capacity_fraction=.75)
        for multiplier in (1.0, 1.25, 1.5)
    ]
    core_variants = [
        down.run(selected, trade_start_ms=start, risk_fraction=.10,
                 compound_web=True, web_multiplier=multiplier,
                 external_signal_times=signals, margin_capacity_fraction=.75,
                 retain_cross_stage_core=True)
        for multiplier in (1.0, 1.25)
    ]
    leverage_variants = [
        down.run(selected, trade_start_ms=start, risk_fraction=.10,
                 compound_web=True, web_multiplier=1.25,
                 external_signal_times=signals, margin_capacity_fraction=.75,
                 retain_cross_stage_core=True, leverage_capacity=leverage)
        for leverage in (15, 20)
    ]
    results = [baseline, *variants, *core_variants, *leverage_variants]
    report = {
        "protocol": "market-trace-compound-web-fixed-10x-v1",
        "mode": "PAPER_RESEARCH",
        "symbol": manifest["symbol"],
        "source_dataset_sha256": manifest["data_sha256"],
        "start": args.start,
        "end_exclusive": args.end,
        "results": results,
        "automatic_promotion": False,
        "position_permission": False,
        "order_permission": False,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    hidden = {"fills", "closed_trades", "web_sequences", "ledger_15m"}
    print(json.dumps([{k: v for k, v in result.items() if k not in hidden}
                      for result in results]))


if __name__ == "__main__":
    main()
