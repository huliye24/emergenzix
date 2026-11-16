#!/usr/bin/env python3
"""Causal PAPER-only short scaling study for reviewed stage-three candidates."""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
from urllib.request import ProxyHandler, build_opener

from backtest_eth_stage_sequence import LAG
from evaluate_flow_following_eth import align_perp, funding_history, load_verified
from prepare_market_trace_eth import STEP, index_unique, pages

UNIT_MARGIN = 0.25
MAX_UNITS = 3
SIDE_COST = 0.0015
ATR_PERIOD = 14
FOUR_HOUR_BARS = 16
STOP_BUFFER_ATR = 1.0


def projected_stop_loss(units: list[dict], stop: float) -> float:
    """Diagnostic account-equity loss if all units exit at stop, including costs."""
    loss = sum(u["qty"] * (stop-u["price"]) for u in units)
    costs = SIDE_COST * sum(u["qty"] * (u["price"]+stop) for u in units)
    return max(0.0, loss+costs)


def completed_atr(rows: list[dict]) -> list[float | None]:
    """Wilder 4h ATR, published only after the 16th completed 15m bar."""
    if not rows or rows[0]["open_ms"] % (FOUR_HOUR_BARS * STEP):
        raise ValueError("spot series must start on a UTC four-hour boundary")
    result: list[float | None] = [None] * len(rows)
    trs: list[float] = []
    atr = None
    previous_close = None
    for start in range(0, len(rows), FOUR_HOUR_BARS):
        end = start + FOUR_HOUR_BARS
        if end > len(rows):
            break
        block = rows[start:end]
        high = max(float(r["high"]) for r in block)
        low = min(float(r["low"]) for r in block)
        close = float(block[-1]["close"])
        tr = max(high-low, abs(high-previous_close), abs(low-previous_close)) if previous_close is not None else high-low
        trs.append(tr)
        if len(trs) == ATR_PERIOD:
            atr = sum(trs) / ATR_PERIOD
        elif len(trs) > ATR_PERIOD:
            atr = ((ATR_PERIOD-1) * atr + tr) / ATR_PERIOD
        result[end-1:end] = [atr] if atr is not None else [None]
        previous_close = close
    last = None
    for i, value in enumerate(result):
        if value is not None:
            last = value
        else:
            result[i] = last
    return result


