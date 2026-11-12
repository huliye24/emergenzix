#!/usr/bin/env python3
"""Large, causal TRAIN/VALID Transformer experiment on immutable public candles."""

from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
import sys
from pathlib import Path

import numpy as np
import pandas as pd

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.chronos_walk_forward import SYMBOLS, TIMEFRAMES  # noqa: E402
from emergenzix_api.qlib_gpu_benchmark import (  # noqa: E402
    FEATURE_NAMES, SEQUENCE_LENGTH, TRAIN_END, VALID_END, VALID_START,
    _load_symbol, causal_feature_rows, resample_candles, supervised_rows,
)

PROTOCOL = "emergenzix-deep-market-sequence-train-valid-v1"
MONTHS = ("2025-11", "2025-12", "2026-01", "2026-02", "2026-03",
          "2026-04", "2026-05", "2026-06", "2026-07", "2026-08")


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def checked_collection(root: Path, expected_hash: str) -> tuple[str, list[dict]]:
    expected_names = {f"{symbol}-{month}.parquet" for symbol in SYMBOLS
                      for month in MONTHS}
    files = sorted(root.glob("*.parquet"), key=lambda row: row.name)
    if {row.name for row in files} != expected_names or len(files) != len(expected_names):
        raise ValueError("collection must contain exactly TRAIN/VALID months; no test files")
    records = [{"name": row.name, "sha256": sha256(row)} for row in files]
    digest = hashlib.sha256()
    for record in records:
        digest.update(f"{record['sha256']}  {record['name']}\n".encode())
    actual = digest.hexdigest()
    if actual != expected_hash:
        raise ValueError("immutable TRAIN/VALID collection hash mismatch")
    return actual, records


def sequences(features: pd.DataFrame, labels: pd.Series) -> tuple[np.ndarray, np.ndarray, np.ndarray]:
    """Each target timestamp sees only earlier completed candle features."""
    if tuple(features.columns) != FEATURE_NAMES or not features.index.equals(labels.index):
        raise ValueError("feature/target alignment or schema mismatch")
    values = features.to_numpy(dtype=np.float32)
    if len(values) < SEQUENCE_LENGTH or not np.isfinite(values).all():
        raise ValueError("insufficient finite feature history")
    windows = np.lib.stride_tricks.sliding_window_view(
        values, window_shape=SEQUENCE_LENGTH, axis=0).transpose(0, 2, 1)
    times = pd.DatetimeIndex(features.index[SEQUENCE_LENGTH - 1:])
    if times.max() > VALID_END:
        raise PermissionError("test or later target reached training preparation")
    targets = labels.iloc[SEQUENCE_LENGTH - 1:].to_numpy(dtype=np.float32) / 100.0
    return np.ascontiguousarray(windows), targets, times.to_numpy()


