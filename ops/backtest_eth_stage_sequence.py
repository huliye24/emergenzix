#!/usr/bin/env python3
"""PAPER simulation of every stage-three seller-build candidate.

Entry is two 15m opens after the completed candidate. Confirmed sequences exit
two opens after stage four; unconfirmed ones exit after a fixed observation
window. All fills use perpetual prices. This is not an exchange order engine.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import statistics
from pathlib import Path
from urllib.request import ProxyHandler, build_opener

from evaluate_flow_following_eth import (
    ROUND_TRIP_COST, align_perp, funding_history, load_verified, score,
)
from prepare_market_trace_eth import STEP, pages


LAG = 2


def simulate_events(rows: list[dict], prices: list[dict], funding: list[dict],
                    events: list[dict], confirm_bars: int) -> tuple[list[dict], int]:
    if len(rows) != len(prices) or not 1 <= confirm_bars <= 192:
        raise ValueError("invalid stage simulation inputs")
    first = rows[0]["open_ms"]
    trades = []
    censored = 0
    previous_exit = -1
    for event in events:
        seller = (event["seller_ms"] - first) // STEP
        if seller < 0 or seller >= len(rows) or rows[seller]["open_ms"] != event["seller_ms"]:
            raise ValueError("seller timestamp absent from dataset")
        entry = seller + LAG
        if event["break_ms"] is not None:
            confirmed = (event["break_ms"] - first) // STEP
            if not seller < confirmed <= seller + confirm_bars:
                raise ValueError("break occurs outside confirmation window")
            exit_ = confirmed + LAG
            reason = "spot_break_confirmed"
        else:
            exit_ = seller + confirm_bars + LAG
            reason = "unconfirmed_time_exit"
        if exit_ >= len(rows):
            censored += 1
            continue
        if entry <= previous_exit or entry >= exit_:
            raise ValueError("candidate positions overlap or reverse time")
        previous_exit = exit_
        start, finish = prices[entry]["open"], prices[exit_]["open"]
        if min(start, finish) <= 0:
            raise ValueError("nonpositive perpetual fill price")
        side = -1
        funding_paid = side * sum(float(item["fundingRate"]) for item in funding
                                  if rows[entry]["open_ms"] <= int(item["fundingTime"])
                                  < rows[exit_]["open_ms"])
        adverse = max(p["high"] for p in prices[entry:exit_]) / start - 1
        trade = {
            "side": "SHORT", "confirmed": reason == "spot_break_confirmed",
            "signal_ms": event["seller_ms"], "entry_ms": rows[entry]["open_ms"],
            "exit_ms": rows[exit_]["open_ms"], "entry_price": start,
            "exit_price": finish, "exit_reason": reason,
            "price_return": 1 - finish / start,
            "funding_paid_fraction": funding_paid,
            "net_notional_return": 1 - finish / start - ROUND_TRIP_COST - funding_paid,
            "adverse_price_fraction": max(0.0, adverse),
            "lead_minutes": event["lead_minutes"],
        }
        trades.append(trade)
    return trades, censored


def run(data: Path, stage_report: Path, output: Path, proxy: str) -> dict:
    rows, manifest = load_verified(data)
    stage = json.loads(stage_report.read_text(encoding="utf-8"))
    if (stage.get("protocol") != "eth-four-stage-sequence-audit-v1"
            or stage.get("data_sha256") != manifest["data_sha256"]
            or stage.get("order_permission") is not False):
        raise ValueError("stage report does not match frozen dataset")
    window = stage["summary"]["confirmation_window_bars"]
    opener = build_opener(ProxyHandler({"https": proxy}) if proxy else ProxyHandler())
    start, end = rows[0]["open_ms"], rows[-1]["open_ms"] + STEP
    klines = pages(opener, "https://fapi.binance.com", "/fapi/v1/klines", start, end)
    prices = align_perp(rows, klines)
    funding = funding_history(opener, start, end)
    trades, censored = simulate_events(rows, prices, funding, stage["events"], window)
    confirmed = [trade for trade in trades if trade["confirmed"]]
    summary = {"stage_three_candidates": len(stage["events"]),
               "simulated_candidates": len(trades), "right_censored": censored,
               "confirmed": len(confirmed),
               "median_adverse_fraction": statistics.median(
                   trade["adverse_price_fraction"] for trade in trades)
                   if trades else None,
               "maximum_adverse_fraction": max(
                   (trade["adverse_price_fraction"] for trade in trades), default=None),
               "confirmed_price_edge_fraction_median": statistics.median(
                   1 - trade["exit_price"] / trade["entry_price"] for trade in confirmed)
                   if confirmed else None}
    result = {
        "protocol": "eth-stage-three-paper-audit-v1", "mode": "PAPER_RESEARCH",
        "symbol": "ETHUSDT", "data_sha256": manifest["data_sha256"],
        "stage_report_sha256": hashlib.sha256(stage_report.read_bytes()).hexdigest(),
        "stage_three_to_fill_lag_bars": LAG,
        "confirmation_window_bars": window,
        "round_trip_notional_cost": ROUND_TRIP_COST,
        "funding_events": len(funding), "summary": summary,
        "results": {str(leverage): score(trades, leverage) for leverage in (1, 3, 5)},
        "liquidation_model": "last-price adverse-range proxy, not exchange mark-price engine",
        "automatic_promotion": False, "position_permission": False,
        "order_permission": False,
    }
    output.parent.mkdir(parents=True, exist_ok=True)
    trades_path = output.with_suffix(".trades.json")
    trades_path.write_text(json.dumps(trades, indent=2, sort_keys=True,
                                      allow_nan=False) + "\n", encoding="utf-8")
    result["trades_sha256"] = hashlib.sha256(trades_path.read_bytes()).hexdigest()
    output.write_text(json.dumps(result, indent=2, sort_keys=True,
                                 allow_nan=False) + "\n", encoding="utf-8")
    return result


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--stages", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--proxy", default="")
    args = parser.parse_args()
    print(json.dumps(run(args.data, args.stages, args.output, args.proxy),
                     sort_keys=True))


if __name__ == "__main__":
    main()
