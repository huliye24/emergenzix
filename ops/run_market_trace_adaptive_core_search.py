#!/usr/bin/env python3
"""Compare trace-adaptive low-cost core retention with full exit."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import analyze_market_trace_cycles as trace
import backtest_market_trace_profit_roll as roll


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
    common = {"leverage": 10, "trade_start_ms": start,
              "trend_end_retrace": .08, "stop_review_cycle_ms": trace.FOUR_HOURS}
    results = [
        roll.run(selected, core_fraction=0.0, core_policy="fixed", **common),
        roll.run(selected, core_policy="trace_adaptive", **common),
    ]
    results.sort(key=lambda item: item["final_equity"], reverse=True)
    report = {
        "protocol": "market-trace-adaptive-core-fixed-10x-v1",
        "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"],
        "source_dataset_sha256": manifest["data_sha256"],
        "start": args.start, "end_exclusive": args.end,
        "fixed_stop_cycle_hours": 4,
        "adaptive_rule": {
            "LEVERAGED_RISE_or_SPOT_BUY_IMPULSE": 1.0,
            "DELEVERAGING_RISE_CANDIDATE": 1.0,
            "weak_bearish_or_no_trace": 0.0,
            "eligibility": "A/B locked above round-trip cost; keeping an existing core never requires new-order headroom",
            "new_order_capacity": "current cross equity including unrealized PnL times 10x minus existing notional",
        },
        "results": results, "automatic_promotion": False,
        "position_permission": False, "order_permission": False,
    }
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    hidden = {"fills", "closed_trades", "campaigns", "stop_reviews", "core_conversions", "core_decisions", "ledger_15m"}
    print(json.dumps([{key: value for key, value in result.items() if key not in hidden}
                      for result in results]))


if __name__ == "__main__":
    main()
