"""Reho E01: conditional dynamical scenario generation, synthetic-only, CPU-only.

Frozen preregistration: docs/research/REHO_E01_PREREGISTRATION.md
No real market data, no account/order interfaces, no GPU training.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
import platform
import random
import time
from pathlib import Path

import numpy as np

PREREG_SHA256 = "8ee86970c93756598e48b48b386178bd5a5e4e8afc1fcb6649454e362879c36b"
TRAJECTORY_SEED_BASE = 2026123000
SCENARIO_SEED_BASE = 2026124000
TRAJECTORY_LENGTH = 256
TRAJECTORIES_PER_WORLD = 32
TRAIN_COUNT, VALIDATION_COUNT, TEST_COUNT = 16, 8, 8
CONTEXT_LENGTH = 64
HORIZON = 16
SCENARIOS = 64
ORIGINS = list(range(64, 241, 16))
MODEL_CODES = {"A": 1, "B": 2, "C": 3, "REF": 4}

WORLDS = [
    {"id": "E01-A", "switching": "slow", "noise": "low", "p_flip": 0.025, "sigma": 1.0, "mu": 0.8, "role": "primary"},
    {"id": "E01-B", "switching": "slow", "noise": "high", "p_flip": 0.025, "sigma": 3.0, "mu": 0.8, "role": "stress"},
    {"id": "E01-C", "switching": "fast", "noise": "low", "p_flip": 0.120, "sigma": 1.0, "mu": 0.8, "role": "stress"},
    {"id": "E01-D", "switching": "fast", "noise": "high", "p_flip": 0.120, "sigma": 3.0, "mu": 0.8, "role": "stress"},
    {"id": "NEG-NP", "switching": "none", "noise": "low", "p_flip": 0.500, "sigma": 1.0, "mu": 0.8, "role": "negative_control"},
    {"id": "NEG-NSI", "switching": "slow", "noise": "low", "p_flip": 0.025, "sigma": 1.0, "mu": 0.0, "role": "negative_control"},
]


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def canonical_json(value) -> bytes:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True).encode("utf-8")


def file_sha256(path: Path) -> str:
    return sha256_bytes(path.read_bytes())


def jsonable(value):
    if isinstance(value, np.ndarray):
        return value.tolist()
    if isinstance(value, (np.floating, np.integer)):
        return value.item()
    if isinstance(value, dict):
        return {str(k): jsonable(v) for k, v in value.items()}
    if isinstance(value, (list, tuple)):
        return [jsonable(v) for v in value]
    return value


def logsumexp(a: np.ndarray, axis=None):
    a = np.asarray(a, dtype=float)
    if axis is None:
        m = float(np.max(a))
        return m + math.log(float(np.sum(np.exp(a - m))))
    m = np.max(a, axis=axis, keepdims=True)
    return np.squeeze(m + np.log(np.sum(np.exp(a - m), axis=axis, keepdims=True)), axis=axis)


def generate_dataset():
    worlds = []
    for wi, world in enumerate(WORLDS):
        trajectories = []
        for ti in range(TRAJECTORIES_PER_WORLD):
            seed = TRAJECTORY_SEED_BASE + 100 * wi + ti
            rng = random.Random(seed)
            state = 1 if rng.random() < 0.5 else -1
            states, observations = [], []
            for t in range(TRAJECTORY_LENGTH):
                if t > 0 and rng.random() < world["p_flip"]:
                    state = -state
                states.append(int(state))
                y = world["mu"] * state + rng.gauss(0.0, world["sigma"])
                observations.append(float(y))
            split = "train" if ti < TRAIN_COUNT else ("validation" if ti < TRAIN_COUNT + VALIDATION_COUNT else "sealed_test")
            trajectories.append({
                "index": ti, "split": split, "seed": seed,
                "states": states, "observations": observations,
            })
        worlds.append({"world_index": wi, "params": {k: world[k] for k in ("id", "switching", "noise", "p_flip", "sigma", "mu", "role")},
                       "trajectories": trajectories})
    return {"schema": "REHO-E01-DATASET-v1", "worlds": worlds}


def dataset_digest(dataset):
    return sha256_bytes(canonical_json(dataset))


# ------------------------- HMM (tied variance) -------------------------

def stationary_distribution(P: np.ndarray) -> np.ndarray:
    den = float(P[0, 1] + P[1, 0])
    if den <= 1e-15:
        return np.array([0.5, 0.5])
    return np.array([P[1, 0] / den, P[0, 1] / den])


def emission_logprob(x: np.ndarray, means: np.ndarray, variance: float) -> np.ndarray:
    x = np.asarray(x, dtype=float)
    var = max(float(variance), 1e-12)
    return -0.5 * (math.log(2.0 * math.pi * var) + ((x[:, None] - means[None, :]) ** 2) / var)


def forward_backward(x: np.ndarray, pi: np.ndarray, P: np.ndarray, means: np.ndarray, variance: float):
    emit = emission_logprob(x, means, variance)
    T = len(x)
    log_pi = np.log(np.maximum(pi, 1e-300))
    log_P = np.log(np.maximum(P, 1e-300))
    la = np.zeros((T, 2))
    la[0] = log_pi + emit[0]
    for t in range(1, T):
        la[t] = emit[t] + logsumexp(la[t - 1][:, None] + log_P, axis=0)
    ll = float(logsumexp(la[-1], axis=0))
    lb = np.zeros((T, 2))
    for t in range(T - 2, -1, -1):
        lb[t] = logsumexp(log_P + (emit[t + 1] + lb[t + 1])[None, :], axis=1)
    log_gamma = la + lb
    log_gamma -= logsumexp(log_gamma, axis=1)[:, None]
    gamma = np.exp(log_gamma)
    return ll, gamma, emit, la, lb, log_P


def hmm_e_step(sequences, pi, P, means, variance):
    """Vectorized scaled forward-backward over equal-length sequences."""
    X = np.asarray(sequences, dtype=float)
    if X.ndim != 2:
        raise ValueError("expected equal-length sequence matrix")
    N, T = X.shape
    var = max(float(variance), 1e-12)
    log_pi = np.log(np.maximum(pi, 1e-300))
    log_P = np.log(np.maximum(P, 1e-300))
    means = np.asarray(means, dtype=float)
    emit = -0.5 * (math.log(2.0 * math.pi * var)
                   + ((X[:, :, None] - means[None, None, :]) ** 2) / var)
    la = np.empty((N, T, 2), dtype=float)
    la[:, 0, :] = log_pi[None, :] + emit[:, 0, :]
    for t in range(1, T):
        la[:, t, :] = emit[:, t, :] + logsumexp(la[:, t - 1, :, None] + log_P[None, :, :], axis=1)
    ll = logsumexp(la[:, -1, :], axis=1)  # (N,)
    lb = np.zeros((N, T, 2), dtype=float)
    for t in range(T - 2, -1, -1):
        lb[:, t, :] = logsumexp(log_P[None, :, :]
                                + (emit[:, t + 1, :] + lb[:, t + 1, :])[:, None, :], axis=2)
    log_gamma = la + lb
    log_gamma = log_gamma - logsumexp(log_gamma, axis=2)[:, :, None]
    gamma = np.exp(log_gamma)
    exp_pi = gamma[:, 0, :].sum(axis=0)
    gamma_sum = gamma.sum(axis=(0, 1))
    gamma_x = (gamma * X[:, :, None]).sum(axis=(0, 1))
    gamma_x2 = (gamma * (X[:, :, None] ** 2)).sum(axis=(0, 1))
    log_xi = (la[:, :-1, :, None] + log_P[None, None, :, :]
              + (emit[:, 1:, :] + lb[:, 1:, :])[:, :, None, :]
              - ll[:, None, None, None])
    exp_trans = np.exp(log_xi).sum(axis=(0, 1))
    return {
        "loglik": float(ll.sum()), "n_seq": N, "total_obs": N * T,
        "pi_counts": exp_pi, "transition_counts": exp_trans,
        "gamma_sum": gamma_sum, "gamma_x": gamma_x, "gamma_x2": gamma_x2,
    }


def fit_hmm_single(sequences, p_stay, mean_sep, all_values):
    sd = max(float(np.std(all_values)), 1e-6)
    var = max(float(np.var(all_values)), 1e-6)
    means = np.array([-mean_sep * sd, mean_sep * sd], dtype=float)
    P = np.array([[p_stay, 1.0 - p_stay], [1.0 - p_stay, p_stay]], dtype=float)
    pi = np.array([0.5, 0.5], dtype=float)
    last_ll = -math.inf
    iterations = 0
    for it in range(1, 501):
        stats = hmm_e_step(sequences, pi, P, means, var)
        ll = stats["loglik"]
        if not math.isfinite(ll):
            raise ValueError("non-finite HMM log likelihood")
        gamma_sum = np.maximum(stats["gamma_sum"], 1e-12)
        new_means = stats["gamma_x"] / gamma_sum
        # tied variance: weighted residual sum over all observations, MLE denominator N
        # sum_s (gamma_x2_s - 2*new_mean_s*gamma_x_s + new_mean_s^2*gamma_sum_s)
        sq = float(np.sum(stats["gamma_x2"] - 2.0 * new_means * stats["gamma_x"]
                          + (new_means ** 2) * stats["gamma_sum"]))
        new_var = max(sq / max(stats["total_obs"], 1), 1e-9)
        new_pi = stats["pi_counts"] / max(stats["n_seq"], 1)
        new_pi = np.maximum(new_pi, 1e-12)
        new_pi /= new_pi.sum()
        new_P = stats["transition_counts"] + 1.0  # one pseudo-count per cell
        new_P /= new_P.sum(axis=1, keepdims=True)
        pi, P, means, var = new_pi, new_P, new_means, new_var
        iterations = it
        if last_ll > -math.inf and abs(ll - last_ll) < 1e-8:
            last_ll = ll
            break
        last_ll = ll
    stats = hmm_e_step(sequences, pi, P, means, var)
    # Reorder states so state 0 is the lower-mean (down) state.
    if means[0] > means[1]:
        perms = [1, 0]
        means = means[perms]
        pi = pi[perms]
        P = P[np.ix_(perms, perms)]
    return {"pi": pi, "P": P, "means": means, "variance": var,
            "loglik": float(stats["loglik"]), "iterations": iterations,
            "init_p_stay": float(p_stay), "init_mean_sep": float(mean_sep)}


def fit_hmm(sequences):
    all_values = np.concatenate([np.asarray(x, dtype=float) for x in sequences])
    candidates = []
    for p_stay, mean_sep in [(0.5, 0.5), (0.5, 1.0), (0.9, 0.5), (0.9, 1.0), (0.98, 0.5), (0.98, 1.0)]:
        candidates.append(fit_hmm_single(sequences, p_stay, mean_sep, all_values))
    best = max(candidates, key=lambda c: c["loglik"])
    return best, candidates


def filter_hmm(context, P, means, variance):
    emit = emission_logprob(np.asarray(context, dtype=float), means, variance)
    prior = stationary_distribution(P)
    log_P = np.log(np.maximum(P, 1e-300))
    la = np.log(np.maximum(prior, 1e-300)) + emit[0]
    for t in range(1, len(context)):
        la = emit[t] + logsumexp(la[:, None] + log_P, axis=0)
    la = la - logsumexp(la, axis=0)
    return np.exp(la)


def simulate_scenarios(rng, posterior, P, means, sigma, scenarios=SCENARIOS, horizon=HORIZON):
    states = rng.choice(2, size=scenarios, p=np.asarray(posterior) / np.sum(posterior))
    increments = np.empty((scenarios, horizon), dtype=float)
    for h in range(horizon):
        # transition to next state
        p_up = P[states, 1]
        states = (rng.random(scenarios) < p_up).astype(int)
        increments[:, h] = rng.normal(means[states], sigma)
    return np.cumsum(increments, axis=1)


# ------------------------- metrics -------------------------

def energy_score(scenarios, truth):
    scenarios = np.asarray(scenarios, dtype=float)
    truth = np.asarray(truth, dtype=float)
    m = scenarios.shape[0]
    term1 = float(np.linalg.norm(scenarios - truth[None, :], axis=1).mean())
    diff = scenarios[:, None, :] - scenarios[None, :, :]
    pair = np.sqrt(np.sum(diff * diff, axis=2))
    np.fill_diagonal(pair, 0.0)
    term2 = float(pair.sum() / (2.0 * m * (m - 1)))
    return term1 - term2


def interval_metrics(scenarios, truth):
    scenarios = np.asarray(scenarios, dtype=float)
    truth = np.asarray(truth, dtype=float)
    q05 = np.quantile(scenarios, 0.05, axis=0)
    q95 = np.quantile(scenarios, 0.95, axis=0)
    coverage = float(np.mean((truth >= q05) & (truth <= q95)))
    width = float(np.mean(q95 - q05))
    return coverage, width


def models_for_world(world_data, fitted=None):
    train = [tr for tr in world_data["trajectories"] if tr["split"] == "train"]
    train_obs = [np.asarray(tr["observations"], dtype=float) for tr in train]
    windows = []
    for obs in train_obs:
        for start in range(0, len(obs) - HORIZON + 1):
            windows.append(obs[start:start + HORIZON])
    windows = np.asarray(windows, dtype=float)
    if fitted is None:
        all_values = np.concatenate(train_obs)
        mean_a = float(np.mean(all_values))
        var_a = float(np.var(all_values, ddof=1))
        sequences = train_obs
        hmm, candidates = fit_hmm(sequences)
        models = {
            "world_id": world_data["params"]["id"],
            "A": {"mean": mean_a, "variance": var_a},
            "B": {"window_count": int(windows.shape[0]), "window_length": HORIZON,
                  "windows_sha256": sha256_bytes(np.asarray(windows, dtype="<f8").tobytes())},
            "C": {
                "pi": hmm["pi"], "P": hmm["P"], "means": hmm["means"], "variance": hmm["variance"],
                "loglik": hmm["loglik"], "iterations": hmm["iterations"],
                "selected_init": {"p_stay": hmm["init_p_stay"], "mean_sep": hmm["init_mean_sep"]},
                "candidates": [{k: c[k] for k in ("loglik", "iterations", "init_p_stay", "init_mean_sep")} for c in candidates],
            },
        }
        return models, windows
    return fitted, windows


def evaluate_split(world_data, windows, models, split, scenario_seed_base=SCENARIO_SEED_BASE):
    world_index = world_data["world_index"]
    params = world_data["params"]
    P_true = np.array([[1.0 - params["p_flip"], params["p_flip"]], [params["p_flip"], 1.0 - params["p_flip"]]])
    means_true = np.array([-params["mu"], params["mu"]], dtype=float)
    rows = []
    transition_rows = []
    for tr in world_data["trajectories"]:
        if tr["split"] != split:
            continue
        obs = np.asarray(tr["observations"], dtype=float)
        states = np.asarray(tr["states"], dtype=int)
        for oi, origin in enumerate(ORIGINS):
            context = obs[origin - CONTEXT_LENGTH:origin]
            future = obs[origin:origin + HORIZON]
            truth = np.cumsum(future)
            # reference current state is S_{origin-1}; state index 0=-1, 1=+1
            s_prev = int(states[origin - 1])
            s_prev_idx = 1 if s_prev > 0 else 0
            for model_name in ("A", "B", "C", "REF"):
                seed = scenario_seed_base + 100000 * world_index + 1000 * tr["index"] + 10 * oi + MODEL_CODES[model_name]
                rng = np.random.default_rng(seed)
                if model_name == "A":
                    scen = np.cumsum(rng.normal(models["A"]["mean"], math.sqrt(max(models["A"]["variance"], 1e-12)),
                                                 size=(SCENARIOS, HORIZON)), axis=1)
                    posterior = None
                elif model_name == "B":
                    sel = rng.integers(0, len(windows), size=SCENARIOS)
                    scen = np.cumsum(windows[sel], axis=1)
                    posterior = None
                else:
                    if model_name == "C":
                        mC = models["C"]
                        posterior = filter_hmm(context, np.asarray(mC["P"]), np.asarray(mC["means"]), float(mC["variance"]))
                        P_use = np.asarray(mC["P"], dtype=float)
                        means_use = np.asarray(mC["means"], dtype=float)
                        var_use = float(mC["variance"])
                    else:
                        posterior = np.array([1.0, 0.0]) if s_prev_idx == 0 else np.array([0.0, 1.0])
                        P_use = P_true
                        means_use = means_true
                        var_use = float(params["sigma"] ** 2)
                    scen = simulate_scenarios(rng, posterior, P_use, means_use, math.sqrt(max(var_use, 1e-12)))
                es = energy_score(scen, truth)
                cov, width = interval_metrics(scen, truth)
                brier = None
                if model_name in ("C", "REF"):
                    if model_name == "C":
                        p_stay_vec = np.diag(np.asarray(models["C"]["P"], dtype=float))
                        base_pred = None
                    else:
                        p_stay_vec = np.diag(P_true)
                        base_pred = None
                    brier_vals = []
                    for h in range(1, HORIZON + 1):
                        event = 1.0 if np.any(states[origin:origin + h] != states[origin - 1]) else 0.0
                        if model_name == "C":
                            pred = 1.0 - float(np.sum(posterior * (p_stay_vec ** h)))
                        else:
                            pred = 1.0 - float(p_stay_vec[s_prev_idx] ** h)
                        brier_vals.append((pred - event) ** 2)
                        if split == "sealed_test":
                            transition_rows.append({
                                "world": params["id"], "split": split, "trajectory": tr["index"],
                                "origin": origin, "horizon": h, "event": event,
                                "pred_c": (pred if model_name == "C" else None),
                                "pred_ref": (pred if model_name == "REF" else None),
                                "brier": (pred - event) ** 2, "model": model_name,
                            })
                    brier = float(np.mean(brier_vals))
                rows.append({
                    "world": params["id"], "split": split, "trajectory": tr["index"],
                    "origin": origin, "origin_index": oi, "model": model_name,
                    "energy_score": float(es), "coverage90": float(cov), "width90": float(width),
                    "brier": (float(brier) if brier is not None else None),
                })
    return rows, transition_rows


def aggregate(rows, transition_rows):
    # Aggregate by model/world/split; reference excluded from ranking.
    out = {}
    worlds = sorted({r["world"] for r in rows})
    splits = sorted({r["split"] for r in rows})
    for w in worlds:
        out[w] = {"params": next((x for x in WORLDS if x["id"] == w), None), "splits": {}}
        for sp in splits:
            mrows = [r for r in rows if r["world"] == w and r["split"] == sp]
            if not mrows:
                continue
            entry = {"models": {}, "trajectories": {}}
            for model in ("A", "B", "C", "REF"):
                mr = [r for r in mrows if r["model"] == model]
                if not mr:
                    continue
                entry["models"][model] = {
                    "n_origins": len(mr),
                    "energy_score": float(np.mean([r["energy_score"] for r in mr])),
                    "coverage90": float(np.mean([r["coverage90"] for r in mr])),
                    "width90": float(np.mean([r["width90"] for r in mr])),
                    "brier": (float(np.mean([r["brier"] for r in mr])) if all(r["brier"] is not None for r in mr) else None),
                }
            # per-trajectory energy scores and wins/failures
            traj_ids = sorted({r["trajectory"] for r in mrows})
            for tid in traj_ids:
                t_rows_c = [r for r in mrows if r["trajectory"] == tid and r["model"] == "C"]
                t_rows_b = [r for r in mrows if r["trajectory"] == tid and r["model"] == "B"]
                if t_rows_c and t_rows_b:
                    es_c = float(np.mean([r["energy_score"] for r in t_rows_c]))
                    es_b = float(np.mean([r["energy_score"] for r in t_rows_b]))
                    gain = (es_b - es_c) / es_b if es_b else None
                    entry["trajectories"][str(tid)] = {"ES_C": es_c, "ES_B": es_b, "relative_gain": gain,
                                                       "C_beats_B": bool(es_c < es_b)}
            if "B" in entry["models"] and "C" in entry["models"]:
                eb = entry["models"]["B"]["energy_score"]
                ec = entry["models"]["C"]["energy_score"]
                entry["relative_gain_C_vs_B"] = (eb - ec) / eb if eb else None
                sealed_trajs = [v for v in entry["trajectories"].values()]
                entry["sealed_trajectory_wins"] = sum(1 for v in sealed_trajs if v["C_beats_B"])
                entry["sealed_trajectory_count"] = len(sealed_trajs)
                entry["failure_rate_any_advantage"] = (sum(1 for v in sealed_trajs if not v["C_beats_B"]) / len(sealed_trajs) if sealed_trajs else None)
                entry["failure_rate_gain_lt_5pct"] = (sum(1 for v in sealed_trajs if v["relative_gain"] < 0.05) / len(sealed_trajs) if sealed_trajs else None)
            out[w]["splits"][sp] = entry
    return out


def primary_decision(agg):
    a_sealed = agg.get("E01-A", {}).get("splits", {}).get("sealed_test", {})
    gain = a_sealed.get("relative_gain_C_vs_B")
    wins = a_sealed.get("sealed_trajectory_wins")
    n = a_sealed.get("sealed_trajectory_count")
    passed = bool(gain is not None and wins is not None and n == 8 and gain >= 0.05 and wins >= 6)
    neg = {}
    for w in ("NEG-NP", "NEG-NSI"):
        e = agg.get(w, {}).get("splits", {}).get("sealed_test", {})
        g = e.get("relative_gain_C_vs_B"); ww = e.get("sealed_trajectory_wins"); nn = e.get("sealed_trajectory_count")
        neg[w] = {
            "gain": g, "wins": ww, "n": nn,
            "stable_false_advantage": bool(g is not None and ww is not None and nn == 8 and g >= 0.05 and ww >= 6),
        }
    return {
        "primary_hypothesis": passed,
        "criterion": "E01-A sealed: gain>=0.05 and wins>=6/8",
        "E01-A": {"gain": gain, "wins": wins, "n": n},
        "negative_controls": neg,
    }


def validation_and_freeze(dataset, outdir: Path):
    outdir.mkdir(parents=True, exist_ok=True)
    (outdir / "dataset.json").write_text(json.dumps(jsonable(dataset), separators=(",", ":"), allow_nan=False), encoding="utf-8")
    dhash = dataset_digest(dataset)
    (outdir / "dataset.sha256").write_text(dhash + "\n", encoding="utf-8")
    frozen = {"schema": "REHO-E01-MODELS-v1", "prereg_sha256": PREREG_SHA256, "dataset_sha256": dhash, "worlds": {}}
    all_val_rows, all_val_trans = [], []
    model_details = {}
    for world in dataset["worlds"]:
        wid = world["params"]["id"]
        models, windows = models_for_world(world, fitted=None)
        model_details[wid] = models
        val_rows, val_trans = evaluate_split(world, windows, models, "validation")
        all_val_rows.extend(val_rows); all_val_trans.extend(val_trans)
    models_payload = jsonable(model_details)
    models_sha = sha256_bytes(canonical_json(models_payload))
    (outdir / "frozen_models.json").write_text(json.dumps(models_payload, indent=2, allow_nan=False), encoding="utf-8")
    val_agg = aggregate(all_val_rows, all_val_trans)
    (outdir / "validation_rows.json").write_text(json.dumps(jsonable(all_val_rows), indent=1), encoding="utf-8")
    (outdir / "validation_results.json").write_text(json.dumps(jsonable(val_agg), indent=2), encoding="utf-8")
    manifest = {
        "schema": "REHO-E01-FREEZE-v1",
        "prereg_sha256": PREREG_SHA256,
        "dataset_sha256": dhash,
        "models_sha256": models_sha,
        "selected_worlds": [w["params"]["id"] for w in dataset["worlds"]],
        "n_validation_origins": len(all_val_rows),
        "freeze_note": "All model parameters fitted on training only; validation used for finite/format checks; sealed test not evaluated before this manifest.",
        "code_file": "research/historical/reho_e01.py",
        "numpy_version": np.__version__, "python_version": platform.python_version(),
    }
    manifest_hash = sha256_bytes(canonical_json(manifest))
    manifest["manifest_sha256"] = manifest_hash
    (outdir / "freeze_manifest.json").write_text(json.dumps(manifest, indent=2), encoding="utf-8")
    return manifest


def sealed_test(dataset, outdir: Path):
    manifest = json.loads((outdir / "freeze_manifest.json").read_text(encoding="utf-8"))
    if manifest["prereg_sha256"] != PREREG_SHA256:
        raise ValueError("prereg hash mismatch")
    if dataset_digest(dataset) != manifest["dataset_sha256"]:
        raise ValueError("dataset hash mismatch")
    models_payload = json.loads((outdir / "frozen_models.json").read_text(encoding="utf-8"))
    if sha256_bytes(canonical_json(models_payload)) != manifest["models_sha256"]:
        raise ValueError("frozen models hash mismatch")
    all_rows, all_trans = [], []
    for world in dataset["worlds"]:
        wid = world["params"]["id"]
        models = models_payload[wid]
        _, windows = models_for_world(world, fitted=models)
        rows, trans = evaluate_split(world, windows, models, "sealed_test")
        all_rows.extend(rows); all_trans.extend(trans)
    # merge validation rows stored by develop for final aggregate
    val_rows_path = outdir / "validation_rows.json"
    val_rows = json.loads(val_rows_path.read_text(encoding="utf-8")) if val_rows_path.exists() else []
    agg = aggregate(val_rows + all_rows, all_trans)
    decision = primary_decision(agg)
    result = {
        "schema": "REHO-E01-RESULTS-v1",
        "prereg_sha256": PREREG_SHA256,
        "dataset_sha256": manifest["dataset_sha256"],
        "models_sha256": manifest["models_sha256"],
        "freeze_manifest_sha256": manifest["manifest_sha256"],
        "aggregate": agg,
        "primary_decision": decision,
        "validation_origin_rows": len(val_rows),
        "sealed_origin_rows": len(all_rows),
        "sealed_transition_rows": len(all_trans),
    }
    (outdir / "results.json").write_text(json.dumps(jsonable(result), indent=2, allow_nan=False), encoding="utf-8")
    (outdir / "sealed_rows.json").write_text(json.dumps(jsonable(all_rows), indent=1), encoding="utf-8")
    (outdir / "transition_rows_sealed.json").write_text(json.dumps(jsonable(all_trans), indent=1), encoding="utf-8")
    return result


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("stage", choices=("develop", "test", "show"))
    ap.add_argument("--outdir", type=Path, required=True)
    args = ap.parse_args()
    start = time.perf_counter()
    if args.stage == "develop":
        dataset = generate_dataset()
        manifest = validation_and_freeze(dataset, args.outdir)
        print(json.dumps({"stage": "develop", "dataset_sha256": manifest["dataset_sha256"],
                          "models_sha256": manifest["models_sha256"],
                          "freeze_manifest_sha256": manifest["manifest_sha256"],
                          "seconds": time.perf_counter() - start}))
    elif args.stage == "test":
        dataset = generate_dataset()
        result = sealed_test(dataset, args.outdir)
        print(json.dumps({"stage": "test", "primary_hypothesis": result["primary_decision"]["primary_hypothesis"],
                          "primary": result["primary_decision"], "seconds": time.perf_counter() - start}, indent=2))
    else:
        p = args.outdir / "results.json"
        print(p.read_text(encoding="utf-8") if p.exists() else "no results yet")


if __name__ == "__main__":
    main()
