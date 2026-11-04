from datetime import datetime, timezone

import pytest

from emergenzix_api.eami_futures_history import parse_klines, quality_summary


def row(opened, price="100"):
    return [opened, price, "101", "99", "100.5", "10", opened + 899999, "1000", 20, "6", "600", "0"]


def test_parses_futures_volume_and_taker_flow_contract():
    rows = parse_klines("BTCUSDT", [row(0)])
    assert rows == [{
        "symbol": "BTCUSDT",
        "timestamp": datetime(1970, 1, 1, tzinfo=timezone.utc),
        "close_time": datetime.fromtimestamp(899.999, tz=timezone.utc),
        "open": 100.0, "high": 101.0, "low": 99.0, "close": 100.5,
        "base_volume": 10.0, "quote_volume": 1000.0, "trade_count": 20,
        "taker_buy_base_volume": 6.0, "taker_buy_quote_volume": 600.0,
        "is_closed": True, "is_imputed": False,
    }]


def test_quality_reports_gaps_without_filling_them():
    rows = parse_klines("BTCUSDT", [row(0), row(900_000), row(2_700_000)])
    quality = quality_summary(rows)
    assert quality["rows"] == 3
    assert quality["gap_count"] == 1
    assert quality["missing_bars"] == 1


def test_quality_rejects_duplicate_or_unordered_timestamps():
    duplicate = parse_klines("BTCUSDT", [row(0), row(0)])
    with pytest.raises(ValueError, match="unique and ordered"):
        quality_summary(duplicate)
