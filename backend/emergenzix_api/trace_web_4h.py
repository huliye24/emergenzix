"""Web (蛛网) state machine and trace gating for the 4h trend engine.

Ports the repository's causal web logic
(``ops/backtest_market_trace_profit_roll.py::upward_web_sequences``) to the
15-minute trace store written by ``trace_15m_collector`` and adds the mirrored
downward web for shorts:

* attack: matching trace regime near the prior 4h range edge (close within
  1.5% of the 16-bar high/low);
* breakout: bar close beyond that level;
* accepted support / resistance: two full 15m bars held beyond the level, no
  close back through it by more than 0.5%; node = min(level, post-low) for
  longs, max(level, post-high) for shorts;
* rejected: back through the attack origin (1%) or no breakout within 4h;
* false break: close back through the level by more than 0.5%.

Two filters are exposed for the 4h engine:

* ``trace``: a directional trace regime printed in the last 4h of 15m bars;
* ``web``: the latest accepted web node of the same direction, no older than
  24h, with price still on the correct side of the node.

Optional web stops are ``node * (1 -/+ lambda * V4h)`` where ``V4h`` is the
median of the last six completed 4h amplitude ratios ``(H-L)/prev_close``.

Research only: no order path.
"""

from __future__ import annotations

import argparse
import bisect
import json
import statistics
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Sequence

from .four_hour_roll import load_klines, run_four_hour_roll

PERIOD_MS = 900_000
FOUR_HOURS_MS = 16 * PERIOD_MS
BULLISH_REGIMES = {"LEVERAGED_RISE", "SPOT_BUY_IMPULSE", "DELEVERAGING_RISE_CANDIDATE"}
BEARISH_REGIMES = {
    "LONG_LIQUIDATION_CANDIDATE", "BEARISH_BUILD_CANDIDATE", "SPOT_SELL_IMPULSE",
}


def load_trace_bars(trace_dir: Path, symbol: str) -> list[dict[str, Any]]:
    directory = Path(trace_dir) / symbol
    files = sorted(directory.glob("bars-*.jsonl"))
    if not files:
        raise ValueError(f"no trace bars for {symbol} under {directory}")
    rows: list[dict[str, Any]] = []
    for path in files:
        for line in path.read_text(encoding="utf-8").splitlines():
            if line.strip():
                rows.append(json.loads(line))
    if not rows:
        raise ValueError(f"trace files for {symbol} are empty")
    rows.sort(key=lambda row: int(row["open_ms"]))
    return rows


