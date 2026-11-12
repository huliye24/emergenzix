import json
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "ops"))
from run_deep_market_long_campaign import (  # noqa: E402
    COLLECTION, PROTOCOL, SEEDS, digest, stop_reason, validate_run,
)


def test_stops_on_weak_or_diminishing_validation_gain():
    weak = [{"relative_mae_gain": .001} for _ in range(4)]
    assert stop_reason(weak[:3]) is None
    assert stop_reason(weak) == "UPGRADE_REQUIRED_WEAK_VALIDATION_GAIN"
    plateau = [{"relative_mae_gain": gain} for gain in
               (.01, .012, .011, .0121, .011, .012)]
    assert stop_reason(plateau) == "UPGRADE_REQUIRED_DIMINISHING_GAIN"
    improving = [{"relative_mae_gain": .01 + .003 * index}
                 for index in range(len(SEEDS))]
    assert stop_reason(improving) == "UPGRADE_REQUIRED_BUDGET_COMPLETE"


def test_rejects_model_mismatch_and_test_access(tmp_path):
    model = tmp_path / "model.pt"
    model.write_bytes(b"paper-model")
    report = {"protocol": PROTOCOL, "mode": "PAPER_RESEARCH",
              "data_partitions": ["TRAIN", "VALID"],
              "source_collection_sha256": COLLECTION,
              "seed": 2026111216, "model_sha256": digest(model),
              "test_accessed": False, "automatic_promotion": False,
              "position_permission": False, "order_permission": False,
              "train_examples": 813039, "valid_examples": 91854,
              "zero_forecast_valid_mae": .002, "best_valid_mae": .0019,
              "best_epoch": 2, "epochs_observed": 3}
    path = tmp_path / "report.json"
    path.write_text(json.dumps(report), encoding="utf-8")
    assert validate_run(tmp_path, 2026111216)["relative_mae_gain"] == pytest.approx(.05)
    model.write_bytes(b"tampered")
    with pytest.raises(ValueError, match="contract"):
        validate_run(tmp_path, 2026111216)
    model.write_bytes(b"paper-model")
    path.write_text(json.dumps({**report, "test_accessed": True}), encoding="utf-8")
    with pytest.raises(ValueError, match="contract"):
        validate_run(tmp_path, 2026111216)
