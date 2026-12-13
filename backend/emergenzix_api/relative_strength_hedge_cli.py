"""Read-only research runner for the relative-strength hedge pair model.

The runner fetches the Yahoo daily AI-hardware cohort, aligns it on common
trading dates, and compares one fixed pair (long MU / short AMD, the thesis
under review) against three control configurations plus a monthly
relative-strength selection ledger.

It cannot place an order, reach any exchange endpoint, or promote a strategy.
Fetched bars are cached as JSON so a later run can be reproduced offline.
"""

from __future__ import annotations

import argparse
import json
from datetime import UTC, date, datetime
from pathlib import Path
from statistics import mean
from types import SimpleNamespace
from typing import Any, Mapping, Sequence

from .cross_asset_daily_lake import (
    DEFAULT_AI_HARDWARE_CATALOG,
    Instrument,
    ProviderError,
    fetch_yahoo_chart,
    load_catalog,
)
from .relative_strength_hedge import (
    run_relative_strength_hedge,
    select_relative_strength_pair,
)

DEFAULT_START = date(2021, 12, 1)
DEFAULT_END = date(2026, 12, 10)
DEFAULT_OUTPUT = Path("outputs") / "relative-strength-hedge-v1"
SHORT_HISTORY_ID = "SHAZ"
FIXED_PAIR = ("MU", "AMD")
FORMATION_BARS = 126
SKIP_BARS = 5


class ResearchRunError(RuntimeError):
    """Sanitized runner failure suitable for operator output."""


def _cache_path(cache_dir: Path, symbol: str, start: date, end: date) -> Path:
    return cache_dir / f"{symbol.replace('/', '-')}-{start.isoformat()}-{end.isoformat()}.json"


def load_cached_bars(
    instruments: Sequence[Instrument], *, start: date, end: date, cache_dir: Path,
    offline: bool, timeout: float = 30.0,
) -> tuple[dict[str, list[dict[str, Any]]], list[dict[str, Any]]]:
    """Return normalized daily bars per instrument, refreshing the cache when allowed."""
    bars_by_symbol: dict[str, list[dict[str, Any]]] = {}
    provenance: list[dict[str, Any]] = []
    cache_dir.mkdir(parents=True, exist_ok=True)
    for instrument in instruments:
        path = _cache_path(cache_dir, instrument.instrument_id, start, end)
        source = "cache"
        if not offline:
            try:
                _, fetched = fetch_yahoo_chart(instrument, start=start, end=end, timeout=timeout)
            except ProviderError as error:
                if not path.exists():
                    raise ResearchRunError(
                        f"{instrument.instrument_id}: provider failed and no cache exists"
                    ) from error
                fetched = None
            if fetched:
                path.write_text(json.dumps({
                    "instrument_id": instrument.instrument_id,
                    "vendor_symbol": instrument.vendor_symbol,
                    "start": start.isoformat(),
                    "end": end.isoformat(),
                    "fetched_at": datetime.now(UTC).isoformat(),
                    "bars": [
                        {
                            "timestamp": bar["timestamp"].isoformat(),
                            "open": bar["open"], "close": bar["close"],
                            "high": bar["high"], "low": bar["low"],
                            "volume": bar["volume"],
                        }
                        for bar in fetched
                    ],
                }, indent=1), encoding="utf-8")
                source = "provider"
        if not path.exists():
            raise ResearchRunError(
                f"{instrument.instrument_id}: no cached bars; rerun without --offline"
            )
        payload = json.loads(path.read_text(encoding="utf-8"))
        bars = [
            {
                "timestamp": datetime.fromisoformat(item["timestamp"]),
                "open": float(item["open"]), "close": float(item["close"]),
                "high": float(item["high"]), "low": float(item["low"]),
                "volume": item["volume"],
            }
            for item in payload["bars"]
        ]
        bars.sort(key=lambda item: item["timestamp"])
        bars_by_symbol[instrument.instrument_id] = bars
        provenance.append({
            "instrument_id": instrument.instrument_id,
            "vendor_symbol": payload["vendor_symbol"],
            "rows": len(bars),
            "first": bars[0]["timestamp"].date().isoformat() if bars else None,
            "last": bars[-1]["timestamp"].date().isoformat() if bars else None,
            "source": source,
        })
    return bars_by_symbol, provenance