def web_sequences(
    rows: Sequence[dict[str, Any]], direction: int,
) -> tuple[dict[int, dict[str, Any]], list[dict[str, Any]]]:
    """Causal attack -> breakout -> accepted/rejected/false-break sequences."""
    if direction not in (1, -1):
        raise ValueError("direction must be 1 or -1")
    bullish = direction > 0
    triggers = BULLISH_REGIMES if bullish else BEARISH_REGIMES
    recent: list[dict[str, Any]] = []
    active: dict[str, Any] | None = None
    completed: list[dict[str, Any]] = []
    acceptances: dict[int, dict[str, Any]] = {}

    def finish(record: dict[str, Any], outcome: str, at: int) -> None:
        record.update({"outcome": outcome, "end_ms": at, "available_ms": at + PERIOD_MS})
        completed.append(record)

    for row in rows:
        at = int(row["open_ms"])
        regime = row.get("trace_regime")
        return_pct = row.get("return_pct") or 0.0
        if active is None:
            if bullish:
                level = max((prior["high"] for prior in recent[-16:]), default=row["high"])
                near = row["close"] >= level * 0.985
                trigger = regime in triggers and return_pct > 0 and near
            else:
                level = min((prior["low"] for prior in recent[-16:]), default=row["low"])
                near = row["close"] <= level * 1.015
                trigger = regime in triggers and return_pct < 0 and near
            if trigger:
                active = {
                    "direction": direction, "attack_ms": at, "attack_price": row["open"],
                    "level": level, "state": "ATTACK", "trace_regime": regime,
                    "strength_score": row.get("strength_score"),
                    "spot_buy_share": row.get("spot_taker_buy_share"),
                    "breakout_ms": None, "post_extreme": None,
                }
                broke = row["close"] > level if bullish else row["close"] < level
                if broke:
                    active.update({
                        "state": "BREAKOUT", "breakout_ms": at,
                        "post_extreme": row["low"] if bullish else row["high"],
                    })
            recent.append(row)
            continue

        age = at - active["attack_ms"]
        if active["state"] == "ATTACK":
            broke = row["close"] > active["level"] if bullish else row["close"] < active["level"]
            if broke:
                active.update({
                    "state": "BREAKOUT", "breakout_ms": at,
                    "post_extreme": row["low"] if bullish else row["high"],
                })
            elif (bullish and row["close"] < active["attack_price"] * 0.99) or (
                not bullish and row["close"] > active["attack_price"] * 1.01
            ) or age > FOUR_HOURS_MS:
                finish(active, "UP_REJECTED" if bullish else "DOWN_REJECTED", at)
                active = None
        elif active["state"] == "BREAKOUT":
            if bullish:
                active["post_extreme"] = min(active["post_extreme"], row["low"])
                if row["close"] < active["level"] * 0.995:
                    finish(active, "FALSE_BREAK", at)
                    active = None
                elif at - active["breakout_ms"] >= 2 * PERIOD_MS:
                    support = min(active["level"], active["post_extreme"])
                    active.update({
                        "outcome": "ACCEPTED_SUPPORT", "end_ms": at,
                        "available_ms": at + PERIOD_MS, "support": support,
                        "acceptance_price": row["close"],
                    })
                    completed.append(active)
                    acceptances[at] = active
                    active = None
            else:
                active["post_extreme"] = max(active["post_extreme"], row["high"])
                if row["close"] > active["level"] * 1.005:
                    finish(active, "FALSE_BREAK", at)
                    active = None
                elif at - active["breakout_ms"] >= 2 * PERIOD_MS:
                    resistance = max(active["level"], active["post_extreme"])
                    active.update({
                        "outcome": "ACCEPTED_RESISTANCE", "end_ms": at,
                        "available_ms": at + PERIOD_MS, "resistance": resistance,
                        "acceptance_price": row["close"],
                    })
                    completed.append(active)
                    acceptances[at] = active
                    active = None
        recent.append(row)
    return acceptances, completed


def _median_vol_4h(klines: Sequence[Sequence[float]], index: int) -> float:
    amplitudes: list[float] = []
    for position in range(max(1, index - 5), index + 1):
        previous_close = float(klines[position - 1][4])
        if previous_close <= 0:
            continue
        high, low = float(klines[position][2]), float(klines[position][3])
        amplitudes.append((high - low) / previous_close)
    return statistics.median(amplitudes) if amplitudes else 0.0


