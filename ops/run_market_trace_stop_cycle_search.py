#!/usr/bin/env python3
"""Compare market-trace stop confirmation cycles at fixed 10x."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import analyze_market_trace_cycles as trace
import backtest_market_trace_profit_roll as roll


STOP_CYCLE_HOURS = (4, 6, 8, 24)
TREND_END_RETRACE = .08


def rank(results):
    return sorted(results, key=lambda item: item["final_equity"], reverse=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--start", required=True)
    parser.add_argument("--end", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()

    rows, manifest = trace.load_verified(args.data)
    start, end = trace.parse_ms(args.start), trace.parse_ms(args.end)
    selected = [row for row in rows
                if start - 15 * 86_400_000 <= row["open_ms"] < end]
    results = []
    for hours in STOP_CYCLE_HOURS:
        result = roll.run(
            selected, leverage=roll.FIXED_LEVERAGE, trade_start_ms=start,
            trend_end_retrace=TREND_END_RETRACE,
            stop_review_cycle_ms=hours * 3_600_000)
        result["stop_cycle_hours"] = hours
        results.append(result)
    results = rank(results)
    report = {
        "protocol": "market-trace-stop-cycle-search-fixed-10x-v1",
        "mode": "PAPER_RESEARCH",
        "symbol": manifest["symbol"],
        "source_dataset_sha256": manifest["data_sha256"],
        "start": args.start,
        "end_exclusive": args.end,
        "objective": "maximize_final_equity",
        "fixed_leverage": roll.FIXED_LEVERAGE,
        "fixed_completed_4h_peak_retrace": TREND_END_RETRACE,
        "stop_review_cycle_hours_from_each_lot_entry": list(STOP_CYCLE_HOURS),
        "entry_delay_bars": 1,
        "initial_stop": "temporary_market_trace_structure_stop",
        "review_rule": "at each lot-specific cycle, evaluate the full completed window; use the structure low since its latest supportive spot/OI trace and advance only when higher",
        "atr_used": False,
        "results": results,
        "automatic_promotion": False,
        "position_permission": False,
        "order_permission": False,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    compact = [{key: value for key, value in result.items()
                if key not in {"fills", "closed_trades", "campaigns", "stop_reviews", "ledger_15m"}}
               for result in results]
    print(json.dumps(compact))


if __name__ == "__main__":
    main()
