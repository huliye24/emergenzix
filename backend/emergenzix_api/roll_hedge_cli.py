"""Rolling-add ("滚仓") comparison for a hedged pair from 2024.

Runs the profit-funded roll engine against the fixed-step pyramid on the same
window, pair and costs. The roll rule set follows the repository's market-trace
records: A spends principal risk, D+ spends only net locked profit, every
tranche has its own stop and review clock, and an 8% campaign drawdown ends the
book.

Read-only research: no order, no promotion, no exchange path.
"""

from __future__ import annotations

import argparse
import json
from datetime import UTC, date, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

from .cross_asset_daily_lake import Instrument
from .megacap_pair_tilt_cli import _beta_to
from .profit_roll_hedge import run_profit_roll_hedge
from .relative_strength_hedge import run_relative_strength_hedge
from .relative_strength_hedge_cli import align_on_common_dates, load_cached_bars

DEFAULT_START = date(2023, 6, 1)
DEFAULT_END = date(2026, 12, 10)
EVALUATION_START = date(2024, 1, 2)
DEFAULT_OUTPUT = Path("outputs") / "roll-hedge-2024-v1"
REPO_ROOT = Path(__file__).resolve().parents[2]

PAIRS: dict[str, dict[str, Any]] = {
    "NVDA/GOOGL": {
        "long": "NVDA",
        "short": "GOOGL",
        "market": "QQQ",
        "sector": "SMH",
        "cache": REPO_ROOT / "outputs" / "nvda-googl-2024-tilt-v1" / "cache",
        "start": date(2023, 6, 1),
    },
    "MU/AMD": {
        "long": "MU",
        "short": "AMD",
        "market": None,
        "sector": None,
        "cache": REPO_ROOT / "outputs" / "relative-strength-hedge-v1" / "cache",
        "start": date(2021, 12, 1),
    },
}

FIXED_PYRAMID = {
    "require_leg_trends": False, "exit_on_regime": False, "entry_band": 0.0,
}
ROLL_BASE = {
    "require_leg_trends": False, "exit_on_regime": False, "entry_band": 0.0,
    "initial_weight": 0.5, "stop_unit": 0.02, "trail_ratio": 0.5,
    "review_bars": 5, "max_tranches": 6, "add_spacing": 1.0,
    "profit_budget_fraction": 1.0, "campaign_drawdown": 0.08,
}


def _instruments(spec: Mapping[str, Any]) -> list[Instrument]:
    instruments = [
        Instrument(spec["long"], "equity", spec["long"], "USD", "common_stock"),
        Instrument(spec["short"], "equity", spec["short"], "USD", "common_stock"),
    ]
    for extra in (spec["market"], spec["sector"]):
        if extra:
            instruments.append(
                Instrument(extra, "equity", extra, "USD", "exchange_traded_fund")
            )
    return instruments


def _row(name: str, result: Mapping[str, Any], sector_beta: float | None) -> dict[str, Any]:
    diagnostics = result.get("hedge_diagnostics") or {}
    return {
        "scheme": name,
        "total_return_pct": result["total_return_pct"],
        "annualized_return_pct": result["annualized_return_pct"],
        "max_drawdown_pct": result["max_drawdown_pct"],
        "annualized_volatility_pct": result["annualized_volatility_pct"],
        "sharpe": result["sharpe"],
        "beta_to_qqq": diagnostics.get("pair_beta_to_market"),
        "beta_to_smh": None if sector_beta is None else round(sector_beta, 6),
        "time_in_market_pct": result["time_in_market_pct"],
        "fees_paid": result["fees_paid"],
        "tranches": result.get("tranches_opened"),
        "max_gross": result.get("max_gross_reached"),
        "first_add_locked_pct": result.get("first_add_locked_pct"),
        "max_locked_pct": result.get("max_locked_profit_pct"),
    }


