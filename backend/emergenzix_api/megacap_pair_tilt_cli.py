"""NVDA/GOOGL 2024-start comparison of static and profit-tilted hedges.

Read-only research runner. It fetches Yahoo daily bars for NVDA, GOOGL and two
measurement proxies (QQQ, SMH), aligns them on common trading dates, and runs
the same entry/exit engine under several weight rules:

* static beta hedge (the v1 model),
* profit tilt at half and full strength,
* a tighter net-exposure cap,
* equal-notional long/short, with and without tilt,
* long-only NVDA, and
* a continuously held pair that only re-weights and stops (no regime exit).

Nothing here can place an order, reach an exchange, or promote a strategy.
"""

from __future__ import annotations

import argparse
import json
from datetime import UTC, date, datetime
from pathlib import Path
from statistics import mean
from typing import Any, Mapping, Sequence

from .cross_asset_daily_lake import Instrument
from .relative_strength_hedge import run_relative_strength_hedge
from .relative_strength_hedge_cli import align_on_common_dates, load_cached_bars

DEFAULT_START = date(2023, 6, 1)
DEFAULT_END = date(2026, 12, 10)
DEFAULT_OUTPUT = Path("outputs") / "nvda-googl-2024-tilt-v1"
EVALUATION_START = date(2024, 1, 2)
LONG = "NVDA"
SHORT = "GOOGL"
MARKET = "QQQ"
SECTOR = "SMH"
MARKET_BETA_RATIO = 2.10
# the pair is held from the start of the window and only stops/de-risks
_HOLD: dict[str, Any] = {
    "require_leg_trends": False, "exit_on_regime": False, "entry_band": 0.0,
}

INSTRUMENTS = (
    Instrument(LONG, "equity", LONG, "USD", "common_stock"),
    Instrument(SHORT, "equity", SHORT, "USD", "common_stock"),
    Instrument(MARKET, "equity", MARKET, "USD", "exchange_traded_fund"),
    Instrument(SECTOR, "equity", SECTOR, "USD", "exchange_traded_fund"),
)

SCHEMES: dict[str, dict[str, Any]] = {
    # timed: the v1 entry/exit rules decide when the pair is on
    "static_beta": {"hedge_mode": "beta"},
    "tilt_1.0": {"hedge_mode": "beta", "tilt_strength": 1.0},
    "equal_static": {"hedge_mode": "equal"},
    "equal_tilt_1.0": {"hedge_mode": "equal", "tilt_strength": 1.0},
    "long_only_nvda": {"hedge_mode": "long_only"},
    # held: enter at the start, no regime exit, only stops and hedge checks
    "hold_static": {**_HOLD, "hedge_mode": "beta"},
    "hold_tilt_1.0": {**_HOLD, "hedge_mode": "beta", "tilt_strength": 1.0},
    "hold_equal": {**_HOLD, "hedge_mode": "equal"},
    "hold_equal_tilt_1.0": {**_HOLD, "hedge_mode": "equal", "tilt_strength": 1.0},
    "hold_market_beta": {**_HOLD, "hedge_mode": "beta", "beta_override": MARKET_BETA_RATIO},
    "hold_market_beta_tilt_1.0": {
        **_HOLD, "hedge_mode": "beta", "beta_override": MARKET_BETA_RATIO,
        "tilt_strength": 1.0,
    },
    # net-exposure grid: static vs profit tilt at the same directional budget
    "hold_static_net05": {**_HOLD, "hedge_mode": "beta", "max_net_exposure": 0.05},
    "hold_static_net10": {**_HOLD, "hedge_mode": "beta", "max_net_exposure": 0.10},
    "hold_static_net20": {**_HOLD, "hedge_mode": "beta", "max_net_exposure": 0.20},
    "hold_static_net35": {**_HOLD, "hedge_mode": "beta", "max_net_exposure": 0.35},
    "hold_tilt_net05": {**_HOLD, "hedge_mode": "beta", "tilt_strength": 1.0, "max_net_exposure": 0.05},
    "hold_tilt_net10": {**_HOLD, "hedge_mode": "beta", "tilt_strength": 1.0, "max_net_exposure": 0.10},
    "hold_tilt_net20": {**_HOLD, "hedge_mode": "beta", "tilt_strength": 1.0, "max_net_exposure": 0.20},
    "hold_tilt_net35": {**_HOLD, "hedge_mode": "beta", "tilt_strength": 1.0, "max_net_exposure": 0.35},
}

