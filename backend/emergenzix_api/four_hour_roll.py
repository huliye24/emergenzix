"""4-hour trend engine with dynamic stops and profit-funded rolling adds.

The rule set follows the repository's own market-trace records
(``docs/MARKET_TRACE_4H_ROLLING_METHOD_V1.md``), applied to a single perpetual
symbol on 4-hour bars:

* a campaign opens on a Donchian breakout with an ATR stop, sized from a fixed
  risk fraction of equity (the A/B/C principal-risk tranche);
* each tranche keeps its own entry, stop and a high/low watermark;
* later tranches (D+) may only spend ``max(0, L - O)`` — the net locked profit —
  never principal risk, and need price to advance ``add_spacing_atr`` ATR from
  the previous add;
* stops ratchet toward profit only;
* a campaign ends when equity drawdown from its own peak reaches
  ``campaign_drawdown`` or every tranche has stopped.

``trailing`` and ``rolling`` are switches so static stop, trailing stop and
rolling tranches can be compared on the same bars with identical entries.

Research only: no order path, no exchange credentials, no promotion.
"""

from __future__ import annotations

import argparse
import json
import math
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Callable, Mapping, Sequence

BARS_PER_YEAR = 6 * 365


def _atr(klines: Sequence[Sequence[float]], period: int) -> list[float | None]:
    true_ranges: list[float] = []
    atr: list[float | None] = [None] * len(klines)
    for index, bar in enumerate(klines):
        high, low = float(bar[2]), float(bar[3])
        if index == 0:
            tr = high - low
        else:
            previous_close = float(klines[index - 1][4])
            tr = max(high - low, abs(high - previous_close), abs(low - previous_close))
        true_ranges.append(tr)
        if index >= period - 1:
            window = true_ranges[index - period + 1:index + 1]
            atr[index] = sum(window) / period
    return atr


