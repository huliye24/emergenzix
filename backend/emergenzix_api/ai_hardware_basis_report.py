"""Daily basis between Binance tokenized equities and the underlying stock closes.

Read-only research. The two cohorts are joined on calendar date and compared; neither
series ever fills a missing bar in the other. Output is advisory and grants no
promotion, strategy, or order permission.
"""

from __future__ import annotations

import argparse
import json
import math
from datetime import UTC, date, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

from .binance_equity_token import (
    TOKENS,
    TokenInstrument,
    TokenProviderError,
    fetch_klines,
    parse_klines,
)
from .cross_asset_daily_lake import (
    DEFAULT_AI_HARDWARE_CATALOG,
    Instrument,
    ProviderError,
    fetch_yahoo_chart,
    load_catalog,
)


REPORT_SCHEMA_VERSION = "tokenized-equity-basis-v1"


def _closes_by_date(bars: Sequence[Mapping[str, Any]]) -> dict[date, float]:
    closes: dict[date, float] = {}
    for bar in bars:
        close = float(bar["close"])
        if close <= 0 or not math.isfinite(close):
            continue
        closes[bar["timestamp"].astimezone(UTC).date()] = close
    return closes


def align_daily(
    stock_bars: Sequence[Mapping[str, Any]], token_bars: Sequence[Mapping[str, Any]]
) -> list[dict[str, Any]]:
    """Join the two cohorts on calendar date without repairing either one."""
    stock = _closes_by_date(stock_bars)
    token = _closes_by_date(token_bars)
    common = sorted(set(stock) & set(token))
    return [
        {
            "date": day.isoformat(),
            "stock_close": stock[day],
            "token_close": token[day],
            "basis_pct": (token[day] / stock[day] - 1.0) * 100.0,
        }
        for day in common
    ]


def _pearson(pairs: Sequence[tuple[float, float]]) -> float | None:
    if len(pairs) < 3:
        return None
    xs = [item[0] for item in pairs]
    ys = [item[1] for item in pairs]
    x_mean = sum(xs) / len(xs)
    y_mean = sum(ys) / len(ys)
    numerator = sum((x - x_mean) * (y - y_mean) for x, y in pairs)
    denominator = math.sqrt(
        sum((x - x_mean) ** 2 for x in xs) * sum((y - y_mean) ** 2 for y in ys)
    )
    return numerator / denominator if denominator else None


def summarize_basis(series: Sequence[Mapping[str, Any]]) -> dict[str, Any]:
    if not series:
        return {"common_days": 0}
    basis = sorted(float(item["basis_pct"]) for item in series)
    count = len(basis)
    mean = sum(basis) / count
    middle = count // 2
    median = basis[middle] if count % 2 else (basis[middle - 1] + basis[middle]) / 2
    variance = sum((value - mean) ** 2 for value in basis) / count
    returns = []
    for previous, current in zip(series, series[1:]):
        stock_previous = float(previous["stock_close"])
        token_previous = float(previous["token_close"])
        if stock_previous <= 0 or token_previous <= 0:
            continue
        returns.append((
            math.log(float(current["stock_close"]) / stock_previous),
            math.log(float(current["token_close"]) / token_previous),
        ))
    return {
        "common_days": count,
        "first_date": series[0]["date"],
        "last_date": series[-1]["date"],
        "mean_basis_pct": round(mean, 4),
        "median_basis_pct": round(median, 4),
        "stdev_basis_pct": round(math.sqrt(variance), 4),
        "min_basis_pct": round(basis[0], 4),
        "max_basis_pct": round(basis[-1], 4),
        "latest_basis_pct": round(float(series[-1]["basis_pct"]), 4),
        "daily_return_correlation": (
            round(correlation, 4) if (correlation := _pearson(returns)) is not None else None
        ),
        "return_days": len(returns),
    }


def _liquidity_from_intraday(bars: Sequence[Mapping[str, Any]], interval: str) -> dict[str, Any]:
    from .binance_equity_token import validate_token_bars

    _, quality = validate_token_bars(bars, interval=interval)
    return {
        "intraday_rows": quality["rows"],
        "missing_24x7_slots": quality["missing_24x7_slots"],
        "zero_volume_share": quality["zero_volume_share"],
        "us_session_volume_share": quality["us_session_volume_share"],
    }


def build_report(
    *, stock: Instrument, token: TokenInstrument, stock_bars: Sequence[Mapping[str, Any]],
    token_daily_bars: Sequence[Mapping[str, Any]],
    token_intraday_bars: Sequence[Mapping[str, Any]] | None = None,
    intraday_interval: str = "15m", generated_at: datetime | None = None,
) -> dict[str, Any]:
    series = align_daily(stock_bars, token_daily_bars)
    if len(series) < 5:
        raise ValueError(
            f"{token.instrument_id}: fewer than five common daily closes; refusing to "
            "summarize a basis from too little overlap"
        )
    entry = {
        "instrument_id": token.instrument_id,
        "underlying_instrument_id": token.underlying_instrument_id,
        "symbol": token.symbol,
        "research_only": True,
        "promotion_permission": "none",
        "cross_provider_imputation": False,
        "basis": summarize_basis(series),
    }
    if token_intraday_bars:
        entry["liquidity"] = _liquidity_from_intraday(token_intraday_bars, intraday_interval)
    entry["caveat"] = (
        "token close is a 24x7 venue print; the stock close is a US session close. "
        "The basis is a measurement, not an arbitrage signal, and is not net of fees."
    )
    return {
        "schema_version": REPORT_SCHEMA_VERSION,
        "generated_at": (generated_at or datetime.now(UTC)).isoformat(),
        "research_only": True,
        "promotion_permission": "none",
        "cross_provider_imputation": False,
        "instruments": [entry],
    }


