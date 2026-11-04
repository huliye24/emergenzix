from datetime import datetime, timedelta, timezone

import pyarrow as pa
import pyarrow.parquet as pq
import pytest

from emergenzix_api.eami_market_fluid_features import FEATURE_VERSION, build_features


def _source_table(count=64):
    start = datetime(2026, 11, 1, tzinfo=timezone.utc)
    timestamps = [start + timedelta(minutes=15 * index) for index in range(count)]
    prices = [100.0 + index for index in range(count)]
    return pa.table({
        "timestamp": pa.array(timestamps, type=pa.timestamp("us", tz="UTC")),
        "open": prices, "high": [price + 1.0 for price in prices],
        "low": [price - 1.0 for price in prices],
        "close": [price + 0.5 for price in prices],
        "base_volume": [100.0 + index for index in range(count)],
        "quote_volume": [1000.0 + 10.0 * index for index in range(count)],
        "trade_count": [20 + index for index in range(count)],
        "taker_buy_base_volume": [40.0 + index / 2 for index in range(count)],
        "taker_buy_quote_volume": [400.0 + 6.0 * index for index in range(count)],
        "is_closed": [True] * count, "is_imputed": [False] * count,
    })


def test_builds_complete_4h_market_fluid_features_deterministically(tmp_path):
    source = tmp_path / "source"
    source.mkdir()
    pq.write_table(_source_table(), source / "btcusdt-2026-11.parquet")
    output = tmp_path / "g1.parquet"
    first = build_features(input_root=source, output=output)
    second = build_features(input_root=source, output=output)
    assert first["content_sha256"] == second["content_sha256"]
    assert first["feature_version"] == FEATURE_VERSION
    assert first["rows"] == 4
    assert first["order_permission"] is False
    rows = pq.read_table(output).to_pylist()
    assert rows[0]["log_return_1"] is None
    assert rows[0]["flow_acceleration_quote_per_second"] is None
    assert rows[0]["directional_efficiency_3"] is None
    assert rows[1]["active_sell_quote"] > 0
    assert -1.0 <= rows[1]["flow_imbalance"] <= 1.0
    assert rows[1]["log_return_1"] > 0
    assert rows[3]["directional_efficiency_3"] == pytest.approx(1.0)
    metadata = pq.read_schema(output).metadata
    assert metadata[b"causal"] == b"true"
    assert metadata[b"depth_semantics"] == b"not_available_trade_flow_proxy_only"


def test_rejects_incomplete_source_contract(tmp_path):
    source = tmp_path / "source"
    source.mkdir()
    pq.write_table(
        _source_table().drop(["taker_buy_quote_volume"]),
        source / "btcusdt-2026-11.parquet",
    )
    with pytest.raises(ValueError, match="missing source columns"):
        build_features(input_root=source, output=tmp_path / "g1.parquet")


def test_rejects_imputed_source_candle(tmp_path):
    source = tmp_path / "source"
    source.mkdir()
    table = _source_table().set_column(
        11, "is_imputed", pa.array([False] * 63 + [True])
    )
    pq.write_table(table, source / "btcusdt-2026-11.parquet")
    with pytest.raises(ValueError, match="closed, non-imputed"):
        build_features(input_root=source, output=tmp_path / "g1.parquet")


def test_rejects_incomplete_4h_group_instead_of_hiding_gap(tmp_path):
    source = tmp_path / "source"
    source.mkdir()
    pq.write_table(
        _source_table(63),
        source / "btcusdt-2026-11.parquet",
    )
    with pytest.raises(ValueError, match="incomplete 4h source group"):
        build_features(input_root=source, output=tmp_path / "g1.parquet")
