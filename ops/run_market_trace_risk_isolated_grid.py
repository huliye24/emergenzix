#!/usr/bin/env python3
"""Compare strict and risk-isolated market-trace profit pyramiding."""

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
    results = [roll.run(selected, d_plus_entry_policy=policy, **common)
               for policy in ("strict", "pivot_ladder", "risk_isolated_grid")]
    results.sort(key=lambda result: result["final_equity"], reverse=True)
    report = {"protocol": "market-trace-risk-isolated-grid-fixed-10x-v1",
              "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"],
              "source_dataset_sha256": manifest["data_sha256"],
              "start": args.start, "end_exclusive": args.end,
              "fixed_stop_cycle_hours": 4,
              "grid_rules": {
                  "previous_D_plus_requires_stop_stage": 1,
                  "unconfirmed_D_plus_budget_is_reserved_until_stage": 2,
                  "budget_fraction": {"deleveraging": .20,
                                      "strong_spot_OI": .60,
                                      "confirmed_spot": .40,
                                      "other_supportive": .20},
                  "after_15_percent_campaign_advance_multiplier": .50,
              },
              "results": results, "automatic_promotion": False,
              "position_permission": False, "order_permission": False}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    hidden = {"fills", "closed_trades", "campaigns", "stop_reviews", "core_conversions", "core_decisions", "ledger_15m"}
    print(json.dumps([{key: value for key, value in result.items() if key not in hidden}
                      for result in results]))


if __name__ == "__main__":
    main()
