"""R01-S1. Offline, synthetic-only, no account or market data interfaces."""
import argparse
import hashlib
import json
import random
import time
from pathlib import Path

import numpy as np

LENGTH, HORIZON = 512, 12
LEVELS = (0.1, 0.5, 0.9)
SEED = 2026122900
REV = "712f5c0eb6bb6a182ae2a6e2c74a13f5e9698b66"
WEIGHTS = "a99ca9fd8fa07d3ad629a41cd4b462db98ba8142e3514820bb35621f3c1a580a"
CONFIG = "5fab5218412fe4c3bc729e439eac351f3d587a855cd0f614411a0b990f59a818"


def path(i, length):
    rng = random.Random(SEED + i)
    sign = rng.choice((-1, 1))
    drift = rng.choice((0.0, 0.4, 1.2))
    sigma, value = 1, 0.0
    result = []
    for _ in range(length):
        if rng.random() < 0.025:
            sign *= -1
        if rng.random() < 0.02:
            sigma = 4 - sigma
        value += sign * drift + rng.gauss(0, sigma)
        result.append(round(value, 8))
    return result


def digest(a):
    return hashlib.sha256(np.asarray(a, dtype="<f8").tobytes()).hexdigest()


def features(x, scales):
    if x.ndim != 2 or x.shape[1] != LENGTH or not np.isfinite(x).all():
        raise ValueError("expected visible 512-step contexts")
    delta = np.diff(x, axis=1)
    cols = []
    for k in scales:
        w = delta[:, -k:]
        cols.extend((w.mean(axis=1), w.std(axis=1)))
    return np.column_stack(cols)


def fit(x, y):
    mu, sd = x.mean(axis=0), x.std(axis=0)
    sd[sd == 0] = 1
    z, base = (x - mu) / sd, y.mean()
    beta = np.linalg.solve(z.T @ z + np.eye(z.shape[1]), z.T @ (y - base))
    return lambda v: base + ((v - mu) / sd) @ beta


def ridge(x, y, scales):
    z = features(x, scales)
    model = fit(z[:512], y[:512])
    residuals = y[512:640] - model(z[512:640])
    q = model(z[640:])[:, None] + np.quantile(residuals, LEVELS)
    a = fit(z[:256], y[:256])(z[640:])
    b = fit(z[256:512], y[256:512])(z[640:])
    return q, float(np.mean(np.abs(a - b)))


def score(y, q):
    if q.shape != (len(y), 3) or not np.isfinite(q).all() or not np.isfinite(y).all():
        raise ValueError("invalid forecast or label")
    if np.any(np.diff(q, axis=1) < 0):
        raise ValueError("crossed quantiles")
    e = y[:, None] - q
    loss = np.maximum(e * LEVELS, e * (np.array(LEVELS) - 1)).mean(axis=1)
    return loss, dict(pinball=float(loss.mean()), mae=float(abs(e[:, 1]).mean()),
                      coverage=float(((e[:, 0] >= 0) & (e[:, 2] <= 0)).mean()),
                      width=float((q[:, 2] - q[:, 0]).mean()))


def run(reference=None):
    start = time.perf_counter()
    data = np.array([path(i, LENGTH + HORIZON) for i in range(768)])
    x = data[:, :LENGTH].copy()
    y = data[:, -1] - x[:, -1]
    results, losses, predictions = {}, {}, {}

    def record(name, q, **meta):
        losses[name], results[name] = score(y[640:], q)
        results[name].update(meta)
        predictions[name] = q.tolist()

    record("walk", np.zeros((128, 3)))
    record("historical", np.tile(np.quantile(y[:512], LEVELS), (128, 1)))
    for name, scales in (("single", (16,)), ("multi", (4, 16, 64)),
                         ("no4", (16, 64)), ("no64", (4, 16))):
        tic = time.perf_counter()
        q, stability = ridge(x, y[:640], scales)
        record(name, q, stability=stability, seconds=time.perf_counter() - tic)
    if reference is not None:
        if (reference["context"] != digest(x[640:]) or reference["weights"] != WEIGHTS
                or reference["revision"] != REV or reference["horizon"] != HORIZON
                or tuple(reference["levels"]) != LEVELS or reference["config"] != CONFIG):
            raise ValueError("mismatched reference")
        record("chronos3", np.array(reference["predictions"]))
    delta = losses["multi"] - losses["single"]
    boot = np.random.default_rng(3107).choice(delta, (2000, len(delta))).mean(axis=1)
    ci = np.quantile(boot, [0.025, 0.975])
    gain = float(-delta.mean() / losses["single"].mean())
    elapsed = time.perf_counter() - start
    if elapsed > 60:
        raise TimeoutError("CPU budget")
    return dict(experiment="R01-S1", synthetic=True, data=digest(data), context=digest(x[640:]),
                seconds=elapsed, scores=results, relative_gain=gain, paired_ci=ci.tolist(),
                expand=bool(gain >= 0.02 and ci[1] < 0), labels=y[640:].tolist(),
                predictions=predictions)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--reference", type=Path)
    args = parser.parse_args()
    ref = json.loads(args.reference.read_bytes()) if args.reference else None
    print(json.dumps(run(ref), allow_nan=False))
