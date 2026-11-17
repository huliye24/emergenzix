#!/usr/bin/env python3
"""Build a causal ETH price-inventory proxy map from frozen 15m public data."""

from __future__ import annotations

import argparse
import gzip
import json
import math
import statistics
from datetime import datetime, timezone
from pathlib import Path

import analyze_market_trace_cycles as trace


BIN_FRACTION = .0025


def price_bin(price):
    key = round(math.log(price) / math.log1p(BIN_FRACTION))
    low = math.exp((key - .5) * math.log1p(BIN_FRACTION))
    high = math.exp((key + .5) * math.log1p(BIN_FRACTION))
    return key, low, high


def load_many(paths):
    rows, repaired, hashes = [], set(), []
    for path in paths:
        batch, manifest = trace.load_verified(path)
        rows.extend(batch)
        hashes.append(manifest["data_sha256"])
        manifest_path = path.with_suffix(".manifest.json")
        full_manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
        repaired.update(full_manifest.get("repaired_isolated_zero_oi_period_ends_ms", []))
    rows.sort(key=lambda row: row["open_ms"])
    if len({row["open_ms"] for row in rows}) != len(rows):
        raise ValueError("overlapping inventory-map datasets")
    if any(right["open_ms"] - left["open_ms"] != trace.STEP
           for left, right in zip(rows, rows[1:])):
        raise ValueError("inventory-map datasets are not continuous")
    return rows, repaired, hashes


def reduce_inventory(zones, side, amount, price):
    candidates = []
    for zone in zones.values():
        stock = zone[side]
        if stock <= 0:
            continue
        center = zone["center"]
        losing = center < price if side == "short_inventory" else center > price
        weight = stock * math.exp(-abs(math.log(center / price)) / .04)
        weight *= 2.0 if losing else .5
        candidates.append((zone, weight))
    total = sum(weight for _, weight in candidates)
    if not total:
        return
    for zone, weight in candidates:
        zone[side] = max(0.0, zone[side] - amount * weight / total)