def prepare(root: Path) -> tuple[tuple[np.ndarray, np.ndarray],
                                  tuple[np.ndarray, np.ndarray], dict]:
    by_instrument = {}
    for symbol in SYMBOLS:
        base = _load_symbol(root, symbol)
        latest = pd.Timestamp(base["timestamp"].max())
        if latest.tz is not None:
            latest = latest.tz_convert("UTC").tz_localize(None)
        if latest > VALID_END:
            raise PermissionError("input contains post-validation candle")
        for timeframe in TIMEFRAMES:
            candles = resample_candles(base, timeframe)
            features, labels = supervised_rows(candles)
            by_instrument[f"{symbol}_{timeframe}"] = (features, labels)
    training_features = pd.concat([features.loc[features.index <= TRAIN_END]
        for features, _ in by_instrument.values()])
    mean = training_features.mean()
    std = training_features.std().replace(0, np.nan)
    if not np.isfinite(mean.to_numpy()).all() or not np.isfinite(std.to_numpy()).all():
        raise ValueError("TRAIN-only normalization failed")
    xs = {"train": [], "valid": []}; ys = {"train": [], "valid": []}
    counts = {}
    for instrument, (features, labels) in by_instrument.items():
        normalized = (features - mean) / std
        x, y, dates = sequences(normalized, labels)
        train = dates <= np.datetime64(TRAIN_END)
        valid = (dates >= np.datetime64(VALID_START)) & (dates <= np.datetime64(VALID_END))
        if np.any(~(train | valid)) or train.sum() < 100 or valid.sum() < 100:
            raise ValueError("instrument has missing TRAIN/VALID coverage")
        for name, selected in (("train", train), ("valid", valid)):
            xs[name].append(x[selected]); ys[name].append(y[selected])
        counts[instrument] = {"train": int(train.sum()), "valid": int(valid.sum())}
    prepared = {}
    for name in ("train", "valid"):
        prepared[name] = (np.concatenate(xs[name]), np.concatenate(ys[name]))
    metadata = {"instrument_counts": counts,
                "feature_names": FEATURE_NAMES, "sequence_length": SEQUENCE_LENGTH,
                "train_end": str(TRAIN_END), "valid_start": str(VALID_START),
                "valid_end": str(VALID_END),
                "normalization_mean": [float(mean[key]) for key in FEATURE_NAMES],
                "normalization_std": [float(std[key]) for key in FEATURE_NAMES]}
    return prepared["train"], prepared["valid"], metadata