def build_gates(
    rows_15m: Sequence[dict[str, Any]], klines_4h: Sequence[Sequence[float]], *,
    acceptance_ttl_ms: int = 24 * 3600 * 1000, trace_lookback_ms: int = FOUR_HOURS_MS,
    volatility_mult: float = 1.0,
) -> dict[str, Any]:
    """Return 4h-index callables and web statistics for one symbol."""
    up_accept, up_done = web_sequences(rows_15m, 1)
    down_accept, down_done = web_sequences(rows_15m, -1)
    all_done = up_done + down_done

    sorted_rows = sorted(rows_15m, key=lambda row: int(row["open_ms"]))
    opens = [int(row["open_ms"]) for row in sorted_rows]
    regime_by_open = {int(row["open_ms"]): row.get("trace_regime") for row in sorted_rows}

    def latest(acceptances: dict[int, dict[str, Any]], available_by: int):
        chosen = None
        for acceptance in acceptances.values():
            if acceptance["available_ms"] <= available_by and (
                chosen is None or acceptance["available_ms"] > chosen["available_ms"]
            ):
                chosen = acceptance
        return chosen

    cache: dict[tuple[int, int], Any] = {}

    def context(index: int, side: int) -> dict[str, Any] | None:
        key = (index, side)
        if key in cache:
            return cache[key]
        available_by = int(klines_4h[index][6]) + 1
        acceptance = latest(up_accept if side > 0 else down_accept, available_by)
        if acceptance is None:
            cache[key] = None
            return None
        fresh = available_by - acceptance["available_ms"] <= acceptance_ttl_ms
        price = float(klines_4h[index][4])
        if side > 0:
            on_side = price > acceptance["support"]
        else:
            on_side = price < acceptance["resistance"]
        payload = {"acceptance": acceptance, "fresh": fresh, "on_side": on_side,
                   "available_by": available_by}
        cache[key] = payload
        return payload

    def gate_web(index: int, side: int) -> bool:
        item = context(index, side)
        return bool(item and item["fresh"] and item["on_side"])

    def gate_trace(index: int, side: int) -> bool:
        end = int(klines_4h[index][6]) + 1
        start = end - trace_lookback_ms
        left = bisect.bisect_left(opens, start)
        right = bisect.bisect_left(opens, end)
        regimes = {regime_by_open[stamp] for stamp in opens[left:right]}
        return bool(regimes & (BULLISH_REGIMES if side > 0 else BEARISH_REGIMES))

    def stop_nodes(index: int, side: int) -> tuple[float, int] | None:
        item = context(index, side)
        if item is None:
            return None
        acceptance = item["acceptance"]
        vol = _median_vol_4h(klines_4h, index)
        if side > 0:
            stop = acceptance["support"] * (1 - volatility_mult * vol)
        else:
            stop = acceptance["resistance"] * (1 + volatility_mult * vol)
        return stop, acceptance["available_ms"]

    outcomes: dict[str, int] = {}
    for record in all_done:
        outcomes[record["outcome"]] = outcomes.get(record["outcome"], 0) + 1
    stats = {
        "outcomes": outcomes,
        "accepted_support": sum(
            1 for record in up_done if record["outcome"] == "ACCEPTED_SUPPORT"
        ),
        "accepted_resistance": sum(
            1 for record in down_done if record["outcome"] == "ACCEPTED_RESISTANCE"
        ),
        "trace_bars_bullish": sum(
            1 for row in sorted_rows if row.get("trace_regime") in BULLISH_REGIMES
        ),
        "trace_bars_bearish": sum(
            1 for row in sorted_rows if row.get("trace_regime") in BEARISH_REGIMES
        ),
    }
    return {
        "gate_web": gate_web,
        "gate_trace": gate_trace,
        "stop_nodes": stop_nodes,
        "stats": stats,
        "klines_4h": klines_4h,
    }


def slice_klines(trace_rows: Sequence[dict[str, Any]], klines: Sequence[Sequence[float]]):
    if not trace_rows:
        raise ValueError("trace rows are empty")
    start_ms = int(trace_rows[0]["open_ms"])
    last_close = int(trace_rows[-1].get("close_ms") or trace_rows[-1]["open_ms"] + PERIOD_MS - 1)
    sliced = [bar for bar in klines if int(bar[0]) >= start_ms and int(bar[6]) <= last_close]
    if len(sliced) < 40:
        raise ValueError("not enough 4h bars to cover the trace window")
    return sliced


VARIANTS: dict[str, dict[str, Any]] = {
    "price_wide": {"trail_mult": 3.0},
    "trace_gate": {"trail_mult": 3.0, "gates": "trace"},
    "web_gate": {"trail_mult": 3.0, "gates": "web"},
    "web_gate_no_roll": {"trail_mult": 3.0, "gates": "web", "rolling": False},
    "web_stop": {"trail_mult": 3.0, "gates": "web", "web_stop": True, "trailing": False},
}