def build_map(rows, repaired_period_ends):
    zones = {}
    excluded = {at - trace.STEP for at in repaired_period_ends}
    excluded |= {at for at in repaired_period_ends}
    absolute_returns = []
    positive_oi = []
    events = {"new_long": 0, "new_short": 0, "long_absorption": 0,
              "short_absorption": 0, "short_cover": 0, "long_exit": 0,
              "excluded_repaired_oi": 0}
    for index in range(1, len(rows)):
        row, previous = rows[index], rows[index - 1]
        if row["open_ms"] in excluded:
            events["excluded_repaired_oi"] += 1
            continue
        oi_change = row["oi_eth"] - previous["oi_eth"]
        price_return = row["close"] / row["open"] - 1
        perp_total = row["perp_buy_usdt"] + row["perp_sell_usdt"]
        spot_total = row["spot_buy_usdt"] + row["spot_sell_usdt"]
        perp_buy_share = row["perp_buy_usdt"] / perp_total
        spot_buy_share = row["spot_buy_usdt"] / spot_total
        baseline_return = statistics.median(absolute_returns[-96:]) if absolute_returns else .001
        baseline_oi = statistics.median(positive_oi[-96:]) if positive_oi else 1.0
        typical = (row["high"] + row["low"] + row["close"]) / 3
        key, low, high = price_bin(typical)
        zone = zones.setdefault(key, {"price_low": low, "price_high": high,
                                     "center": math.sqrt(low * high),
                                     "long_inventory": 0.0, "short_inventory": 0.0,
                                     "retail_long": 0.0, "retail_short": 0.0,
                                     "dominant_long": 0.0, "dominant_short": 0.0,
                                     "last_event_ms": row["open_ms"],
                                     "event_count": 0})
        if oi_change > 0:
            concentration = min(4.0, oi_change / max(baseline_oi, 1e-9))
            buy_pressure = max(0.0, (perp_buy_share - .5) * 2)
            sell_pressure = max(0.0, (.5 - perp_buy_share) * 2)
            long_confidence = buy_pressure * (1.0 if price_return > 0 else .35)
            short_confidence = sell_pressure * (1.0 if price_return < 0 else .35)
            low_impact = min(1.0, baseline_return / max(abs(price_return), baseline_return / 4))
            long_absorption = sell_pressure * low_impact * (1.0 if spot_buy_share >= .48 else .5)
            short_absorption = buy_pressure * low_impact * (1.0 if spot_buy_share <= .52 else .5)
            zone["long_inventory"] += oi_change * (long_confidence + long_absorption)
            zone["short_inventory"] += oi_change * (short_confidence + short_absorption)
            zone["retail_long"] += oi_change * long_confidence * concentration
            zone["retail_short"] += oi_change * short_confidence * concentration
            zone["dominant_long"] += oi_change * long_absorption
            zone["dominant_short"] += oi_change * short_absorption
            zone["event_count"] += 1
            zone["last_event_ms"] = row["open_ms"]
            events["new_long"] += long_confidence >= .15
            events["new_short"] += short_confidence >= .15
            events["long_absorption"] += long_absorption >= .15
            events["short_absorption"] += short_absorption >= .15
            positive_oi.append(oi_change)
        elif oi_change < 0:
            if price_return > 0:
                reduce_inventory(zones, "short_inventory", -oi_change, row["close"])
                events["short_cover"] += 1
            elif price_return < 0:
                reduce_inventory(zones, "long_inventory", -oi_change, row["close"])
                events["long_exit"] += 1
        absolute_returns.append(abs(price_return))
    current = rows[-1]["close"]
    latest = rows[-1]["open_ms"]
    half_life = 30 * 86_400_000
    output = []
    for zone in zones.values():
        freshness = math.exp(-math.log(2) * (latest - zone["last_event_ms"]) / half_life)
        short_control = (zone["short_inventory"] + 1.5 * zone["dominant_short"]) * freshness
        long_control = (zone["long_inventory"] + 1.5 * zone["dominant_long"]) * freshness
        output.append({**zone, "freshness": freshness,
                       "short_control": short_control, "long_control": long_control,
                       "distance_percent": (zone["center"] / current - 1) * 100})
    max_short = max((zone["short_control"] for zone in output), default=1)
    max_long = max((zone["long_control"] for zone in output), default=1)
    for zone in output:
        zone["resistance_score"] = zone["short_control"] / max_short
        zone["support_score"] = zone["long_control"] / max_long
    resistance = sorted((zone for zone in output if zone["price_high"] > current),
                        key=lambda zone: zone["short_control"], reverse=True)[:12]
    support = sorted((zone for zone in output if zone["price_low"] < current),
                     key=lambda zone: zone["long_control"], reverse=True)[:12]
    retail_short = sorted(output, key=lambda zone: zone["retail_short"], reverse=True)[:12]
    retail_long = sorted(output, key=lambda zone: zone["retail_long"], reverse=True)[:12]
    dominant_short = sorted(output, key=lambda zone: zone["dominant_short"], reverse=True)[:12]
    dominant_long = sorted(output, key=lambda zone: zone["dominant_long"], reverse=True)[:12]
    nearby = sorted((zone for zone in output if abs(zone["distance_percent"]) <= 10),
                    key=lambda zone: zone["center"])
    fields = ("price_low", "price_high", "center", "distance_percent", "freshness",
              "long_inventory", "short_inventory", "retail_long", "retail_short",
              "dominant_long", "dominant_short", "support_score", "resistance_score",
              "event_count", "last_event_ms")
    compact = lambda items: [{key: item[key] for key in fields} for item in items]
    return {"current_price": current, "as_of_open_ms": latest,
            "rows": len(rows), "events": events,
            "resistance_zones": compact(resistance),
            "support_zones": compact(support),
            "retail_short_zones": compact(retail_short),
            "retail_long_zones": compact(retail_long),
            "dominant_short_zones": compact(dominant_short),
            "dominant_long_zones": compact(dominant_long),
            "nearby_zones": compact(nearby)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    rows, repaired, hashes = load_many(args.data)
    result = build_map(rows, repaired)
    report = {"protocol": "eth-price-inventory-map-v1", "mode": "PAPER_RESEARCH",
              "symbol": "ETHUSDT", "dataset_sha256": hashes,
              "repaired_oi_period_ends_ms": sorted(repaired),
              "automatic_promotion": False, "order_permission": False, **result}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n",
                           encoding="utf-8")
    print(json.dumps({key: report[key] for key in (
        "protocol", "current_price", "as_of_open_ms", "rows", "events")},
        sort_keys=True))


if __name__ == "__main__":
    main()