def run_four_hour_roll(
    klines: Sequence[Sequence[float]],
    *,
    symbol: str = "BTCUSDT",
    initial_cash: float = 10_000.0,
    entry_bars: int = 20,
    atr_bars: int = 14,
    atr_stop_mult: float = 2.0,
    trail_mult: float = 2.0,
    trailing: bool = True,
    rolling: bool = True,
    risk_per_tranche: float = 0.01,
    max_tranches: int = 6,
    add_spacing_atr: float = 1.5,
    profit_budget_fraction: float = 1.0,
    gross_cap: float = 3.0,
    campaign_drawdown: float = 0.08,
    cooldown_bars: int = 0,
    allow_short: bool = True,
    fee_bps: float = 5.0,
    slippage_bps: float = 2.0,
    include_events: bool = False,
    entry_gate: Callable[[int, int], bool] | None = None,
    add_gate: Callable[[int, int], bool] | None = None,
    stop_nodes: Callable[[int, int], tuple[float, int]] | None = None,
) -> dict[str, Any]:
    if len(klines) <= max(entry_bars, atr_bars) + 2:
        raise ValueError("history is too short for the lookbacks")
    if entry_bars < 2 or atr_bars < 2:
        raise ValueError("lookbacks must be at least two bars")
    if not 0 < risk_per_tranche <= 0.2:
        raise ValueError("risk_per_tranche must sit in (0, 0.2]")
    if not 1 <= max_tranches <= 20:
        raise ValueError("max_tranches must sit in [1, 20]")
    if not 1 <= gross_cap <= 20:
        raise ValueError("gross_cap must sit in [1, 20]")
    if not 0 < campaign_drawdown <= 0.5:
        raise ValueError("campaign_drawdown must sit in (0, 0.5]")
    if isinstance(cooldown_bars, bool) or not isinstance(cooldown_bars, int) or cooldown_bars < 0:
        raise ValueError("cooldown_bars must be a non-negative integer")
    if fee_bps < 0 or slippage_bps < 0:
        raise ValueError("costs must be non-negative")

    cost_rate = (fee_bps + slippage_bps) / 10_000
    atr = _atr(klines, atr_bars)
    warmup = max(entry_bars, atr_bars) + 1
    if warmup >= len(klines):
        raise ValueError("history is shorter than the warm-up")

    cash = float(initial_cash)
    tranches: list[dict[str, Any]] = []
    campaign: dict[str, Any] | None = None
    pending: dict[str, Any] | None = None
    events: list[dict[str, Any]] = []
    equity_curve: list[dict[str, Any]] = []
    peak_equity = cash
    max_drawdown = 0.0
    fees_paid = 0.0
    closed_tranches = 0
    winning_tranches = 0
    campaigns = 0
    bars_in_market = 0
    max_gross_leverage = 0.0
    cooldown_until = -1

    def equity_at(price: float) -> float:
        return cash + sum(t["side"] * t["qty"] * (price - t["entry"]) for t in tranches)

    def gross_at(price: float) -> float:
        return sum(t["qty"] * price for t in tranches)

    def ledger() -> tuple[float, float]:
        locked = open_risk = 0.0
        for tranche in tranches:
            value = (
                tranche["side"] * tranche["qty"] * (tranche["stop"] - tranche["entry"])
                - 2 * cost_rate * tranche["qty"] * tranche["entry"]
            )
            if value > 0:
                locked += value
            else:
                open_risk -= value
        return locked, open_risk

    def open_tranche(side: int, price: float, atr_value: float, label: str, index: int,
                     stop_override: float | None = None,
                     node_time: int | None = None) -> bool:
        nonlocal cash, fees_paid
        stop_distance = atr_stop_mult * atr_value / price
        if stop_distance <= 0 or not math.isfinite(stop_distance):
            return False
        stop = price * (1 - stop_distance) if side > 0 else price * (1 + stop_distance)
        if stop_override is not None:
            candidate = float(stop_override)
            valid = (side > 0 and 0 < candidate < price) or (side < 0 and candidate > price)
            if valid and math.isfinite(candidate):
                stop = candidate
                stop_distance = abs(price - stop) / price
        if label == "A":
            equity_now = equity_at(price)
            risk_amount = equity_now * risk_per_tranche
            notional = risk_amount / (stop_distance + 2 * cost_rate)
            room = gross_cap * equity_now - gross_at(price)
        else:
            locked, open_risk = ledger()
            budget = max(0.0, locked - open_risk) * profit_budget_fraction
            notional = budget / (stop_distance + 2 * cost_rate)
            equity_now = equity_at(price)
            room = gross_cap * equity_now - gross_at(price)
        notional = min(notional, max(0.0, room))
        if notional <= min(100.0, 0.01 * equity_at(price)):
            return False
        qty = notional / price
        cash -= cost_rate * notional
        fees_paid += cost_rate * notional
        tranche = {
            "label": label, "side": side, "qty": qty, "entry": price,
            "entry_bar": index, "stop": stop, "watermark": price,
            "node_time": node_time,
        }
        tranches.append(tranche)
        events.append({
            "time": datetime.fromtimestamp(int(klines[index][0]) / 1000, tz=UTC).isoformat(),
            "action": "OPEN" if label == "A" else "ADD",
            "tranche": label, "side": side, "price": round(price, 4),
            "qty": round(qty, 8), "stop": round(stop, 4),
            "notional": round(notional, 4), "locked": round(locked, 6) if label != "A" else 0.0,
            "open_risk": round(open_risk, 6) if label != "A" else round(equity_now * risk_per_tranche, 6),
        })
        return True

    def close_tranche(tranche: Mapping[str, Any], price: float, reason: str, index: int) -> None:
        nonlocal cash, fees_paid, closed_tranches, winning_tranches
        side, qty, entry = tranche["side"], tranche["qty"], tranche["entry"]
        gross_pnl = side * qty * (price - entry)
        close_cost = cost_rate * qty * price
        cash += gross_pnl - close_cost
        fees_paid += close_cost
        closed_tranches += 1
        if gross_pnl - cost_rate * qty * entry - close_cost > 0:
            winning_tranches += 1
        events.append({
            "time": datetime.fromtimestamp(int(klines[index][0]) / 1000, tz=UTC).isoformat(),
            "action": "CLOSE", "tranche": tranche["label"], "side": side,
            "price": round(price, 4), "reason": reason,
            "net_pnl": round(gross_pnl - close_cost, 6),
        })
        tranches.remove(tranche)

    def close_all(price: float, reason: str, index: int) -> None:
        for tranche in list(tranches):
            close_tranche(tranche, price, reason, index)

    for index in range(warmup, len(klines)):
        opened = float(klines[index][1])
        high = float(klines[index][2])
        low = float(klines[index][3])
        closed = float(klines[index][4])

        # 1. execute the action decided at the previous close
        if pending is not None:
            action = pending["action"]
            if action in ("ENTRY", "ADD") and atr[index - 1] is not None:
                side = pending["side"]
                if action == "ENTRY":
                    label = "A"
                else:
                    if campaign is None:
                        pending = None
                        continue
                    label = chr(ord("A") + campaign["opened"])
                stop_override = node_time = None
                if stop_nodes is not None:
                    node = stop_nodes(index - 1, side)
                    if node is not None:
                        stop_override, node_time = node
                created = open_tranche(
                    side, opened, float(atr[index - 1]), label, index,
                    stop_override=stop_override, node_time=node_time,
                )
                if created and action == "ENTRY":
                    campaigns += 1
                    campaign = {"peak": equity_at(opened), "last_add": opened, "opened": 1}
                if created and action == "ADD" and campaign is not None:
                    campaign["last_add"] = opened
                    campaign["opened"] += 1
            elif action == "EXIT":
                close_all(opened, pending["reason"], index)
                campaign = None
                cooldown_until = index + cooldown_bars
            pending = None

        # 2. intrabar stop hits
        if tranches:
            for tranche in list(tranches):
                stop = tranche["stop"]
                if tranche["side"] > 0 and low <= stop:
                    fill = min(opened, stop)
                    close_tranche(tranche, fill, "STOP", index)
                elif tranche["side"] < 0 and high >= stop:
                    fill = max(opened, stop)
                    close_tranche(tranche, fill, "STOP", index)
            if not tranches:
                campaign = None
                cooldown_until = index + cooldown_bars

        # 3. mark to close
        equity = equity_at(closed)
        if campaign is not None:
            campaign["peak"] = max(campaign["peak"], equity)
        peak_equity = max(peak_equity, equity)
        max_drawdown = max(
            max_drawdown, (peak_equity - equity) / peak_equity if peak_equity else 1.0
        )
        equity_curve.append({
            "time": datetime.fromtimestamp(int(klines[index][0]) / 1000, tz=UTC).isoformat(),
            "equity": round(equity, 6),
        })

        if tranches:
            bars_in_market += 1
            max_gross_leverage = max(
                max_gross_leverage, gross_at(closed) / equity if equity > 0 else 0.0
            )

        # 4. decisions at this close, executed on the next open
        if campaign is not None and (campaign["peak"] - equity) / campaign["peak"] >= campaign_drawdown:
            pending = {"action": "EXIT", "reason": "CAMPAIGN_DRAWDOWN"}
            continue
        if campaign is not None and tranches:
            for tranche in tranches:
                side = tranche["side"]
                if side > 0:
                    tranche["watermark"] = max(tranche["watermark"], high)
                else:
                    tranche["watermark"] = min(tranche["watermark"], low)
                if stop_nodes is not None:
                    node = stop_nodes(index, side)
                    if node is not None:
                        candidate, node_time = node
                        if node_time is not None and (
                            tranche.get("node_time") is None or node_time > tranche["node_time"]
                        ) and (
                            (side > 0 and candidate > tranche["stop"])
                            or (side < 0 and candidate < tranche["stop"])
                        ):
                            tranche["stop"] = candidate
                            tranche["node_time"] = node_time
                elif trailing and atr[index] is not None:
                    atr_now = float(atr[index])
                    if side > 0:
                        candidate = min(tranche["watermark"] - trail_mult * atr_now, closed * 0.999)
                        if candidate > tranche["stop"]:
                            tranche["stop"] = candidate
                    else:
                        candidate = max(tranche["watermark"] + trail_mult * atr_now, closed * 1.001)
                        if candidate < tranche["stop"]:
                            tranche["stop"] = candidate
            if rolling and len(tranches) < max_tranches and atr[index] is not None:
                locked, open_risk = ledger()
                if locked - open_risk > 0:
                    side = tranches[0]["side"]
                    spacing = add_spacing_atr * float(atr[index])
                    reached = (
                        closed >= campaign["last_add"] + spacing if side > 0
                        else closed <= campaign["last_add"] - spacing
                    )
                    if reached and (add_gate is None or add_gate(index, side)):
                        pending = {"action": "ADD", "side": side}
        elif campaign is None and atr[index] is not None and index >= cooldown_until:
            prior = klines[index - entry_bars:index]
            prior_high = max(float(bar[2]) for bar in prior)
            prior_low = min(float(bar[3]) for bar in prior)
            if closed > prior_high and (entry_gate is None or entry_gate(index, 1)):
                pending = {"action": "ENTRY", "side": 1}
            elif allow_short and closed < prior_low and (
                entry_gate is None or entry_gate(index, -1)
            ):
                pending = {"action": "ENTRY", "side": -1}

    if tranches:
        close_all(float(klines[-1][4]), "TERMINAL", len(klines) - 1)
        equity_curve[-1]["equity"] = round(equity_at(float(klines[-1][4])), 6)

    final_equity = equity_curve[-1]["equity"] if equity_curve else float(initial_cash)
    bars = len(klines) - warmup
    returns = []
    for previous, current in zip(equity_curve, equity_curve[1:]):
        if previous["equity"] > 0:
            returns.append(current["equity"] / previous["equity"] - 1)
    mean_return = sum(returns) / len(returns) if returns else 0.0
    volatility = _stdev(returns) * math.sqrt(BARS_PER_YEAR)
    sharpe = (
        mean_return / _stdev(returns) * math.sqrt(BARS_PER_YEAR)
        if returns and _stdev(returns) > 0 else None
    )
    result: dict[str, Any] = {
        "strategy": f"four-hour-roll/{symbol}",
        "symbol": symbol,
        "bars": len(klines),
        "evaluated_bars": bars,
        "trailing": trailing,
        "rolling": rolling,
        "gross_cap": gross_cap,
        "final_equity": round(final_equity, 6),
        "total_return_pct": round((final_equity / initial_cash - 1) * 100, 4),
        "annualized_return_pct": round(
            ((final_equity / initial_cash) ** (BARS_PER_YEAR / max(1, bars)) - 1) * 100, 4
        ) if final_equity > 0 else -100.0,
        "max_drawdown_pct": round(max_drawdown * 100, 4),
        "annualized_volatility_pct": round(volatility * 100, 4),
        "sharpe": None if sharpe is None else round(sharpe, 4),
        "campaigns": campaigns,
        "tranches_opened": closed_tranches,
        "win_rate": round(winning_tranches / closed_tranches, 4) if closed_tranches else None,
        "time_in_market_pct": round(100 * bars_in_market / max(1, bars), 4),
        "max_gross_leverage": round(max_gross_leverage, 4),
        "fees_paid": round(fees_paid, 6),
        "parameters": {
            "entry_bars": entry_bars, "atr_bars": atr_bars,
            "atr_stop_mult": atr_stop_mult, "trail_mult": trail_mult,
            "risk_per_tranche": risk_per_tranche, "max_tranches": max_tranches,
            "add_spacing_atr": add_spacing_atr,
            "profit_budget_fraction": profit_budget_fraction,
            "campaign_drawdown": campaign_drawdown, "allow_short": allow_short,
            "fee_bps": fee_bps, "slippage_bps": slippage_bps,
        },
        "assumptions": {
            "execution": "completed 4h close signal; next-bar-open fill",
            "stops": "intrabar stop fill at the stop price, or the open on a gap",
            "tranches": "A spends equity risk; D+ spends max(0, locked - open risk)",
            "leverage": "gross cap is simulated capacity; no liquidation or funding",
            "automatic_strategy_promotion": False,
            "order_permission": False,
            "research_only": True,
        },
        "equity_curve": equity_curve,
    }
    if include_events:
        result["events"] = events
    return result