def render_markdown(report: Mapping[str, Any]) -> str:
    lines = [
        "# Tokenized-equity basis — Binance prints vs underlying closes",
        "",
        f"Generated: `{report['generated_at']}`",
        "",
        "Research only. No promotion or order permission is granted, and no bar from one",
        "provider is used to fill a bar from the other.",
        "",
        "## Daily basis",
        "",
        "| Instrument | Token | Common days | Window | Mean | Median | Stdev | Min | Max "
        "| Latest | Return corr |",
        "|---|---|---|---|---|---|---|---|---|---|---|",
    ]
    for entry in report["instruments"]:
        if "basis" not in entry:
            continue
        basis = entry["basis"]
        correlation = basis["daily_return_correlation"]
        lines.append(
            f"| {entry['instrument_id']} | `{entry['symbol']}` | {basis['common_days']} "
            f"| {basis['first_date']} → {basis['last_date']} "
            f"| {basis['mean_basis_pct']:+.2f}% | {basis['median_basis_pct']:+.2f}% "
            f"| {basis['stdev_basis_pct']:.2f}% | {basis['min_basis_pct']:+.2f}% "
            f"| {basis['max_basis_pct']:+.2f}% | {basis['latest_basis_pct']:+.2f}% "
            f"| {'n/a' if correlation is None else f'{correlation:.3f}'} |"
        )
    liquidity = [
        entry for entry in report["instruments"]
        if entry.get("liquidity") and "basis" in entry
    ]
    if liquidity:
        lines += [
            "",
            "## Intraday liquidity (15m prints)",
            "",
            "| Instrument | Bars | Missing 24x7 slots | Zero-volume share | US-session volume share |",
            "|---|---|---|---|---|",
        ]
        for entry in liquidity:
            item = entry["liquidity"]
            lines.append(
                f"| {entry['instrument_id']} | {item['intraday_rows']} "
                f"| {item['missing_24x7_slots']} | {item['zero_volume_share'] * 100:.2f}% "
                f"| {item['us_session_volume_share'] * 100:.2f}% |"
            )
    lines += [
        "",
        "## Reading notes",
        "",
        "- A positive basis means the token traded above the underlying close.",
        "- The basis is measured at two different closes (24x7 vs US session), so part of",
        "  the spread is timing, not mispricing.",
        "- Zero-volume share is the fraction of 15-minute bars with no trades. A high value",
        "  means a 15-minute strategy cannot assume a fill.",
    ]
    return "\n".join(lines) + "\n"


def main() -> int:
    parser = argparse.ArgumentParser(description="Tokenized-equity basis research report")
    parser.add_argument("--start", type=date.fromisoformat, default=date(2026, 2, 18))
    parser.add_argument("--end", type=date.fromisoformat, default=datetime.now(UTC).date())
    parser.add_argument("--intraday-interval", default="15m")
    parser.add_argument("--intraday-limit", type=int, default=1000)
    parser.add_argument("--output-dir", type=Path, default=Path("."))
    args = parser.parse_args()

    _, instruments = load_catalog(DEFAULT_AI_HARDWARE_CATALOG)
    stocks = {item.instrument_id: item for item in instruments}

    entries = []
    for token in TOKENS:
        stock = stocks.get(token.underlying_instrument_id)
        if stock is None:
            entries.append({
                "instrument_id": token.instrument_id, "status": "failed",
                "error": "underlying not present in the AI hardware catalog",
            })
            continue
        try:
            _, stock_bars = fetch_yahoo_chart(stock, start=args.start, end=args.end)
            token_daily = fetch_klines(token.symbol, interval="1d", limit=1000)
            daily_bars, _ = parse_klines(token_daily, interval="1d")
            intraday_rows = fetch_klines(
                token.symbol, interval=args.intraday_interval, limit=args.intraday_limit
            )
            intraday_bars, _ = parse_klines(intraday_rows, interval=args.intraday_interval)
            report = build_report(
                stock=stock, token=token, stock_bars=stock_bars,
                token_daily_bars=daily_bars, token_intraday_bars=intraday_bars,
                intraday_interval=args.intraday_interval,
            )
            entry = report["instruments"][0]
            entry["status"] = "ok"
            entries.append(entry)
        except (ProviderError, TokenProviderError, ValueError) as exc:
            entries.append({
                "instrument_id": token.instrument_id, "status": "failed",
                "error_type": type(exc).__name__, "error": str(exc)[:120],
            })

    combined = {
        "schema_version": REPORT_SCHEMA_VERSION,
        "generated_at": datetime.now(UTC).isoformat(),
        "research_only": True,
        "promotion_permission": "none",
        "cross_provider_imputation": False,
        "requested_start": args.start.isoformat(),
        "requested_end": args.end.isoformat(),
        "instruments": entries,
    }
    args.output_dir.mkdir(parents=True, exist_ok=True)
    (args.output_dir / "tokenized_equity_basis.json").write_text(
        json.dumps(combined, indent=2), encoding="utf-8"
    )
    ok = [entry for entry in entries if entry.get("status") == "ok"]
    (args.output_dir / "tokenized_equity_basis.md").write_text(
        render_markdown(combined), encoding="utf-8"
    )
    print(json.dumps({
        "ok": len(ok),
        "failed": len(entries) - len(ok),
        "instruments": [entry["instrument_id"] for entry in ok],
    }, indent=2))
    return 0 if len(ok) == len(TOKENS) else 1


if __name__ == "__main__":
    raise SystemExit(main())
