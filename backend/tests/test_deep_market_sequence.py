import importlib.util
import sys
from pathlib import Path

import numpy as np
import pandas as pd
import pytest

from emergenzix_api.qlib_gpu_benchmark import FEATURE_NAMES


SCRIPT = Path(__file__).resolve().parents[2] / "ops" / "train_deep_market_sequence.py"
sys.path.insert(0, str(SCRIPT.parent))
spec = importlib.util.spec_from_file_location("train_deep_market_sequence", SCRIPT)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


def test_collection_rejects_test_month_before_training(tmp_path):
    (tmp_path / "btcusdt-2026-09.parquet").write_bytes(b"test-month")
    with pytest.raises(ValueError, match="no test files"):
        module.checked_collection(tmp_path, "any")


def test_sequence_windows_end_at_causal_target(tmp_path):
    dates = pd.date_range("2026-06-29", periods=70, freq="h")
    matrix = np.arange(70 * len(FEATURE_NAMES), dtype=np.float32).reshape(70, -1)
    features = pd.DataFrame(matrix, index=dates, columns=FEATURE_NAMES)
    labels = pd.Series(np.arange(70, dtype=np.float32), index=dates)
    x, y, targets = module.sequences(features, labels)
    assert x.shape == (11, 60, len(FEATURE_NAMES))
    assert x[0, 0, 0] == matrix[0, 0]
    assert x[0, -1, 0] == matrix[59, 0]
    assert y[0] == pytest.approx(0.59)
    assert targets[0] == np.datetime64(dates[59])


def test_sequence_rejects_post_validation_target():
    dates = pd.date_range("2026-08-31", periods=61, freq="h")
    features = pd.DataFrame(np.ones((61, len(FEATURE_NAMES)), dtype=np.float32),
                            index=dates, columns=FEATURE_NAMES)
    labels = pd.Series(np.ones(61), index=dates)
    with pytest.raises(PermissionError, match="test or later"):
        module.sequences(features, labels)


def test_snapshot_copies_only_train_validation_months(tmp_path):
    from freeze_deep_market_snapshot import freeze

    source = tmp_path / "source"; source.mkdir()
    for symbol in module.SYMBOLS:
        for month in module.MONTHS:
            (source / f"{symbol}-{month}.parquet").write_bytes(b"frozen")
    (source / "btcusdt-2026-09.parquet").write_bytes(b"sealed")
    output = tmp_path / "snapshot"
    manifest = freeze(source, output)
    assert manifest["file_count"] == 30
    assert manifest["test_files_copied"] is False
    assert not (output / "btcusdt-2026-09.parquet").exists()
    assert module.checked_collection(output, manifest["collection_sha256"])[0] == manifest["collection_sha256"]


def test_cpu_audit_rejects_test_access_and_model_mismatch():
    from audit_deep_market_sequence import audit

    files = [{"name": f"{symbol}-{month}.parquet", "sha256": "a" * 64}
             for symbol in module.SYMBOLS for month in module.MONTHS]
    manifest = {"protocol": "emergenzix-deep-market-train-valid-snapshot-v1",
                "file_count": 30, "test_files_copied": False,
                "collection_sha256": "collection", "files": files}
    report = {"protocol": module.PROTOCOL, "mode": "PAPER_RESEARCH",
              "data_partitions": ["TRAIN", "VALID"], "test_accessed": False,
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False, "source_collection_sha256": "collection",
              "source_files": files, "model_sha256": "model",
              "train_examples": 90495, "valid_examples": 23436,
              "epochs_observed": 1, "best_epoch": 1,
              "best_valid_mae": .001, "zero_forecast_valid_mae": .002,
              "history": [{"epoch": 1, "valid_mae": .001}]}
    assert audit(manifest, report, "model")["decision"] == "VALIDATION_GAIN_RESEARCH_ONLY"
    with pytest.raises(ValueError):
        audit(manifest, report, "different-model")
    with pytest.raises(ValueError):
        audit(manifest, {**report, "test_accessed": True}, "model")
