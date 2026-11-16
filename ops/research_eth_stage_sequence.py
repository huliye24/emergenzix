#!/usr/bin/env python3
"""Audit the ordered absorption -> rally -> seller-build -> spot-break sequence.

All stage decisions use completed rows only. Names are hypotheses about market
behavior, not verified accounts, inventory, long/short ownership or intent.
This script produces observations, not positions or exchange orders.
"""

from __future__ import annotations

import argparse
import json
import statistics
from pathlib import Path

from evaluate_flow_following_eth import load_verified


STEP = 900_000
LOW_CONTEXT = 96
BLOCK = 16
BUILD_BLOCK = 4
MAX_STAGE_GAP = 96
MAX_CONFIRM_GAP = 32


def ratio(buy: float, sell: float) -> float:
    total = buy + sell
    return buy / total if total > 0 else 0.0


def low_absorption_proxy(rows: list[dict], i: int) -> bool:
    if i < LOW_CONTEXT:
        return False
    current = rows[i - BLOCK + 1:i + 1]
    prior = rows[i - LOW_CONTEXT:i - BLOCK + 1]
    sell = sum(row["spot_sell_usdt"] for row in current)
    buy = sum(row["spot_buy_usdt"] for row in current)
    baseline = BLOCK * statistics.median(row["spot_sell_usdt"] for row in prior)
    price_start = current[0]["open"]
    price_end = current[-1]["close"]
    context_low = min(row["low"] for row in rows[i - LOW_CONTEXT:i + 1])
    return (baseline > 0 and sell >= 1.4 * baseline
            and ratio(sell, buy) >= .52
            and price_end / price_start - 1 >= -.01
            and price_end <= 1.03 * context_low)


def rally_exhaustion_proxy(rows: list[dict], low: int, i: int) -> bool:
    if not low < i <= low + MAX_STAGE_GAP or i < BLOCK:
        return False
    base = rows[low]["close"]
    segment = rows[low + 1:i + 1]
    rejected = sum(row["high"] >= 1.015 * base and
                   row["close"] <= .995 * row["high"] for row in segment)
    recent = rows[i - BLOCK + 1:i + 1]
    futures_buy = sum(row["perp_buy_usdt"] for row in recent)
    futures_sell = sum(row["perp_sell_usdt"] for row in recent)
    oi_before, oi_now = rows[low]["oi_eth"], rows[i]["oi_eth"]
    return (rejected >= 2 and rows[i]["close"] >= 1.005 * base
            and ratio(futures_buy, futures_sell) >= .50
            and oi_before > 0 and oi_now / oi_before - 1 >= .001)


def seller_build_proxy(rows: list[dict], low: int, rally: int, i: int) -> bool:
    if not rally < i <= rally + MAX_STAGE_GAP or i < BUILD_BLOCK:
        return False
    recent = rows[i - BUILD_BLOCK + 1:i + 1]
    sell = sum(row["perp_sell_usdt"] for row in recent)
    buy = sum(row["perp_buy_usdt"] for row in recent)
    oi_before, oi_now = rows[i - BUILD_BLOCK]["oi_eth"], rows[i]["oi_eth"]
    previous_peak = max(row["high"] for row in rows[low:i])
    return (ratio(sell, buy) >= .52 and oi_before > 0
            and oi_now / oi_before - 1 >= .002
            and rows[i]["close"] <= .997 * previous_peak
            and rows[i]["close"] >= 1.005 * rows[low]["close"])


def spot_break_proxy(rows: list[dict], rally: int, seller: int, i: int,
                     *, max_confirm_gap=MAX_CONFIRM_GAP) -> bool:
    if not seller < i <= seller + max_confirm_gap:
        return False
    row = rows[i]
    sell, buy = row["spot_sell_usdt"], row["spot_buy_usdt"]
    median = statistics.median(r["spot_sell_usdt"]
                               for r in rows[i - BLOCK:i])
    support = min(r["low"] for r in rows[rally:seller + 1])
    return (sell >= 1.8 * median and ratio(sell, buy) >= .55
            and row["close"] < support)


