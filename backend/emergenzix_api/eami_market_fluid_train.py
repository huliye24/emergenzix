"""Train EAMI market-fluid sequence models on a pinned feature asset.

The command is GPU-only, research-only, and writes an immutable artifact plus a
fail-closed JSON report.  It cannot promote models or create orders.
"""

from __future__ import annotations

import argparse
import hashlib
import json
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Iterable

import numpy as np
import pandas as pd

from .chronos_walk_forward import summarize_predictions
from .eami_market_fluid_features import FEATURE_VERSION
from .qlib_gpu_train import FrameDataset, _configure_torch


SEED = 20261104
SEQUENCE_LENGTH = 12
TRAIN_BATCH_SIZE = 16
DEFAULT_TRAIN_DAYS = 45
DEFAULT_VALID_DAYS = 7
DEFAULT_TEST_DAYS = 7
MODEL_NAMES = ("transformer", "lstm", "alstm")
MODEL_FEATURES = (
    "log_return_1",
    "candle_body",
    "high_low_range",
    "flow_imbalance",
    "flow_velocity_quote_per_second",
    "flow_acceleration_quote_per_second",
    "flow_persistence",
    "impact_efficiency",
    "directional_efficiency_3",
    "log_quote_volume",
    "log_trade_count",
)


@dataclass(frozen=True)
class PreparedFluidFrames:
    train: pd.DataFrame
    valid: pd.DataFrame
    test: pd.DataFrame
    feature_mean: tuple[float, ...]
    feature_std: tuple[float, ...]
    train_start: pd.Timestamp
    valid_start: pd.Timestamp
    test_start: pd.Timestamp
    data_end: pd.Timestamp


def _sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def _read_feature_asset(path: Path) -> pd.DataFrame:
    import pyarrow.parquet as pq

    schema = pq.read_schema(path)
    metadata = schema.metadata or {}
    if metadata.get(b"feature_version") != FEATURE_VERSION.encode():
        raise ValueError("feature asset version does not match EAMI market-fluid v1")
    if metadata.get(b"causal") != b"true":
        raise ValueError("feature asset must explicitly declare causal=true")
    frame = pq.read_table(path).to_pandas().sort_values("timestamp")
    if frame.empty or frame["timestamp"].duplicated().any():
        raise ValueError("feature timestamps must be non-empty and unique")
    timestamps = pd.DatetimeIndex(frame["timestamp"])
    expected = pd.date_range(timestamps[0], timestamps[-1], freq="4h", tz="UTC")
    observed = timestamps.tz_convert("UTC").as_unit("ns")
    if len(observed) != len(expected) or not np.array_equal(observed.asi8, expected.asi8):
        raise ValueError("feature asset contains a 4h timestamp gap")
    frame = frame.set_index(observed)
    frame["log_quote_volume"] = np.log1p(frame["quote_volume"].astype(float))
    frame["log_trade_count"] = np.log1p(frame["trade_count"].astype(float))
    return frame