NET_CAP_GRID = (0.05, 0.10, 0.20, 0.35)

PRIMARY = (
    "static_beta", "long_only_nvda", "hold_static", "hold_static_net10",
    "hold_tilt_1.0", "hold_market_beta",
)


def _beta_to(curve: Sequence[Mapping[str, Any]], proxy: Sequence[Any]) -> float | None:
    prices = {item.timestamp.isoformat(): item.close for item in proxy}
    positions = {item["timestamp"]: item["equity"] for item in curve}
    strategy_returns: list[float] = []
    proxy_returns: list[float] = []
    stamps = [item.timestamp.isoformat() for item in proxy]
    for index in range(1, len(stamps)):
        previous, current = positions.get(stamps[index - 1]), positions.get(stamps[index])
        if previous is None or current is None or previous <= 0:
            continue
        strategy_returns.append(current / previous - 1)
        proxy_returns.append(prices[stamps[index]] / prices[stamps[index - 1]] - 1)
    if len(strategy_returns) < 20:
        return None
    mean_x = mean(proxy_returns)
    mean_y = mean(strategy_returns)
    covariance = sum(
        (x - mean_x) * (y - mean_y) for x, y in zip(proxy_returns, strategy_returns)
    )
    variance = sum((x - mean_x) ** 2 for x in proxy_returns)
    if variance <= 0:
        return None
    return covariance / variance


def _row(label: str, result: Mapping[str, Any], sector_beta: float | None) -> dict[str, Any]:
    diagnostics = result.get("hedge_diagnostics") or {}
    return {
        "scheme": label,
        "mode": result["hedge_mode"],
        "tilt": result["tilt_strength"],
        "total_return_pct": result["total_return_pct"],
        "annualized_return_pct": result["annualized_return_pct"],
        "max_drawdown_pct": result["max_drawdown_pct"],
        "annualized_volatility_pct": result["annualized_volatility_pct"],
        "sharpe": result["sharpe"],
        "beta_to_qqq": diagnostics.get("pair_beta_to_market"),
        "beta_to_smh": None if sector_beta is None else round(sector_beta, 6),
        "time_in_market_pct": result["time_in_market_pct"],
        "adds": result["adds_executed"],
        "tilt_rebalances": result["tilt_rebalances"],
        "max_net_exposure": result["max_net_exposure_reached"],
        "max_gross": result["max_gross_reached"],
        "fees_paid": result["fees_paid"],
        "slippage_paid": result["slippage_paid"],
        "trade_count": result["trade_count"],
        "exit_counts": result["exit_counts"],
    }


def _run_schemes(
    aligned: Mapping[str, Sequence[Any]], *, start_index: int, end_index: int,
) -> tuple[dict[str, Any], list[dict[str, Any]]]:
    long_bars = aligned[LONG][: end_index + 1]
    short_bars = aligned[SHORT][: end_index + 1]
    market_bars = aligned[MARKET][: end_index + 1]
    sector_bars = aligned[SECTOR][: end_index + 1]
    results: dict[str, Any] = {}
    rows: list[dict[str, Any]] = []
    for label, overrides in SCHEMES.items():
        result = run_relative_strength_hedge(
            long_bars, short_bars,
            strong_symbol=LONG, weak_symbol=SHORT,
            market=market_bars, market_symbol=MARKET,
            evaluation_start_index=start_index,
            include_equity_curve=True,
            **overrides,
        )
        results[label] = result
        rows.append(_row(label, result, _beta_to(result["equity_curve"], sector_bars)))
    return results, rows


