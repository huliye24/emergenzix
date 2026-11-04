import json
from datetime import datetime, timedelta, timezone

import pyarrow as pa
import pyarrow.parquet as pq
import pytest

from emergenzix_api.eami_paper_environment import (
    PaperConfig,
    model_policy,
    run_paper_replay,
)


def _assets(tmp_path, predictions):
    feature = tmp_path / "features.parquet"
    start = datetime(2026, 10, 1, tzinfo=timezone.utc)
    times = [start + timedelta(hours=4 * index) for index in range(len(predictions) + 1)]
    prices = [100.0 + index for index in range(len(times))]
    pq.write_table(pa.table({"timestamp": times, "open": prices, "close": [p + 0.5 for p in prices]}), feature)
    report = tmp_path / "training.json"
    report.write_text(json.dumps({
        "safety": {"live_order_permission": False},
        "predictions": {"qlib/transformer": [
            {"decision_at": times[index].isoformat(), "predicted_return": value}
            for index, value in enumerate(predictions)
        ]},
    }))
    return feature, report


def test_policy_supports_flat_spot_perp_long_and_perp_short():
    assert model_policy(0.0, 0.5) == ("FLAT", 0.0)
    assert model_policy(0.001, 0.5)[0] == "SPOT"
    assert model_policy(0.01, 0.5) == ("PERP", 0.5)
    assert model_policy(-0.01, 0.5) == ("PERP", -0.5)


def test_replay_uses_10000_usdt_and_records_costs_drawdown_and_fills(tmp_path):
    feature, report = _assets(tmp_path, [0.001, 0.01, -0.01, 0.0])
    output = tmp_path / "paper.json"
    result = run_paper_replay(
        feature_asset=feature, training_report=report, output=output,
        config=PaperConfig(),
    )
    assert result["metrics"]["initial_equity"] == 10_000.0
    assert result["metrics"]["decisions"] == 4
    assert result["metrics"]["fills"] >= 4
    assert result["metrics"]["fees"] > 0
    assert result["metrics"]["funding_cost"] > 0
    assert result["metrics"]["maximum_drawdown_pct"] >= 0
    assert {fill["venue"] for fill in result["fills"]} == {"SPOT", "PERP"}
    assert result["safety"]["live_order_permission"] is False
    assert output.is_file()


def test_drawdown_gate_forces_flat_and_stays_blocked(tmp_path):
    feature, report = _assets(tmp_path, [-0.01, -0.01, -0.01])
    result = run_paper_replay(
        feature_asset=feature, training_report=report,
        output=tmp_path / "paper.json",
        config=PaperConfig(maximum_drawdown_fraction=0.00001),
    )
    assert any(item["risk"] == "MAX_DRAWDOWN" for item in result["decisions"])
    blocked = [item for item in result["decisions"] if item["risk"] == "MAX_DRAWDOWN"]
    assert all(item["approved_venue"] == "FLAT" for item in blocked)


def test_replay_rejects_missing_prediction_evidence(tmp_path):
    feature, report = _assets(tmp_path, [0.01])
    report.write_text(json.dumps({"safety": {"live_order_permission": False}}))
    with pytest.raises(ValueError, match="contains no predictions"):
        run_paper_replay(
            feature_asset=feature, training_report=report,
            output=tmp_path / "paper.json",
        )
