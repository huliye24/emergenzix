import json
from datetime import datetime, timedelta, timezone

import pyarrow as pa
import pyarrow.parquet as pq
import pytest

from emergenzix_api.eami_strategy_policy import (
    candidate_actions,
    evaluate_action,
    learn_policy,
)
from emergenzix_api.eami_protective_exit import ProtectionAction


def _inputs(tmp_path):
    start = datetime(2026, 1, 1, tzinfo=timezone.utc)
    times = [start + timedelta(hours=4 * index) for index in range(80)]
    prices = [100.0 + (index % 12) for index in range(80)]
    feature = tmp_path / "features.parquet"
    pq.write_table(pa.table({
        "timestamp": times, "open": prices,
        "high": [price + 2 for price in prices],
        "low": [price - 2 for price in prices],
        "close": [price + 0.5 for price in prices],
    }), feature)
    def records(indices):
        return [
            {"decision_at": times[index].isoformat(), "predicted_return": 0.01 if index % 2 else -0.01}
            for index in indices
        ]
    report = tmp_path / "training.json"
    report.write_text(json.dumps({
        "policy_learning_predictions": {
            "qlib/transformer": {"train": records(range(20, 55)), "valid": records(range(55, 65))}
        },
        "predictions": {"qlib/transformer": records(range(65, 75))},
    }))
    return feature, report


def test_action_space_contains_learnable_stop_target_and_trailing_choices():
    actions = candidate_actions()
    assert len(actions) > 100
    assert {action.stop_method for action in actions} == {"ATR", "STRUCTURE"}
    assert {action.take_profit_method for action in actions} == {"RR", "STRUCTURE"}
    assert {action.trailing_atr_multiplier for action in actions} == {1.0, 1.5, 2.0}


def test_learns_on_train_valid_only_and_writes_frozen_policy(tmp_path):
    feature, report = _inputs(tmp_path)
    output = tmp_path / "policy.json"
    result = learn_policy(
        feature_asset=feature, training_report=report, output=output
    )
    assert result["test_predictions_read"] is False
    assert result["candidate_count"] == len(candidate_actions())
    assert result["validation_finalist_count"] == 12
    assert result["selected_action"]["stop_method"] in {"ATR", "STRUCTURE"}
    assert isinstance(result["validation_gate_passed"], bool)
    assert isinstance(result["validation_gate_reasons"], list)
    assert result["order_permission"] is False
    assert output.is_file()


def test_rejects_report_without_isolated_learning_segments(tmp_path):
    feature, report = _inputs(tmp_path)
    report.write_text(json.dumps({"predictions": {"qlib/transformer": []}}))
    with pytest.raises(ValueError, match="lacks isolated"):
        learn_policy(
            feature_asset=feature, training_report=report,
            output=tmp_path / "policy.json",
        )


def test_trailing_multiplier_changes_sequential_policy_score(tmp_path):
    import pandas as pd

    index = pd.date_range("2026-01-01", periods=23, freq="4h", tz="UTC")
    candles = pd.DataFrame(
        {"open": [100.0] * 23, "high": [101.0] * 23,
         "low": [99.0] * 23, "close": [100.0] * 23},
        index=index,
    )
    candles.loc[index[21], ["open", "high", "low", "close"]] = [100.0, 111.0, 99.0, 110.0]
    candles.loc[index[22], ["open", "high", "low", "close"]] = [110.0, 111.0, 107.0, 110.0]
    records = [
        {"decision_at": index[20].isoformat(), "predicted_return": 0.01},
        {"decision_at": index[21].isoformat(), "predicted_return": 0.01},
    ]
    tight = evaluate_action(
        action=ProtectionAction("ATR", 2.0, "RR", 3.0, 1.0),
        records=records, candles=candles,
    )
    loose = evaluate_action(
        action=ProtectionAction("ATR", 2.0, "RR", 3.0, 2.0),
        records=records, candles=candles,
    )
    assert tight != loose