def align_on_common_dates(
    bars_by_symbol: Mapping[str, Sequence[Mapping[str, Any]]],
) -> tuple[list[date], dict[str, list[SimpleNamespace]]]:
    """Inner-join instruments on calendar date without filling either series."""
    dates_per_symbol = {
        symbol: {bar["timestamp"].date() for bar in bars}
        for symbol, bars in bars_by_symbol.items()
    }
    common = sorted(set.intersection(*dates_per_symbol.values()))
    if len(common) < FORMATION_BARS + SKIP_BARS + 10:
        raise ResearchRunError("common history is too short for the formation window")
    lookup = {
        symbol: {bar["timestamp"].date(): bar for bar in bars}
        for symbol, bars in bars_by_symbol.items()
    }
    aligned: dict[str, list[SimpleNamespace]] = {}
    for symbol in bars_by_symbol:
        series = []
        for day in common:
            bar = lookup[symbol][day]
            series.append(SimpleNamespace(
                timestamp=datetime.combine(day, datetime.min.time(), tzinfo=UTC),
                open=bar["open"], close=bar["close"],
                high=bar["high"], low=bar["low"], volume=bar["volume"],
            ))
        aligned[symbol] = series
    return common, aligned


def equal_weight_proxy(
    aligned: Mapping[str, Sequence[SimpleNamespace]],
) -> list[SimpleNamespace]:
    """Equal-weight index of the aligned cohort, used only to measure hedge beta."""
    symbols = sorted(aligned)
    length = len(aligned[symbols[0]])
    level = 100.0
    series = [SimpleNamespace(timestamp=aligned[symbols[0]][0].timestamp, open=level, close=level)]
    for index in range(1, length):
        daily = mean(
            aligned[symbol][index].close / aligned[symbol][index - 1].close - 1
            for symbol in symbols
        )
        level *= 1 + daily
        series.append(SimpleNamespace(
            timestamp=aligned[symbols[0]][index].timestamp, open=level, close=level,
        ))
    return series


def build_ledger(
    aligned: Mapping[str, Sequence[SimpleNamespace]], *, step_bars: int = 21,
) -> list[dict[str, Any]]:
    """Monthly relative-strength ranking with no look-ahead beyond the slice."""
    symbols = sorted(aligned)
    length = len(aligned[symbols[0]])
    needed = FORMATION_BARS + SKIP_BARS
    entries: list[dict[str, Any]] = []
    for end_index in range(needed, length, step_bars):
        slice_ = {symbol: aligned[symbol][:end_index + 1] for symbol in symbols}
        try:
            selection = select_relative_strength_pair(
                slice_, formation_bars=FORMATION_BARS, skip_bars=SKIP_BARS,
            )
        except ValueError:
            continue
        entries.append({
            "as_of": selection["as_of"],
            "strong": selection["strong"],
            "weak": selection["weak"],
            "spread_score": selection["spread_score"],
            "ordered": selection["ordered"],
        })
    return entries


def summarize_ledger(entries: Sequence[Mapping[str, Any]]) -> dict[str, Any]:
    if not entries:
        return {"months": 0}
    pair_counts: dict[str, int] = {}
    for entry in entries:
        key = f"{entry['strong']}/{entry['weak']}"
        pair_counts[key] = pair_counts.get(key, 0) + 1
    fixed = [entry for entry in entries if (
        entry["strong"], entry["weak"]
    ) == FIXED_PAIR]
    return {
        "months": len(entries),
        "first_month": entries[0]["as_of"],
        "last_month": entries[-1]["as_of"],
        "pair_counts": dict(sorted(pair_counts.items(), key=lambda item: (-item[1], item[0]))),
        "fixed_pair_months": len(fixed),
        "fixed_pair_share_pct": round(100 * len(fixed) / len(entries), 4),
        "months_mu_strongest": sum(1 for entry in entries if entry["strong"] == "MU"),
        "months_amd_weakest": sum(1 for entry in entries if entry["weak"] == "AMD"),
    }


def run_fixed_pair_comparison(
    aligned: Mapping[str, Sequence[SimpleNamespace]], proxy: Sequence[SimpleNamespace],
) -> dict[str, Any]:
    strong_symbol, weak_symbol = FIXED_PAIR
    results: dict[str, Any] = {}
    for label, mode in (
        ("hedged_beta", "beta"),
        ("hedged_equal_notional", "equal"),
        ("long_only_strong", "long_only"),
    ):
        results[label] = run_relative_strength_hedge(
            aligned[strong_symbol], aligned[weak_symbol],
            strong_symbol=strong_symbol, weak_symbol=weak_symbol,
            market=proxy, market_symbol="AI_HARDWARE_EQUAL_WEIGHT",
            hedge_mode=mode, include_equity_curve=True,
        )
    reversed_pair = run_relative_strength_hedge(
        aligned[weak_symbol], aligned[strong_symbol],
        strong_symbol=weak_symbol, weak_symbol=strong_symbol,
        market=proxy, market_symbol="AI_HARDWARE_EQUAL_WEIGHT",
        hedge_mode="beta", include_equity_curve=True,
    )
    return {"runs": results, "reversed_pair": reversed_pair}


