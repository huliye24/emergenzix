import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
RECORDS = ROOT / "research" / "market_trace_records"


def test_local_market_trace_records_are_safe_and_reproducible():
    paths = sorted(RECORDS.glob("*.json"))
    assert paths, "at least one local market-trace observation must be retained"

    for path in paths:
        record = json.loads(path.read_text(encoding="utf-8"))
        assert record["protocol"] in {
            "emergenzix-market-trace-observation-v1",
            "emergenzix-market-trace-cycle-analysis-v1",
        }
        assert record["mode"] == "PAPER_RESEARCH"
        assert record["symbol"] in {"ETHUSDT", "BTCUSDT"}
        assert record["timeframe"] == "15m"
        if record["protocol"] == "emergenzix-market-trace-observation-v1":
            assert record["data"]["rows"] > 0
            assert len(record["data"]["dataset_sha256"]) == 64
            assert record["data"]["oi_timestamp_semantics"] == "period_end"
            assert record["data"]["oi_feature_delay_bars"] >= 1
        else:
            assert record["interval"]["rows"] > 0
            assert len(record["source_dataset_sha256"]) == 64
            assert record["parameters"]["confirmed_reversal_percent"] > 0
        assert record["automatic_promotion"] is False
        assert record["position_permission"] is False
        assert record["order_permission"] is False


def test_local_market_trace_method_is_retained():
    method = (ROOT / "docs" / "MARKET_TRACE_LOCAL_RECORDS.md").read_text(
        encoding="utf-8"
    )
    assert "现货异常成交" in method
    assert "OI 异常变化" in method
    assert "BTCUSDT" in method
    assert "不得前值填充" in method