def _benchmarks(aligned: Mapping[str, Sequence[Any]], start_index: int) -> dict[str, Any]:
    """Cost-free, stop-free references for the same window."""
    dates = [bar.timestamp for bar in aligned[LONG]]
    long_closes = [bar.close for bar in aligned[LONG]]
    short_closes = [bar.close for bar in aligned[SHORT]]
    market_closes = [bar.close for bar in aligned[MARKET]]

    def market_beta(series: Sequence[float]) -> float | None:
        exposures, values = [], []
        for index in range(start_index + 1, len(dates)):
            exposures.append(market_closes[index] / market_closes[index - 1] - 1)
            values.append(series[index] / series[index - 1] - 1)
        mean_x, mean_y = mean(exposures), mean(values)
        covariance = sum(
            (x - mean_x) * (y - mean_y) for x, y in zip(exposures, values)
        )
        variance = sum((x - mean_x) ** 2 for x in exposures)
        return covariance / variance if variance > 0 else None

    beta_long = market_beta(long_closes)
    beta_short = market_beta(short_closes)
    ratio = beta_long / beta_short if beta_long and beta_short else None
    equal_curve = 1.0
    beta_curve = 1.0
    for index in range(start_index + 1, len(dates)):
        long_return = long_closes[index] / long_closes[index - 1] - 1
        short_return = short_closes[index] / short_closes[index - 1] - 1
        equal_curve *= 1 + 0.5 * long_return - 0.5 * short_return
        if ratio:
            beta_curve *= 1 + (long_return - ratio * short_return) / (1 + ratio)
    return {
        "evaluation_start": dates[start_index].date().isoformat(),
        "evaluation_end": dates[-1].date().isoformat(),
        "nvda_buy_hold_pct": round((long_closes[-1] / long_closes[start_index] - 1) * 100, 4),
        "googl_buy_hold_pct": round((short_closes[-1] / short_closes[start_index] - 1) * 100, 4),
        "market_beta_nvda": None if beta_long is None else round(beta_long, 4),
        "market_beta_googl": None if beta_short is None else round(beta_short, 4),
        "market_beta_ratio": None if ratio is None else round(ratio, 4),
        "equal_notional_long_short_pct": round((equal_curve - 1) * 100, 4),
        "constant_market_beta_long_short_pct": round((beta_curve - 1) * 100, 4),
        "friction": "none: no fees, no slippage, no stops, daily rebalance",
    }


def _grid(rows: Sequence[Mapping[str, Any]]) -> list[dict[str, Any]]:
    by_label = {row["scheme"]: row for row in rows}
    grid = []
    for cap in NET_CAP_GRID:
        suffix = f"{int(round(cap * 100)):02d}"
        grid.append({
            "net_cap": cap,
            "static": by_label.get(f"hold_static_net{suffix}"),
            "tilt": by_label.get(f"hold_tilt_net{suffix}"),
        })
    return grid


def _fmt(value: Any) -> str:
    return "n/a" if value is None else f"{value:.2f}"