def _run(
    aligned: Mapping[str, Sequence[Any]], spec: Mapping[str, Any],
    start_index: int, end_index: int,
) -> tuple[dict[str, Any], list[dict[str, Any]]]:
    long_bars = aligned[spec["long"]][: end_index + 1]
    short_bars = aligned[spec["short"]][: end_index + 1]
    market_bars = aligned[spec["market"]][: end_index + 1] if spec["market"] else None
    sector_bars = aligned[spec["sector"]][: end_index + 1] if spec["sector"] else None
    common = dict(
        strong_symbol=spec["long"], weak_symbol=spec["short"],
        market=market_bars, market_symbol=spec["market"],
        evaluation_start_index=start_index, include_equity_curve=True,
    )
    results: dict[str, Any] = {}
    rows: list[dict[str, Any]] = []

    base = run_relative_strength_hedge(
        long_bars, short_bars, hedge_mode="beta", **common, **FIXED_PYRAMID,
    )
    results["fixed_pyramid"] = base
    rows.append(_row("fixed_pyramid", base, _sector_beta(base, sector_bars)))
    results["long_only"] = run_relative_strength_hedge(
        long_bars, short_bars, hedge_mode="long_only", **common, **FIXED_PYRAMID,
    )
    rows.append(_row("long_only", results["long_only"], _sector_beta(results["long_only"], sector_bars)))

    for label, overrides in (
        ("roll_cap1", {"gross_cap": 1.0}),
        ("roll_cap2", {"gross_cap": 2.0}),
        ("roll_cap3", {"gross_cap": 3.0}),
        ("roll_cap2_fin", {"gross_cap": 2.0, "financing_bps_per_bar": 0.2}),
        ("roll_cap2_fast", {"gross_cap": 2.0, "review_bars": 2}),
        ("roll_cap2_halfbudget", {"gross_cap": 2.0, "profit_budget_fraction": 0.5}),
        ("roll_tuned", {
            "gross_cap": 2.0, "review_bars": 10, "trail_ratio": 0.8,
            "stop_unit": 0.02, "cooldown_bars": 5,
        }),
        ("roll_wide", {
            "gross_cap": 1.0, "review_bars": 10, "trail_ratio": 0.5,
            "stop_unit": 0.05, "cooldown_bars": 10,
        }),
    ):
        parameters = {**common, **ROLL_BASE, **overrides}
        result = run_profit_roll_hedge(long_bars, short_bars, **parameters)
        results[label] = result
        rows.append(_row(label, result, _sector_beta(result, sector_bars)))
    return results, rows


def _sector_beta(result: Mapping[str, Any], sector_bars: Sequence[Any] | None) -> float | None:
    if not sector_bars:
        return None
    curve = result.get("equity_curve")
    if not curve:
        return None
    return _beta_to(curve, sector_bars)


def _fmt(value: Any) -> str:
    return "n/a" if value is None else f"{value:.2f}"


