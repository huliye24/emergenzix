import json
from datetime import UTC, datetime

import pytest

from emergenzix_api.binance_equity_token import (
    SCHEMA_VERSION,
    TOKENS,
    build_token_bundle,
    capture,
    export_bundle,
    is_us_session,
    parse_klines,
    validate_token_bars,
)

NOW = datetime(2026, 12, 10, 23, 0, tzinfo=UTC)


def _row(opened, *, o=100.0, h=102.0, low=99.0, c=101.0, v=10.0, qv=1000.0, trades=5):
    open_ms = int(opened.timestamp() * 1000)
    close_ms = open_ms + 15 * 60 * 1000 - 1
    return [open_ms, str(o), str(h), str(low), str(c), str(v), close_ms,
            str(qv), trades, "0", "0", "0"]


def _at(hour, minute=0):
    return datetime(2026, 12, 10, hour, minute, tzinfo=UTC)


def _bars(hours=(14, 15, 16)):
    return [_row(_at(hour)) for hour in hours]


def test_incomplete_tail_bar_is_dropped_not_stored():
    rows = _bars((22, 23))
    bars, dropped = parse_klines(rows, now=NOW)
    assert dropped == 1
    assert len(bars) == 1
    assert bars[0]["timestamp"] == _at(22)
    assert bars[0]["is_closed"] is True
    assert bars[0]["is_imputed"] is False


def test_us_session_window_is_half_open():
    assert is_us_session(_at(14, 30)) is True
    assert is_us_session(_at(20, 45)) is True
    assert is_us_session(_at(21, 0)) is False
    assert is_us_session(_at(2, 0)) is False


def test_quality_gate_rejects_misalignment_and_bad_ohlc():
    bars, _ = parse_klines(_bars(), now=NOW)
    bad_grid = [dict(bars[0], timestamp=_at(14, 7))]
    with pytest.raises(ValueError, match="misaligned=1"):
        validate_token_bars(bad_grid)
    bad_ohlc = [dict(bars[0], high=50.0)]
    with pytest.raises(ValueError, match="invalid_ohlc=1"):
        validate_token_bars(bad_ohlc)
    imputed = [dict(bars[0], is_imputed=True)]
    with pytest.raises(ValueError, match="imputed=1"):
        validate_token_bars(imputed)


def test_missing_24x7_slots_are_counted_against_the_clock_not_the_rows():
    rows = [_row(_at(0, 0)), _row(_at(0, 15)), _row(_at(0, 45))]
    bars, _ = parse_klines(rows, now=NOW)
    _, quality = validate_token_bars(bars)
    assert quality["rows"] == 3
    assert quality["expected_24x7_slots"] == 4
    assert quality["missing_24x7_slots"] == 1
    assert quality["trading_calendar"] == "24x7"


def test_session_volume_split_and_zero_volume_share():
    rows = [
        _row(_at(2), qv=100.0),
        _row(_at(15), qv=900.0),
        _row(_at(16), qv=0.0, v=0.0),
    ]
    bars, _ = parse_klines(rows, now=NOW)
    _, quality = validate_token_bars(bars)
    assert quality["us_session_bars"] == 2
    assert quality["us_session_volume_share"] == 0.9
    assert quality["zero_volume_bars"] == 1
    assert quality["zero_volume_share"] == pytest.approx(1 / 3, abs=1e-6)


def test_bundle_is_research_only_and_explicitly_not_the_underlying_price():
    instrument = TOKENS[0]
    raw = b'{"rows":[]}'
    bars, _ = parse_klines(_bars((14, 15, 16)), now=NOW)
    bundle = build_token_bundle(
        instrument=instrument, raw=raw, bars=bars, code_version="test"
    )
    manifest = bundle["manifest"]
    assert manifest["schema_version"] == SCHEMA_VERSION
    assert manifest["not_a_substitute_for"] == "AMD"
    assert "moving premium" in manifest["basis_caveat"]
    assert manifest["research_only"] is True
    assert manifest["promotion_permission"] == "none"
    assert manifest["cross_provider_imputation"] is False
    assert bundle["manifest_key"].startswith("market-data/tokenized-equity/v1/")
    assert any(
        "venue=binance_spot_tokenized_equity" in item["key"] for item in manifest["objects"]
    )
    assert any("instrument=amd" in item["key"] for item in manifest["objects"])
    assert set(bundle["objects"]) == (
        {item["key"] for item in manifest["objects"]} | {bundle["manifest_key"]}
    )
    canonical = {k: v for k, v in manifest.items() if k != "snapshot_id"}
    import hashlib
    assert bundle["snapshot_id"] == hashlib.sha256(
        json.dumps(canonical, sort_keys=True, separators=(",", ":")).encode()
    ).hexdigest()


def test_coverage_gate_fails_closed_on_a_truncated_response():
    bars, _ = parse_klines(_bars(), now=NOW)
    with pytest.raises(ValueError, match="history coverage gate failed"):
        build_token_bundle(
            instrument=TOKENS[0], raw=b"{}", bars=bars, code_version="test",
            minimum_rows=500,
        )


def test_capture_exports_content_addressed_objects(tmp_path):
    def fake_fetcher(symbol, *, interval, limit):
        assert symbol == "AMDBUSDT"
        assert interval == "15m"
        return _bars((14, 15, 16))

    bundle = capture(
        instrument=TOKENS[0], fetcher=fake_fetcher, now=NOW, code_version="test"
    )
    assert bundle["dropped_incomplete_bars"] == 0
    assert bundle["manifest"]["quality"]["rows"] == 3
    export_bundle(root=tmp_path, bundle=bundle)
    for key, payload in bundle["objects"].items():
        assert tmp_path.joinpath(*key.split("/")).read_bytes() == payload


def test_daily_bars_do_not_report_a_meaningless_session_split():
    rows = [
        _row(datetime(2026, 12, 8, tzinfo=UTC)),
        _row(datetime(2026, 12, 9, tzinfo=UTC)),
    ]
    bars, _ = parse_klines(rows, interval="1d", now=NOW)
    _, quality = validate_token_bars(bars, interval="1d")
    assert quality["session_metrics"] == "not_applicable_for_daily_bars"
    assert quality["us_session_bars"] is None
    assert quality["us_session_volume_share"] is None
    assert quality["trading_calendar"] == "24x7"


def test_unknown_interval_is_rejected():
    with pytest.raises(ValueError, match="unsupported interval"):
        validate_token_bars([], interval="7m")