def render_markdown(report: Mapping[str, Any]) -> str:
    lines = [
        "# NVDA long / GOOGL short — 2024 start, static hedge vs profit tilt",
        "",
        "Status: **research only**. No promotion, no order permission, no exchange path.",
        "",
        f"- window: {report['window']['start']} → {report['window']['end']} "
        f"(evaluation starts {report['evaluation_start']})",
        f"- bars: {report['bars']} total, {report['evaluation_bars']} evaluated",
        f"- pair: long {LONG} / short {SHORT}; measurement proxies {MARKET} and {SECTOR}",
        "",
        "## Full period",
        "",
        "| scheme | return % | annualized % | max DD % | vol % | Sharpe | β QQQ | β SMH | "
        "time in % | adds | tilt rebalances | max net | fees |",
        "|---|---|---|---|---|---|---|---|---|---|---|---|---|",
    ]
    for row in sorted(report["full_period"], key=lambda item: -item["total_return_pct"]):
        lines.append(
            f"| {row['scheme']} | {_fmt(row['total_return_pct'])} | "
            f"{_fmt(row['annualized_return_pct'])} | {_fmt(row['max_drawdown_pct'])} | "
            f"{_fmt(row['annualized_volatility_pct'])} | {_fmt(row['sharpe'])} | "
            f"{_fmt(row['beta_to_qqq'])} | {_fmt(row['beta_to_smh'])} | "
            f"{_fmt(row['time_in_market_pct'])} | {row['adds']} | "
            f"{row['tilt_rebalances']} | {_fmt(row['max_net_exposure'])} | "
            f"{_fmt(row['fees_paid'])} |"
        )
    lines.extend(["", "## Profit tilt vs static hedge at the same net budget", ""])
    lines.append("| net cap | static return % | static DD % | static Sharpe | tilt return % | tilt DD % | tilt Sharpe |")
    lines.append("|---|---|---|---|---|---|---|")
    for cell in report["net_cap_grid"]:
        static = cell["static"] or {}
        tilt = cell["tilt"] or {}
        lines.append(
            f"| {_fmt(cell['net_cap'])} | {_fmt(static.get('total_return_pct'))} | "
            f"{_fmt(static.get('max_drawdown_pct'))} | {_fmt(static.get('sharpe'))} | "
            f"{_fmt(tilt.get('total_return_pct'))} | {_fmt(tilt.get('max_drawdown_pct'))} | "
            f"{_fmt(tilt.get('sharpe'))} |"
        )
    lines.append("")
    lines.append(
        "Both columns hold the pair from 2024-01-02 with the same stops; only the "
        "net-exposure budget and the tilt rule differ."
    )
    lines.extend(["", "## Cost-free references", ""])
    benchmarks = report["benchmarks"]
    lines.append(f"- buy and hold {LONG}: {_fmt(benchmarks['nvda_buy_hold_pct'])}%")
    lines.append(f"- buy and hold {SHORT}: {_fmt(benchmarks['googl_buy_hold_pct'])}%")
    lines.append(
        f"- equal-notional long/short, daily rebalanced, no costs: "
        f"{_fmt(benchmarks['equal_notional_long_short_pct'])}%"
    )
    lines.append(
        f"- constant market-beta long/short (ratio {_fmt(benchmarks['market_beta_ratio'])}), "
        f"daily rebalanced, no costs: {_fmt(benchmarks['constant_market_beta_long_short_pct'])}%"
    )
    lines.append(
        f"- measured market beta over the window: {LONG} "
        f"{_fmt(benchmarks['market_beta_nvda'])}, {SHORT} "
        f"{_fmt(benchmarks['market_beta_googl'])}"
    )
    lines.extend(["", "## Calendar years", ""])
    schemes = [row["scheme"] for row in report["full_period"]]
    header = "| scheme | " + " | ".join(report["periods"].keys()) + " |"
    lines.append(header)
    lines.append("|---|" + "---|" * len(report["periods"]))
    for scheme in schemes:
        cells = []
        for period in report["periods"].values():
            entry = period.get(scheme)
            cells.append("—" if entry is None else f"{_fmt(entry['total_return_pct'])} / {_fmt(entry['max_drawdown_pct'])}")
        lines.append(f"| {scheme} | " + " | ".join(cells) + " |")
    lines.extend([
        "",
        "Cells are `return % / max drawdown %` inside that calendar year.",
        "",
        "## Parameters",
        "",
    ])
    for key, value in report["parameters"].items():
        lines.append(f"- {key}: {value}")
    lines.extend(["", "## Notes and limits", ""])
    for note in report["limits"]:
        lines.append(f"- {note}")
    lines.append("")
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--start", type=date.fromisoformat, default=DEFAULT_START)
    parser.add_argument("--end", type=date.fromisoformat, default=DEFAULT_END)
    parser.add_argument("--output-dir", type=Path, default=DEFAULT_OUTPUT)
    parser.add_argument("--cache-dir", type=Path, default=None)
    parser.add_argument("--offline", action="store_true")
    parser.add_argument("--no-chart", action="store_true")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    output_dir: Path = args.output_dir
    cache_dir = args.cache_dir or (output_dir / "cache")
    bars_by_symbol, provenance = load_cached_bars(
        INSTRUMENTS, start=args.start, end=args.end,
        cache_dir=cache_dir, offline=args.offline,
    )
    common, aligned = align_on_common_dates(bars_by_symbol)
    dates = list(common)
    start_index = next(
        (index for index, day in enumerate(dates) if day >= EVALUATION_START),
        None,
    )
    if start_index is None:
        raise SystemExit("evaluation start is outside the data window")
    end_index = len(dates) - 1
    results, rows = _run_schemes(aligned, start_index=start_index, end_index=end_index)

    period_windows = {
        "2024": (start_index, _index_on_or_before(dates, date(2024, 12, 31))),
        "2025": (_index_on_or_after(dates, date(2025, 1, 2)), _index_on_or_before(dates, date(2025, 12, 31))),
        "2026": (_index_on_or_after(dates, date(2026, 1, 2)), end_index),
    }
    periods: dict[str, dict[str, Any]] = {}
    for name, (period_start, period_end) in period_windows.items():
        if period_start is None or period_end is None or period_end <= period_start:
            continue
        _, period_rows = _run_schemes(
            aligned, start_index=period_start, end_index=period_end,
        )
        periods[name] = {row["scheme"]: row for row in period_rows}

    report: dict[str, Any] = {
        "generated_at": datetime.now(UTC).isoformat(),
        "research_only": True,
        "order_permission": False,
        "promotion_permission": "none",
        "pair": [LONG, SHORT],
        "window": {"start": dates[0].isoformat(), "end": dates[-1].isoformat()},
        "evaluation_start": dates[start_index].isoformat(),
        "bars": len(dates),
        "evaluation_bars": end_index - start_index + 1,
        "data_provenance": provenance,
        "benchmarks": _benchmarks(aligned, start_index),
        "full_period": rows,
        "net_cap_grid": _grid(rows),
        "periods": periods,
        "runs": results,
        "parameters": results["static_beta"]["parameters"],
        "limits": [
            "Nasdaq daily reference closes substitute for Yahoo, which returned HTTP 403 for this host; split discontinuities are detected and repaired, dividends are not adjusted.",
            "Spot long/short simulation: no borrow fee, locate cost, financing, margin or liquidation modelling.",
            "The 2024 start and the NVDA/GOOGL pair were chosen by the hypothesis, not selected by a rule; treat as one in-sample case.",
            "Profit tilt deliberately raises net exposure toward the winning leg, so a mean-reverting spread hurts more than the static hedge.",
            "The constant market-beta ratio is fitted on the whole window it is evaluated on; it is a diagnostic, not a tradable rule.",
            "Tilt strength, net cap and the hold schemes were not tuned on a holdout; the comparison is descriptive, not a validated selection.",
            "Calendar-year cells are separate simulations restarted with fresh cash, not the same equity path compounded.",
        ],
    }
    output_dir.mkdir(parents=True, exist_ok=True)
    (output_dir / "nvda-googl-2024-tilt-run.json").write_text(
        json.dumps(report, indent=1), encoding="utf-8",
    )
    (output_dir / "nvda-googl-2024-tilt-run.md").write_text(
        render_markdown(report), encoding="utf-8",
    )
    if not args.no_chart:
        try:
            _render_chart(results, output_dir / "nvda-googl-2024-tilt.png")
        except Exception as error:  # pragma: no cover - charting is best effort
            print(f"chart skipped: {type(error).__name__}")

    print(f"window {dates[start_index]}..{dates[end_index]} bars={end_index - start_index + 1}")
    print(f"{'scheme':18s} {'ret%':>8s} {'DD%':>7s} {'vol%':>7s} {'Sharpe':>7s} "
          f"{'bQQQ':>6s} {'bSMH':>6s} {'net':>5s} {'tilt#':>5s}")
    for row in rows:
        print(
            f"{row['scheme']:18s} {row['total_return_pct']:8.2f} {row['max_drawdown_pct']:7.2f} "
            f"{_fmt(row['annualized_volatility_pct']):>7s} {_fmt(row['sharpe']):>7s} "
            f"{_fmt(row['beta_to_qqq']):>6s} {_fmt(row['beta_to_smh']):>6s} "
            f"{_fmt(row['max_net_exposure']):>5s} {row['tilt_rebalances']:5d}"
        )
    return 0