def run_comparison(trace_dir: Path, kline_dir: Path, symbols: Sequence[str]) -> dict[str, Any]:
    report: dict[str, Any] = {
        "generated_at": datetime.now(UTC).isoformat(),
        "research_only": True,
        "order_permission": False,
        "acceptance_ttl_hours": 24,
        "trace_lookback_hours": 4,
        "volatility_mult": 1.0,
        "symbols": {},
    }
    for symbol in symbols:
        rows_15m = load_trace_bars(trace_dir, symbol)
        klines = slice_klines(rows_15m, load_klines(Path(kline_dir) / f"{symbol}-4h.json"))
        gates = build_gates(rows_15m, klines)
        results: dict[str, Any] = {}
        for name, option in VARIANTS.items():
            kwargs: dict[str, Any] = {
                "trail_mult": option["trail_mult"],
                "trailing": option.get("trailing", True),
                "rolling": option.get("rolling", True),
            }
            if option.get("gates") == "trace":
                kwargs["entry_gate"] = gates["gate_trace"]
                kwargs["add_gate"] = gates["gate_trace"]
            elif option.get("gates") == "web":
                kwargs["entry_gate"] = gates["gate_web"]
                kwargs["add_gate"] = gates["gate_web"]
            if option.get("web_stop"):
                kwargs["stop_nodes"] = gates["stop_nodes"]
            result = run_four_hour_roll(klines, symbol=symbol, **kwargs)
            results[name] = {
                key: result[key] for key in (
                    "total_return_pct", "annualized_return_pct", "max_drawdown_pct",
                    "annualized_volatility_pct", "sharpe", "campaigns", "tranches_opened",
                    "win_rate", "time_in_market_pct", "max_gross_leverage",
                )
            }
        first_close = float(klines[0][4])
        last_close = float(klines[-1][4])
        report["symbols"][symbol] = {
            "window": {
                "first": datetime.fromtimestamp(int(klines[0][0]) / 1000, tz=UTC).isoformat(),
                "last": datetime.fromtimestamp(int(klines[-1][0]) / 1000, tz=UTC).isoformat(),
                "bars_4h": len(klines),
            },
            "buy_hold_pct": round((last_close / first_close - 1) * 100, 4),
            "web": gates["stats"],
            "variants": results,
        }
    return report


def render_markdown(report: dict[str, Any]) -> str:
    lines = [
        "# Trace / web gating on the 4h trend engine — first round",
        "",
        "**Research only. Short window (29 days of 15m trace). In-sample mechanism check.**",
        "",
        "| symbol | variant | return % | max DD % | Sharpe | campaigns | tranches | win rate | max gross |",
        "|---|---|---|---|---|---|---|---|---|",
    ]
    for symbol, block in report["symbols"].items():
        for name, row in block["variants"].items():
            lines.append(
                f"| {symbol} | {name} | {row['total_return_pct']} | {row['max_drawdown_pct']} | "
                f"{row['sharpe']} | {row['campaigns']} | {row['tranches_opened']} | "
                f"{row['win_rate']} | {row['max_gross_leverage']} |"
            )
        lines.append(f"| {symbol} | buy & hold | {block['buy_hold_pct']} | — | — | — | — | — | — |")
        web = block["web"]
        lines.append(
            f"| {symbol} | web outcomes: accepted_support={web['accepted_support']}, "
            f"accepted_resistance={web['accepted_resistance']}, outcomes={web['outcomes']} |"
        )
    lines.append("")
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace-dir", type=Path, required=True)
    parser.add_argument("--kline-dir", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    symbols = [item.strip() for item in args.symbols.split(",") if item.strip()]
    report = run_comparison(args.trace_dir, args.kline_dir, symbols)
    args.output_dir.mkdir(parents=True, exist_ok=True)
    markdown = render_markdown(report)
    (args.output_dir / "trace-web-4h-report.json").write_text(
        json.dumps(report, indent=1), encoding="utf-8",
    )
    (args.output_dir / "trace-web-4h-report.md").write_text(markdown, encoding="utf-8")
    print(markdown)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
