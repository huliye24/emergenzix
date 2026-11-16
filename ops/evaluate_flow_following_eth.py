#!/usr/bin/env python3
"""PAPER-only data-flow following study; no chart patterns or order endpoint.

Signals are observed on completed 15m intervals and entered/exited two opens
later. Prices for simulated fills come from ETHUSDT USD-M perpetuals. Leverage
uses a fixed 10% account margin allocation and is not an exchange liquidation
engine; flagged intratrade adverse moves make the result unsuitable for trading.
"""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import statistics
from pathlib import Path
from urllib.request import ProxyHandler, build_opener

from prepare_market_trace_eth import STEP, SYMBOL, index_unique, pages, request_json


LOOKBACK = 16
LAG = 2
MAX_HOLD = 96
MARGIN_FRACTION = 0.10
ROUND_TRIP_COST = 0.003


def load_verified(data: Path) -> tuple[list[dict], dict]:
    manifest = json.loads(data.with_suffix(".manifest.json").read_text())
    if (manifest.get("protocol") != "eth-market-trace-15m-v1"
            or manifest.get("order_permission") is not False
            or hashlib.sha256(data.read_bytes()).hexdigest() != manifest.get("data_sha256")):
        raise ValueError("unverified research dataset")
    with gzip.open(data, "rt", encoding="utf-8") as stream:
        rows = [json.loads(line) for line in stream]
    if len(rows) != manifest["rows"] or any(
        b["open_ms"] - a["open_ms"] != STEP for a, b in zip(rows, rows[1:])
    ) or any(row["available_ms"] != row["open_ms"] + 2 * STEP for row in rows):
        raise ValueError("dataset continuity or availability lag failed")
    return rows, manifest


def classify(rows: list[dict], *, surge=1.8, share=0.55) -> list[dict]:
    events = [{"buy_surge": False, "sell_surge": False, "long_entry": False,
               "short_entry": False, "long_exit": False, "short_exit": False}
              for _ in rows]
    for i in range(LOOKBACK, len(rows)):
        row, previous = rows[i], rows[i - 1]
        buy, sell = row["spot_buy_usdt"], row["spot_sell_usdt"]
        median_buy = statistics.median(r["spot_buy_usdt"] for r in rows[i - LOOKBACK:i])
        median_sell = statistics.median(r["spot_sell_usdt"] for r in rows[i - LOOKBACK:i])
        buy_surge = buy >= surge * median_buy and buy / (buy + sell) >= share
        sell_surge = sell >= surge * median_sell and sell / (buy + sell) >= share
        oi_change = row["oi_eth"] / previous["oi_eth"] - 1
        events[i] = {
            "buy_surge": buy_surge, "sell_surge": sell_surge,
            "long_entry": buy_surge and row["close"] > previous["close"],
            "short_entry": sell_surge and row["close"] < min(
                r["low"] for r in rows[i - LOOKBACK:i]),
            "long_exit": sell_surge,
            "short_exit": buy_surge or (sell_surge and oi_change <= -.003),
        }
    return events


def align_perp(rows: list[dict], klines: list) -> list[dict]:
    indexed = index_unique(klines)
    if set(indexed) != {row["open_ms"] for row in rows}:
        raise ValueError("perpetual price series is incomplete")
    return [{"open": float(indexed[row["open_ms"]][1]),
             "high": float(indexed[row["open_ms"]][2]),
             "low": float(indexed[row["open_ms"]][3])} for row in rows]


def candidate_trades(rows: list[dict], prices: list[dict], events: list[dict],
                     funding: list[dict]) -> list[dict]:
    if len(rows) != len(prices) or len(rows) != len(events):
        raise ValueError("misaligned simulator input")
    funding = sorted(funding, key=lambda item: int(item["fundingTime"]))
    trades = []
    i = LOOKBACK
    while i + LAG < len(rows) - 1:
        event = events[i]
        side = 1 if event["long_entry"] else -1 if event["short_entry"] else 0
        if not side:
            i += 1
            continue
        entry = i + LAG
        deadline = min(entry + MAX_HOLD, len(rows) - 1)
        exit_ = deadline
        reason = "max_hold_or_data_end"
        for j in range(entry, deadline - LAG + 1):
            if events[j]["long_exit" if side == 1 else "short_exit"]:
                exit_, reason = j + LAG, "flow_exit"
                break
        open_price, exit_price = prices[entry]["open"], prices[exit_]["open"]
        if min(open_price, exit_price) <= 0:
            raise ValueError("invalid perpetual fill price")
        funding_paid = side * sum(float(item["fundingRate"]) for item in funding
                                  if rows[entry]["open_ms"] <= int(item["fundingTime"])
                                  < rows[exit_]["open_ms"])
        adverse = (1 - min(p["low"] for p in prices[entry:exit_]) / open_price)
        if side == -1:
            adverse = max(p["high"] for p in prices[entry:exit_]) / open_price - 1
        trades.append({
            "signal_ms": rows[i]["open_ms"], "entry_ms": rows[entry]["open_ms"],
            "exit_ms": rows[exit_]["open_ms"], "side": "LONG" if side == 1 else "SHORT",
            "entry_price": open_price, "exit_price": exit_price,
            "price_return": side * (exit_price / open_price - 1),
            "funding_paid_fraction": funding_paid,
            "net_notional_return": side * (exit_price / open_price - 1)
                                   - ROUND_TRIP_COST - funding_paid,
            "adverse_price_fraction": max(0.0, adverse), "exit_reason": reason,
        })
        i = exit_ + 1
    return trades


