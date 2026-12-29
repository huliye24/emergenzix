"""Frozen comparator. Invoke on Linux under the lab CUDA lock and timeout 90s."""
import hashlib
import importlib.metadata
import json
import os
from pathlib import Path
import time

from reho_r01 import CONFIG, HORIZON, LENGTH, LEVELS, REV, WEIGHTS, digest, path


def main():
    start = time.monotonic()
    if os.environ.get("HF_HUB_OFFLINE") != "1":
        raise RuntimeError("offline mode required")
    version = importlib.metadata.version("chronos-forecasting")
    if version != "3.0.0":
        raise ValueError("unregistered version")
    root = Path(os.environ["HF_HOME"]) / "hub/models--amazon--chronos-3-large/snapshots" / REV
    for filename, expected in (("config.json", CONFIG), ("model.safetensors", WEIGHTS)):
        with (root / filename).open("rb") as f:
            if hashlib.file_digest(f, "sha256").hexdigest() != expected:
                raise ValueError("mismatched checkpoint")
    import torch
    from chronos import Chronos3Pipeline

    torch.manual_seed(3107)
    cap = 8 * 1024**3
    free, total = torch.cuda.mem_get_info()
    if free < cap or total - free > 512 * 1024**2:
        raise RuntimeError("GPU busy")
    torch.cuda.set_per_process_memory_fraction(cap / total)
    pipeline = Chronos3Pipeline.from_pretrained(root, device_map="cuda", local_files_only=True)
    x = [path(i, LENGTH) for i in range(640, 768)]
    predictions = []
    for i in range(0, len(x), 8):
        batch = [torch.tensor(v, dtype=torch.float32) for v in x[i:i + 8]]
        out, _ = pipeline.predict_quantiles(
            batch, prediction_length=HORIZON, quantile_levels=list(LEVELS),
            context_length=LENGTH, batch_size=8, cross_learning=False)
        if len(out) != len(batch):
            raise ValueError("missing prediction")
        for j, val in enumerate(out):
            if tuple(val.shape) != (1, HORIZON, len(LEVELS)):
                raise ValueError("forecast axes changed")
            if not torch.isfinite(val).all() or (val.diff(dim=-1) < 0).any():
                raise ValueError("invalid quantiles")
            predictions.append((val[0, -1].double().cpu() - x[i + j][-1]).tolist())
    peak = torch.cuda.max_memory_reserved()
    elapsed = time.monotonic() - start
    if peak > cap or elapsed > 90:
        raise RuntimeError("budget exceeded")
    print(json.dumps(dict(context=digest(x), revision=REV, config=CONFIG, version=version,
                          weights=WEIGHTS, horizon=HORIZON, levels=LEVELS, predictions=predictions,
                          seconds=elapsed, peak_reserved=peak), allow_nan=False))


if __name__ == "__main__":
    main()