def _stdev(values: Sequence[float]) -> float:
    if len(values) < 2:
        return 0.0
    mean = sum(values) / len(values)
    return math.sqrt(sum((value - mean) ** 2 for value in values) / (len(values) - 1))


def load_klines(path: Path) -> list[list[float]]:
    payload = json.loads(path.read_text(encoding="utf-8"))
    return payload["bars"]


VARIANTS: dict[str, dict[str, Any]] = {
    "static_stop": {"trailing": False, "rolling": False},
    "static_roll": {"trailing": False, "rolling": True},
    "trail_stop": {"trailing": True, "rolling": False},
    "trail_roll": {"trailing": True, "rolling": True},
    "trail_roll_wide": {"trailing": True, "rolling": True, "trail_mult": 3.0},
    "trail_roll_wide_cd12": {
        "trailing": True, "rolling": True, "trail_mult": 3.0, "cooldown_bars": 12,
    },
    "trail_roll_wide_10x": {
        "trailing": True, "rolling": True, "trail_mult": 3.0, "gross_cap": 10.0,
    },
}


def run_comparison(
    symbols: Sequence[str], data_dir: Path, *, output_dir: Path,
    include_events: bool = False,
) -> dict[str, Any]:
    report: dict[str, Any] = {
        "generated_at": datetime.now(UTC).isoformat(),
        "research_only": True,
        "order_permission": False,
        "symbols": {},
    }
    for symbol in symbols:
        klines = load_klines(data_dir / f"{symbol}-4h.json")
        buy_hold = (float(klines[-1][4]) / float(klines[0][1]) - 1) * 100
        rows: dict[str, Any] = {}
        for name, overrides in VARIANTS.items():
            result = run_four_hour_roll(
                klines, symbol=symbol, include_events=include_events, **overrides,
            )
            rows[name] = {
                key: value for key, value in result.items()
                if key not in ("equity_curve", "events")
            }
            if "events" in result:
                rows[name]["events_count"] = len(result["events"])
            target = output_dir / "curves"
            target.mkdir(parents=True, exist_ok=True)
            (target / f"{symbol}-{name}.json").write_text(json.dumps({
                "equity_curve": result["equity_curve"],
                "events": result.get("events", []),
            }, indent=1), encoding="utf-8")
        report["symbols"][symbol] = {
            "first": datetime.fromtimestamp(int(klines[0][0]) / 1000, tz=UTC).isoformat(),
            "last": datetime.fromtimestamp(int(klines[-1][0]) / 1000, tz=UTC).isoformat(),
            "bars": len(klines),
            "buy_hold_pct": round(buy_hold, 4),
            "variants": rows,
        }
    return report