def simulate(rows: list[dict], prices: list[dict], funding: list[dict],
             events: list[dict], confirm_bars: int, leverage: int) -> dict:
    if leverage not in (3, 5) or not 1 <= confirm_bars <= 192 or len(rows) != len(prices):
        raise ValueError("invalid PAPER simulation inputs")
    if any(b["open_ms"]-a["open_ms"] != STEP for a,b in zip(rows,rows[1:])):
        raise ValueError("market data gap")
    atrs = completed_atr(rows)
    first = rows[0]["open_ms"]
    trades = []
    skipped = {"right_censored": 0, "atr_unavailable": 0, "overlap": 0}
    previous_exit = -1
    for event_index, event in enumerate(events):
        seller = (event["seller_ms"]-first)//STEP
        low = (event["low_ms"]-first)//STEP
        if not 0 <= low < seller < len(rows) or rows[seller]["open_ms"] != event["seller_ms"]:
            raise ValueError("stage timestamps do not match dataset")
        entry = seller + LAG
        confirm = ((event["break_ms"]-first)//STEP if event["break_ms"] is not None else None)
        if confirm is not None and not seller < confirm <= seller + confirm_bars:
            raise ValueError("confirmation outside fixed window")
        deadline = (confirm if confirm is not None else seller + confirm_bars) + LAG
        if deadline >= len(rows):
            skipped["right_censored"] += 1
            continue
        if entry <= previous_exit:
            skipped["overlap"] += 1
            continue
        atr = atrs[entry-1]
        if atr is None or atr <= 0:
            skipped["atr_unavailable"] += 1
            continue
        resistance = max(float(p["high"]) for p in prices[low:seller+1])
        initial_stop = resistance + STOP_BUFFER_ATR * atr
        entry_price = float(prices[entry]["open"])
        if entry_price <= 0 or initial_stop <= entry_price:
            raise ValueError("invalid initial stop or perpetual entry")
        units = [{"bar": entry, "price": entry_price, "qty": UNIT_MARGIN*leverage/entry_price}]
        stop = initial_stop
        stop_history = [stop]
        initial_projected_stop_loss = projected_stop_loss(units, stop)
        maximum_projected_stop_loss = initial_projected_stop_loss
        add_signal_entries: dict[int, list[dict]] = {}
        for add_event in events[event_index + 1:]:
            add_seller = (add_event["seller_ms"]-first)//STEP
            add_low = (add_event["low_ms"]-first)//STEP
            if not 0 <= add_low < add_seller < len(rows):
                raise ValueError("add-on stage timestamps do not match dataset")
            add_entry = add_seller + LAG
            if entry < add_entry < deadline:
                add_signal_entries.setdefault(add_entry, []).append(add_event)
        accepted_add_signals = 0
        exit_index = deadline
        exit_price = float(prices[deadline]["open"])
        reason = "spot_break_confirmed" if confirm is not None else "time_exit"
        for j in range(entry, deadline):
            bar = prices[j]
            bar_open, bar_high = float(bar["open"]), float(bar["high"])
            if bar_open <= 0 or bar_high < bar_open or float(bar["close"]) <= 0:
                raise ValueError("invalid perpetual OHLC")
            # Intrabar stop is checked before an add-on; an open gap fills worse.
            if bar_high >= stop:
                exit_index, exit_price, reason = j, max(bar_open, stop), "stop"
                break
            # Holding a profitable position is not an add-on signal. Every
            # additional unit requires a separate reviewed stage-three event,
            # subject to the same causal publication lag as the first entry.
            if len(units) < MAX_UNITS and atrs[j-1] is not None:
                for _add_event in add_signal_entries.get(j, []):
                    if len(units) >= MAX_UNITS:
                        break
                    new_unit = {"bar": j, "price": bar_open,
                                "qty": UNIT_MARGIN*leverage/bar_open}
                    units.append(new_unit)
                    accepted_add_signals += 1
                    # For a short, the common stop after an add is based on
                    # that new fill: new entry + one completed 4h ATR. It may
                    # only move down; an add can never loosen the old stop.
                    candidate_stop = bar_open + STOP_BUFFER_ATR*atrs[j-1]
                    proposed_stop = min(stop, candidate_stop)
                    if proposed_stop < stop:
                        stop = proposed_stop
                        stop_history.append(stop)
                    maximum_projected_stop_loss = max(
                        maximum_projected_stop_loss,
                        projected_stop_loss(units, stop),
                    )
                    if bar_high >= stop:
                        exit_index, exit_price, reason = j, max(bar_open, stop), "stop_after_add"
                        break
                if reason == "stop_after_add":
                    break
        previous_exit = exit_index
        fees = sum(u["qty"]*u["price"]*SIDE_COST for u in units)
        fees += sum(u["qty"]*exit_price*SIDE_COST for u in units)
        funding_cost = 0.0
        for item in funding:
            ts = int(item["fundingTime"])
            if rows[entry]["open_ms"] <= ts < rows[exit_index]["open_ms"]:
                k = (ts-first)//STEP
                active_qty = sum(u["qty"] for u in units if rows[u["bar"]]["open_ms"] <= ts)
                funding_cost -= active_qty*float(prices[k]["open"])*float(item["fundingRate"])
        gross = sum(u["qty"]*(u["price"]-exit_price) for u in units)
        trade = {"signal_ms": event["seller_ms"], "entry_ms": rows[entry]["open_ms"],
                 "exit_ms": rows[exit_index]["open_ms"], "exit_reason": reason,
                 "entry_price": entry_price, "exit_price": exit_price,
                 "units": units, "unit_count": len(units),
                 "maximum_margin_fraction": len(units)*UNIT_MARGIN,
                 "initial_stop": initial_stop, "final_stop": stop,
                 "stop_history": stop_history,
                 "initial_projected_stop_loss_fraction": initial_projected_stop_loss,
                 "maximum_projected_stop_loss_fraction": maximum_projected_stop_loss,
                 "accepted_add_signals": accepted_add_signals,
                 "initial_stop_loss_fraction_before_cost": UNIT_MARGIN*leverage*(initial_stop/entry_price-1),
                 "initial_stop_distance_fraction": initial_stop/entry_price-1,
                 "initial_stop_beyond_simple_leverage_distance": initial_stop/entry_price-1 >= 1/leverage,
                 "gross_account_return": gross, "fees_account_fraction": fees,
                 "funding_account_fraction": funding_cost,
                 "net_account_return": gross-fees-funding_cost}
        if trade["maximum_margin_fraction"] > 0.75 or len(units) > MAX_UNITS:
            raise AssertionError("PAPER margin cap breached")
        trades.append(trade)
    equity = peak = 1.0
    max_drawdown = 0.0
    for trade in trades:
        equity *= max(0.0, 1+trade["net_account_return"])
        peak = max(peak,equity)
        max_drawdown = max(max_drawdown,1-equity/peak)
    return {"trades": trades, "skipped": skipped,
            "account_return": equity-1,
            "exit_marked_max_drawdown": max_drawdown,
            "trades_count": len(trades),
            "stopped": sum(t["exit_reason"].startswith("stop") for t in trades),
            "pyramided": sum(t["unit_count"] > 1 for t in trades)}


def run(data: Path, stages: Path, output: Path, proxy: str) -> dict:
    rows, manifest = load_verified(data)
    report = json.loads(stages.read_text(encoding="utf-8"))
    if (report.get("protocol") != "eth-four-stage-sequence-audit-v1"
            or report.get("data_sha256") != manifest["data_sha256"]
            or report.get("order_permission") is not False):
        raise ValueError("stage report is not tied to verified research data")
    opener = build_opener(ProxyHandler({"https": proxy}) if proxy else ProxyHandler())
    start, end = rows[0]["open_ms"], rows[-1]["open_ms"]+STEP
    klines = pages(opener, "https://fapi.binance.com", "/fapi/v1/klines", start, end)
    prices = align_perp(rows, klines)
    indexed = index_unique(klines)
    for row, price in zip(rows, prices):
        price["close"] = float(indexed[row["open_ms"]][4])
    funding = funding_history(opener, start, end)
    window = report["summary"]["confirmation_window_bars"]
    result = {"protocol": "eth-stage-signal-scaling-paper-v4", "mode": "PAPER_RESEARCH",
              "symbol": "ETHUSDT", "data_sha256": manifest["data_sha256"],
              "stage_report_sha256": hashlib.sha256(stages.read_bytes()).hexdigest(),
              "confirmation_window_bars": window, "unit_margin_fraction": UNIT_MARGIN,
              "maximum_margin_fraction": 0.75, "atr_timeframe": "4h_completed",
              "atr_period": ATR_PERIOD,
              "initial_stop_resistance_buffer_atr": STOP_BUFFER_ATR,
              "add_trigger": "new_reviewed_stage_three_event_with_same_publication_lag_as_entry",
              "stop_update": "on_add_only_new_fill_plus_one_completed_4h_atr",
              "add_risk_gate": "none",
              "side_cost_notional_fraction": SIDE_COST,
              "results": {str(lev): simulate(rows,prices,funding,report["events"],window,lev)
                          for lev in (3,5)},
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False,
              "liquidation_model": "not modeled; stop uses last-price OHLC, not mark price"}
    output.parent.mkdir(parents=True,exist_ok=True)
    output.write_text(json.dumps(result,indent=2,sort_keys=True,allow_nan=False)+"\n",encoding="utf-8")
    return result


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data",type=Path,required=True)
    parser.add_argument("--stages",type=Path,required=True)
    parser.add_argument("--output",type=Path,required=True)
    parser.add_argument("--proxy",default="")
    args = parser.parse_args()
    result = run(args.data,args.stages,args.output,args.proxy)
    print(json.dumps({k:{"account_return":v["account_return"],"trades":v["trades_count"]}
                      for k,v in result["results"].items()},sort_keys=True))


if __name__ == "__main__":
    main()
