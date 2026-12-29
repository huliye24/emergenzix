"""Reho E03: state identifiability, predictability boundaries and selective adaptation.

Synthetic-only, CPU-only, frozen protocol.  E03 is independent of E01/E02.
Commands (see task):
  python3 run_e03.py preregister
  python3 run_e03.py develop --seed 20261231
  python3 run_e03.py freeze
  python3 run_e03.py sealed-test
"""
from __future__ import annotations

import argparse
import csv
import hashlib
import json
import math
import os
import platform
import sys
import time
from pathlib import Path

for _v in ("OMP_NUM_THREADS", "OPENBLAS_NUM_THREADS", "MKL_NUM_THREADS", "NUMEXPR_NUM_THREADS"):
    os.environ.setdefault(_v, "1")

import numpy as np

# ---------------------------------------------------------------------------
# frozen protocol constants
# ---------------------------------------------------------------------------
BASE_SEED = 20261231
T = 320
N_TRAIN = 16
N_VALID = 8
N_SEALED = 16
M = 64
MU = 0.8
P_VALUES = [0.025, 0.05, 0.10, 0.20, 0.50]
SIGMA_VALUES = [0.5, 1.0, 2.0, 3.0, 5.0]
PERSISTENCE = [1.0 / p for p in P_VALUES]  # 40,20,10,5,2
CTX1 = 64
ORIGINS1 = [63, 95, 127, 159, 191, 223, 255, 287]
H1 = 32
HORIZONS1 = [4, 16, 32]
MODELS1 = ["A_iid", "B_empirical", "C_hmm_filtered", "D_hmm_unconditioned", "REF_true"]
MODEL_CODES1 = {"A_iid": 1, "B_empirical": 2, "C_hmm_filtered": 3, "D_hmm_unconditioned": 3, "REF_true": 5}
GRID_META = []
for _pi, _p in enumerate(P_VALUES):
    for _si, _s in enumerate(SIGMA_VALUES):
        GRID_META.append({
            "group": f"p{_p:g}_s{_s:g}", "kind": "grid", "grid_index": 5 * _pi + _si,
            "p": _p, "sigma": _s, "mu": MU, "persistence": 1.0 / _p,
            "snr": MU / _s, "negative": False,
        })
NEG_META = [
    {"group": "NEG_p025", "kind": "negative", "grid_index": 25, "p": 0.025, "sigma": 1.0, "mu": 0.0, "persistence": 40.0, "snr": 0.0, "negative": True},
    {"group": "NEG_p020", "kind": "negative", "grid_index": 26, "p": 0.20, "sigma": 1.0, "mu": 0.0, "persistence": 5.0, "snr": 0.0, "negative": True},
    {"group": "NEG_p050", "kind": "negative", "grid_index": 27, "p": 0.50, "sigma": 1.0, "mu": 0.0, "persistence": 2.0, "snr": 0.0, "negative": True},
]
GROUPS1 = GRID_META + NEG_META
N_GROUPS1 = len(GROUPS1)  # 28

# Experiment 2
GROUPS2 = [
    {"group": "G0_stable", "idx": 0, "p01": 0.025, "p10": 0.025, "mu": 0.8, "sigma": 1.0, "noise": "normal", "injection": "none"},
    {"group": "G1_fast", "idx": 1, "p01": 0.20, "p10": 0.20, "mu": 0.8, "sigma": 1.0, "noise": "normal", "injection": "sustained fast transitions"},
    {"group": "G2_asymmetric", "idx": 2, "p01": 0.15, "p10": 0.01, "mu": 0.8, "sigma": 1.0, "noise": "normal", "injection": "sustained asymmetric transitions"},
    {"group": "G3_noise", "idx": 3, "p01": 0.025, "p10": 0.025, "mu": 0.8, "sigma": 3.0, "noise": "normal", "injection": "sustained observation noise"},
    {"group": "G4_transient", "idx": 4, "p01": 0.025, "p10": 0.025, "mu": 0.8, "sigma": 1.0, "noise": "normal", "injection": "transient noise sigma=5 at t=160..175"},
    {"group": "G5_signal_loss", "idx": 5, "p01": 0.025, "p10": 0.025, "mu": 0.0, "sigma": 1.0, "noise": "normal", "injection": "state signal removed (mu=0)"},
    {"group": "G6_combined", "idx": 6, "p01": 0.20, "p10": 0.20, "mu": 0.8, "sigma": 3.0, "noise": "normal", "injection": "fast transitions and noise"},
    {"group": "G7_heavy_tail", "idx": 7, "p01": 0.025, "p10": 0.025, "mu": 0.8, "sigma": 1.0, "noise": "t3", "injection": "standardized t3 noise"},
]
N_GROUPS2 = len(GROUPS2)  # 8
N_TRAIN2 = 24
N_VALID2 = 16
N_SEALED2 = 16
CTX2 = 96
H2 = 16
ORIGINS2 = [95, 111, 127, 143, 159, 175, 191, 207, 223, 239, 255, 271, 287, 303]
POST2 = [o for o in ORIGINS2 if o >= 175]
PRE2 = [o for o in ORIGINS2 if o <= 143]
CROSS2 = [159]
ONSET = 160
ARMS2 = ["B_frozen", "C_always_adaptive", "M0_gated", "M2_selective"]
CLASSES = ["STABLE", "FAST", "ASYM", "NOISE", "COMBINED", "SIGNAL_LOSS", "HEAVY_TAIL", "UNKNOWN"]
STRUCTURAL = {"FAST", "ASYM", "COMBINED"}
TARGET_CLASS = {
    "G0_stable": "STABLE", "G1_fast": "FAST", "G2_asymmetric": "ASYM", "G3_noise": "NOISE",
    "G4_transient": "NOISE", "G5_signal_loss": "SIGNAL_LOSS", "G6_combined": "COMBINED", "G7_heavy_tail": "HEAVY_TAIL",
}
TIMELY_ORIGINS = [175, 191]