def render_markdown(report: Mapping[str, Any]) -> str:
    lines = [
        "# 4h trend: static stop vs dynamic stop vs rolling adds",
        "",
        "Status: **research only**. No order permission, no promotion.",
        "",
        "| symbol | variant | return % | annualized % | max DD % | vol % | Sharpe | "
        "campaigns | tranches | win rate | max gross | time in market % |",
        "|---|---|---|---|---|---|---|---|---|---|---|---|",
    ]
    for symbol, block in report["symbols"].items():
        for name, row in block["variants"].items():
            lines.append(
                f"| {symbol} | {name} | {row['total_return_pct']} | "
                f"{row['annualized_return_pct']} | {row['max_drawdown_pct']} | "
                f"{row['annualized_volatility_pct']} | {row['sharpe']} | "
                f"{row['campaigns']} | {row['tranches_opened']} | {row['win_rate']} | "
                f"{row['max_gross_leverage']} | {row['time_in_market_pct']} |"
            )
        lines.append(
            f"| {symbol} | buy & hold | {block['buy_hold_pct']} | — | — | — | — | — | — | — | — | — |"
        )
    lines.append("")
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data-dir", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    parser.add_argument("--events", action="store_true")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    symbols = [item.strip() for item in args.symbols.split(",") if item.strip()]
    report = run_comparison(
        symbols, args.data_dir, output_dir=args.output_dir,
        include_events=args.events,
    )
    args.output_dir.mkdir(parents=True, exist_ok=True)
    (args.output_dir / "four-hour-roll-report.json").write_text(
        json.dumps(report, indent=1), encoding="utf-8",
    )
    (args.output_dir / "four-hour-roll-report.md").write_text(
        render_markdown(report), encoding="utf-8",
    )
    print(render_markdown(report))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