def _metric_row(name: str, result: Mapping[str, Any]) -> dict[str, Any]:
    diagnostics = result.get("hedge_diagnostics") or {}
    return {
        "run": name,
        "pair": f"{result['pair'][0]} long / {result['pair'][1]} short",
        "mode": result["hedge_mode"],
        "total_return_pct": result["total_return_pct"],
        "annualized_return_pct": result["annualized_return_pct"],
        "max_drawdown_pct": result["max_drawdown_pct"],
        "sharpe": result["sharpe"],
        "annualized_volatility_pct": result["annualized_volatility_pct"],
        "beta_to_proxy": diagnostics.get("pair_beta_to_market"),
        "r2_to_proxy": diagnostics.get("pair_r2_to_market"),
        "residual_volatility_pct": diagnostics.get("residual_volatility_pct"),
        "down_market_capture": diagnostics.get("down_market_capture"),
        "time_in_market_pct": result["time_in_market_pct"],
        "adds_executed": result["adds_executed"],
        "double_kill_bars": result["double_kill_bars"],
        "fees_paid": result["fees_paid"],
        "slippage_paid": result["slippage_paid"],
        "turnover": result["turnover"],
        "exit_counts": result["exit_counts"],
        "max_gross_reached": result["max_gross_reached"],
    }


