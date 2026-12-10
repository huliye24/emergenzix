from datetime import UTC, datetime, timedelta

import pytest

from emergenzix_api.ai_hardware_basis_report import (
    align_daily,
    build_report,
    render_markdown,
    summarize_basis,
)
from emergenzix_api.binance_equity_token import TOKENS
from emergenzix_api.cross_asset_daily_lake import Instrument

STOCK = Instrument("AMD", "equity", "AMD", "USD", "common_stock")


def _series(days=6, stock=100.0, basis=0.02):
    base = datetime(2026, 12, 1, 14, 30, tzinfo=UTC)
    stock_bars, token_bars = [], []
    for offset in range(days):
        day = base + timedelta(days=offset)
        price = stock + offset
        stock_bars.append({"timestamp": day, "close": price})
        token_bars.append({
            "timestamp": day.replace(hour=0, minute=0),
            "close": price * (1 + basis),
        })
    return stock_bars, token_bars


def test_align_joins_on_calendar_date_only():
    stock_bars, token_bars = _series()
    token_bars = token_bars[:4]
    series = align_daily(stock_bars, token_bars)
    assert len(series) == 4
    assert series[0]["date"] == "2026-12-01"
    assert series[0]["basis_pct"] == pytest.approx(2.0)


def test_days_missing_from_either_provider_are_never_filled():
    stock_bars, token_bars = _series()
    gaps = [bar for bar in token_bars if bar["timestamp"].date().isoformat() != "2026-12-03"]
    series = align_daily(stock_bars, gaps)
    assert len(series) == 5
    assert "2026-12-03" not in {item["date"] for item in series}


def test_basis_stats_and_return_correlation():
    stock_bars, token_bars = _series(basis=0.05)
    summary = summarize_basis(align_daily(stock_bars, token_bars))
    assert summary["common_days"] == 6
    assert summary["mean_basis_pct"] == pytest.approx(5.0)
    assert summary["min_basis_pct"] == pytest.approx(5.0)
    assert summary["daily_return_correlation"] == pytest.approx(1.0, abs=1e-9)


def test_report_refuses_to_summarize_thin_overlap():
    stock_bars, token_bars = _series(days=6)
    with pytest.raises(ValueError, match="fewer than five common daily closes"):
        build_report(
            stock=STOCK, token=TOKENS[0], stock_bars=stock_bars,
            token_daily_bars=token_bars[:3],
        )


def test_report_is_research_only_and_carries_the_basis_caveat():
    stock_bars, token_bars = _series()
    report = build_report(
        stock=STOCK, token=TOKENS[0], stock_bars=stock_bars, token_daily_bars=token_bars
    )
    assert report["research_only"] is True
    assert report["promotion_permission"] == "none"
    assert report["cross_provider_imputation"] is False
    entry = report["instruments"][0]
    assert entry["symbol"] == "AMDBUSDT"
    assert "not net of fees" in entry["caveat"]
    assert render_markdown(report).startswith("# Tokenized-equity basis")


def test_markdown_renders_a_failed_entry_without_crashing():
    report = {
        "generated_at": "2026-12-10T00:00:00+00:00",
        "instruments": [{"instrument_id": "AMD", "status": "failed", "error": "boom"}],
    }
    text = render_markdown(report)
    assert "| Instrument |" in text
    assert "AMD" not in text