def _index_on_or_after(dates: Sequence[date], target: date) -> int | None:
    for index, day in enumerate(dates):
        if day >= target:
            return index
    return None


def _index_on_or_before(dates: Sequence[date], target: date) -> int | None:
    for index in range(len(dates) - 1, -1, -1):
        if dates[index] <= target:
            return index
    return None


def _render_chart(
    results: Mapping[str, Any], path: Path,
) -> None:  # pragma: no cover - visual artifact only
    import matplotlib

    matplotlib.use("Agg")
    import matplotlib.pyplot as plt

    figure, axes = plt.subplots(2, 1, figsize=(11, 8), sharex=True)
    for label in PRIMARY:
        result = results[label]
        curve = result["equity_curve"]
        stamps = [datetime.fromisoformat(item["timestamp"]) for item in curve]
        equities = [item["equity"] for item in curve]
        axes[0].plot(stamps, equities, label=label, linewidth=1.1)
        peak = equities[0]
        drawdowns = []
        for value in equities:
            peak = max(peak, value)
            drawdowns.append(100 * (value / peak - 1))
        axes[1].plot(stamps, drawdowns, label=label, linewidth=1.0)
    axes[0].set_title("Long NVDA / short GOOGL from 2024: static hedge vs profit tilt")
    axes[0].set_ylabel("equity (USDT)")
    axes[0].legend(loc="upper left", fontsize=8)
    axes[0].grid(alpha=0.25)
    axes[1].set_ylabel("drawdown %")
    axes[1].legend(loc="lower left", fontsize=8)
    axes[1].grid(alpha=0.25)
    figure.tight_layout()
    figure.savefig(path, dpi=130)
    plt.close(figure)


if __name__ == "__main__":
    raise SystemExit(main())
