#!/usr/bin/env python3
"""Scan the PAPER crowded-short game frontier on two OI label assumptions."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import analyze_market_trace_cycles as trace
import run_market_trace_high_yield_web_ablation as engine


def compact(result):
    keys = ("final_equity", "net_return_percent", "maximum_intrabar_drawdown_percent",
            "peak_equity", "final_profit_giveback_usdt", "maximum_open_notional",
            "entries", "rejected_entries", "crowding_events", "crowding_exits",
            "squeeze_frozen_entries", "cost", "maximum_profit_giveback_usdt",
            "minimum_current_equity", "minimum_stop_out_equity",
            "minimum_principal_safety_buffer", "principal_erosion_bars",
            "first_principal_erosion_ms", "last_principal_erosion_ms",
            "maximum_principal_erosion_usdt")
    keys += ("principal_gate_rejections", "principal_gate_reductions",
             "trailing_stop_moves", "base_entries", "attack_entries",
             "base_stop_moves", "attack_stop_moves", "retail_tail_entries",
             "retail_tail_dominant_entries")
    summary = {key: result[key] for key in keys}
    summary["minimum_available_balance_raw"] = result["double_ledger"][
        "minimum_binance_available_balance_raw"]
    summary["minimum_liquidation_buffer"] = result["double_ledger"][
        "minimum_liquidation_buffer"]
    summary["maximum_ledger_error"] = result["double_ledger"][
        "maximum_absolute_equity_error"]
    return summary


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--period-end-data", type=Path, required=True)
    parser.add_argument("--start-data", type=Path, required=True)
    parser.add_argument("--start", required=True)
    parser.add_argument("--end", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--principal-floor", type=float)
    parser.add_argument("--structure-trailing", action="store_true")
    parser.add_argument("--initial-stop-mode",
                        choices=("legacy-atr", "web-structure", "web-retail-tail"),
                        default="legacy-atr")
    parser.add_argument("--structure-atr-buffer", type=float, default=0.0)
    parser.add_argument("--base-volatility-multiplier", type=float, default=0.0)
    parser.add_argument("--attack-volatility-multiplier", type=float, default=0.0)
    args = parser.parse_args()
    start, end = trace.parse_ms(args.start), trace.parse_ms(args.end)
    datasets = {}
    hashes = {}
    for name, path in (("period-end", args.period_end_data), ("start", args.start_data)):
        rows, manifest = trace.load_verified(path)
        selected = [row for row in rows
                    if start - 15 * 86_400_000 <= row["open_ms"] <= end]
        datasets[name] = (selected, engine.detect_actions(selected, start, end))
        hashes[name] = manifest["data_sha256"]
    scenarios = []
    for exit_fraction in (0.0, .25, .5, .75, 1.0):
        for freeze_bars in (0, 4, 8, 16):
            for confirmation in (False, True):
                results = {}
                for name, (rows, actions) in datasets.items():
                    result = engine.replay(
                        rows, actions, start_ms=start, end_ms=end,
                        cross_capacity_guard=True, crowding_game=True,
                        crowding_exit_fraction=exit_fraction,
                        crowding_freeze_bars=freeze_bars,
                        crowding_reentry_confirmation=confirmation,
                        principal_floor=args.principal_floor,
                        structure_trailing=args.structure_trailing,
                        initial_stop_mode=args.initial_stop_mode,
                        structure_atr_buffer=args.structure_atr_buffer,
                        base_volatility_multiplier=args.base_volatility_multiplier,
                        attack_volatility_multiplier=args.attack_volatility_multiplier)
                    results[name] = compact(result)
                feasible = all(item["minimum_available_balance_raw"] >= 0
                               for item in results.values())
                scenarios.append({"exit_fraction": exit_fraction,
                                  "freeze_bars": freeze_bars,
                                  "reentry_confirmation": confirmation,
                                  "feasible_both_semantics": feasible,
                                  "worst_final_equity": min(
                                      item["final_equity"] for item in results.values()),
                                  "worst_drawdown_percent": max(
                                      item["maximum_intrabar_drawdown_percent"]
                                      for item in results.values()),
                                  "results": results})
    feasible = [item for item in scenarios if item["feasible_both_semantics"]]
    winner = max(feasible, key=lambda item: item["worst_final_equity"])
    report = {"protocol": "market-trace-crowding-frontier-v1",
              "mode": "PAPER_RESEARCH", "order_permission": False,
              "start": args.start, "end_exclusive": args.end,
              "dataset_sha256": hashes, "scenario_count": len(scenarios),
              "principal_floor": args.principal_floor,
              "structure_trailing": args.structure_trailing,
              "initial_stop_mode": args.initial_stop_mode,
              "structure_atr_buffer": args.structure_atr_buffer,
              "base_volatility_multiplier": args.base_volatility_multiplier,
              "attack_volatility_multiplier": args.attack_volatility_multiplier,
              "feasible_scenario_count": len(feasible), "winner": winner,
              "scenarios": scenarios}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n",
                           encoding="utf-8")
    print(json.dumps({key: value for key, value in report.items()
                      if key != "scenarios"}, sort_keys=True))


if __name__ == "__main__":
    main()
