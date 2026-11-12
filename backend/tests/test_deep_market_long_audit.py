import hashlib
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "ops"))
from audit_deep_market_sequence_long import (  # noqa: E402
    COLLECTION, MONTHS, SYMBOLS, audit, check_data,
)


def test_cpu_data_rejects_extra_test_month_and_corruption(tmp_path):
    files = []
    for symbol in SYMBOLS:
        for month in MONTHS:
            name = f"{symbol}-{month}.parquet"
            payload = name.encode()
            (tmp_path / name).write_bytes(payload)
            files.append({"name": name, "sha256": hashlib.sha256(payload).hexdigest()})
    files.sort(key=lambda row: row["name"])
    digest = hashlib.sha256()
    for row in files:
        digest.update(f"{row['sha256']}  {row['name']}\n".encode())
    manifest = {"files": files, "collection_sha256": digest.hexdigest()}
    check_data(tmp_path, manifest)
    (tmp_path / "btcusdt-2026-09.parquet").write_bytes(b"test")
    with pytest.raises(ValueError, match="file set"):
        check_data(tmp_path, manifest)
    (tmp_path / "btcusdt-2026-09.parquet").unlink()
    (tmp_path / "btcusdt-2020-01.parquet").write_bytes(b"corrupted")
    with pytest.raises(ValueError, match="file hash"):
        check_data(tmp_path, manifest)


def test_cpu_audit_rejects_wrong_collection_and_test_access():
    files = [{"name": f"{symbol}-{month}.parquet", "sha256": "a" * 64}
             for symbol in SYMBOLS for month in MONTHS]
    manifest = {"protocol": "emergenzix-long-market-train-valid-snapshot-v1",
                "mode": "PAPER_RESEARCH", "file_count": 240, "files": files,
                "rows": 700824, "within_month_gaps": 45,
                "boundary_gaps": {symbol: 0 for symbol in SYMBOLS},
                "test_files_copied": False, "end_month": "2026-08",
                "collection_sha256": COLLECTION}
    report = {"protocol": "emergenzix-deep-market-sequence-long-train-valid-v2",
              "mode": "PAPER_RESEARCH", "data_partitions": ["TRAIN", "VALID"],
              "test_accessed": False, "automatic_promotion": False,
              "position_permission": False, "order_permission": False,
              "source_collection_sha256": COLLECTION,
              "source_files": files, "model_sha256": "model",
              "architecture": "transformer-6x192-8head-v2",
              "metadata": {"segment_counts": {symbol: 16 for symbol in SYMBOLS}},
              "train_examples": 813039, "valid_examples": 91854,
              "epochs_observed": 1, "best_epoch": 1,
              "best_valid_mae": .001, "zero_forecast_valid_mae": .002,
              "history": [{"epoch": 1, "valid_mae": .001}]}
    assert audit(manifest, report, "model")["decision"] == "VALIDATION_GAIN_RESEARCH_ONLY"
    with pytest.raises(ValueError, match="provenance"):
        audit({**manifest, "collection_sha256": "wrong"}, report, "model")
    with pytest.raises(ValueError, match="provenance"):
        audit(manifest, {**report, "test_accessed": True}, "model")