def render_markdown(report: Mapping[str, Any]) -> str:
    lines: list[str] = []
    lines.append("# Relative-Strength Hedge Pair — research run\n")
    lines.append(
        "Status: **research only**. No strategy promotion, no order permission, "
        "no exchange execution.\n"
    )
    lines.append(f"- generated: {report['generated_at']}")
    lines.append(f"- window: {report['window']['start']} → {report['window']['end']}")
    lines.append(f"- bars evaluated: {report['bars_evaluated']}")
    lines.append(f"- fixed pair: {FIXED_PAIR[0]} long / {FIXED_PAIR[1]} short\n")
    lines.append("## Data provenance\n")
    lines.append("| instrument | vendor | rows | first | last | source |")
    lines.append("|---|---|---|---|---|---|")
    for row in report["data_provenance"]:
        lines.append(
            f"| {row['instrument_id']} | {row['vendor_symbol']} | {row['rows']} | "
            f"{row['first']} | {row['last']} | {row['source']} |"
        )
    lines.append("")
    lines.append("## Run comparison\n")
    lines.append(
        "| run | total % | annualized % | max DD % | Sharpe | beta to proxy | R² | "
        "down capture | time in market % | adds | double-kill bars | fees |"
    )
    lines.append("|---|---|---|---|---|---|---|---|---|---|---|---|")
    def fmt(value: Any) -> str:
        return "n/a" if value is None else f"{value:.3f}"

    for row in report["metrics"]:
        lines.append(
            f"| {row['run']} | {fmt(row['total_return_pct'])} | "
            f"{fmt(row['annualized_return_pct'])} | {fmt(row['max_drawdown_pct'])} | "
            f"{fmt(row['sharpe'])} | {fmt(row['beta_to_proxy'])} | "
            f"{fmt(row['r2_to_proxy'])} | {fmt(row['down_market_capture'])} | "
            f"{fmt(row['time_in_market_pct'])} | {row['adds_executed']} | "
            f"{row['double_kill_bars']} | {fmt(row['fees_paid'])} |"
        )
    lines.append("")
    lines.append("## Selection ledger\n")
    summary = report["selection_summary"]
    lines.append(f"- months evaluated: {summary['months']}")
    lines.append(
        f"- MU/AMD was the rule's pick in {summary['fixed_pair_months']} months "
        f"({summary['fixed_pair_share_pct']}%)"
    )
    lines.append(
        f"- MU was the strongest name in {summary['months_mu_strongest']} months; "
        f"AMD was the weakest in {summary['months_amd_weakest']} months."
    )
    lines.append("")
    lines.append("| pair | months |")
    lines.append("|---|---|")
    for pair, count in summary["pair_counts"].items():
        lines.append(f"| {pair} | {count} |")
    lines.append("")
    lines.append("## Parameters (hedged beta run)\n")
    for key, value in report["parameters"].items():
        lines.append(f"- {key}: {value}")
    lines.append("")
    lines.append("## Interpretation limits\n")
    for limit in report["limits"]:
        lines.append(f"- {limit}")
    lines.append("")
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--start", type=date.fromisoformat, default=DEFAULT_START)
    parser.add_argument("--end", type=date.fromisoformat, default=DEFAULT_END)
    parser.add_argument("--output-dir", type=Path, default=DEFAULT_OUTPUT)
    parser.add_argument("--cache-dir", type=Path, default=None)
    parser.add_argument("--catalog", type=Path, default=DEFAULT_AI_HARDWARE_CATALOG)
    parser.add_argument("--offline", action="store_true")
    parser.add_argument("--timeout", type=float, default=30.0)
    parser.add_argument("--no-chart", action="store_true")
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    output_dir: Path = args.output_dir
    cache_dir = args.cache_dir or (output_dir / "cache")
    catalog_id, instruments = load_catalog(Path(args.catalog))
    panel = [item for item in instruments if item.instrument_id != SHORT_HISTORY_ID]
    bars_by_symbol, provenance = load_cached_bars(
        panel, start=args.start, end=args.end, cache_dir=cache_dir,
        offline=args.offline, timeout=args.timeout,
    )
    common, aligned = align_on_common_dates(bars_by_symbol)
    proxy = equal_weight_proxy(aligned)
    runs = run_fixed_pair_comparison(aligned, proxy)
    ledger = build_ledger(aligned)
    selection_summary = summarize_ledger(ledger)

    metrics = [_metric_row(label, result) for label, result in runs["runs"].items()]
    metrics.append(_metric_row("reversed_pair", runs["reversed_pair"]))
    report: dict[str, Any] = {
        "generated_at": datetime.now(UTC).isoformat(),
        "catalog_id": catalog_id,
        "research_only": True,
        "promotion_permission": "none",
        "order_permission": False,
        "window": {"start": common[0].isoformat(), "end": common[-1].isoformat()},
        "bars_evaluated": len(common),
        "data_provenance": provenance,
        "metrics": metrics,
        "runs": runs,
        "selection_ledger": ledger,
        "selection_summary": selection_summary,
        "parameters": runs["runs"]["hedged_beta"]["parameters"],
        "limits": [
            "Daily Yahoo reference closes, not an execution venue; no intraday path is modelled.",
            "The pair is simulated as spot long/short with no borrow cost, funding, or margin call.",
            "Shorting a US equity realistically requires borrow availability and short interest cost "
            "that a zero-borrow simulation ignores.",
            "The fixed MU/AMD pair was named in the hypothesis before this run; it is a single "
            "in-sample pair, not evidence of a repeatable edge.",
            "The equal-weight cohort index is a research measurement proxy, not a tradable index.",
            "Corporate actions are not adjusted: raw provider closes are used, so a split inside "
            "the window would corrupt the spread.",
            "Selection ledger entries are descriptive; no walk-forward promotion decision is made here.",
        ],
    }
    output_dir.mkdir(parents=True, exist_ok=True)
    (output_dir / "relative-strength-hedge-run.json").write_text(
        json.dumps(report, indent=1), encoding="utf-8",
    )
    (output_dir / "relative-strength-hedge-run.md").write_text(
        render_markdown(report), encoding="utf-8",
    )
    if not args.no_chart:
        try:
            _render_chart(runs, ledger, output_dir / "relative-strength-hedge-equity.png")
        except Exception as error:  # pragma: no cover - charting is best effort
            print(f"chart skipped: {type(error).__name__}")
    print(f"bars={len(common)} window={common[0]}..{common[-1]} output={output_dir}")
    for row in metrics:
        print(
            f"{row['run']:22s} ret={row['total_return_pct']:9.3f}% "
            f"dd={row['max_drawdown_pct']:7.3f}% beta={row['beta_to_proxy']} "
            f"adds={row['adds_executed']}"
        )
    print(
        f"selection: MU/AMD picked in {selection_summary['fixed_pair_months']}"
        f"/{selection_summary['months']} months"
    )
    return 0


def _render_chart(
    runs: Mapping[str, Any], ledger: Sequence[Mapping[str, Any]], path: Path,
) -> None:  # pragma: no cover - visual artifact only
    import matplotlib

    matplotlib.use("Agg")
    import matplotlib.pyplot as plt

    figure, axes = plt.subplots(2, 1, figsize=(11, 8), sharex=True)
    for label, result in runs["runs"].items():
        curve = result["equity_curve"]
        stamps = [datetime.fromisoformat(item["timestamp"]) for item in curve]
        equities = [item["equity"] for item in curve]
        axes[0].plot(stamps, equities, label=f"{label} ({result['hedge_mode']})")
        peak = equities[0]
        drawdowns = []
        for value in equities:
            peak = max(peak, value)
            drawdowns.append(100 * (value / peak - 1))
        axes[1].plot(stamps, drawdowns, label=label)
    axes[0].set_title("Relative-strength hedge: long MU / short AMD and controls")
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