def render_markdown(report: Mapping[str, Any]) -> str:
    lines = [
        f"# Rolling adds (滚仓) on a hedged pair — {report['pair']}",
        "",
        "Status: **research only**. No promotion, no order permission.",
        "",
        f"- window: {report['window']['start']} → {report['window']['end']} "
        f"(evaluation starts {report['evaluation_start']})",
        f"- bars: {report['bars']} total, {report['evaluation_bars']} evaluated",
        f"- data: {'cache of the Nasdaq fetch' if report['pair'].startswith('NVDA') else 'cache of the Yahoo fetch'}",
        "",
        "## Schemes",
        "",
        "| scheme | return % | annualized % | max DD % | vol % | Sharpe | β QQQ | β SMH | "
        "time in % | tranches | first add funded % | max locked % | fees |",
        "|---|---|---|---|---|---|---|---|---|---|---|---|---|",
    ]
    for row in sorted(report["rows"], key=lambda item: -item["total_return_pct"]):
        lines.append(
            f"| {row['scheme']} | {_fmt(row['total_return_pct'])} | "
            f"{_fmt(row['annualized_return_pct'])} | {_fmt(row['max_drawdown_pct'])} | "
            f"{_fmt(row['annualized_volatility_pct'])} | {_fmt(row['sharpe'])} | "
            f"{_fmt(row['beta_to_qqq'])} | {_fmt(row['beta_to_smh'])} | "
            f"{_fmt(row['time_in_market_pct'])} | "
            f"{'—' if row['tranches'] is None else row['tranches']} | "
            f"{_fmt(row['first_add_locked_pct'])} | {_fmt(row['max_locked_pct'])} | "
            f"{_fmt(row['fees_paid'])} |"
        )
    lines.extend(["", "## Calendar years", ""])
    periods = list(report["periods"].keys())
    lines.append("| scheme | " + " | ".join(periods) + " |")
    lines.append("|---|" + "---|" * len(periods))
    for scheme in [row["scheme"] for row in report["rows"]]:
        cells = []
        for period in report["periods"].values():
            entry = period.get(scheme)
            cells.append(
                "—" if entry is None
                else f"{_fmt(entry['total_return_pct'])} / {_fmt(entry['max_drawdown_pct'])}"
            )
        lines.append(f"| {scheme} | " + " | ".join(cells) + " |")
    lines.extend([
        "",
        "Cells are `return % / max drawdown %` for that calendar year, each restarted"
        " with fresh cash.",
        "",
        "## Roll parameters",
        "",
    ])
    for key, value in report["roll_parameters"].items():
        lines.append(f"- {key}: {value}")
    lines.extend(["", "## Rules taken from the repository records", ""])
    for note in report["rules"]:
        lines.append(f"- {note}")
    lines.extend(["", "## Limits", ""])
    for note in report["limits"]:
        lines.append(f"- {note}")
    lines.append("")
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pair", choices=sorted(PAIRS), default="NVDA/GOOGL")
    parser.add_argument("--end", type=date.fromisoformat, default=DEFAULT_END)
    parser.add_argument("--output-dir", type=Path, default=DEFAULT_OUTPUT)
    parser.add_argument("--offline", action="store_true")
    parser.add_argument("--no-chart", action="store_true")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    spec = PAIRS[args.pair]
    start: date = spec["start"]
    output_dir: Path = args.output_dir / args.pair.replace("/", "-")
    cache_dir: Path = spec["cache"]
    bars_by_symbol, provenance = load_cached_bars(
        _instruments(spec), start=start, end=args.end, cache_dir=cache_dir,
        offline=args.offline,
    )
    common, aligned = align_on_common_dates(bars_by_symbol)
    dates = list(common)
    start_index = next(
        (index for index, day in enumerate(dates) if day >= EVALUATION_START), None
    )
    if start_index is None:
        raise SystemExit("evaluation start is outside the data window")
    end_index = len(dates) - 1
    results, rows = _run(aligned, spec, start_index, end_index)

    period_windows = {
        "2024": (start_index, _on_or_before(dates, date(2024, 12, 31))),
        "2025": (_on_or_after(dates, date(2025, 1, 2)), _on_or_before(dates, date(2025, 12, 31))),
        "2026": (_on_or_after(dates, date(2026, 1, 2)), end_index),
    }
    periods: dict[str, dict[str, Any]] = {}
    for name, (period_start, period_end) in period_windows.items():
        if period_start is None or period_end is None or period_end <= period_start:
            continue
        _, period_rows = _run(aligned, spec, period_start, period_end)
        periods[name] = {row["scheme"]: row for row in period_rows}

    roll_parameters = dict(ROLL_BASE)
    roll_parameters.update({"gross_cap": 2.0})
    report: dict[str, Any] = {
        "generated_at": datetime.now(UTC).isoformat(),
        "research_only": True,
        "order_permission": False,
        "promotion_permission": "none",
        "pair": args.pair,
        "window": {"start": dates[0].isoformat(), "end": dates[-1].isoformat()},
        "evaluation_start": dates[start_index].isoformat(),
        "bars": len(dates),
        "evaluation_bars": end_index - start_index + 1,
        "data_provenance": provenance,
        "rows": rows,
        "periods": periods,
        "roll_parameters": roll_parameters,
        "runs": results,
        "rules": [
            "First tranche spends principal risk; later tranches spend only max(0, locked profit - open risk).",
            "Each tranche carries its own stop, entry and review clock, so exits are partial.",
            "The first review may only reduce risk; a second independent advance may cross entry and lock profit.",
            "Adds need a new spread pivot at least one stop unit above the previous add.",
            "An 8% equity drawdown from the campaign peak ends the campaign.",
        ],
        "limits": [
            "Daily closes only; the repository records use 15-minute bars with 4-hour structure reviews, which a daily series cannot reproduce.",
            "Tranche stops are modelled in spread-return units, not as real exchange orders with slippage through the stop.",
            "Gross above 1x is simulated leverage: the gross cap stands in for margin capacity and no liquidation is modelled.",
            "Borrow, locate and financing costs are zero unless a financing variant is shown.",
            "The 2024 start and the pair are the hypothesis, not a rule-selected sample; every number is in-sample.",
            "Calendar-year cells restart with fresh cash and do not compound into the full-period figure.",
        ],
    }
    output_dir.mkdir(parents=True, exist_ok=True)
    (output_dir / "roll-hedge-run.json").write_text(
        json.dumps(report, indent=1), encoding="utf-8",
    )
    (output_dir / "roll-hedge-run.md").write_text(
        render_markdown(report), encoding="utf-8",
    )
    if not args.no_chart:
        try:
            _render_chart(results, output_dir / "roll-hedge.png")
        except Exception as error:  # pragma: no cover - best effort
            print(f"chart skipped: {type(error).__name__}")

    print(f"pair={args.pair} window {dates[start_index]}..{dates[end_index]} "
          f"bars={end_index - start_index + 1}")
    print(f"{'scheme':20s} {'ret%':>8s} {'ann%':>7s} {'DD%':>7s} {'vol%':>7s} "
          f"{'Sharpe':>7s} {'tr':>3s} {'1stAdd%':>8s} {'maxGr':>6s}")
    for row in rows:
        print(
            f"{row['scheme']:20s} {row['total_return_pct']:8.2f} "
            f"{row['annualized_return_pct']:7.2f} {row['max_drawdown_pct']:7.2f} "
            f"{_fmt(row['annualized_volatility_pct']):>7s} {_fmt(row['sharpe']):>7s} "
            f"{'—' if row['tranches'] is None else row['tranches']:>3} "
            f"{_fmt(row['first_add_locked_pct']):>8s} {_fmt(row['max_gross']):>6s}"
        )
    return 0