def prepare_fluid_frames(
    path: Path,
    *,
    sequence_length: int = SEQUENCE_LENGTH,
    train_days: int = DEFAULT_TRAIN_DAYS,
    valid_days: int = DEFAULT_VALID_DAYS,
    test_days: int = DEFAULT_TEST_DAYS,
) -> PreparedFluidFrames:
    if sequence_length < 2:
        raise ValueError("sequence_length must be at least 2")
    if min(train_days, valid_days, test_days) < 1:
        raise ValueError("train, validation, and test days must be positive")
    source = _read_feature_asset(path)
    features = source.loc[:, MODEL_FEATURES].astype(float).replace([np.inf, -np.inf], np.nan)
    labels = source["log_return_1"].shift(-1).mul(100.0).rename("LABEL0")
    data_end = pd.Timestamp(labels.dropna().index[-1]).as_unit("ns")
    test_start = data_end - pd.Timedelta(days=test_days) + pd.Timedelta(hours=4)
    valid_start = test_start - pd.Timedelta(days=valid_days)
    train_start = valid_start - pd.Timedelta(days=train_days)

    train_mask = (features.index >= train_start) & (features.index < valid_start)
    train_values = features.loc[train_mask].dropna()
    if len(train_values) < sequence_length:
        raise ValueError("feature asset does not contain the required training history")
    mean = train_values.mean()
    std = train_values.std(ddof=0).replace(0.0, 1.0)
    normalized = ((features - mean) / std).clip(-10.0, 10.0)

    rows: list[np.ndarray] = []
    row_index: list[pd.Timestamp] = []
    row_labels: list[float] = []
    for position in range(sequence_length - 1, len(normalized)):
        timestamp = normalized.index[position]
        window = normalized.iloc[position - sequence_length + 1 : position + 1]
        label = labels.iloc[position]
        if timestamp < train_start or window.isna().any().any() or not np.isfinite(label):
            continue
        rows.append(window.to_numpy(dtype=np.float32).T.reshape(-1))
        row_index.append(timestamp)
        row_labels.append(float(label))
    if not rows:
        raise ValueError("no complete market-fluid training sequences were produced")

    columns = [
        f"{name}__lag_{lag}"
        for name in MODEL_FEATURES
        for lag in range(sequence_length - 1, -1, -1)
    ]
    index = pd.MultiIndex.from_arrays(
        [row_index, ["btcusdt_4h"] * len(row_index)],
        names=["datetime", "instrument"],
    )
    prepared = pd.DataFrame(rows, columns=columns, index=index)
    prepared["LABEL0"] = row_labels
    stamps = prepared.index.get_level_values("datetime")
    train = prepared.loc[stamps < valid_start]
    valid = prepared.loc[(stamps >= valid_start) & (stamps < test_start)]
    test = prepared.loc[stamps >= test_start]
    if min(len(train), len(valid), len(test)) == 0:
        raise ValueError("train, validation, and test segments must all be non-empty")
    return PreparedFluidFrames(
        train=train,
        valid=valid,
        test=test,
        feature_mean=tuple(float(mean[name]) for name in MODEL_FEATURES),
        feature_std=tuple(float(std[name]) for name in MODEL_FEATURES),
        train_start=train_start,
        valid_start=valid_start,
        test_start=test_start,
        data_end=data_end,
    )


def _model(name: str):
    common = {
        "d_feat": len(MODEL_FEATURES),
        # A seven-day 4h validation window has about 42 samples.  Qlib drops
        # incomplete batches during evaluation, so the batch must remain below
        # that boundary or no best validation checkpoint can be selected.
        "batch_size": TRAIN_BATCH_SIZE,
        "n_epochs": 30,
        "lr": 0.001,
        "early_stop": 5,
        "GPU": 0,
        "seed": SEED,
    }
    if name == "transformer":
        from qlib.contrib.model.pytorch_transformer import TransformerModel

        return TransformerModel(
            d_model=32, nhead=4, num_layers=2, dropout=0.1, n_jobs=0, **common
        )
    if name == "lstm":
        from qlib.contrib.model.pytorch_lstm import LSTM

        return LSTM(hidden_size=64, num_layers=2, dropout=0.1, **common)
    if name == "alstm":
        from qlib.contrib.model.pytorch_alstm import ALSTM

        return ALSTM(hidden_size=64, num_layers=2, dropout=0.1, **common)
    raise ValueError(f"unsupported model: {name}")


def _json_safe(value: Any) -> Any:
    if isinstance(value, np.generic):
        return value.item()
    if isinstance(value, dict):
        return {key: _json_safe(item) for key, item in value.items()}
    if isinstance(value, (list, tuple)):
        return [_json_safe(item) for item in value]
    if isinstance(value, float) and not np.isfinite(value):
        return None
    return value


def prediction_records(
    frame: pd.DataFrame, predicted_pct: Iterable[float]
) -> list[dict[str, Any]]:
    values = [float(value) for value in predicted_pct]
    if len(values) != len(frame):
        raise ValueError("prediction count does not match test frame")
    timestamps = frame.index.get_level_values("datetime")
    actual = frame["LABEL0"].astype(float).tolist()
    return [
        {
            "decision_at": pd.Timestamp(timestamp).isoformat(),
            "horizon": "4h",
            "predicted_return": prediction / 100.0,
            "actual_return": outcome / 100.0,
            "order_permission": False,
        }
        for timestamp, prediction, outcome in zip(timestamps, values, actual)
    ]


