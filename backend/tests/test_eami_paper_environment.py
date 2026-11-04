import json
import hashlib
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
    warmup = 20
    times = [
        start + timedelta(hours=4 * index)
        for index in range(warmup + len(predictions) + 1)
    ]
    prices = [100.0 + index for index in range(len(times))]
    pq.write_table(pa.table({
        "timestamp": times,
        "open": prices,
        "high": [price + 1.0 for price in prices],
        "low": [price - 1.0 for price in prices],
        "close": [price + 0.5 for price in prices],
    }), feature)
    report = tmp_path / "training.json"
    report.write_text(json.dumps({
        "safety": {"live_order_permission": False},
        "predictions": {"qlib/transformer": [
            {
                "decision_at": times[warmup + index].isoformat(),
                "predicted_return": value,
            }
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


def test_replay_uses_stop_when_stop_and_target_hit_same_bar(tmp_path):
    feature, report = _assets(tmp_path, [0.01])
    table = pq.read_table(feature).to_pydict()
    execution_index = 21
    table["high"][execution_index] = 200.0
    table["low"][execution_index] = 1.0
    pq.write_table(pa.table(table), feature)

    result = run_paper_replay(
        feature_asset=feature, training_report=report,
        output=tmp_path / "paper.json",
    )

    assert result["metrics"]["protective_exits"] == 1
    assert result["decisions"][0]["protection"]["exit_trigger"] == "STOP_AND_TARGET_SAME_BAR"
    assert any(fill["reason"] == "STOP_AND_TARGET_SAME_BAR" for fill in result["fills"])


def test_replay_fills_gap_stop_at_next_open(tmp_path):
    feature, report = _assets(tmp_path, [0.01, 0.0])
    table = pq.read_table(feature).to_pydict()
    gap_index = 22
    for field in ("open", "high", "low", "close"):
        table[field][gap_index] = 100.0
    pq.write_table(pa.table(table), feature)

    result = run_paper_replay(
        feature_asset=feature, training_report=report,
        output=tmp_path / "paper.json",
    )

    assert any(fill["reason"] == "GAP_STOP" for fill in result["fills"])


def test_replay_loads_only_policy_pinned_to_exact_evidence(tmp_path):
    feature, report = _assets(tmp_path, [0.01])
    policy = tmp_path / "policy.json"
    policy.write_text(json.dumps({
        "policy_version": "eami-protection-policy-v1",
        "selected_action": {
            "stop_method": "ATR", "atr_multiplier": 1.5,
            "take_profit_method": "RR", "reward_risk_multiple": 2.0,
            "trailing_atr_multiplier": 1.0,
        },
        "test_predictions_read": False,
        "input_feature_sha256": hashlib.sha256(feature.read_bytes()).hexdigest(),
        "input_training_report_sha256": hashlib.sha256(report.read_bytes()).hexdigest(),
    }))
    result = run_paper_replay(
        feature_asset=feature, training_report=report,
        protection_policy=policy, output=tmp_path / "paper.json",
    )
    assert result["protection_policy"]["policy_version"] == "eami-protection-policy-v1"
    assert result["decisions"][0]["protection"]["method"] == "LEARNED_ATR_RR"

    policy_data = json.loads(policy.read_text())
    policy_data["input_feature_sha256"] = "0" * 64
    policy.write_text(json.dumps(policy_data))
    with pytest.raises(ValueError, match="feature hash does not match"):
        run_paper_replay(
            feature_asset=feature, training_report=report,
            protection_policy=policy, output=tmp_path / "rejected.json",
        )