def train(args: argparse.Namespace) -> dict:
    import torch

    if args.output.exists():
        raise FileExistsError("experiment output already exists")
    if not 1 <= args.epochs <= 40 or not 64 <= args.batch_size <= 512:
        raise ValueError("training budget exceeds bounded experiment")
    collection_hash, files = checked_collection(args.data_root, args.collection_sha256)
    train_data, valid_data, metadata = prepare(args.data_root)
    if not torch.cuda.is_available():
        raise RuntimeError("CUDA is required for this deep-learning experiment")
    torch.manual_seed(args.seed); torch.cuda.manual_seed_all(args.seed)
    np.random.seed(args.seed); torch.set_num_threads(3)
    torch.backends.cudnn.benchmark = False
    torch.use_deterministic_algorithms(True, warn_only=True)
    device = torch.device("cuda:0")

    class SequenceTransformer(torch.nn.Module):
        def __init__(self):
            super().__init__()
            width = 128
            self.project = torch.nn.Linear(len(FEATURE_NAMES), width)
            self.position = torch.nn.Parameter(torch.zeros(1, SEQUENCE_LENGTH, width))
            layer = torch.nn.TransformerEncoderLayer(d_model=width, nhead=8,
                dim_feedforward=512, dropout=.1, activation="gelu",
                batch_first=True, norm_first=True)
            self.encoder = torch.nn.TransformerEncoder(layer, num_layers=4)
            self.head = torch.nn.Sequential(torch.nn.LayerNorm(width),
                torch.nn.Linear(width, 64), torch.nn.GELU(), torch.nn.Linear(64, 2))

        def forward(self, value):
            encoded = self.encoder(self.project(value) + self.position)
            return self.head(encoded[:, -1, :])

    x_train, y_train = train_data; x_valid, y_valid = valid_data
    target_mean = float(y_train.mean()); target_std = float(y_train.std())
    if not math.isfinite(target_std) or target_std <= 0:
        raise ValueError("TRAIN targets have no finite variation")
    tx = torch.as_tensor(x_train, dtype=torch.float32, device=device)
    ty = torch.as_tensor((y_train - target_mean) / target_std,
                         dtype=torch.float32, device=device)
    ts = torch.as_tensor((y_train > 0).astype(np.float32), device=device)
    vx = torch.as_tensor(x_valid, dtype=torch.float32, device=device)
    vy = torch.as_tensor(y_valid, dtype=torch.float32, device=device)
    model = SequenceTransformer().to(device)
    optimizer = torch.optim.AdamW(model.parameters(), lr=2e-4, weight_decay=1e-3)
    args.output.mkdir(parents=True)
    history = []; best_mae = math.inf; best_epoch = None; stale = 0
    for epoch in range(1, args.epochs + 1):
        model.train(); order = torch.randperm(len(tx), device=device)
        loss_total = 0.0; batches = 0
        for start in range(0, len(tx), args.batch_size):
            index = order[start:start + args.batch_size]
            output = model(tx[index])
            regression = torch.nn.functional.smooth_l1_loss(output[:, 0], ty[index])
            direction = torch.nn.functional.binary_cross_entropy_with_logits(
                output[:, 1], ts[index])
            loss = regression + .25 * direction
            optimizer.zero_grad(set_to_none=True); loss.backward()
            torch.nn.utils.clip_grad_norm_(model.parameters(), 1.0)
            optimizer.step(); loss_total += float(loss.detach()); batches += 1
        model.eval(); absolute = 0.0; correct = 0; total = 0
        with torch.inference_mode():
            for start in range(0, len(vx), args.batch_size):
                pred = model(vx[start:start + args.batch_size])
                actual = vy[start:start + args.batch_size]
                returned = pred[:, 0] * target_std + target_mean
                absolute += float((returned - actual).abs().sum())
                correct += int(((pred[:, 1] > 0) == (actual > 0)).sum())
                total += len(actual)
        mae = absolute / total; accuracy = correct / total
        history.append({"epoch": epoch, "train_loss": loss_total / batches,
                        "valid_mae": mae, "valid_direction_accuracy": accuracy})
        if mae < best_mae:
            best_mae = mae; best_epoch = epoch; stale = 0
            temporary = args.output / "model.pt.tmp"
            torch.save({"state_dict": model.state_dict(), "metadata": metadata,
                "target_mean": target_mean, "target_std": target_std,
                "collection_sha256": collection_hash, "seed": args.seed,
                "architecture": "transformer-4x128-8head-v1"}, temporary)
            os.replace(temporary, args.output / "model.pt")
        else:
            stale += 1
        (args.output / "progress.json").write_text(json.dumps({
            "protocol": PROTOCOL, "current_epoch": epoch, "best_epoch": best_epoch,
            "best_valid_mae": best_mae, "train_examples": len(tx),
            "valid_examples": len(vx), "history": history,
            "order_permission": False}, indent=2) + "\n", encoding="utf-8")
        print(json.dumps(history[-1]), flush=True)
        if stale >= 5:
            break
    report = {"protocol": PROTOCOL, "mode": "PAPER_RESEARCH",
        "data_partitions": ["TRAIN", "VALID"], "test_accessed": False,
        "source_collection_sha256": collection_hash, "source_files": files,
        "architecture": "transformer-4x128-8head-v1", "seed": args.seed,
        "max_epochs": args.epochs, "epochs_observed": len(history),
        "batch_size": args.batch_size, "train_examples": len(tx),
        "valid_examples": len(vx), "best_epoch": best_epoch,
        "best_valid_mae": best_mae,
        "zero_forecast_valid_mae": float(np.abs(y_valid).mean()),
        "valid_majority_direction_accuracy": float(max(
            (y_valid > 0).mean(), (y_valid <= 0).mean())),
        "history": history, "metadata": metadata,
        "model_sha256": sha256(args.output / "model.pt"),
        "automatic_promotion": False, "position_permission": False,
        "order_permission": False}
    temporary = args.output / "report.json.tmp"
    temporary.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    os.replace(temporary, args.output / "report.json")
    return report


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data-root", type=Path, required=True)
    parser.add_argument("--collection-sha256", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seed", type=int, default=2026111211)
    parser.add_argument("--epochs", type=int, default=20)
    parser.add_argument("--batch-size", type=int, default=256)
    args = parser.parse_args()
    report = train(args)
    print(json.dumps({key: report[key] for key in ("train_examples", "valid_examples",
        "epochs_observed", "best_epoch", "best_valid_mae", "model_sha256")}, indent=2))


if __name__ == "__main__":
    main()