def run_training(
    *, feature_asset: Path, output: Path, artifacts: Path,
    models: Iterable[str] = ("transformer",),
    train_days: int = DEFAULT_TRAIN_DAYS,
    valid_days: int = DEFAULT_VALID_DAYS,
    test_days: int = DEFAULT_TEST_DAYS,
) -> dict[str, Any]:
    selected = tuple(models)
    if not selected or any(name not in MODEL_NAMES for name in selected):
        raise ValueError(f"models must be selected from {MODEL_NAMES}")
    runtime = _configure_torch()
    frames = prepare_fluid_frames(
        feature_asset,
        train_days=train_days,
        valid_days=valid_days,
        test_days=test_days,
    )
    artifacts.mkdir(parents=True, exist_ok=True)
    dataset = FrameDataset(frames)
    report: dict[str, Any] = {
        "protocol": "eami-g1-market-fluid-qlib-v1",
        "dataset_collection_sha256": _sha256(feature_asset),
        "qlib": {
            "seed": SEED, "runtime": runtime,
            "feature_names": list(MODEL_FEATURES),
            "feature_version": FEATURE_VERSION,
            "sequence_length": SEQUENCE_LENGTH,
            "split_days": {
                "train": train_days,
                "validation": valid_days,
                "test": test_days,
            },
            "train_start": frames.train_start.isoformat(),
            "train_end": (frames.valid_start - pd.Timedelta(hours=4)).isoformat(),
            "valid_start": frames.valid_start.isoformat(),
            "valid_end": (frames.test_start - pd.Timedelta(hours=4)).isoformat(),
            "test_start": frames.test_start.isoformat(),
            "data_end": frames.data_end.isoformat(),
            "normalization_mean": list(frames.feature_mean),
            "normalization_std": list(frames.feature_std),
            "models": {},
        },
        "metrics": {},
        "predictions": {},
        "policy_learning_predictions": {},
        "safety": {
            "mode": "RESEARCH_ONLY", "orders_created": False,
            "automatic_strategy_promotion": False,
            "paper_order_permission": False, "testnet_order_permission": False,
            "live_order_permission": False,
        },
    }
    actual = frames.test["LABEL0"].astype(float).div(100.0).tolist()
    for name in selected:
        model = _model(name)
        evaluation: dict[str, Any] = {}
        artifact = artifacts / f"eami-g1-fluid-{name}.pt"
        model.fit(dataset, evals_result=evaluation, save_path=str(artifact))
        predicted = model.predict(dataset, segment="test")
        values = np.asarray(predicted, dtype=float).reshape(-1).tolist()
        if len(values) != len(actual) or not np.isfinite(values).all():
            raise ValueError(f"invalid predictions returned by {name}")
        report["qlib"]["models"][name] = {
            "artifact": str(artifact.resolve()),
            "artifact_sha256": _sha256(artifact),
            "epochs_observed": len(evaluation.get("valid", [])),
        }
        report["metrics"][f"qlib/{name}"] = {
            "overall": summarize_predictions(actual, [v / 100.0 for v in values], round_trip_cost_bps=0.0)
        }
        report["predictions"][f"qlib/{name}"] = prediction_records(
            frames.test, values
        )
        learning_segments = {}
        for segment_name in ("train", "valid"):
            segment_frame = getattr(frames, segment_name)
            segment_prediction = model.predict(dataset, segment=segment_name)
            segment_values = np.asarray(
                segment_prediction, dtype=float
            ).reshape(-1).tolist()
            learning_segments[segment_name] = prediction_records(
                segment_frame, segment_values
            )
        report["policy_learning_predictions"][f"qlib/{name}"] = learning_segments
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_suffix(output.suffix + ".tmp")
    temporary.write_text(
        json.dumps(_json_safe(report), indent=2, sort_keys=True, allow_nan=False) + "\n",
        encoding="utf-8",
    )
    temporary.replace(output)
    return report


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--feature-asset", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--artifacts", type=Path, required=True)
    parser.add_argument("--models", nargs="+", choices=MODEL_NAMES, default=["transformer"])
    parser.add_argument("--train-days", type=int, default=DEFAULT_TRAIN_DAYS)
    parser.add_argument("--valid-days", type=int, default=DEFAULT_VALID_DAYS)
    parser.add_argument("--test-days", type=int, default=DEFAULT_TEST_DAYS)
    args = parser.parse_args()
    report = run_training(
        feature_asset=args.feature_asset, output=args.output,
        artifacts=args.artifacts, models=args.models,
        train_days=args.train_days,
        valid_days=args.valid_days,
        test_days=args.test_days,
    )
    print(json.dumps({
        "output": str(args.output.resolve()),
        "models": sorted(report["qlib"]["models"]),
        "safety": report["safety"],
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