def detect(rows: list[dict], *, max_confirm_gap=MAX_CONFIRM_GAP) -> tuple[list[dict], dict]:
    if not 1 <= max_confirm_gap <= 192:
        raise ValueError("invalid confirmation window")
    if len(rows) < LOW_CONTEXT + MAX_STAGE_GAP + max_confirm_gap:
        raise ValueError("insufficient continuous data for stage audit")
    state = "SEEK_LOW"
    low = rally = seller = None
    events = []
    counts = {"low_absorption": 0, "rally_exhaustion": 0,
              "seller_build_candidate": 0, "spot_break_confirmed": 0}
    for i in range(LOW_CONTEXT, len(rows)):
        if state == "SEEK_LOW":
            if low_absorption_proxy(rows, i):
                low, state = i, "SEEK_RALLY"
                counts["low_absorption"] += 1
        elif state == "SEEK_RALLY":
            if i > low + MAX_STAGE_GAP:
                state = "SEEK_LOW"
            elif rally_exhaustion_proxy(rows, low, i):
                rally, state = i, "SEEK_SELLER"
                counts["rally_exhaustion"] += 1
        elif state == "SEEK_SELLER":
            if i > rally + MAX_STAGE_GAP:
                state = "SEEK_LOW"
            elif seller_build_proxy(rows, low, rally, i):
                seller, state = i, "SEEK_BREAK"
                counts["seller_build_candidate"] += 1
                events.append({"low_ms": rows[low]["open_ms"],
                               "rally_ms": rows[rally]["open_ms"],
                               "seller_ms": rows[seller]["open_ms"],
                               "low_close": rows[low]["close"],
                               "seller_close": rows[seller]["close"],
                               "break_ms": None, "break_close": None,
                               "lead_minutes": None,
                               "seller_delayed_open": rows[seller + 2]["open"]
                               if seller + 2 < len(rows) else None,
                               "break_delayed_open": None})
        elif state == "SEEK_BREAK":
            if i > seller + max_confirm_gap:
                state = "SEEK_LOW"
            elif spot_break_proxy(rows, rally, seller, i,
                                  max_confirm_gap=max_confirm_gap):
                event = events[-1]
                event["break_ms"] = rows[i]["open_ms"]
                event["break_close"] = rows[i]["close"]
                event["lead_minutes"] = (i - seller) * 15
                event["break_delayed_open"] = (rows[i + 2]["open"]
                                                if i + 2 < len(rows) else None)
                counts["spot_break_confirmed"] += 1
                state = "SEEK_LOW"
    for event in events:
        seller_index = (event["seller_ms"] - rows[0]["open_ms"]) // STEP
        event["right_censored"] = (event["break_ms"] is None
                                    and seller_index + max_confirm_gap >= len(rows))
    confirmed = [event for event in events if event["break_ms"] is not None]
    complete_unconfirmed = [event for event in events if event["break_ms"] is None
                            and not event["right_censored"]]
    evaluable = len(confirmed) + len(complete_unconfirmed)
    lead = [event["lead_minutes"] for event in confirmed]
    entry_edge = [(event["seller_delayed_open"] / event["break_delayed_open"] - 1)
                  for event in confirmed if event["seller_delayed_open"]
                  and event["break_delayed_open"]]
    summary = {**counts, "unconfirmed_seller_build": len(complete_unconfirmed),
               "right_censored": len(events) - evaluable,
               "confirmation_window_bars": max_confirm_gap,
               "confirmation_fraction": len(confirmed) / evaluable
               if evaluable else None,
               "median_lead_minutes": statistics.median(lead) if lead else None,
               "median_early_short_price_edge_fraction": statistics.median(entry_edge)
               if entry_edge else None,
               "early_entry_price_higher_fraction": sum(edge > 0 for edge in entry_edge)
               / len(entry_edge) if entry_edge else None}
    return events, summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--confirm-bars", type=int, default=MAX_CONFIRM_GAP)
    args = parser.parse_args()
    rows, manifest = load_verified(args.data)
    events, summary = detect(rows, max_confirm_gap=args.confirm_bars)
    result = {"protocol": "eth-four-stage-sequence-audit-v1",
              "mode": "PAPER_RESEARCH", "symbol": "ETHUSDT",
              "data_sha256": manifest["data_sha256"],
              "data_rows": len(rows), "thresholds": {
                  "low_sell_multiple": 1.4, "low_sell_share": .52,
                  "near_context_low": .03, "low_block_max_drop": -.01,
                  "rally_min": .015, "rally_rejections": 2,
                  "futures_buy_share": .50, "rally_oi_growth": .001,
                  "seller_futures_sell_share": .52,
                  "seller_oi_growth_4bars": .002,
                  "spot_break_sell_multiple": 1.8,
                  "spot_break_sell_share": .55,
                  "confirmation_window_bars": args.confirm_bars},
              "summary": summary, "events": events,
              "stage_labels_are_proxies": True,
              "long_short_oi_side_known": False,
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2,
                                      sort_keys=True, allow_nan=False) + "\n",
                           encoding="utf-8")
    print(json.dumps(summary, sort_keys=True))


if __name__ == "__main__":
    main()
