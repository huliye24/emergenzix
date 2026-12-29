"""Independent standard-library S2 replay. No imports from the predictor."""
import hashlib
import json
import math
import random
import struct
import sys
import time
from pathlib import Path


def generate(seed, stress):
    rand = random.Random(seed)
    state = 2 * rand.randrange(2) + rand.randrange(2)
    for _ in range(256):
        if rand.random() < (.12 if stress else .025):
            state ^= 2
        if rand.random() < (.06 if stress else .02):
            state ^= 1
        noise = rand.gauss(0, ((1.5, 4.5) if stress else (1, 3))[state % 2])
        yield state, noise + (.8 if state >= 2 else -.8)


def train():
    transitions = [[1] * 4 for _ in range(4)]
    n, mean, ss = [0] * 4, [0.] * 4, [0.] * 4
    for seed in range(410000, 410256):
        previous = -1
        for state, x in generate(seed, False):
            n[state] += 1
            old = mean[state]
            mean[state] += (x - old) / n[state]
            ss[state] += (x - old) * (x - mean[state])
            if previous >= 0:
                transitions[previous][state] += 1
            previous = state
    sd = [math.sqrt(s / count) for s, count in zip(ss, n)]
    return mean, sd, [[count / sum(row) for count in row] for row in transitions]


def check_path(seed, records, params, stress):
    if len(records) != 224:
        raise ValueError("wrong length")
    mean, sd, matrix = params
    correct, switches, brier = [0] * 3, [0] * 3, [0.] * 3
    maximum = state_hits = 0
    previous = last = None
    obs = []
    for step, (truth, x) in enumerate(generate(seed, stress)):
        obs.append(x)
        weights, densities = [], []
        for s in range(4):
            prior = .25 if previous is None else math.fsum(previous[j] * matrix[j][s]
                                                           for j in range(4))
            density = math.exp(-.5 * ((x - mean[s]) / sd[s]) ** 2) / sd[s]
            densities.append(density)
            weights.append(density * prior)
        previous = [v / math.fsum(weights) for v in weights]
        if step < 32:
            continue
        prob = (sum(previous[2:]), sum(densities[2:]) / sum(densities),
                float(sum(obs[-16:]) >= 0))
        state = max(range(4), key=weights.__getitem__)
        row = records[step - 32]
        if len(row) != 5 or row[3:] != [state, truth]:
            raise ValueError("state mismatch")
        for i, p in enumerate(prob):
            if not 0 <= row[i] <= 1 or abs(p - row[i]) > 1e-9 or (p >= .5) != (row[i] >= .5):
                raise ValueError("posterior mismatch")
            maximum = max(maximum, abs(p - row[i]))
            correct[i] += int((p >= .5) == (truth >= 2))
            brier[i] += (p - int(truth >= 2)) ** 2
            if last is not None:
                switches[i] += int((p >= .5) != (last[i] >= .5))
        last = prob
        state_hits += state == truth
    return (correct, switches, brier, state_hits), maximum


def summarize(rows):
    def means(key, n):
        return [math.fsum(row[key][i] for row in rows) / (len(rows) * n) for i in range(3)]

    def quantile(seq, q):
        k = q * (len(seq) - 1)
        frac = k - int(k)
        return (1 - frac) * seq[int(k)] + frac * seq[int(k) + 1]

    differences = [(r[0][0] - r[0][2]) / 224 for r in rows]
    rng = random.Random(4411)
    sample = sorted(math.fsum(rng.choices(differences, k=len(rows))) / len(rows)
                    for _ in range(2000))
    gain = math.fsum(differences) / len(rows)
    lower = quantile(sample, .025)
    return dict(paths=len(rows), accuracy=means(0, 224), switches=means(1, 223),
                brier=means(2, 224), state_accuracy=sum(r[3] for r in rows) / (224 * len(rows)),
                gain=gain, ci=[lower, quantile(sample, .975)], passed=gain >= .02 and lower > 0)


def verify():
    start = time.monotonic()
    params, maximum = train(), 0
    samples = {"nominal": [], "stress": []}
    hashes = []
    for i in range(5):
        data = Path(f"shard-{i}.json").read_bytes()
        hashes.append(hashlib.sha256(data).hexdigest())
        shard = json.loads(data)
        if shard["index"] != i or shard["schema"] != "S2" or len(shard["paths"]) != 128:
            raise ValueError("incomplete shard")
        for mode, base in (("nominal", 420000), ("stress", 430000)):
            for seed in range(base + i * 64, base + (i + 1) * 64):
                metrics, err = check_path(seed, shard["paths"][str(seed)], params, mode == "stress")
                samples[mode].append(metrics)
                maximum = max(maximum, err)
    result = {mode: summarize(rows) for mode, rows in samples.items()}
    result.update(hashes=hashes, max_error=maximum, seconds=time.monotonic() - start,
                  order=["online", "memoryless", "threshold"])
    return result


def verify_fit(result, forecasts):
    """Rebuild the held-out targets in float32. Never load the model or optimizer."""
    if ([step for step, _ in result["steps"]] != list(range(1, 9))
            or not all(math.isfinite(loss) for _, loss in result["steps"])
            or not 0 < result["changed"] <= result["tensors"]):
        raise ValueError("invalid training receipt")
    if set(forecasts) != {"before", "after", "reload"}:
        raise ValueError("missing forecast arm")
    scores = {}
    for arm, paths in forecasts.items():
        if len(paths) != 16:
            raise ValueError("path count")
        terms = []
        for i, rows in enumerate(paths):
            if len(rows) != 12:
                raise ValueError("horizon")
            price = 0.
            for t, (_, x) in enumerate(generate(460000 + i, False)):
                price += x
                if t < 128:
                    continue
                y = struct.unpack("<f", struct.pack("<f", price))[0]
                low, mid, high = rows[t - 128]
                if not low <= mid <= high:
                    raise ValueError("crossed quantiles")
                for value, q in zip((low, mid, high), (.1, .5, .9)):
                    terms.append(abs(y - value) * (q if y >= value else 1 - q))
                if t == 139:
                    break
        scores[arm] = math.fsum(terms) / len(terms)
        if not abs(scores[arm] - result[arm]) < 1e-10:
            raise ValueError("different scores")
    error = max(abs(x - y) for p, r in zip(forecasts["after"], forecasts["reload"])
                for a, b in zip(p, r) for x, y in zip(a, b))
    if not error <= 1e-5 or error != result["reload_error"]:
        raise ValueError("reload mismatch")
    return dict(scores=scores, predictions_per_arm=576, reload_error=error)


if __name__ == "__main__":
    if sys.argv[1:] == ["--fit"]:
        output = verify_fit(json.loads(Path("fit.json").read_bytes()),
                            json.loads(Path("pred.json").read_bytes()))
    elif not sys.argv[1:]:
        output = verify()
    else:
        raise SystemExit("expected no arguments or --fit")
    print(json.dumps(output, allow_nan=False))
