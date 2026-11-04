import json
from datetime import datetime, timezone

import pytest

from emergenzix_api.eami_derivatives_collector import (
    ChainedJsonlWriter,
    DepthContinuity,
    combined_stream_url,
    normalize_symbols,
    stream_names,
)


def test_stream_contract_covers_flow_depth_liquidation_funding_and_top_of_book():
    streams = stream_names(["BTCUSDT"])
    assert streams == (
        "btcusdt@aggTrade", "btcusdt@depth@100ms", "btcusdt@forceOrder",
        "btcusdt@markPrice@1s", "btcusdt@bookTicker",
    )
    assert combined_stream_url(["BTCUSDT"]).startswith(
        "wss://fstream.binance.com/stream?streams=btcusdt@aggTrade/"
    )


def test_symbol_validation_deduplicates_and_rejects_unsafe_values():
    assert normalize_symbols(["btcusdt", "BTCUSDT", "ethusdt"]) == (
        "BTCUSDT", "ETHUSDT"
    )
    with pytest.raises(ValueError, match="uppercase letters and digits"):
        normalize_symbols(["BTC/USDT"])


def test_append_only_records_form_a_persistent_hash_chain(tmp_path):
    writer = ChainedJsonlWriter(tmp_path)
    at = datetime(2026, 11, 4, tzinfo=timezone.utc)
    first = writer.append(kind="TEST", symbol="BTCUSDT", payload={"x": 1}, observed_at=at)
    second = writer.append(kind="TEST", symbol="BTCUSDT", payload={"x": 2}, observed_at=at)
    assert second["sequence"] == 2
    assert second["previous_hash"] == first["record_hash"]

    resumed = ChainedJsonlWriter(tmp_path)
    third = resumed.append(kind="TEST", symbol="BTCUSDT", payload={"x": 3}, observed_at=at)
    assert third["sequence"] == 3
    assert third["previous_hash"] == second["record_hash"]
    lines = (tmp_path / "date=2026-11-04" / "events-20261104T00.jsonl").read_text().splitlines()
    assert [json.loads(line)["sequence"] for line in lines] == [1, 2, 3]


def test_depth_sequence_gap_is_recordable_and_tracker_recovers():
    tracker = DepthContinuity()
    tracker.accept_snapshot("BTCUSDT", 100)
    assert tracker.inspect("BTCUSDT", {"pu": 100, "u": 105}) is None
    gap = tracker.inspect("BTCUSDT", {"pu": 103, "u": 110})
    assert gap == {
        "expected_previous_update_id": 105,
        "observed_previous_update_id": 103,
        "observed_final_update_id": 110,
    }
    assert tracker.inspect("BTCUSDT", {"pu": 110, "u": 115}) is None