def _on_or_after(dates: Sequence[date], target: date) -> int | None:
    for index, day in enumerate(dates):
        if day >= target:
            return index
    return None


def _on_or_before(dates: Sequence[date], target: date) -> int | None:
    for index in range(len(dates) - 1, -1, -1):
        if dates[index] <= target:
            return index
    return None


def _render_chart(results: Mapping[str, Any], path: Path) -> None:  # pragma: no cover
    import matplotlib

    matplotlib.use("Agg")
    import matplotlib.pyplot as plt

    figure, axes = plt.subplots(2, 1, figsize=(11, 8), sharex=True)
    for label in ("fixed_pyramid", "long_only", "roll_cap1", "roll_cap2", "roll_cap3"):
        curve = results[label]["equity_curve"]
        stamps = [datetime.fromisoformat(item["timestamp"]) for item in curve]
        equities = [item["equity"] for item in curve]
        axes[0].plot(stamps, equities, label=label, linewidth=1.1)
        peak = equities[0]
        drawdowns = []
        for value in equities:
            peak = max(peak, value)
            drawdowns.append(100 * (value / peak - 1))
        axes[1].plot(stamps, drawdowns, label=label, linewidth=1.0)
    axes[0].set_title("Profit-funded rolling adds vs fixed-step pyramid (from 2024)")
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