# ---------------------------------------------------------------------------
# utilities
# ---------------------------------------------------------------------------
def sha256_bytes(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def sha256_file(p: Path) -> str:
    return sha256_bytes(Path(p).read_bytes())


def canonical_json(x) -> bytes:
    return json.dumps(x, sort_keys=True, separators=(",", ":"), allow_nan=False).encode("utf-8")


def jsonable(x):
    if isinstance(x, np.ndarray):
        return x.tolist()
    if isinstance(x, (np.floating, np.integer)):
        return x.item()
    if isinstance(x, dict):
        return {str(k): jsonable(v) for k, v in x.items()}
    if isinstance(x, (list, tuple)):
        return [jsonable(v) for v in x]
    if isinstance(x, float) and (math.isnan(x) or math.isinf(x)):
        return None
    return x


def write_json(p: Path, obj):
    Path(p).write_text(json.dumps(jsonable(obj), indent=2, allow_nan=False), encoding="utf-8")


def write_csv(p: Path, rows, fieldnames=None):
    if not rows:
        raise ValueError(f"empty table: {p}")
    if fieldnames is None:
        fieldnames = list(rows[0].keys())
    with Path(p).open("w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=fieldnames, extrasaction="ignore")
        w.writeheader()
        w.writerows(rows)


def rng_traj(seed: int, experiment: int, split: int, group: int, local_index: int):
    return np.random.default_rng(np.random.SeedSequence([seed, experiment, split, group, local_index]))


def rng_scenario(seed: int, experiment: int, group: int, traj: int, origin_index: int, code: int):
    return np.random.default_rng(np.random.SeedSequence([seed, experiment, 900, group, traj, origin_index, code]))


def stationary_distribution(P: np.ndarray) -> np.ndarray:
    p01, p10 = float(P[0, 1]), float(P[1, 0])
    den = p01 + p10
    if den <= 1e-15:
        return np.array([0.5, 0.5])
    return np.array([p10 / den, p01 / den])


# ---------------------------------------------------------------------------
# HMM machinery
# ---------------------------------------------------------------------------
def logsumexp(a, axis=None):
    a = np.asarray(a, dtype=float)
    if axis is None:
        m = float(np.max(a))
        return m + math.log(float(np.sum(np.exp(a - m))))
    m = np.max(a, axis=axis, keepdims=True)
    return np.squeeze(m + np.log(np.sum(np.exp(a - m), axis=axis, keepdims=True)), axis=axis)


def emission_logprob(x, means, variance):
    x = np.asarray(x, dtype=float)
    var = max(float(variance), 1e-12)
    return -0.5 * (math.log(2.0 * math.pi * var) + ((x[:, None] - np.asarray(means)[None, :]) ** 2) / var)


def hmm_e_step(sequences, pi, P, means, variance):
    X = np.asarray(sequences, dtype=float)
    N, Tn = X.shape
    var = max(float(variance), 1e-12)
    means = np.asarray(means, dtype=float)
    log_pi = np.log(np.maximum(pi, 1e-300))
    log_P = np.log(np.maximum(P, 1e-300))
    emit = -0.5 * (math.log(2.0 * math.pi * var) + ((X[:, :, None] - means[None, None, :]) ** 2) / var)
    la = np.empty((N, Tn, 2), dtype=float)
    la[:, 0, :] = log_pi[None, :] + emit[:, 0, :]
    for t in range(1, Tn):
        la[:, t, :] = emit[:, t, :] + logsumexp(la[:, t - 1, :, None] + log_P[None, :, :], axis=1)
    ll = logsumexp(la[:, -1, :], axis=1)
    lb = np.zeros((N, Tn, 2), dtype=float)
    for t in range(Tn - 2, -1, -1):
        lb[:, t, :] = logsumexp(log_P[None, :, :] + (emit[:, t + 1, :] + lb[:, t + 1, :])[:, None, :], axis=2)
    log_gamma = la + lb
    log_gamma = log_gamma - logsumexp(log_gamma, axis=2)[:, :, None]
    gamma = np.exp(log_gamma)
    exp_pi = gamma[:, 0, :].sum(axis=0)
    gamma_sum = gamma.sum(axis=(0, 1))
    gamma_x = (gamma * X[:, :, None]).sum(axis=(0, 1))
    gamma_x2 = (gamma * (X[:, :, None] ** 2)).sum(axis=(0, 1))
    log_xi = (la[:, :-1, :, None] + log_P[None, None, :, :]
              + (emit[:, 1:, :] + lb[:, 1:, :])[:, :, None, :] - ll[:, None, None, None])
    exp_trans = np.exp(log_xi).sum(axis=(0, 1))
    return {"loglik": float(ll.sum()), "n_seq": N, "total_obs": N * Tn,
            "pi_counts": exp_pi, "transition_counts": exp_trans,
            "gamma_sum": gamma_sum, "gamma_x": gamma_x, "gamma_x2": gamma_x2}


def fit_hmm_single(sequences, p_stay, mean_sep, all_values, max_iter=300, tol=1e-8):
    sd = max(float(np.std(all_values)), 1e-6)
    var = max(float(np.var(all_values)), 1e-6)
    means = np.array([-mean_sep * sd, mean_sep * sd], dtype=float)
    P = np.array([[p_stay, 1.0 - p_stay], [1.0 - p_stay, p_stay]], dtype=float)
    pi = np.array([0.5, 0.5], dtype=float)
    last_ll = -math.inf
    iterations = 0
    for it in range(1, max_iter + 1):
        stats = hmm_e_step(sequences, pi, P, means, var)
        ll = stats["loglik"]
        if not math.isfinite(ll):
            raise ValueError("nonfinite HMM loglik")
        gamma_sum = np.maximum(stats["gamma_sum"], 1e-12)
        new_means = stats["gamma_x"] / gamma_sum
        sq = float(np.sum(stats["gamma_x2"] - 2.0 * new_means * stats["gamma_x"] + (new_means ** 2) * stats["gamma_sum"]))
        new_var = max(sq / max(stats["total_obs"], 1), 1e-9)
        new_pi = stats["pi_counts"] / max(stats["n_seq"], 1)
        new_pi = np.maximum(new_pi, 1e-12)
        new_pi /= new_pi.sum()
        new_P = stats["transition_counts"] + 1.0
        new_P /= new_P.sum(axis=1, keepdims=True)
        pi, P, means, var = new_pi, new_P, new_means, new_var
        iterations = it
        if last_ll > -math.inf and abs(ll - last_ll) < tol:
            last_ll = ll
            break
        last_ll = ll
    stats = hmm_e_step(sequences, pi, P, means, var)
    if means[0] > means[1]:
        perm = [1, 0]
        means = means[perm]
        pi = pi[perm]
        P = P[np.ix_(perm, perm)]
    return {"pi": pi, "P": P, "means": means, "variance": var,
            "loglik": float(stats["loglik"]), "iterations": iterations,
            "init_p_stay": float(p_stay), "init_mean_sep": float(mean_sep)}


def fit_hmm(sequences):
    all_values = np.concatenate([np.asarray(x, dtype=float) for x in sequences])
    candidates = []
    for p_stay, mean_sep in [(0.5, 0.5), (0.5, 1.0), (0.9, 1.0), (0.98, 1.0)]:
        candidates.append(fit_hmm_single(sequences, p_stay, mean_sep, all_values))
    return max(candidates, key=lambda c: c["loglik"]), candidates


def filter_hmm(context, P, means, variance):
    emit = emission_logprob(np.asarray(context, dtype=float), np.asarray(means, dtype=float), float(variance))
    prior = stationary_distribution(np.asarray(P, dtype=float))
    log_P = np.log(np.maximum(np.asarray(P, dtype=float), 1e-300))
    la = np.log(np.maximum(prior, 1e-300)) + emit[0]
    for t in range(1, len(context)):
        la = emit[t] + logsumexp(la[:, None] + log_P, axis=0)
    la = la - logsumexp(la, axis=0)
    return np.exp(la)


def simulate_hmm_paths(rng, posterior, P, means, sigma, horizon, m=M):
    P = np.asarray(P, dtype=float)
    states = (rng.random(m) < float(posterior[1])).astype(np.int8)
    vals = np.empty((m, horizon), dtype=float)
    for h in range(horizon):
        flip_p = P[states, 1 - states]
        flip = rng.random(m) < flip_p
        states = np.where(flip, 1 - states, states).astype(np.int8)
        vals[:, h] = np.asarray(means, dtype=float)[states] + float(sigma) * rng.standard_normal(m)
    return np.cumsum(vals, axis=1)


# ---------------------------------------------------------------------------
# metrics
# ---------------------------------------------------------------------------
def energy_score(paths, truth):
    x = np.asarray(paths, dtype=float)
    y = np.asarray(truth, dtype=float)
    m = x.shape[0]
    t1 = float(np.linalg.norm(x - y[None, :], axis=1).mean())
    gram = x @ x.T
    sq = np.sum(x * x, axis=1)
    d2 = np.maximum(0.0, sq[:, None] + sq[None, :] - 2.0 * gram)
    np.fill_diagonal(d2, 0.0)
    d = np.sqrt(d2)
    t2 = float(d.sum() / (2.0 * m * (m - 1)))
    return t1 - t2


def interval_metrics(paths, truth, h):
    x = np.asarray(paths, dtype=float)[:, :h]
    y = np.asarray(truth, dtype=float)[:h]
    lo = np.quantile(x, 0.05, axis=0)
    hi = np.quantile(x, 0.95, axis=0)
    return float(np.mean((y >= lo) & (y <= hi))), float(np.mean(hi - lo))


def markov_event_probs(posterior, P, horizons):
    posterior = np.asarray(posterior, dtype=float)
    P = np.asarray(P, dtype=float)
    out = {}
    Ph = np.eye(P.shape[0])
    for h in range(1, max(horizons) + 1):
        Ph = Ph @ P
        if h in horizons:
            any_switch = 1.0 - float(np.sum(posterior * (np.diag(P) ** h)))
            endpoint_diff = 1.0 - float(np.sum(posterior * np.diag(Ph)))
            out[h] = {"any_switch": any_switch, "endpoint_diff": endpoint_diff}
    return out


def state_brier(p, actual):
    return float((float(p) - float(actual)) ** 2)


def transition_truth(states, origin, h):
    # origin is the last observed time index; future states are origin+1 .. origin+h
    prev = int(states[origin])
    fut = np.asarray(states[origin + 1:origin + 1 + h], dtype=int)
    any_switch = int(np.any(fut != prev))
    endpoint_diff = int(int(fut[-1]) != prev)
    return any_switch, endpoint_diff


def energy_scores_batch(paths, truths, hs=(4, 16, 32)):
    """Parity with energy_score; vectorized over rows, each row M x Hmax."""
    x = np.asarray(paths, dtype=float)  # R,M,H
    y = np.asarray(truths, dtype=float)  # R,H
    out = {}
    for h in hs:
        xh = x[:, :, :h]
        yh = y[:, :h]
        t1 = np.linalg.norm(xh - yh[:, None, :], axis=2).mean(axis=1)
        gram = np.matmul(xh, xh.transpose(0, 2, 1))
        sq = np.sum(xh * xh, axis=2)
        d2 = np.maximum(0.0, sq[:, :, None] + sq[:, None, :] - 2.0 * gram)
        idx = np.arange(M)
        d2[:, idx, idx] = 0.0
        d = np.sqrt(d2)
        t2 = d.sum(axis=(1, 2)) / (2.0 * M * (M - 1))
        out[h] = t1 - t2
    return out


# ---------------------------------------------------------------------------
# synthetic data generation
# ---------------------------------------------------------------------------
def generate_exp1_dataset(seed: int):
    y = np.empty((N_GROUPS1, 40, T), dtype=np.float64)
    states = np.empty((N_GROUPS1, 40, T), dtype=np.int8)
    for gi, g in enumerate(GROUPS1):
        for ti in range(40):
            split = 0 if ti < N_TRAIN else (1 if ti < N_TRAIN + N_VALID else 2)
            local = ti if split == 0 else (ti - N_TRAIN if split == 1 else ti - N_TRAIN - N_VALID)
            rng = rng_traj(seed, 1, split, gi, local)
            s = 1 if rng.random() < 0.5 else -1
            for t in range(T):
                if t > 0 and rng.random() < float(g["p"]):
                    s = -s
                states[gi, ti, t] = s
                y[gi, ti, t] = float(g["mu"]) * s + float(g["sigma"]) * rng.standard_normal()
    return y, states


def exp2_config(gi: int, t: int):
    g = GROUPS2[gi]
    if t < ONSET:
        return 0.025, 0.025, 0.8, 1.0, "normal"
    # post-160 defaults for each group (stable baseline for G0)
    p01, p10, mu, sigma, noise = 0.025, 0.025, 0.8, 1.0, "normal"
    if gi == 1:
        p01 = p10 = 0.20
    elif gi == 2:
        p01, p10 = 0.15, 0.01
    elif gi == 3:
        sigma = 3.0
    elif gi == 4:
        sigma = 5.0 if t < 176 else 1.0
    elif gi == 5:
        mu = 0.0
    elif gi == 6:
        p01 = p10 = 0.20
        sigma = 3.0
    elif gi == 7:
        noise = "t3"
    return p01, p10, mu, sigma, noise


def _draw_exp2_trajectory(seed, split, gi, world):
    rng = rng_traj(seed, 2, split, gi, world)
    s = 1 if rng.random() < 0.5 else -1
    ys = np.empty(T, dtype=float)
    ss = np.empty(T, dtype=np.int8)
    for t in range(T):
        p01, p10, mu, sigma, noise = exp2_config(gi, t)
        if t > 0:
            flip_p = p01 if s == -1 else p10
            if rng.random() < flip_p:
                s = -s
        if noise == "t3":
            eps = rng.standard_t(3) / math.sqrt(3.0)
        else:
            eps = rng.standard_normal()
        ss[t] = s
        ys[t] = mu * s + sigma * eps
    return ys, ss


def generate_exp2_dataset(seed: int):
    train_y = np.empty((N_TRAIN2, T)); train_s = np.empty((N_TRAIN2, T), dtype=np.int8)
    valid_y = np.empty((N_VALID2, T)); valid_s = np.empty((N_VALID2, T), dtype=np.int8)
    sealed_y = np.empty((N_GROUPS2, N_SEALED2, T)); sealed_s = np.empty((N_GROUPS2, N_SEALED2, T), dtype=np.int8)
    for wi in range(N_TRAIN2):
        train_y[wi], train_s[wi] = _draw_exp2_trajectory(seed, 0, 0, wi)
    for wi in range(N_VALID2):
        valid_y[wi], valid_s[wi] = _draw_exp2_trajectory(seed, 1, 0, wi)
    for gi in range(N_GROUPS2):
        for wi in range(N_SEALED2):
            sealed_y[gi, wi], sealed_s[gi, wi] = _draw_exp2_trajectory(seed, 2, gi, wi)
    return train_y, train_s, valid_y, valid_s, sealed_y, sealed_s


def write_raw_exp1(path: Path, y, states, seed: int):
    with Path(path).open("w", newline="", encoding="utf-8") as f:
        w = csv.writer(f)
        w.writerow(["split", "group", "world", "t", "observed_y", "true_state", "p", "sigma", "mu", "negative"])
        for gi, g in enumerate(GROUPS1):
            for ti in range(40):
                split = "TRAIN" if ti < N_TRAIN else ("VALID" if ti < N_TRAIN + N_VALID else "SEALED")
                for t in range(T):
                    w.writerow([split, g["group"], ti, t, f"{y[gi, ti, t]:.17g}", int(states[gi, ti, t]),
                                g["p"], g["sigma"], g["mu"], int(g["negative"])])


def write_raw_exp2(path: Path, train_y, train_s, valid_y, valid_s, sealed_y, sealed_s, seed: int):
    with Path(path).open("w", newline="", encoding="utf-8") as f:
        w = csv.writer(f)
        w.writerow(["split", "group", "world", "t", "observed_y", "true_state", "p01", "p10", "mu", "sigma", "noise"])
        for wi in range(N_TRAIN2):
            for t in range(T):
                p01, p10, mu, sigma, noise = exp2_config(0, t)
                w.writerow(["TRAIN", "G0_stable", wi, t, f"{train_y[wi, t]:.17g}", int(train_s[wi, t]), p01, p10, mu, sigma, noise])
        for wi in range(N_VALID2):
            for t in range(T):
                p01, p10, mu, sigma, noise = exp2_config(0, t)
                w.writerow(["VALID", "G0_stable", wi, t, f"{valid_y[wi, t]:.17g}", int(valid_s[wi, t]), p01, p10, mu, sigma, noise])
        for gi in range(N_GROUPS2):
            g = GROUPS2[gi]
            for wi in range(N_SEALED2):
                for t in range(T):
                    p01, p10, mu, sigma, noise = exp2_config(gi, t)
                    w.writerow(["SEALED", g["group"], wi, t, f"{sealed_y[gi, wi, t]:.17g}", int(sealed_s[gi, wi, t]), p01, p10, mu, sigma, noise])


# ---------------------------------------------------------------------------
# experiment 1 model fitting and evaluation
# ---------------------------------------------------------------------------
def write_json_models_exp1(models):
    return jsonable(models)


def fit_models_exp1(y, states, seed):
    """Fit C on TRAIN only for every grid/negative group; return model dict."""
    out = {}
    for gi, g in enumerate(GROUPS1):
        train_obs = [y[gi, ti] for ti in range(N_TRAIN)]
        std = float(np.std(np.concatenate(train_obs)))
        all_values = np.concatenate(train_obs)
        mean_a = float(np.mean(all_values))
        var_a = float(np.var(all_values, ddof=1))
        hmm, candidates = fit_hmm(train_obs)
        windows = []
        for tr in train_obs:
            for st in range(0, T - H1 + 1):
                windows.append(tr[st:st + H1])
        windows = np.asarray(windows, dtype=float)
        out[g["group"]] = {
            "group": g["group"], "grid_index": gi, "p": g["p"], "sigma": g["sigma"], "mu": g["mu"],
            "negative": bool(g["negative"]), "train_scale": std,
            "A": {"mean": mean_a, "variance": var_a},
            "B": {"window_count": int(windows.shape[0]), "window_length": H1,
                  "windows_sha256": sha256_bytes(np.asarray(windows, dtype="<f8").tobytes())},
            "C": {"P": hmm["P"], "means": hmm["means"], "variance": hmm["variance"],
                  "loglik": hmm["loglik"], "iterations": hmm["iterations"],
                  "selected_init": {"p_stay": hmm["init_p_stay"], "mean_sep": hmm["init_mean_sep"]},
                  "candidates": [{k: c[k] for k in ("loglik", "iterations", "init_p_stay", "init_mean_sep")} for c in candidates]},
        }
    return out


def _windows_from_y(y, gi):
    windows = []
    for ti in range(N_TRAIN):
        tr = np.asarray(y[gi, ti], dtype=float)
        for st in range(0, T - H1 + 1):
            windows.append(tr[st:st + H1])
    return np.asarray(windows, dtype=float)


def evaluate_exp1_split(y, states, models, split: str, seed: int, collect_paths: bool = True):
    """Evaluate VALID or SEALED for all 28 groups and all arms; collect paths."""
    metrics = []
    transition_rows = []
    state_rows = []
    meta_paths = []
    all_paths = []
    examples = []
    # determine trajectories in split
    if split == "VALID":
        tis = list(range(N_TRAIN, N_TRAIN + N_VALID))
        split_idx = 1
    elif split == "SEALED":
        tis = list(range(N_TRAIN + N_VALID, 40))
        split_idx = 2
    else:
        raise ValueError(split)
    for gi, g in enumerate(GROUPS1):
        m = models[g["group"]]
        scale = float(m["train_scale"])
        C = m["C"]
        P_fit = np.asarray(C["P"], dtype=float)
        means_fit = np.asarray(C["means"], dtype=float)
        var_fit = float(C["variance"])
        sig_fit = math.sqrt(max(var_fit, 1e-12))
        A = m["A"]
        windows = _windows_from_y(y, gi)
        P_true = np.array([[1.0 - g["p"], g["p"]], [g["p"], 1.0 - g["p"]]], dtype=float)
        means_true = np.array([-g["mu"], g["mu"]], dtype=float)
        sig_true = float(g["sigma"])
        for ti_local, ti in enumerate(tis):
            ti_index = ti - (N_TRAIN if split_idx == 1 else N_TRAIN + N_VALID)
            obs = np.asarray(y[gi, ti], dtype=float)
            st = np.asarray(states[gi, ti], dtype=int)
            for oi, origin in enumerate(ORIGINS1):
                ctx = obs[origin - CTX1 + 1:origin + 1]
                future = obs[origin + 1:origin + 1 + H1]
                truth = np.cumsum(future) / scale
                truth_states = st[origin + 1:origin + 1 + H1]
                current_state = st[origin]
                current_idx = 1 if current_state > 0 else 0
                # C posterior (causal filter on context), D stationary prior, REF true current
                qC = filter_hmm(ctx, P_fit, means_fit, var_fit)
                qD = stationary_distribution(P_fit)
                qREF = np.array([1.0, 0.0]) if current_idx == 0 else np.array([0.0, 1.0])
                # models
                # A: IID Gaussian increments
                rng = rng_scenario(seed, 1, gi, ti_index, oi, 1)
                pathsA = np.cumsum(rng.normal(A["mean"], math.sqrt(max(A["variance"], 1e-12)), size=(M, H1)), axis=1) / scale
                # B: empirical 32-step training windows
                rng = rng_scenario(seed, 1, gi, ti_index, oi, 2)
                sel = rng.integers(0, len(windows), size=M)
                pathsB = np.cumsum(windows[sel], axis=1) / scale
                # C and D paired: same RNG stream (code 3)
                rng = rng_scenario(seed, 1, gi, ti_index, oi, 3)
                pathsC = simulate_hmm_paths(rng, qC, P_fit, means_fit, sig_fit, H1) / scale
                rng = rng_scenario(seed, 1, gi, ti_index, oi, 3)
                pathsD = simulate_hmm_paths(rng, qD, P_fit, means_fit, sig_fit, H1) / scale
                # REF: true state and true mechanism; own RNG
                rng = rng_scenario(seed, 1, gi, ti_index, oi, 5)
                pathsREF = simulate_hmm_paths(rng, qREF, P_true, means_true, sig_true, H1) / scale
                paths = [pathsA, pathsB, pathsC, pathsD, pathsREF]
                if collect_paths:
                    all_paths.append(np.stack([p.astype(np.float32) for p in paths], axis=0))
                    meta_paths.append((gi, ti_index, origin))
                # event truth and predicted probabilities
                for midx, model in enumerate(MODELS1):
                    p = paths[midx]
                    es = {h: energy_score(p[:, :h], truth[:h]) for h in HORIZONS1}
                    row = {
                        "experiment": "E03", "split": split, "group": g["group"], "negative": int(g["negative"]),
                        "world": ti_index, "trajectory": ti, "origin": origin, "origin_index": oi,
                        "model": model, "status": "PASS", "p": g["p"], "sigma": g["sigma"], "mu": g["mu"],
                        "train_scale": scale,
                    }
                    for h in HORIZONS1:
                        cov, wid = interval_metrics(p, truth, h)
                        row[f"es_h{h}"] = es[h]
                        row[f"cov_h{h}"] = cov
                        row[f"width_h{h}"] = wid
                    qcur = None
                    if model == "C_hmm_filtered":
                        qcur = float(qC[1]); Puse, mus, varuse = P_fit, means_fit, var_fit
                    elif model == "D_hmm_unconditioned":
                        qcur = float(qD[1]); Puse, mus, varuse = P_fit, means_fit, var_fit
                    elif model == "REF_true":
                        qcur = float(qREF[1]); Puse, mus, varuse = P_true, means_true, g["sigma"] ** 2
                    if qcur is not None:
                        row["current_state_actual"] = int(current_idx)
                        row["current_state_pplus"] = qcur
                        row["current_state_brier"] = state_brier(qcur, current_idx)
                        # terminal state probability for h=16
                        Ph16 = np.linalg.matrix_power(Puse, 16)
                        term_prob = float(np.sum(qC if model == "C_hmm_filtered" else (qD if model == "D_hmm_unconditioned" else qREF) * Ph16[:, 1]))
                        row["terminal_state_pplus"] = term_prob
                        row["terminal_state_actual"] = int(st[origin + 16] > 0)
                        row["terminal_state_brier"] = state_brier(term_prob, int(st[origin + 16] > 0))
                        events = markov_event_probs(qC if model == "C_hmm_filtered" else (qD if model == "D_hmm_unconditioned" else qREF), Puse, HORIZONS1)
                        for h in HORIZONS1:
                            any_actual, end_actual = transition_truth(st, origin, h)
                            pa = events[h]["any_switch"]; pe = events[h]["endpoint_diff"]
                            row[f"any_flip_actual_h{h}"] = any_actual
                            row[f"any_flip_pred_h{h}"] = pa
                            row[f"any_flip_brier_h{h}"] = (pa - any_actual) ** 2
                            row[f"endpoint_diff_actual_h{h}"] = end_actual
                            row[f"endpoint_diff_pred_h{h}"] = pe
                            row[f"endpoint_diff_brier_h{h}"] = (pe - end_actual) ** 2
                            if split == "SEALED" or split == "VALID":
                                transition_rows.append({
                                    "split": split, "group": g["group"], "world": ti_index, "trajectory": ti,
                                    "origin": origin, "horizon": h, "model": model,
                                    "any_flip_actual": any_actual, "any_flip_pred": pa,
                                    "any_flip_brier": (pa - any_actual) ** 2,
                                    "endpoint_diff_actual": end_actual, "endpoint_diff_pred": pe,
                                    "endpoint_diff_brier": (pe - end_actual) ** 2,
                                })
                    for k in list(row.keys()):
                        if isinstance(row[k], float) and (math.isnan(row[k]) or math.isinf(row[k])):
                            raise ValueError(f"nonfinite metric {k}")
                    metrics.append(row)
                    if model in ("C_hmm_filtered", "D_hmm_unconditioned", "REF_true"):
                        state_rows.append({
                            "split": split, "group": g["group"], "world": ti_index, "trajectory": ti,
                            "origin": origin, "model": model,
                            "current_state_actual": int(current_idx),
                            "current_state_pplus": qcur,
                            "current_state_brier": state_brier(qcur, current_idx),
                        })
                # example paths for SEALED fast/high-noise cell p=.20 sigma=3
                if split == "SEALED" and abs(g["p"] - 0.20) < 1e-12 and abs(g["sigma"] - 3.0) < 1e-12 and ti_index == 0 and origin in (63, 159, 255):
                    for midx, model in enumerate(MODELS1):
                        p = paths[midx]
                        lo = np.quantile(p, 0.05, axis=0)
                        med = np.quantile(p, 0.5, axis=0)
                        hi = np.quantile(p, 0.95, axis=0)
                        for h in range(1, H1 + 1):
                            examples.append({
                                "group": g["group"], "world": ti_index, "origin": origin, "model": model, "h": h,
                                "actual": float(truth[h - 1]), "q05": float(lo[h - 1]), "median": float(med[h - 1]), "q95": float(hi[h - 1]),
                            })
    paths_arr = np.asarray(all_paths, dtype=np.float32) if collect_paths else None
    return metrics, transition_rows, state_rows, paths_arr, meta_paths, examples


def exp1_aggregate(metrics):
    """Return per trajectory mean ES16 (and other stats) for bootstrap/summary."""
    out = {}
    for r in metrics:
        key = (r["split"], r["group"], r["model"], int(r["world"]))
        out.setdefault(key, []).append(r)
    return out


def bootstrap_gain(traj_c, traj_b, seed, n_boot=10000):
    """Paired trajectory bootstrap of relative ES16 gain (C vs B); traj arrays aligned."""
    c = np.asarray(traj_c, dtype=float); b = np.asarray(traj_b, dtype=float)
    nn = len(c)
    rng = np.random.default_rng(seed)
    idx = rng.integers(0, nn, size=(n_boot, nn))
    mc = c[idx].mean(axis=1); mb = b[idx].mean(axis=1)
    gains = 1.0 - mc / mb
    return float(1.0 - c.mean() / b.mean()), float(np.quantile(gains, 0.025)), float(np.quantile(gains, 0.975))


def bootstrap_gain_diff(traj_c_a, traj_b_a, traj_c_b, traj_b_b, seed, n_boot=10000):
    """Independent-cell bootstrap for gain_A - gain_B; cells have independent trajectories."""
    ca = np.asarray(traj_c_a, float); ba = np.asarray(traj_b_a, float)
    cb = np.asarray(traj_c_b, float); bb = np.asarray(traj_b_b, float)
    rng = np.random.default_rng(seed)
    ia = rng.integers(0, len(ca), size=(n_boot, len(ca)))
    ib = rng.integers(0, len(cb), size=(n_boot, len(cb)))
    ga = 1.0 - ca[ia].mean(axis=1) / ba[ia].mean(axis=1)
    gb = 1.0 - cb[ib].mean(axis=1) / bb[ib].mean(axis=1)
    d = ga - gb
    point = (1.0 - ca.mean() / ba.mean()) - (1.0 - cb.mean() / bb.mean())
    return float(point), float(np.quantile(d, 0.025)), float(np.quantile(d, 0.975))


# ---------------------------------------------------------------------------
# experiment 2: frozen symmetric HMM, monitor, diagnostic M0/M1/M2
# ---------------------------------------------------------------------------
def fit_symmetric_hmm(train_y, iterations=40):
    y = np.asarray(train_y, dtype=float)
    n, Tn = y.shape
    scale = float(np.std(y))
    p = 0.1
    mu = 0.5 * scale
    var = max(float(np.mean(y ** 2)) - mu ** 2, 1e-8)
    trace = []
    stay = math.log(1.0 - p); flip = math.log(p)
    for it in range(iterations):
        em = -0.5 * (math.log(2.0 * math.pi * var) + ((y[:, :, None] - np.array([-mu, mu])[None, None, :]) ** 2) / var)
        f = np.empty_like(em)
        f[:, 0, :] = math.log(0.5) + em[:, 0, :]
        for t in range(1, Tn):
            f[:, t, 0] = em[:, t, 0] + np.logaddexp(f[:, t - 1, 0] + stay, f[:, t - 1, 1] + flip)
            f[:, t, 1] = em[:, t, 1] + np.logaddexp(f[:, t - 1, 1] + stay, f[:, t - 1, 0] + flip)
        ll = np.logaddexp(f[:, -1, 0], f[:, -1, 1])
        trace.append(float(np.sum(ll)))
        b = np.zeros_like(em)
        for t in range(Tn - 2, -1, -1):
            b[:, t, 0] = np.logaddexp(stay + em[:, t + 1, 0] + b[:, t + 1, 0], flip + em[:, t + 1, 1] + b[:, t + 1, 1])
            b[:, t, 1] = np.logaddexp(stay + em[:, t + 1, 1] + b[:, t + 1, 1], flip + em[:, t + 1, 0] + b[:, t + 1, 0])
        gamma = np.exp(f + b - ll[:, None, None])
        gamma /= gamma.sum(axis=2, keepdims=True)
        xf = np.exp(f[:, :-1, 0] + flip + em[:, 1:, 1] + b[:, 1:, 1] - ll[:, None])
        xb = np.exp(f[:, :-1, 1] + flip + em[:, 1:, 0] + b[:, 1:, 0] - ll[:, None])
        p = float(np.clip((xf.sum() + xb.sum()) / (n * (Tn - 1)), 0.001, 0.5))
        mu = max(0.0, float(np.sum((gamma[:, :, 1] - gamma[:, :, 0]) * y) / y.size))
        var = max(1e-8, float(np.sum(gamma[:, :, 0] * (y + mu) ** 2 + gamma[:, :, 1] * (y - mu) ** 2) / y.size))
        stay = math.log(1.0 - p); flip = math.log(p)
    em = -0.5 * (math.log(2.0 * math.pi * var) + ((y[:, :, None] - np.array([-mu, mu])[None, None, :]) ** 2) / var)
    f = np.empty_like(em); f[:, 0, :] = math.log(0.5) + em[:, 0, :]
    for t in range(1, Tn):
        f[:, t, 0] = em[:, t, 0] + np.logaddexp(f[:, t - 1, 0] + stay, f[:, t - 1, 1] + flip)
        f[:, t, 1] = em[:, t, 1] + np.logaddexp(f[:, t - 1, 1] + stay, f[:, t - 1, 0] + flip)
    ll = np.logaddexp(f[:, -1, 0], f[:, -1, 1])
    if not np.all(np.isfinite(trace)) or any(b < a - 1e-5 for a, b in zip(trace, trace[1:])):
        raise RuntimeError("nonfinite or decreasing symmetric HMM likelihood")
    return {"p": p, "mu": mu, "var": var, "scale": scale, "loglik": float(np.sum(ll)), "trace": trace}


def monitor_trace(y, p, mu, var):
    q = 0.5
    nll = np.empty(T, dtype=float)
    post = np.empty(T, dtype=float)
    for t, obs in enumerate(y):
        pred = q * (1.0 - p) + (1.0 - q) * p if t else 0.5
        em = -0.5 * (math.log(2.0 * math.pi * var) + ((obs - np.array([-mu, mu])) ** 2) / var)
        l0 = math.log(max(1.0 - pred, 1e-300)) + em[0]
        l1 = math.log(max(pred, 1e-300)) + em[1]
        z = np.logaddexp(l0, l1)
        nll[t] = -z
        q = float(np.exp(l1 - z))
        post[t] = q
    roll = np.full(T, np.nan)
    roll[15:] = np.convolve(nll, np.ones(16) / 16.0, "valid")
    return nll, roll, post


def filter_asym_context(ctx, p01, p10, mu, var, prior=(0.5, 0.5)):
    em = emission_logprob(np.asarray(ctx, dtype=float), np.array([-mu, mu]), var)
    f = np.empty((len(ctx), 2), dtype=float)
    f[0] = np.log(np.maximum(np.asarray(prior, dtype=float), 1e-300)) + em[0]
    l00 = math.log(max(1.0 - p01, 1e-300)); l01 = math.log(max(p01, 1e-300))
    l10 = math.log(max(p10, 1e-300)); l11 = math.log(max(1.0 - p10, 1e-300))
    for t in range(1, len(ctx)):
        f[t, 0] = em[t, 0] + np.logaddexp(f[t - 1, 0] + l00, f[t - 1, 1] + l10)
        f[t, 1] = em[t, 1] + np.logaddexp(f[t - 1, 0] + l01, f[t - 1, 1] + l11)
    z = np.logaddexp(f[-1, 0], f[-1, 1])
    return np.exp(f[-1] - z)


def filter_symmetric_context(ctx, p, mu, var):
    return filter_asym_context(ctx, p, p, mu, var, prior=(0.5, 0.5))


def asym_fb(y, p01, p10, mu, var):
    em = emission_logprob(np.asarray(y, dtype=float), np.array([-mu, mu]), var)
    n = len(y)
    f = np.empty_like(em); b = np.zeros_like(em)
    l00 = math.log(max(1.0 - p01, 1e-300)); l01 = math.log(max(p01, 1e-300))
    l10 = math.log(max(p10, 1e-300)); l11 = math.log(max(1.0 - p10, 1e-300))
    f[0] = math.log(0.5) + em[0]
    for t in range(1, n):
        f[t, 0] = em[t, 0] + np.logaddexp(f[t - 1, 0] + l00, f[t - 1, 1] + l10)
        f[t, 1] = em[t, 1] + np.logaddexp(f[t - 1, 0] + l01, f[t - 1, 1] + l11)
    ll = np.logaddexp(f[-1, 0], f[-1, 1])
    for t in range(n - 2, -1, -1):
        b[t, 0] = np.logaddexp(l00 + em[t + 1, 0] + b[t + 1, 0], l01 + em[t + 1, 1] + b[t + 1, 1])
        b[t, 1] = np.logaddexp(l10 + em[t + 1, 0] + b[t + 1, 0], l11 + em[t + 1, 1] + b[t + 1, 1])
    return em, f, b, ll


def local_fit_gamma(ctx, base, n_iter=10, pseudo=10.0):
    bp = float(base["p"]); mu = float(base["mu"]); var = float(base["var"])
    p01 = p10 = bp
    for _ in range(n_iter):
        em, f, b, ll = asym_fb(ctx, p01, p10, mu, var)
        gam = np.exp(f + b - ll)
        gam /= gam.sum(axis=1, keepdims=True)
        x01 = float(np.exp(f[:-1, 0] + math.log(max(p01, 1e-300)) + em[1:, 1] + b[1:, 1] - ll).sum())
        x10 = float(np.exp(f[:-1, 1] + math.log(max(p10, 1e-300)) + em[1:, 0] + b[1:, 0] - ll).sum())
        p01 = float(np.clip((x01 + pseudo * bp) / (gam[:-1, 0].sum() + pseudo), 0.005, 0.5))
        p10 = float(np.clip((x10 + pseudo * bp) / (gam[:-1, 1].sum() + pseudo), 0.005, 0.5))
        mu = max(0.0, float(np.mean((gam[:, 1] - gam[:, 0]) * ctx)))
        var = max(1e-8, float(np.mean(gam[:, 0] * (ctx + mu) ** 2 + gam[:, 1] * (ctx - mu) ** 2)))
    em, f, b, ll = asym_fb(ctx, p01, p10, mu, var)
    gam = np.exp(f + b - ll)
    gam /= gam.sum(axis=1, keepdims=True)
    if not np.isfinite([p01, p10, mu, var]).all():
        raise ValueError("nonfinite local fit")
    return p01, p10, mu, var, gam


def recent_features(ctx, window=32):
    x = np.asarray(ctx, dtype=float)[-window:]
    xc = x - x.mean()
    v = float(np.mean(xc ** 2))
    g1 = float(np.mean(xc[:-1] * xc[1:]))
    ac1 = g1 / (v + 1e-12)
    kurt = float(np.mean(xc ** 4) / (v ** 2 + 1e-12) - 3.0)
    return {"recent_n": int(len(x)), "recent_mean": float(x.mean()), "recent_absmean": float(abs(x.mean())),
            "recent_var": v, "recent_ac1": ac1, "recent_kurt": kurt}


def local_features(ctx, base):
    try:
        p01, p10, mu, var, gam = local_fit_gamma(ctx, base)
        sigma = math.sqrt(max(var, 1e-12))
        pmean = 0.5 * (p01 + p10)
        asym = abs(p01 - p10)
        resid = np.asarray(ctx, dtype=float) - mu * (2.0 * gam[:, 1] - 1.0)
        resid = resid - resid.mean()
        m2 = float(np.mean(resid ** 2)) + 1e-12
        kurt = float(np.mean(resid ** 4) / (m2 ** 2) - 3.0)
        return {"local_status": "PASS", "p01_local": p01, "p10_local": p10, "p_mean": pmean,
                "asym": asym, "sigma_hat": sigma, "mu_hat": mu, "kurtosis_resid": kurt}
    except Exception:
        return {"local_status": "FALLBACK", "p01_local": float(base["p"]), "p10_local": float(base["p"]),
                "p_mean": float(base["p"]), "asym": 0.0, "sigma_hat": math.sqrt(max(base["var"], 1e-12)),
                "mu_hat": float(base["mu"]), "kurtosis_resid": 0.0}


def calibrate_thresholds(base, valid_y):
    rows = []
    for wi in range(N_VALID2):
        y = np.asarray(valid_y[wi], dtype=float)
        for oi, origin in enumerate(ORIGINS2):
            ctx = y[origin - CTX2 + 1:origin + 1]
            f = local_features(ctx, base)
            f.update(recent_features(ctx))
            rows.append({"split": "VALID", "group": "G0_stable", "world": wi, "origin": origin, "origin_index": oi, **f})
    p_thr = max(r["p_mean"] for r in rows)
    asym_thr = max(r["asym"] for r in rows)
    sigma_thr = max(r["sigma_hat"] for r in rows)
    mu_thr = min(r["mu_hat"] for r in rows)
    kurt_thr = max(r["kurtosis_resid"] for r in rows)
    var_w_thr = max(r["recent_var"] for r in rows)
    abs_w_thr = min(r["recent_absmean"] for r in rows)
    kurt_w_thr = max(r["recent_kurt"] for r in rows)
    thr = {"p_thr": float(p_thr), "asym_thr": float(asym_thr), "sigma_thr": float(sigma_thr),
           "mu_thr": float(mu_thr), "kurt_thr": float(kurt_thr),
           "var_w_thr": float(var_w_thr), "absmean_w_thr": float(abs_w_thr), "kurt_w_thr": float(kurt_w_thr),
           "calibration": "VALID stable global max (upper) / min (lower) over all 16*14 origins; local HMM features and recent-32 moments"}
    return thr, rows


def classify_mechanism(feat, thr):
    lost = feat["recent_absmean"] < thr["absmean_w_thr"]
    heavy = feat["recent_kurt"] > thr["kurt_w_thr"]
    fast = feat["p_mean"] > thr["p_thr"]
    asym = feat["asym"] > thr["asym_thr"]
    noise = feat["recent_var"] > thr["var_w_thr"]
    if lost and (fast or asym or noise or heavy):
        label = "UNKNOWN"
    elif heavy and (fast or asym or noise):
        label = "UNKNOWN"
    elif asym and noise:
        label = "COMBINED"
    elif fast and noise:
        label = "COMBINED"
    elif asym:
        label = "ASYM"
    elif fast:
        label = "FAST"
    elif noise:
        label = "NOISE"
    elif lost:
        label = "SIGNAL_LOSS"
    elif heavy:
        label = "HEAVY_TAIL"
    else:
        label = "STABLE"
    e_fast = (feat["p_mean"] - thr["p_thr"]) / max(abs(thr["p_thr"]), 1e-12)
    e_asym = (feat["asym"] - thr["asym_thr"]) / max(abs(thr["asym_thr"]), 1e-12)
    e_noise = (feat["recent_var"] - thr["var_w_thr"]) / max(abs(thr["var_w_thr"]), 1e-12)
    e_lost = (thr["absmean_w_thr"] - feat["recent_absmean"]) / max(abs(thr["absmean_w_thr"]), 1e-12)
    e_heavy = (feat["recent_kurt"] - thr["kurt_w_thr"]) / max(abs(thr["kurt_w_thr"]), 1e-12)
    conf = max(0.0, e_fast, e_asym, e_noise, e_lost, e_heavy)
    conf_struct = max(0.0, e_fast, e_asym)
    return {"label": label, "confidence": float(conf), "structural_confidence": float(conf_struct),
            "flag_fast": int(fast), "flag_asym": int(asym), "flag_noise": int(noise),
            "flag_signal_loss": int(lost), "flag_heavy_tail": int(heavy)}


def majority_label(labels):
    counts = {}
    for x in labels:
        counts[x] = counts.get(x, 0) + 1
    if not counts:
        return "UNKNOWN"
    mx = max(counts.values())
    winners = [k for k, v in counts.items() if v == mx]
    if len(winners) != 1:
        return "UNKNOWN"
    return winners[0]


def local_features_params(ctx, base):
    """One local fit used for both diagnosis and adaptive scenario generation."""
    try:
        p01, p10, mu, var, gam = local_fit_gamma(ctx, base)
        sigma = math.sqrt(max(var, 1e-12))
        pmean = 0.5 * (p01 + p10)
        asym = abs(p01 - p10)
        resid = np.asarray(ctx, dtype=float) - mu * (2.0 * gam[:, 1] - 1.0)
        resid = resid - resid.mean()
        m2 = float(np.mean(resid ** 2)) + 1e-12
        kurt = float(np.mean(resid ** 4) / (m2 ** 2) - 3.0)
        feat = {"local_status": "PASS", "p01_local": p01, "p10_local": p10, "p_mean": pmean,
                "asym": asym, "sigma_hat": sigma, "mu_hat": mu, "kurtosis_resid": kurt}
        return feat, (p01, p10, mu, var, gam)
    except Exception:
        feat = {"local_status": "FALLBACK", "p01_local": float(base["p"]), "p10_local": float(base["p"]),
                "p_mean": float(base["p"]), "asym": 0.0, "sigma_hat": math.sqrt(max(base["var"], 1e-12)),
                "mu_hat": float(base["mu"]), "kurtosis_resid": 0.0}
        return feat, (float(base["p"]), float(base["p"]), float(base["mu"]), float(base["var"]), None)


def _alert_from_flags(flags):
    pre = np.flatnonzero(flags[:ONSET])
    post_alert = np.flatnonzero(flags[ONSET:]) + ONSET
    early = np.flatnonzero(flags[ONSET:ONSET + 32]) + ONSET
    return {
        "any_alarm": int(flags.any()), "pre_alarm": int(len(pre) > 0),
        "first_alarm": int(np.flatnonzero(flags)[0]) if flags.any() else None,
        "first_post": int(post_alert[0]) if len(post_alert) else None,
        "detected32": int(len(early) > 0), "clean_detected32": int(len(early) > 0 and len(pre) == 0),
        "miss32": int(len(early) == 0), "late_first": int(len(post_alert) > 0 and len(early) == 0),
        "delay": int(early[0] - ONSET) if len(early) else None,
        "late_alarm_count": int(flags[ONSET + 32:].sum()),
    }


def evaluate_exp2_sealed(sealed_y, sealed_s, base, thresholds, m0_threshold, seed):
    metrics = []; diagnostics = []; monitor_rows = []; world_alert_rows = []; paths = []; path_meta = []
    examples = []; failures = []
    P_base = np.array([[1.0 - base["p"], base["p"]], [base["p"], 1.0 - base["p"]]], dtype=float)
    means_base = np.array([-base["mu"], base["mu"]], dtype=float)
    sig_base = math.sqrt(max(base["var"], 1e-12))
    scale = float(base["scale"])
    for gi, g in enumerate(GROUPS2):
        for wi in range(N_SEALED2):
            y = np.asarray(sealed_y[gi, wi], dtype=float)
            st = np.asarray(sealed_s[gi, wi], dtype=int)
            nll, roll, post = monitor_trace(y, base["p"], base["mu"], base["var"])
            flags = (roll > m0_threshold) & (np.arange(T) >= 95)
            for t in range(T):
                monitor_rows.append({"split": "SEALED", "group": g["group"], "world": wi, "t": t,
                                     "nll": float(nll[t]), "rolling16": None if not np.isfinite(roll[t]) else float(roll[t]),
                                     "threshold": float(m0_threshold), "flag": int(flags[t]), "frozen_pplus": float(post[t])})
            ar = _alert_from_flags(flags)
            world_alert_rows.append({"split": "SEALED", "group": g["group"], "world": wi, "any_alarm": ar["any_alarm"],
                                     "pre_alarm": ar["pre_alarm"], "first_alarm": ar["first_alarm"],
                                     "first_post": ar["first_post"], "detected32": ar["detected32"],
                                     "clean_detected32": ar["clean_detected32"], "miss32": ar["miss32"],
                                     "late_first": ar["late_first"], "delay": ar["delay"],
                                     "late_alarm_count": ar["late_alarm_count"]})
            for oi, origin in enumerate(ORIGINS2):
                ctx = y[origin - CTX2 + 1:origin + 1]
                future = y[origin + 1:origin + 1 + H2]
                truth = np.cumsum(future) / scale
                epoch = "PRE" if origin <= 143 else ("CROSS" if origin == 159 else "POST")
                feat, (p01, p10, mu_l, var_l, gam) = local_features_params(ctx, base)
                feat.update(recent_features(ctx))
                cls = classify_mechanism(feat, thresholds)
                m0_flag = bool(flags[origin])
                m2_gate = cls["label"] in STRUCTURAL
                diagnostics.append({
                    "split": "SEALED", "group": g["group"], "group_idx": gi, "world": wi, "origin": origin,
                    "origin_index": oi, "epoch": epoch, **feat, **cls,
                    "m0_flag": int(m0_flag), "m2_gate": int(m2_gate), "m2_action": "ADAPT" if m2_gate else "FALLBACK",
                })
                # frozen
                qB = filter_symmetric_context(ctx, base["p"], base["mu"], base["var"])
                rng = rng_scenario(seed, 2, gi, wi, oi, 1)
                pB = simulate_hmm_paths(rng, qB, P_base, means_base, sig_base, H2) / scale
                # adaptive (local asymmetric HMM)
                if gam is not None:
                    qA = filter_asym_context(ctx, p01, p10, mu_l, var_l)
                    PA = np.array([[1.0 - p01, p01], [p10, 1.0 - p10]], dtype=float)
                else:
                    qA = qB; PA = P_base; p01, p10, mu_l, var_l = base["p"], base["p"], base["mu"], base["var"]
                rng = rng_scenario(seed, 2, gi, wi, oi, 2)
                pA = simulate_hmm_paths(rng, qA, PA, np.array([-mu_l, mu_l]), math.sqrt(max(var_l, 1e-12)), H2) / scale
                p0 = pA if m0_flag else pB
                p2 = pA if m2_gate else pB
                arm_paths = [pB, pA, p0, p2]
                paths.append(np.stack([x.astype(np.float32) for x in arm_paths], axis=0))
                path_meta.append((gi, wi, origin))
                if feat["local_status"] == "FALLBACK":
                    failures.append({"experiment": "E03-exp2", "group": g["group"], "world": wi, "origin": origin,
                                     "stage": "local_fit", "reason": "nonfinite local fit; base fallback"})
                for ai, arm in enumerate(ARMS2):
                    pth = arm_paths[ai]
                    es = energy_score(pth, truth)
                    cov, wid = interval_metrics(pth, truth, H2)
                    metrics.append({
                        "experiment": "E03-exp2", "split": "SEALED", "group": g["group"], "group_idx": gi,
                        "world": wi, "origin": origin, "origin_index": oi, "epoch": epoch, "arm": arm,
                        "status": "PASS", "es_h16": float(es), "cov_h16": float(cov), "width_h16": float(wid),
                        "m0_flag": int(m0_flag), "m2_gate": int(m2_gate),
                    })
                if gi == 1 and wi == 0 and origin in (175, 207, 255):
                    for ai, arm in enumerate(ARMS2):
                        pth = arm_paths[ai]
                        lo, med, hi = np.quantile(pth, [0.05, 0.5, 0.95], axis=0)
                        for h in range(H2):
                            examples.append({"group": g["group"], "world": wi, "origin": origin, "arm": arm,
                                             "h": h + 1, "actual": float(truth[h]), "q05": float(lo[h]),
                                             "median": float(med[h]), "q95": float(hi[h])})
    return {
        "metrics": metrics, "diagnostics": diagnostics, "monitor_rows": monitor_rows,
        "world_alert_rows": world_alert_rows, "paths": np.asarray(paths, dtype=np.float32),
        "path_meta": np.asarray(path_meta, dtype=np.int16), "examples": examples, "failures": failures,
    }


def exp2_alert_summary(world_alert_rows):
    out = []
    for g in GROUPS2:
        ar = [a for a in world_alert_rows if a["group"] == g["group"]]
        delays = [a["delay"] for a in ar if a["delay"] is not None]
        out.append({"group": g["group"], "expected": len(ar), "any_alarms": sum(a["any_alarm"] for a in ar),
                    "pre_alarms": sum(a["pre_alarm"] for a in ar), "detected32": sum(a["detected32"] for a in ar),
                    "clean_detected32": sum(a["clean_detected32"] for a in ar), "miss32": sum(a["miss32"] for a in ar),
                    "late_first": sum(a["late_first"] for a in ar),
                    "median_delay": float(np.median(delays)) if delays else None,
                    "mean_late_alert_slots": float(np.mean([a["late_alarm_count"] for a in ar]))})
    return out


def exp2_trajectory_diagnosis(diagnostics):
    rows = []
    for g in GROUPS2:
        for wi in range(N_SEALED2):
            rr = sorted([r for r in diagnostics if r["split"] == "SEALED" and r["group"] == g["group"] and r["world"] == wi], key=lambda x: x["origin"])
            post = [r for r in rr if r["origin"] >= 175]
            labels_post = [r["label"] for r in post]
            maj = majority_label(labels_post)
            timely = [r for r in rr if r["origin"] in TIMELY_ORIGINS]
            target = TARGET_CLASS[g["group"]]
            timely_labels = [r["label"] for r in timely]
            any_structural_timely = any(x in STRUCTURAL for x in timely_labels)
            any_correct_timely = any(x == target for x in timely_labels)
            any_unknown_timely = any(x == "UNKNOWN" for x in timely_labels)
            post_structural = any(r["label"] in STRUCTURAL for r in post)
            post_unknown = any(r["label"] == "UNKNOWN" for r in post)
            rows.append({
                "group": g["group"], "group_idx": g["idx"], "world": wi, "target": target,
                "majority_post_label": maj, "post_n": len(post), "post_unknown_fraction": float(np.mean([x == "UNKNOWN" for x in labels_post])),
                "post_structural_any": int(post_structural), "post_unknown_any": int(post_unknown),
                "timely_labels": "|".join(timely_labels), "timely_any_structural": int(any_structural_timely),
                "timely_any_correct": int(any_correct_timely), "timely_any_unknown": int(any_unknown_timely),
                "timely_structural_wrong_confident": int(any_structural_timely and target not in STRUCTURAL),
                "majority_correct": int(maj == target),
            })
    return rows


def exp2_confusion_matrix(trajectory_rows):
    counts = {c: {p: 0 for p in CLASSES} for c in CLASSES}
    for r in trajectory_rows:
        truec = r["target"]; predc = r["majority_post_label"]
        if predc not in counts[truec]:
            predc = "UNKNOWN"
        counts[truec][predc] += 1
    rows = []
    for truec in CLASSES:
        if not any(r["target"] == truec for r in trajectory_rows):
            continue
        row = {"true_class": truec}
        row.update({f"pred_{p}": counts[truec][p] for p in CLASSES})
        rows.append(row)
    return rows, counts


def exp2_forecast_tables(metrics, diagnostics, seed):
    summary = []
    contrasts = []
    world_contrasts = []
    # epoch means
    for g in GROUPS2:
        for epoch in ["PRE", "CROSS", "POST", "ALL"]:
            rr = [r for r in metrics if r["group"] == g["group"] and (epoch == "ALL" or r["epoch"] == epoch)]
            for arm in ARMS2:
                v = [r["es_h16"] for r in rr if r["arm"] == arm]
                cov = [r["cov_h16"] for r in rr if r["arm"] == arm]
                wid = [r["width_h16"] for r in rr if r["arm"] == arm]
                summary.append({"group": g["group"], "epoch": epoch, "arm": arm, "n": len(v),
                                "es_h16": float(np.mean(v)) if v else None,
                                "cov_h16": float(np.mean(cov)) if cov else None,
                                "width_h16": float(np.mean(wid)) if wid else None})
    # paired trajectory contrasts vs frozen
    for gi, g in enumerate(GROUPS2):
        for epoch in ["PRE", "CROSS", "POST", "ALL"]:
            rr = [r for r in metrics if r["group"] == g["group"] and (epoch == "ALL" or r["epoch"] == epoch)]
            base = {}
            for r in rr:
                if r["arm"] == "B_frozen":
                    base.setdefault(r["world"], []).append(r["es_h16"])
            base = {w: float(np.mean(v)) for w, v in base.items()}
            for ai, cand in enumerate(["C_always_adaptive", "M0_gated", "M2_selective"]):
                d = {}
                for r in rr:
                    if r["arm"] == cand:
                        d.setdefault(r["world"], []).append(r["es_h16"])
                d = {w: float(np.mean(v)) for w, v in d.items()}
                worlds = sorted(set(base) & set(d))
                if not worlds:
                    continue
                tc = np.array([d[w] for w in worlds]); tb = np.array([base[w] for w in worlds])
                arm_idx = ["C_always_adaptive", "M0_gated", "M2_selective"].index(cand)
                bseed = seed + 50000 + 100 * gi + 10 * ({"PRE": 0, "CROSS": 1, "POST": 2, "ALL": 3}[epoch]) + arm_idx
                gain, lo, hi = bootstrap_gain(tc, tb, bseed, 10000)
                contrasts.append({
                    "group": g["group"], "epoch": epoch, "candidate": cand, "paired": len(worlds), "worlds": len(worlds),
                    "worlds_better": int(np.sum(tc < tb)), "improvement": float(gain),
                    "delta": float(tc.mean() - tb.mean()), "ci_low": float(lo), "ci_high": float(hi),
                })
                for w in worlds:
                    world_contrasts.append({"group": g["group"], "epoch": epoch, "world": w, "candidate": cand,
                                            "paired": 1, "es_candidate": d[w], "es_frozen": base[w], "delta": d[w] - base[w]})
    # H3 primary (M2) and always-adaptive comparison
    def contrast(g, ep, cand):
        return next(x for x in contrasts if x["group"] == g and x["epoch"] == ep and x["candidate"] == cand)
    g0_wrong_worlds = []
    for wi in range(N_SEALED2):
        rr = [r for r in diagnostics if r["split"] == "SEALED" and r["group"] == "G0_stable" and r["world"] == wi]
        if any(r["label"] in STRUCTURAL for r in rr):
            g0_wrong_worlds.append(wi)
    g0_deg = -contrast("G0_stable", "ALL", "M2_selective")["improvement"]
    h3_struct = {}
    h3_ok = (len(g0_wrong_worlds) <= 1 and g0_deg <= 0.05)
    for g in ["G1_fast", "G2_asymmetric", "G6_combined"]:
        c = contrast(g, "POST", "M2_selective")
        ok = c["improvement"] >= 0.05 and c["worlds_better"] >= 12
        h3_struct[g] = {"improvement": c["improvement"], "worlds_better": c["worlds_better"], "n": 16, "pass": bool(ok)}
        h3_ok = h3_ok and ok
    h3 = {
        "H3_supported": bool(h3_ok),
        "primary_arm": "M2_selective",
        "G0_wrong_adaptation_worlds": len(g0_wrong_worlds), "G0_wrong_adaptation_world_ids": g0_wrong_worlds,
        "G0_wrong_adaptation_guard": "<=1/16 trajectories", "G0_wrong_adaptation_pass": bool(len(g0_wrong_worlds) <= 1),
        "G0_all_origin_es_degradation_M2": float(g0_deg), "G0_degradation_guard": "<=5%", "G0_degradation_pass": bool(g0_deg <= 0.05),
        "structural_pairs": h3_struct,
        "always_adaptive_comparison": {
            "G0_all_origin_degradation": float(-contrast("G0_stable", "ALL", "C_always_adaptive")["improvement"]),
            "G1_post_gain": float(contrast("G1_fast", "POST", "C_always_adaptive")["improvement"]),
            "G2_post_gain": float(contrast("G2_asymmetric", "POST", "C_always_adaptive")["improvement"]),
            "G6_post_gain": float(contrast("G6_combined", "POST", "C_always_adaptive")["improvement"]),
        },
    }
    return summary, contrasts, world_contrasts, h3


def exp2_risk_coverage(diagnostics):
    post = [r for r in diagnostics if r["split"] == "SEALED" and r["origin"] >= 175]
    total = len(post)
    cs = [r["structural_confidence"] for r in post if r["label"] in STRUCTURAL]
    maxc = max(cs) if cs else 0.0
    thresholds = list(np.linspace(0.0, maxc, 21)) if maxc > 0 else [0.0]
    rows = []
    def wrong(r):
        if r["group"] == "G1_fast":
            return int(r["label"] != "FAST")
        if r["group"] == "G2_asymmetric":
            return int(r["label"] != "ASYM")
        if r["group"] == "G6_combined":
            return int(r["label"] != "COMBINED")
        return 1
    for th in thresholds:
        acc = [r for r in post if r["label"] in STRUCTURAL and r["structural_confidence"] >= th]
        coverage = len(acc) / total if total else None
        risk = float(np.mean([wrong(r) for r in acc])) if acc else None
        rows.append({"threshold": float(th), "accepted": len(acc), "total_post_origins": total,
                     "coverage": coverage, "risk": risk})
    return rows


def exp2_h2_decision(trajectory_rows):
    groups = {}
    for g in GROUPS2:
        rr = [r for r in trajectory_rows if r["group"] == g["group"]]
        groups[g["group"]] = {
            "n": len(rr), "timely_correct": sum(r["timely_any_correct"] for r in rr),
            "timely_structural": sum(r["timely_any_structural"] for r in rr),
            "wrong_confident_structural": sum(r["timely_structural_wrong_confident"] for r in rr),
            "timely_unknown_trajectories": sum(r["timely_any_unknown"] for r in rr),
            "post_unknown_trajectories": sum(r["post_unknown_any"] for r in rr),
            "majority_correct": sum(r["majority_correct"] for r in rr),
            "post_structural_trajectories": sum(r["post_structural_any"] for r in rr),
        }
    g1 = groups["G1_fast"]["timely_correct"] >= 12
    g2 = groups["G2_asymmetric"]["timely_correct"] >= 12
    g3 = groups["G3_noise"]["timely_structural"] <= 2
    g4 = groups["G4_transient"]["timely_structural"] <= 2
    g5 = groups["G5_signal_loss"]["wrong_confident_structural"] <= 2
    g7 = groups["G7_heavy_tail"]["wrong_confident_structural"] <= 2
    return {
        "H2_supported": bool(g1 and g2 and g3 and g4 and g5 and g7),
        "criteria": "G1/G2 timely correct >=12/16; G3/G4 timely structural misattribution <=2/16; G5/G7 wrong-confident structural <=2/16",
        "checks": {"G1_timely_correct": bool(g1), "G2_timely_correct": bool(g2),
                   "G3_structural_misattribution": bool(g3), "G4_structural_misattribution": bool(g4),
                   "G5_wrong_confident": bool(g5), "G7_wrong_confident": bool(g7)},
        "groups": groups,
        "timely_origins": TIMELY_ORIGINS,
        "unknown_definition": "timely label UNKNOWN at origin 175 or 191; structural = FAST/ASYM/COMBINED",
    }


def exp1_grid_summary(metrics, split, seed, bootstrap=True):
    rows = []
    traj_rows = []
    for gi, g in enumerate(GROUPS1):
        group = g["group"]
        rr = [r for r in metrics if r["split"] == split and r["group"] == group]
        if not rr:
            continue
        worlds = sorted({int(r["world"]) for r in rr})
        es = {}
        for arm in MODELS1:
            for h in HORIZONS1:
                v = [r[f"es_h{h}"] for r in rr if r["model"] == arm]
                es[(arm, h)] = float(np.mean(v))
        traj_es = {}
        for arm in ["B_empirical", "C_hmm_filtered", "D_hmm_unconditioned", "REF_true"]:
            for h in [4, 16, 32]:
                traj_es[(arm, h)] = {w: float(np.mean([r[f"es_h{h}"] for r in rr if r["model"] == arm and int(r["world"]) == w])) for w in worlds}
        row = {
            "split": split, "group": group, "kind": g["kind"], "grid_index": gi, "p": g["p"], "sigma": g["sigma"],
            "mu": g["mu"], "persistence": g["persistence"], "snr": g["snr"], "negative": int(g["negative"]),
            "n_trajectories": len(worlds), "n_origins": len(rr) // len(MODELS1),
        }
        for h in HORIZONS1:
            row[f"es_A_h{h}"] = es[("A_iid", h)]
            row[f"es_B_h{h}"] = es[("B_empirical", h)]
            row[f"es_C_h{h}"] = es[("C_hmm_filtered", h)]
            row[f"es_D_h{h}"] = es[("D_hmm_unconditioned", h)]
            row[f"es_REF_h{h}"] = es[("REF_true", h)]
            row[f"gain_C_B_h{h}"] = 1.0 - es[("C_hmm_filtered", h)] / es[("B_empirical", h)]
            row[f"gain_C_D_h{h}"] = 1.0 - es[("C_hmm_filtered", h)] / es[("D_hmm_unconditioned", h)]
            gains = {w: 1.0 - traj_es[("C_hmm_filtered", h)][w] / traj_es[("B_empirical", h)][w] for w in worlds}
            row[f"wins_C_B_h{h}"] = int(sum(1 for w in worlds if traj_es[("C_hmm_filtered", h)][w] < traj_es[("B_empirical", h)][w]))
            row[f"fail_any_C_B_h{h}"] = float(1.0 - row[f"wins_C_B_h{h}"] / len(worlds))
            row[f"fail_gain_lt5_h{h}"] = float(np.mean([gains[w] < 0.05 for w in worlds]))
            if bootstrap:
                # seed is frozen: BASE_SEED + 10000 + 100*grid_index + horizon
                bseed = seed + 10000 + 100 * gi + h
                gain, lo, hi = bootstrap_gain([traj_es[("C_hmm_filtered", h)][w] for w in worlds],
                                              [traj_es[("B_empirical", h)][w] for w in worlds], bseed, 10000)
                row[f"ci_low_C_B_h{h}"] = lo
                row[f"ci_high_C_B_h{h}"] = hi
                row[f"ci_low_C_D_h{h}"] = np.nan
                row[f"ci_high_C_D_h{h}"] = np.nan
                if h == 16:
                    gain_cd, lo_cd, hi_cd = bootstrap_gain([traj_es[("C_hmm_filtered", h)][w] for w in worlds],
                                                           [traj_es[("D_hmm_unconditioned", h)][w] for w in worlds],
                                                           seed + 20000 + gi, 10000)
                    row[f"ci_low_C_D_h{h}"] = lo_cd
                    row[f"ci_high_C_D_h{h}"] = hi_cd
                    row["wins_C_D_h16"] = int(sum(1 for w in worlds if traj_es[("C_hmm_filtered", 16)][w] < traj_es[("D_hmm_unconditioned", 16)][w]))
            else:
                row[f"ci_low_C_B_h{h}"] = np.nan
                row[f"ci_high_C_B_h{h}"] = np.nan
                row[f"ci_low_C_D_h{h}"] = np.nan
                row[f"ci_high_C_D_h{h}"] = np.nan
            if bootstrap:
                if g["negative"]:
                    row[f"class_h{h}"] = "NEGATIVE_CONTROL"
                elif row[f"gain_C_B_h{h}"] >= 0.05 and row[f"wins_C_B_h{h}"] >= 12 and row[f"ci_low_C_B_h{h}"] > 0:
                    row[f"class_h{h}"] = "SUPPORTED"
                elif row[f"ci_high_C_B_h{h}"] < 0.05:
                    row[f"class_h{h}"] = "BELOW_PRACTICAL"
                else:
                    row[f"class_h{h}"] = "UNCERTAIN"
            else:
                row[f"class_h{h}"] = None
        if bootstrap:
            # any-time negative-control support according to the same numeric support rule
            row["negative_control_support_flag"] = int(bool(g["negative"] and row["gain_C_B_h16"] >= 0.05 and row["wins_C_B_h16"] >= 12 and row["ci_low_C_B_h16"] > 0))
        else:
            row["negative_control_support_flag"] = 0
        rows.append(row)
        for w in worlds:
            tr = {"split": split, "group": group, "world": w, "negative": int(g["negative"])}
            for h in HORIZONS1:
                for arm in ["B_empirical", "C_hmm_filtered", "D_hmm_unconditioned", "REF_true"]:
                    tr[f"es_{arm}_h{h}"] = traj_es[(arm, h)][w]
            tr["gain_C_B_h16"] = 1.0 - traj_es[("C_hmm_filtered", 16)][w] / traj_es[("B_empirical", 16)][w]
            tr["win_C_B_h16"] = int(traj_es[("C_hmm_filtered", 16)][w] < traj_es[("B_empirical", 16)][w])
            tr["gain_C_D_h16"] = 1.0 - traj_es[("C_hmm_filtered", 16)][w] / traj_es[("D_hmm_unconditioned", 16)][w]
            tr["win_C_D_h16"] = int(traj_es[("C_hmm_filtered", 16)][w] < traj_es[("D_hmm_unconditioned", 16)][w])
            traj_rows.append(tr)
    return rows, traj_rows


def exp1_h1_decision(summary_rows, metrics, seed):
    def row(p, s):
        return next(r for r in summary_rows if abs(r["p"] - p) < 1e-12 and abs(r["sigma"] - s) < 1e-12 and not r["negative"])
    base = row(0.025, 1.0); fast = row(0.20, 1.0); noise = row(0.025, 3.0)
    def traj(grp):
        rr = [r for r in metrics if r["split"] == "SEALED" and r["group"] == grp]
        worlds = sorted({int(r["world"]) for r in rr})
        c = [float(np.mean([r["es_h16"] for r in rr if r["model"] == "C_hmm_filtered" and int(r["world"]) == w])) for w in worlds]
        b = [float(np.mean([r["es_h16"] for r in rr if r["model"] == "B_empirical" and int(r["world"]) == w])) for w in worlds]
        return c, b
    c0, b0 = traj("p0.025_s1")
    cf, bf = traj("p0.2_s1")
    cn, bn = traj("p0.025_s3")
    df, lof, hif = bootstrap_gain_diff(c0, b0, cf, bf, seed + 30001, 10000)
    dn, lon, hin = bootstrap_gain_diff(c0, b0, cn, bn, seed + 30002, 10000)
    base_support = base["class_h16"] == "SUPPORTED"
    decline_fast = df > 0 and lof > 0
    decline_noise = dn > 0 and lon > 0
    systematic = bool(base_support and decline_fast and decline_noise)
    practical = bool(systematic and fast["class_h16"] == "BELOW_PRACTICAL" and noise["class_h16"] == "BELOW_PRACTICAL")
    negatives = [r for r in summary_rows if r["negative"]]
    return {
        "H1_base_supported": bool(base_support),
        "H1_systematic_decline_supported": systematic,
        "H1_practical_disappearance_supported": practical,
        "definition": "H1 base supported if p=0.025,sigma=1 cell passes grid support; systematic decline requires base supported and both direct contrasts (fast p=0.20,sigma=1 and noise p=0.025,sigma=3) have positive decline with bootstrap CI lower>0; practical disappearance additionally requires both stressed cells BELOW_PRACTICAL.",
        "base": {"gain": base["gain_C_B_h16"], "wins": base["wins_C_B_h16"], "class": base["class_h16"], "ci_low": base["ci_low_C_B_h16"], "ci_high": base["ci_high_C_B_h16"]},
        "fast": {"gain": fast["gain_C_B_h16"], "wins": fast["wins_C_B_h16"], "class": fast["class_h16"], "ci_low": fast["ci_low_C_B_h16"], "ci_high": fast["ci_high_C_B_h16"]},
        "noise": {"gain": noise["gain_C_B_h16"], "wins": noise["wins_C_B_h16"], "class": noise["class_h16"], "ci_low": noise["ci_low_C_B_h16"], "ci_high": noise["ci_high_C_B_h16"]},
        "delta_fast": {"point": df, "ci_low": lof, "ci_high": hif, "support_decline": bool(decline_fast)},
        "delta_noise": {"point": dn, "ci_low": lon, "ci_high": hin, "support_decline": bool(decline_noise)},
        "negative_controls": [{"group": r["group"], "gain": r["gain_C_B_h16"], "wins": r["wins_C_B_h16"], "support_flag": int(r["negative_control_support_flag"])} for r in negatives],
        "negative_control_false_advantage": any(int(r["negative_control_support_flag"]) for r in negatives),
    }


def exp1_state_calibration(state_rows):
    rows = []
    bins = np.linspace(0.0, 1.0, 11)
    for model in ["C_hmm_filtered", "D_hmm_unconditioned", "REF_true"]:
        rr = [r for r in state_rows if r["split"] == "SEALED" and r["model"] == model]
        if not rr:
            continue
        q = np.array([r["current_state_pplus"] for r in rr], dtype=float)
        obs = np.array([r["current_state_actual"] for r in rr], dtype=float)
        brier = float(np.mean((q - obs) ** 2))
        for b in range(10):
            lo, hi = bins[b], bins[b + 1]
            if b == 9:
                sel = (q >= lo) & (q <= hi)
            else:
                sel = (q >= lo) & (q < hi)
            cnt = int(sel.sum())
            rows.append({"model": model, "bin": b + 1, "bin_lo": float(lo), "bin_hi": float(hi),
                         "count": cnt, "mean_pred": float(q[sel].mean()) if cnt else None,
                         "observed_freq": float(obs[sel].mean()) if cnt else None,
                         "overall_brier": brier, "n": len(rr)})
    return rows


def exp1_transition_summary(transition_rows):
    out = []
    for g in GROUPS1:
        for model in ["C_hmm_filtered", "D_hmm_unconditioned", "REF_true"]:
            for h in HORIZONS1:
                rr = [r for r in transition_rows if r["split"] == "SEALED" and r["group"] == g["group"] and r["model"] == model and r["horizon"] == h]
                if not rr:
                    continue
                out.append({
                    "group": g["group"], "p": g["p"], "sigma": g["sigma"], "negative": int(g["negative"]),
                    "model": model, "horizon": h, "n": len(rr),
                    "any_flip_brier": float(np.mean([r["any_flip_brier"] for r in rr])),
                    "endpoint_diff_brier": float(np.mean([r["endpoint_diff_brier"] for r in rr])),
                    "any_flip_rate": float(np.mean([r["any_flip_actual"] for r in rr])),
                    "endpoint_diff_rate": float(np.mean([r["endpoint_diff_actual"] for r in rr])),
                    "mean_any_flip_pred": float(np.mean([r["any_flip_pred"] for r in rr])),
                    "mean_endpoint_diff_pred": float(np.mean([r["endpoint_diff_pred"] for r in rr])),
                })
    return out


# ---------------------------------------------------------------------------
# stage helpers
# ---------------------------------------------------------------------------
def _peak_rss_kib():
    try:
        import resource
        return int(resource.getrusage(resource.RUSAGE_SELF).ru_maxrss)
    except Exception:
        try:
            import psutil
            return int(psutil.Process().memory_info().rss / 1024.0)
        except Exception:
            return None


def _record_stage(out: Path, name: str, start: float, extra=None):
    rec = {"stage": name, "wall_s": float(time.monotonic() - start), "peak_rss_kib": _peak_rss_kib(),
           "python": sys.version, "numpy": np.__version__, "platform": platform.platform()}
    if extra:
        rec.update(extra)
    p = out / f"stage_{name}.json"
    write_json(p, rec)
    return rec


def _dataset_digest_exp1(y, states, seed):
    h = hashlib.sha256()
    h.update(np.asarray(y, dtype="<f8").tobytes())
    h.update(np.asarray(states, dtype="<i1").tobytes())
    h.update(canonical_json({"seed": seed, "shape": list(y.shape), "kind": "exp1"}))
    return h.hexdigest()


def _dataset_digest_exp2(train_y, valid_y, sealed_y, seed):
    h = hashlib.sha256()
    for a in (train_y, valid_y):
        h.update(np.asarray(a, dtype="<f8").tobytes())
    h.update(np.asarray(sealed_y, dtype="<f8").tobytes())
    h.update(canonical_json({"seed": seed, "shape": list(sealed_y.shape), "kind": "exp2"}))
    return h.hexdigest()


def _write_manifest_exp1(out, y, states, seed, raw_path):
    rows = []
    for gi, g in enumerate(GROUPS1):
        for split, lo, hi in [("TRAIN", 0, N_TRAIN), ("VALID", N_TRAIN, N_TRAIN + N_VALID), ("SEALED", N_TRAIN + N_VALID, 40)]:
            rows.append({"split": split, "group": g["group"], "grid_index": gi, "kind": g["kind"], "p": g["p"],
                         "sigma": g["sigma"], "mu": g["mu"], "negative": int(g["negative"]),
                         "n_trajectories": hi - lo, "steps": T,
                         "seed_base": seed, "seed_tags": f"seed={seed},experiment=1,split={ {'TRAIN':0,'VALID':1,'SEALED':2}[split] },group={gi}"})
    write_csv(out / "world_manifest_exp1.csv", rows)
    manifest = {"schema": "REHO-E03-EXP1-DATASET-v1", "seed": seed, "n_groups": N_GROUPS1,
                "n_trajectories": int(y.shape[0] * y.shape[1]), "n_observations": int(y.size),
                "sealed_trajectories": N_GROUPS1 * N_SEALED, "sealed_origins": N_GROUPS1 * N_SEALED * len(ORIGINS1),
                "dataset_digest": _dataset_digest_exp1(y, states, seed),
                "raw_csv_sha256": sha256_file(raw_path), "npz_sha256": sha256_file(out / "dataset_exp1.npz")}
    write_json(out / "dataset_manifest_exp1.json", manifest)
    return manifest


def _write_manifest_exp2(out, train_y, valid_y, sealed_y, seed, raw_path):
    rows = []
    rows.append({"split": "TRAIN", "group": "G0_stable", "group_idx": 0, "n_trajectories": N_TRAIN2, "steps": T,
                 "mechanism": "stable", "seed_base": seed, "seed_tags": f"seed={seed},experiment=2,split=0,group=0"})
    rows.append({"split": "VALID", "group": "G0_stable", "group_idx": 0, "n_trajectories": N_VALID2, "steps": T,
                 "mechanism": "stable", "seed_base": seed, "seed_tags": f"seed={seed},experiment=2,split=1,group=0"})
    for g in GROUPS2:
        rows.append({"split": "SEALED", "group": g["group"], "group_idx": g["idx"], "n_trajectories": N_SEALED2,
                     "steps": T, "mechanism": g["injection"], "seed_base": seed,
                     "seed_tags": f"seed={seed},experiment=2,split=2,group={g['idx']}"})
    write_csv(out / "world_manifest_exp2.csv", rows)
    manifest = {"schema": "REHO-E03-EXP2-DATASET-v1", "seed": seed, "train_worlds": N_TRAIN2, "valid_worlds": N_VALID2,
                "sealed_groups": N_GROUPS2, "sealed_worlds_per_group": N_SEALED2, "total_worlds": N_TRAIN2 + N_VALID2 + N_GROUPS2 * N_SEALED2,
                "n_observations": int(train_y.size + valid_y.size + sealed_y.size),
                "sealed_trajectories": N_GROUPS2 * N_SEALED2, "sealed_origins": N_GROUPS2 * N_SEALED2 * len(ORIGINS2),
                "dataset_digest": _dataset_digest_exp2(train_y, valid_y, sealed_y, seed),
                "raw_csv_sha256": sha256_file(raw_path), "npz_sha256": sha256_file(out / "dataset_exp2.npz")}
    write_json(out / "dataset_manifest_exp2.json", manifest)
    return manifest


# ---------------------------------------------------------------------------
# CLI stages
# ---------------------------------------------------------------------------
def stage_preregister(out: Path):
    out.mkdir(parents=True, exist_ok=True)
    prereg = out / "PREREGISTRATION.md"
    if not prereg.exists():
        prereg = Path(__file__).resolve().parent / "PREREGISTRATION.md"
    if not prereg.exists():
        raise FileNotFoundError("PREREGISTRATION.md not found; write/freeze protocol before data generation")
    reg = {"schema": "REHO-E03-PREREG-v1", "preregister_sha256": sha256_file(prereg),
           "base_seed": BASE_SEED, "preregister_file": str(prereg)}
    write_json(out / "preregistration.json", reg)
    print(json.dumps(reg, indent=2))
    return reg


def stage_develop(out: Path, seed: int):
    out.mkdir(parents=True, exist_ok=True)
    if (out / "sealed_test_results.json").exists():
        raise RuntimeError("sealed test already exists; refusing to develop again")
    reg = json.loads((out / "preregistration.json").read_text(encoding="utf-8"))
    prereg = out / "PREREGISTRATION.md"
    if not prereg.exists():
        prereg = Path(__file__).resolve().parent / "PREREGISTRATION.md"
    if sha256_file(prereg) != reg["preregister_sha256"]:
        raise RuntimeError("preregistration hash mismatch")
    if int(seed) != BASE_SEED:
        raise ValueError(f"frozen base seed is {BASE_SEED}, got {seed}")
    start = time.monotonic()
    y1, st1 = generate_exp1_dataset(seed)
    np.savez_compressed(out / "dataset_exp1.npz", y=y1, states=st1)
    raw1 = out / "raw_trajectories_exp1.csv"
    write_raw_exp1(raw1, y1, st1, seed)
    man1 = _write_manifest_exp1(out, y1, st1, seed, raw1)
    models1 = fit_models_exp1(y1, st1, seed)
    write_json(out / "models_exp1.json", models1)
    metrics_v, trans_v, state_v, paths_v, meta_v, examples_v = evaluate_exp1_split(y1, st1, models1, "VALID", seed, collect_paths=True)
    write_csv(out / "exp1_validation_metrics.csv", metrics_v)
    np.savez_compressed(out / "scenario_paths_validation.npz", paths=paths_v, meta=np.asarray(meta_v, dtype=np.int16),
                        models=np.asarray(MODELS1))
    val_summary, val_traj = exp1_grid_summary(metrics_v, "VALID", seed, bootstrap=False)
    write_csv(out / "exp1_validation_summary.csv", val_summary)
    write_csv(out / "exp1_validation_trajectory_summary.csv", val_traj)
    del paths_v, metrics_v, trans_v, state_v, y1, st1
    train_y, train_s, valid_y, valid_s, sealed_y, sealed_s = generate_exp2_dataset(seed)
    np.savez_compressed(out / "dataset_exp2.npz", train_y=train_y, train_s=train_s, valid_y=valid_y, valid_s=valid_s,
                        sealed_y=sealed_y, sealed_s=sealed_s)
    raw2 = out / "raw_trajectories_exp2.csv"
    write_raw_exp2(raw2, train_y, train_s, valid_y, valid_s, sealed_y, sealed_s, seed)
    man2 = _write_manifest_exp2(out, train_y, valid_y, sealed_y, seed, raw2)
    base = fit_symmetric_hmm(train_y, 40)
    m0_vals = []
    for wi in range(N_VALID2):
        nll, roll, post = monitor_trace(valid_y[wi], base["p"], base["mu"], base["var"])
        m0_vals.append(float(np.nanmax(roll[95:])))
    m0_threshold = float(max(m0_vals))
    thr, valid_diag = calibrate_thresholds(base, valid_y)
    models2 = {"base": base, "m0_threshold": m0_threshold, "m1_thresholds": thr,
               "valid_worlds": N_VALID2, "train_worlds": N_TRAIN2, "calibration": "M0 threshold=max VALID stable per-world max rolling16 NLL; M1 thresholds=global max/min of VALID stable local features (16 worlds x 14 origins)"}
    write_json(out / "models_exp2.json", models2)
    write_csv(out / "exp2_valid_diagnostics.csv", valid_diag)
    develop = {
        "schema": "REHO-E03-DEVELOP-summary", "seed": seed,
        "exp1_dataset_digest": man1["dataset_digest"], "exp2_dataset_digest": man2["dataset_digest"],
        "exp1_validation_origins": 28 * N_VALID * len(ORIGINS1), "exp1_validation_metrics_rows": 28 * N_VALID * len(ORIGINS1) * len(MODELS1),
        "exp1_sealed_origins": 28 * N_SEALED * len(ORIGINS1), "exp1_sealed_origin_arm_rows": 28 * N_SEALED * len(ORIGINS1) * len(MODELS1),
        "exp2_sealed_origins": N_GROUPS2 * N_SEALED2 * len(ORIGINS2), "exp2_sealed_metric_rows": N_GROUPS2 * N_SEALED2 * len(ORIGINS2) * len(ARMS2),
        "m0_threshold": m0_threshold, "m1_thresholds": thr,
        "note": "exp1 TRAIN16/VALID8/SEALED16; exp2 TRAIN24 stable / VALID16 stable / SEALED 8x16; no sealed outcomes scored in develop.",
    }
    rec = _record_stage(out, "develop", start, develop)
    write_json(out / "develop_summary.json", develop)
    print(json.dumps({"stage": "develop", "seed": seed, "wall_s": rec["wall_s"], **develop}, indent=2))
    return develop


def stage_freeze(out: Path):
    out.mkdir(parents=True, exist_ok=True)
    if (out / "sealed_test_results.json").exists():
        raise RuntimeError("sealed test already exists; refusing to freeze")
    if (out / "freeze_manifest.json").exists():
        raise RuntimeError("freeze manifest already exists; refusing to overwrite")
    reg = json.loads((out / "preregistration.json").read_text(encoding="utf-8"))
    prereg = out / "PREREGISTRATION.md"
    if not prereg.exists():
        prereg = Path(__file__).resolve().parent / "PREREGISTRATION.md"
    if sha256_file(prereg) != reg["preregister_sha256"]:
        raise RuntimeError("prereg hash mismatch")
    required = ["dataset_exp1.npz", "dataset_exp2.npz", "raw_trajectories_exp1.csv", "raw_trajectories_exp2.csv",
                "models_exp1.json", "models_exp2.json", "exp1_validation_metrics.csv", "exp1_validation_summary.csv",
                "scenario_paths_validation.npz", "exp2_valid_diagnostics.csv", "dataset_manifest_exp1.json", "dataset_manifest_exp2.json",
                "world_manifest_exp1.csv", "world_manifest_exp2.csv"]
    for fn in required:
        if not (out / fn).exists():
            raise FileNotFoundError(f"missing develop artifact: {fn}")
    manifest = {
        "schema": "REHO-E03-FREEZE-v1", "base_seed": BASE_SEED,
        "preregister_sha256": reg["preregister_sha256"], "code_sha256": sha256_file(Path(__file__)),
        "python": sys.version, "numpy": np.__version__, "platform": platform.platform(),
        "files_sha256": {fn: sha256_file(out / fn) for fn in required},
        "freeze_note": "All models and thresholds fitted/calibrated on TRAIN/VALID only; sealed outcomes not evaluated before this manifest. E01 and E02 untouched.",
        "sealed_evaluated": False,
    }
    write_json(out / "freeze_manifest.json", manifest)
    print(json.dumps({"stage": "freeze", "manifest_sha256": sha256_file(out / "freeze_manifest.json"), "code_sha256": manifest["code_sha256"]}, indent=2))
    return manifest


def stage_sealed(out: Path):
    out.mkdir(parents=True, exist_ok=True)
    if (out / "sealed_test_results.json").exists():
        raise RuntimeError("sealed test already evaluated once; refusing to rerun")
    fpath = out / "freeze_manifest.json"
    if not fpath.exists():
        raise FileNotFoundError("freeze_manifest.json missing; run freeze first")
    fm = json.loads(fpath.read_text(encoding="utf-8"))
    if sha256_file(Path(__file__)) != fm["code_sha256"]:
        raise RuntimeError("code changed after freeze; refusing sealed test")
    prereg = out / "PREREGISTRATION.md"
    if not prereg.exists():
        prereg = Path(__file__).resolve().parent / "PREREGISTRATION.md"
    if sha256_file(prereg) != fm["preregister_sha256"]:
        raise RuntimeError("prereg changed after freeze")
    for fn, dig in fm["files_sha256"].items():
        if sha256_file(out / fn) != dig:
            raise RuntimeError(f"frozen file changed: {fn}")
    start = time.monotonic()
    seed = BASE_SEED
    # ---------------- experiment 1 sealed ----------------
    d1 = np.load(out / "dataset_exp1.npz")
    y1 = d1["y"]; st1 = d1["states"]
    man1 = json.loads((out / "dataset_manifest_exp1.json").read_text(encoding="utf-8"))
    if _dataset_digest_exp1(y1, st1, seed) != man1["dataset_digest"]:
        raise RuntimeError("exp1 dataset digest mismatch")
    models1 = json.loads((out / "models_exp1.json").read_text(encoding="utf-8"))
    metrics_s, trans_s, state_s, paths_s, meta_s, examples_s = evaluate_exp1_split(y1, st1, models1, "SEALED", seed, True)
    write_csv(out / "exp1_metrics_sealed.csv", metrics_s)
    write_csv(out / "exp1_state_probabilities_sealed.csv", state_s)
    write_csv(out / "exp1_transition_events_sealed.csv", trans_s)
    write_csv(out / "exp1_example_paths.csv", examples_s)
    np.savez_compressed(out / "scenario_paths_sealed.npz", paths=paths_s, meta=np.asarray(meta_s, dtype=np.int16), models=np.asarray(MODELS1))
    summary1, traj1 = exp1_grid_summary(metrics_s, "SEALED", seed, bootstrap=True)
    write_csv(out / "exp1_grid_summary.csv", summary1)
    write_csv(out / "exp1_trajectory_summary.csv", traj1)
    calib = exp1_state_calibration(state_s)
    write_csv(out / "exp1_state_calibration.csv", calib)
    trans_sum = exp1_transition_summary(trans_s)
    write_csv(out / "exp1_transition_summary.csv", trans_sum)
    h1 = exp1_h1_decision(summary1, metrics_s, seed)
    write_json(out / "h1_decision.json", h1)
    # ---------------- experiment 2 sealed ----------------
    d2 = np.load(out / "dataset_exp2.npz")
    train_y = d2["train_y"]; valid_y = d2["valid_y"]; sealed_y = d2["sealed_y"]; sealed_s = d2["sealed_s"]
    man2 = json.loads((out / "dataset_manifest_exp2.json").read_text(encoding="utf-8"))
    if _dataset_digest_exp2(train_y, valid_y, sealed_y, seed) != man2["dataset_digest"]:
        raise RuntimeError("exp2 dataset digest mismatch")
    m2 = json.loads((out / "models_exp2.json").read_text(encoding="utf-8"))
    base = m2["base"]; thr = m2["m1_thresholds"]; m0_threshold = m2["m0_threshold"]
    ev2 = evaluate_exp2_sealed(sealed_y, sealed_s, base, thr, m0_threshold, seed)
    write_csv(out / "exp2_metrics_sealed.csv", ev2["metrics"])
    write_csv(out / "exp2_diagnostics_sealed.csv", ev2["diagnostics"])
    write_csv(out / "exp2_monitor_trace_sealed.csv", ev2["monitor_rows"])
    write_csv(out / "exp2_world_alerts.csv", ev2["world_alert_rows"])
    write_csv(out / "exp2_example_paths.csv", ev2["examples"])
    write_csv(out / "exp2_failures.csv", ev2["failures"]) if ev2["failures"] else write_csv(out / "exp2_failures.csv", [{"experiment": "E03-exp2", "group": "", "world": "", "origin": "", "stage": "", "reason": "none"}])
    np.savez_compressed(out / "scenario_paths_exp2_sealed.npz", paths=ev2["paths"], meta=ev2["path_meta"], arms=np.asarray(ARMS2))
    alert_sum = exp2_alert_summary(ev2["world_alert_rows"])
    write_csv(out / "exp2_alert_summary.csv", alert_sum)
    tdiag = exp2_trajectory_diagnosis(ev2["diagnostics"])
    write_csv(out / "exp2_trajectory_diagnosis.csv", tdiag)
    conf_rows, conf = exp2_confusion_matrix(tdiag)
    write_csv(out / "exp2_confusion_matrix.csv", conf_rows)
    h2 = exp2_h2_decision(tdiag)
    write_json(out / "h2_decision.json", h2)
    fsum, fcontr, fwcontr, h3 = exp2_forecast_tables(ev2["metrics"], ev2["diagnostics"], seed)
    write_csv(out / "exp2_summary.csv", fsum)
    write_csv(out / "exp2_contrasts.csv", fcontr)
    write_csv(out / "exp2_world_contrasts.csv", fwcontr)
    write_json(out / "h3_decision.json", h3)
    rc = exp2_risk_coverage(ev2["diagnostics"])
    write_csv(out / "exp2_risk_coverage.csv", rc)
    decisions = {"schema": "REHO-E03-DECISIONS-v1", "seed": seed, "H1": h1, "H2": h2, "H3": h3}
    write_json(out / "decisions.json", decisions)
    failures = [{"experiment": "E03-exp1", "group": "", "world": "", "origin": "", "stage": "scoring", "reason": "none"}] + ev2["failures"]
    write_csv(out / "failure_records.csv", failures)
    results = {
        "schema": "REHO-E03-SEALED-RESULTS-v1", "seed": seed, "status": "SEALED_TEST_COMPLETED_ONCE",
        "decisions": decisions,
        "counts": {
            "exp1_trajectories": int(y1.shape[0] * y1.shape[1]), "exp1_observations": int(y1.size),
            "exp1_sealed_origins": 28 * N_SEALED * len(ORIGINS1), "exp1_sealed_metric_rows": len(metrics_s),
            "exp2_sealed_trajectories": int(sealed_y.shape[0] * sealed_y.shape[1]),
            "exp2_sealed_observations": int(sealed_y.shape[0] * sealed_y.shape[1] * T),
            "exp2_sealed_origins": N_GROUPS2 * N_SEALED2 * len(ORIGINS2), "exp2_sealed_metric_rows": len(ev2["metrics"]),
            "exp2_failures": len(ev2["failures"]),
        },
        "artifacts_sha256": {},
        "freeze_manifest_sha256": sha256_file(fpath),
        "preregister_sha256": fm["preregister_sha256"], "code_sha256": fm["code_sha256"],
    }
    for fn in sorted(out.iterdir()):
        if fn.is_file() and fn.name not in ("sealed_test_results.json",) and fn.suffix in (".csv", ".json", ".npz"):
            if fn.name.startswith("stage_"):
                continue
            results["artifacts_sha256"][fn.name] = sha256_file(fn)
    write_json(out / "sealed_test_results.json", results)
    rec = _record_stage(out, "sealed", start, {"checks": results["counts"], "H1": h1["H1_systematic_decline_supported"],
                                               "H2": h2["H2_supported"], "H3": h3["H3_supported"]})
    print(json.dumps({"stage": "sealed-test", "wall_s": rec["wall_s"], "counts": results["counts"],
                      "H1": h1["H1_systematic_decline_supported"], "H2": h2["H2_supported"],
                      "H3": h3["H3_supported"]}, indent=2))
    return results


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("stage", choices=["preregister", "develop", "freeze", "sealed-test"])
    ap.add_argument("--seed", type=int, default=BASE_SEED)
    ap.add_argument("--outdir", type=Path, default=Path("."))
    args = ap.parse_args()
    out = Path(args.outdir)
    if args.stage == "preregister":
        stage_preregister(out)
    elif args.stage == "develop":
        stage_develop(out, args.seed)
    elif args.stage == "freeze":
        stage_freeze(out)
    else:
        stage_sealed(out)


if __name__ == "__main__":
    main()