def score(trades: list[dict], leverage: int) -> dict:
    if leverage not in (1, 3, 5):
        raise ValueError("unsupported paper leverage")
    equity, peak, max_drawdown, possible_liquidations = 1.0, 1.0, 0.0, 0
    wins = 0
    side_counts = {"LONG": 0, "SHORT": 0}
    for trade in trades:
        side_counts[trade["side"]] += 1
        possible_liquidation = trade["adverse_price_fraction"] >= 1 / leverage - .005
        if possible_liquidation:
            possible_liquidations += 1
        account_return = (-MARGIN_FRACTION if possible_liquidation else
                          MARGIN_FRACTION * leverage * trade["net_notional_return"])
        wins += account_return > 0
        equity *= max(0.0, 1 + account_return)
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, 1 - equity / peak)
    return {"account_return": equity - 1, "exit_marked_max_drawdown": max_drawdown,
            "trades": len(trades), "long_trades": side_counts["LONG"],
            "short_trades": side_counts["SHORT"], "win_rate": wins / len(trades)
            if trades else 0.0, "possible_liquidations": possible_liquidations,
            "margin_fraction_per_trade": MARGIN_FRACTION,
            "leverage": leverage}


def funding_history(opener, start: int, end: int) -> list[dict]:
    rows = request_json(opener, "https://fapi.binance.com", "/fapi/v1/fundingRate",
                        {"symbol": SYMBOL, "startTime": start, "endTime": end,
                         "limit": 1000})
    if not rows or len({int(row["fundingTime"]) for row in rows}) != len(rows):
        raise ValueError("funding history missing or duplicated")
    return rows


def run(data: Path, output: Path, proxy: str, *, surge=1.8, share=0.55) -> dict:
    rows, manifest = load_verified(data)
    opener = build_opener(ProxyHandler({"https": proxy}) if proxy else ProxyHandler())
    start, end = rows[0]["open_ms"], rows[-1]["open_ms"] + STEP
    perp = pages(opener, "https://fapi.binance.com", "/fapi/v1/klines", start, end)
    prices = align_perp(rows, perp)
    funding = funding_history(opener, start, end)
    events = classify(rows, surge=surge, share=share)
    trades = candidate_trades(rows, prices, events, funding)
    report = {
        "protocol": "eth-data-only-flow-following-paper-v1", "symbol": SYMBOL,
        "mode": "PAPER_RESEARCH", "data_sha256": manifest["data_sha256"],
        "data_rows": len(rows), "start_ms": start, "end_exclusive_ms": end,
        "rule": {"lookback_bars": LOOKBACK, "surge_multiple": surge,
                 "dominant_side_share": share, "short_oi_exit_change": -.003,
                 "signal_to_fill_lag_bars": LAG, "max_hold_bars": MAX_HOLD},
        "perp_price_source": "Binance public USD-M 15m kline REST",
        "funding_source": "Binance public USD-M fundingRate REST",
        "funding_events": len(funding), "round_trip_notional_cost": ROUND_TRIP_COST,
        "liquidation_model": "adverse perpetual last-price range proxy, not mark-price exchange engine",
        "results": {str(leverage): score(trades, leverage) for leverage in (1, 3, 5)},
        "automatic_promotion": False, "position_permission": False,
        "order_permission": False,
    }
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2, sort_keys=True,
                                 allow_nan=False) + "\n", encoding="utf-8")
    trades_path = output.with_suffix(".trades.json")
    trades_path.write_text(json.dumps(trades, indent=2, sort_keys=True,
                                      allow_nan=False) + "\n", encoding="utf-8")
    report["trade_file_sha256"] = hashlib.sha256(trades_path.read_bytes()).hexdigest()
    output.write_text(json.dumps(report, indent=2, sort_keys=True,
                                 allow_nan=False) + "\n", encoding="utf-8")
    return report


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--proxy", default="")
    parser.add_argument("--surge", type=float, default=1.8)
    parser.add_argument("--share", type=float, default=0.55)
    args = parser.parse_args()
    if not 1 < args.surge <= 5 or not .5 < args.share < 1:
        raise ValueError("invalid signal threshold")
    print(json.dumps(run(args.data, args.output, args.proxy,
                         surge=args.surge, share=args.share), sort_keys=True))


if __name__ == "__main__":
    main()
