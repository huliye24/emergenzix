"""S2 controlled simulation. No real market data or execution interfaces."""
import argparse
import hashlib
import json
import math
import random
import statistics
import time
from pathlib import Path


def trajectory(seed, stress=False):
    rng = random.Random(seed)
    sign, high = rng.choice((-1, 1)), rng.choice((False, True))
    for _ in range(256):
        if rng.random() < (.12 if stress else .025):
            sign = -sign
        if rng.random() < (.06 if stress else .02):
            high = not high
        sigma = (3 if high else 1) * (1.5 if stress else 1)
        yield sign * .8 + rng.gauss(0, sigma), 2 * int(sign > 0) + int(high)


def estimate():
    groups = [[] for _ in range(4)]
    counts = [[1] * 4 for _ in range(4)]
    for seed in range(410000, 410256):
        prev = None
        for x, label in trajectory(seed):
            groups[label].append(x)
            if prev is not None:
                counts[prev][label] += 1
            prev = label
    emission = [(statistics.mean(g), statistics.pvariance(g)) for g in groups]
    transition = [[v / sum(row) for v in row] for row in counts]
    return emission, transition


def normalize(values):
    den = sum(values)
    if not math.isfinite(den) or den <= 0:
        raise ValueError("invalid probability mass")
    return [z / den for z in values]


def filter_online(observations, params):
    emission, transition = params
    prior = [.25] * 4
    history = []
    for x in observations:
        if not math.isfinite(x):
            raise ValueError("non-finite observation")
        logp = [-.5 * (math.log(var) + (x - mu) ** 2 / var) for mu, var in emission]
        peak = max(logp)
        likelihood = [math.exp(v - peak) for v in logp]
        posterior = normalize([p * l for p, l in zip(prior, likelihood)])
        history = history[-15:] + [x]
        yield (sum(posterior[2:]), sum(normalize(likelihood)[2:]),
               int(sum(history) >= 0), posterior.index(max(posterior)))
        prior = [sum(p * v for p, v in zip(posterior, col)) for col in zip(*transition)]


def shard(index):
    if index not in range(5):
        raise ValueError("unknown shard")
    start = time.monotonic()
    params = estimate()
    paths = {}
    for base in (420000, 430000):
        for seed in range(base + index * 64, base + (index + 1) * 64):
            obs, labels = zip(*trajectory(seed, base == 430000))
            preds = list(filter_online(obs, params))
            paths[str(seed)] = [list(p) + [s] for p, s in zip(preds[32:], labels[32:])]
    return dict(schema="S2", index=index, seconds=time.monotonic() - start, paths=paths)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("index", type=int, choices=range(5))
    args = parser.parse_args()
    dest = Path(f"shard-{args.index}.json")
    with dest.open("x", encoding="utf8") as fh:
        json.dump(shard(args.index), fh, separators=(",", ":"), allow_nan=False)
    print(dest.name, hashlib.sha256(dest.read_bytes()).hexdigest())


if __name__ == "__main__":
    main()
