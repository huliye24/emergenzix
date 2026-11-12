import sys
from pathlib import Path

import pandas as pd
import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "ops"))
from freeze_long_market_history import months, select_objects  # noqa: E402
import train_deep_market_sequence_long as long  # noqa: E402


def test_selection_excludes_test_months_and_requires_coverage():
    records = [{"timeframe": "15m", "first_at": f"{month}-01T00:00:00+00:00",
                "last_at": f"{month}-28T23:45:00+00:00",
                "key": f"market-data/v2/silver/symbol=btcusdt/month={month}/part.parquet",
                "rows": 1000, "sha256": "a" * 64} for month in months()]
    records.append({**records[-1], "first_at": "2026-09-01T00:00:00+00:00",
                    "last_at": "2026-09-28T23:45:00+00:00"})
    selected = select_objects({"objects": records}, "btcusdt")
    assert len(selected) == 80
    assert all(row["first_at"][:7] <= "2026-08" for row in selected)
    with pytest.raises(ValueError, match="complete month"):
        select_objects({"objects": records[:-2]}, "btcusdt")


def test_windows_never_cross_candle_gap():
    before = pd.date_range("2024-01-01", periods=100, freq="15min", tz="UTC")
    after = pd.date_range(before[-1] + pd.Timedelta(minutes=45), periods=100,
                          freq="15min", tz="UTC")
    frame = pd.DataFrame({"timestamp": before.append(after)})
    segments = long.contiguous_slices(frame)
    assert [len(part) for part in segments] == [100, 100]
    assert segments[0]["timestamp"].iloc[-1] == before[-1]
    assert segments[1]["timestamp"].iloc[0] == after[0]
