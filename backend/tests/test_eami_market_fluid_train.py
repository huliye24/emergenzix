from datetime import datetime, timedelta, timezone

import pyarrow as pa
import pyarrow.parquet as pq
import pytest

from emergenzix_api.eami_market_fluid_features import FEATURE_VERSION
from emergenzix_api.eami_market_fluid_train import (
    MODEL_FEATURES,
    SEQUENCE_LENGTH,
    TRAIN_BATCH_SIZE,
    prediction_records,
    prepare_fluid_frames,
)


def _feature_asset(path, *, days=70, feature_version=FEATURE_VERSION):
    count = days * 6
    start = datetime(2026, 8, 1, tzinfo=timezone.utc)
    timestamps = [start + timedelta(hours=4 * index) for index in range(count)]
    rows = []
    for index, timestamp in enumerate(timestamps):
        flow = ((index % 11) - 5) / 10
        price_return = ((index % 7) - 3) / 1000
        rows.append({
            "timestamp": timestamp, "quote_volume": 1_000_000 + index * 100,
            "trade_count": 1000 + index, "log_return_1": price_return,
            "candle_body": price_return / 2, "high_low_range": 0.01,
            "flow_imbalance": flow,
            "flow_velocity_quote_per_second": flow * 100,
            "flow_acceleration_quote_per_second": ((index % 5) - 2) * 10,
            "flow_persistence": flow * (((index - 1) % 11) - 5) / 10,
            "impact_efficiency": price_return / flow if flow else 0.0,
            "directional_efficiency_3": (index % 4) / 3,
        })
    table = pa.Table.from_pylist(rows).replace_schema_metadata({
        b"feature_version": feature_version.encode(), b"causal": b"true",
    })
    pq.write_table(table, path)


def test_prepares_train_valid_test_sequences_without_future_normalization(tmp_path):
    path = tmp_path / "fluid.parquet"
    _feature_asset(path)
    frames = prepare_fluid_frames(path)
    assert len(frames.train) > len(frames.valid) > 0
    assert len(frames.test) > 0
    assert frames.valid_start < frames.test_start <= frames.data_end
    assert frames.train.index.get_level_values("datetime").max() < frames.valid_start
    assert frames.valid.index.get_level_values("datetime").max() < frames.test_start
    assert frames.test.shape[1] == len(MODEL_FEATURES) * SEQUENCE_LENGTH + 1
    assert all(value == value for value in frames.feature_mean)


def test_supports_explicit_thirty_day_research_split(tmp_path):
    path = tmp_path / "fluid.parquet"
    _feature_asset(path, days=31)
    frames = prepare_fluid_frames(
        path, train_days=20, valid_days=5, test_days=5
    )
    assert frames.valid_start - frames.train_start == timedelta(days=20)
    assert frames.test_start - frames.valid_start == timedelta(days=5)
    assert frames.data_end - frames.test_start == timedelta(days=5) - timedelta(hours=4)
    assert len(frames.train) > len(frames.valid) > 0
    assert len(frames.test) == 5 * 6


def test_rejects_non_positive_split_days(tmp_path):
    path = tmp_path / "fluid.parquet"
    _feature_asset(path)
    with pytest.raises(ValueError, match="days must be positive"):
        prepare_fluid_frames(path, train_days=0)


def test_rejects_wrong_feature_contract(tmp_path):
    path = tmp_path / "fluid.parquet"
    _feature_asset(path, feature_version="wrong-version")
    with pytest.raises(ValueError, match="version does not match"):
        prepare_fluid_frames(path)


def test_rejects_timestamp_gap(tmp_path):
    import pyarrow as pa

    path = tmp_path / "fluid.parquet"
    _feature_asset(path)
    original = pq.read_table(path)
    table = pa.concat_tables([original.slice(0, 100), original.slice(101)])
    table = table.replace_schema_metadata({
        b"feature_version": FEATURE_VERSION.encode(), b"causal": b"true",
    })
    pq.write_table(table, path)
    with pytest.raises(ValueError, match="timestamp gap"):
        prepare_fluid_frames(path)


def test_batch_size_fits_seven_day_4h_validation_window():
    assert TRAIN_BATCH_SIZE < 7 * 6


def test_prediction_records_preserve_decision_time_and_deny_orders():
    import pandas as pd

    index = pd.MultiIndex.from_tuples(
        [(pd.Timestamp("2026-10-01T00:00:00Z"), "btcusdt_4h")],
        names=["datetime", "instrument"],
    )
    frame = pd.DataFrame({"LABEL0": [1.5]}, index=index)
    records = prediction_records(frame, [2.0])
    assert records == [{
        "decision_at": "2026-10-01T00:00:00+00:00",
        "horizon": "4h",
        "predicted_return": 0.02,
        "actual_return": 0.015,
        "order_permission": False,
    }]


def test_prediction_records_reject_misaligned_model_output():
    import pandas as pd

    index = pd.MultiIndex.from_tuples(
        [(pd.Timestamp("2026-10-01T00:00:00Z"), "btcusdt_4h")],
        names=["datetime", "instrument"],
    )
    frame = pd.DataFrame({"LABEL0": [1.5]}, index=index)
    with pytest.raises(ValueError, match="count does not match"):
        prediction_records(frame, [])
