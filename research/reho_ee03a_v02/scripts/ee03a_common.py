"""Shared utilities for Reho Extreme Events v0.1 (EE00/EE01)."""
from __future__ import annotations
import argparse, hashlib, json, math, os, pathlib, sys, time
from typing import Any
import numpy as np
import yaml

ROOT = pathlib.Path(__file__).resolve().parents[1]  # ee03a/
SYSTEM_CODES = {"S01": 1, "S02": 2, "S03": 3}
SPLIT_CODES = {"train": 0, "valid": 1, "sealed": 2, "tune": 3, "calib": 4, "calibration": 4, "dev": 5, "reference": 6}


def load_config(path: str | pathlib.Path) -> dict:
    with open(path, "r", encoding="utf-8") as f:
        return yaml.safe_load(f)


def sha256_file(p: str | pathlib.Path) -> str:
    h = hashlib.sha256()
    with open(p, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def write_json(p: str | pathlib.Path, obj: Any):
    p = pathlib.Path(p); p.parent.mkdir(parents=True, exist_ok=True)
    def conv(x):
        if isinstance(x, np.ndarray):
            return x.tolist()
        if isinstance(x, (np.floating, np.integer)):
            return x.item()
        if isinstance(x, dict):
            return {str(k): conv(v) for k, v in x.items()}
        if isinstance(x, (list, tuple)):
            return [conv(v) for v in x]
        if isinstance(x, float) and (math.isnan(x) or math.isinf(x)):
            return None
        return x
    p.write_text(json.dumps(conv(obj), indent=2, allow_nan=False), encoding="utf-8")


def rng_for(seed: int, *tags: int):
    return np.random.default_rng(np.random.SeedSequence([int(seed), *[int(t) for t in tags]]))


# ---------------------------------------------------------------------------
# dynamical systems (RK4, vectorized over trajectories)
# ---------------------------------------------------------------------------
def init_states(cfg: dict, system: str, n: int, seed: int, split_code: int, indices=None):
    sysc = cfg["systems"][system]
    init = sysc["init"]
    dim = 3 if system == "S01" else (2 if system == "S02" else int(sysc["params"]["N"]))
    if indices is None:
        indices = list(range(n))
    out = np.empty((len(indices), dim), dtype=float)
    for j, idx in enumerate(indices):
        r = rng_for(seed, SYSTEM_CODES[system], split_code, idx)
        if system == "S03":
            mean = float(np.mean(init["mean"])); sd = float(np.mean(init["std"]))
            out[j] = mean + sd * r.standard_normal(dim)
        else:
            mean = np.asarray(init["mean"], dtype=float); sd = np.asarray(init["std"], dtype=float)
            out[j] = mean + sd * r.standard_normal(dim)
    return out


def rhs(state: np.ndarray, t: float, system: str, params: dict) -> np.ndarray:
    if system == "S01":
        x, y, z = state[:, 0], state[:, 1], state[:, 2]
        return np.stack([params["sigma"] * (y - x),
                         x * (params["rho"] - z) - y,
                         x * y - params["beta"] * z], axis=1)
    if system == "S02":
        x, v = state[:, 0], state[:, 1]
        return np.stack([v,
                         -params["delta"] * v - params["alpha"] * x
                         - params["beta"] * x ** 3 + params["gamma"] * math.cos(params["omega"] * t)], axis=1)
    if system == "S03":
        # dx_i/dt = (x_{i+1} - x_{i-2}) x_{i-1} - x_i + F, cyclic
        xp1 = np.roll(state, -1, axis=1)
        xm1 = np.roll(state, 1, axis=1)
        xm2 = np.roll(state, 2, axis=1)
        return (xp1 - xm2) * xm1 - state + float(params["F"])
    raise ValueError(system)


def rk4_step(state: np.ndarray, t: float, dt: float, system: str, params: dict) -> np.ndarray:
    k1 = rhs(state, t, system, params)
    k2 = rhs(state + 0.5 * dt * k1, t + 0.5 * dt, system, params)
    k3 = rhs(state + 0.5 * dt * k2, t + 0.5 * dt, system, params)
    k4 = rhs(state + dt * k3, t + dt, system, params)
    return state + (dt / 6.0) * (k1 + 2 * k2 + 2 * k3 + k4)


def observable_from_state(system: str, state: np.ndarray):
    if system == "S01":
        return state[:, 2].copy(), None
    if system == "S02":
        return np.abs(state[:, 0]).copy(), None
    if system == "S03":
        energy = np.mean(state ** 2, axis=1)
        return energy, state[:, 1].copy()  # local observable x_1
    raise ValueError(system)


def simulate_split(cfg: dict, system: str, n: int, split_code: int, seed: int | None = None,
                   indices=None, dt_override: float | None = None):
    seed = int(cfg["seed"] if seed is None else seed)
    sysc = cfg["systems"][system]
    dt = float(sysc["dt"] if dt_override is None else dt_override)
    burn = int(round(sysc["burn_in_steps"] * (float(sysc["dt"]) / dt))) if dt_override else int(sysc["burn_in_steps"])
    n_obs = int(sysc["n_obs"])
    state = init_states(cfg, system, n, seed, split_code, indices)
    params = {k: float(v) if not isinstance(v, str) else v for k, v in sysc["params"].items()}
    ntraj = state.shape[0]
    obs = np.empty((ntraj, n_obs), dtype=float)
    local = np.empty_like(obs) if system == "S03" else None
    t = 0.0
    for step in range(burn + n_obs):
        state = rk4_step(state, t, dt, system, params)
        t += dt
        if step >= burn:
            o, loc = observable_from_state(system, state)
            obs[:, step - burn] = o
            if local is not None:
                local[:, step - burn] = loc
    return obs, local, init_states(cfg, system, n, seed, split_code, indices)


# ---------------------------------------------------------------------------
# event/table utilities
# ---------------------------------------------------------------------------
def count_event_processes(y: np.ndarray, u: float, gap: int = 16):
    """Count distinct supra-threshold processes; exceedances separated by < gap merge."""
    counts = []
    for row in y:
        idx = np.flatnonzero(row > u)
        if len(idx) == 0:
            counts.append(0); continue
        groups = 1
        for a, b in zip(idx[:-1], idx[1:]):
            if int(b - a) > gap:
                groups += 1
        counts.append(groups)
    return {"processes": int(sum(counts)), "trajectories_with_event": int(sum(1 for c in counts if c > 0)),
            "per_trajectory": counts}


def thresholds_from_y(y: np.ndarray, quantiles=(0.95, 0.99)):
    vals = np.asarray(y, dtype=float).ravel()
    return {f"q{int(round(q*100)):02d}": float(np.quantile(vals, q)) for q in quantiles} | {"scale": float(np.std(vals))}


def evaluation_origins(y: np.ndarray, u: float, L: int, h: int, exclude_current: bool = True):
    """Return origins (trajectory, start, label, current) for all non-overlap future windows."""
    T = y.shape[1]
    starts = list(range(L, T - h + 1, h))  # future windows [start, start+h) non-overlapping
    rows = []
    for ti in range(y.shape[0]):
        for start in starts:
            current = float(y[ti, start - 1])
            fut = y[ti, start:start + h]
            label = int(np.max(fut) > u)
            eligible = (not exclude_current) or (current <= u)
            rows.append({"trajectory": ti, "start": int(start), "current": current, "label": label, "eligible": int(eligible),
                         "future_max": float(np.max(fut))})
    return rows


def primary_eval_table(cfg: dict, system: str, y: np.ndarray, u: float):
    from collections import Counter
    L = int(cfg["evaluation"]["primary"]["context_length"]); h = int(cfg["evaluation"]["primary"]["horizon"])
    rows = evaluation_origins(y, u, L, h, bool(cfg["evaluation"]["exclude_current_extreme"]))
    elig = [r for r in rows if r["eligible"]]
    return {"L": L, "h": h, "n_origins_all": len(rows), "n_origins_eligible": len(elig),
            "n_events_eligible": int(sum(r["label"] for r in elig)),
            "event_rate_eligible": float(np.mean([r["label"] for r in elig])) if elig else None,
            "n_event_trajectories_eligible": int(len({r["trajectory"] for r in elig if r["label"] == 1})),
            "origins": rows}


# ---------------------------------------------------------------------------
# metrics
# ---------------------------------------------------------------------------
def brier(y, p):
    y = np.asarray(y, float); p = np.asarray(p, float)
    return float(np.mean((p - y) ** 2))


def log_loss(y, p, eps=1e-12):
    y = np.asarray(y, float); p = np.clip(np.asarray(p, float), eps, 1 - eps)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))


def pr_auc(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float)
    if y.sum() == 0 or y.sum() == len(y):
        return None
    order = np.argsort(-p, kind="mergesort")
    y = y[order]; p = p[order]
    # average precision with tie handling (conservative: grouped equal scores)
    total_pos = int(y.sum()); tp = 0; fp = 0; prev = None; ap = 0.0; last_idx = 0
    i = 0
    while i < len(y):
        j = i
        while j + 1 < len(y) and p[j + 1] == p[i]:
            j += 1
        tp_grp = int(y[i:j + 1].sum()); fp_grp = (j - i + 1) - tp_grp
        tp += tp_grp; fp += fp_grp
        rec = tp / total_pos; prec = tp / (tp + fp)
        ap += prec * (tp_grp / total_pos)
        i = j + 1
    return float(ap)


def recall_at_fpr(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float)
    if y.sum() == 0:
        return None
    order = np.argsort(-p, kind="mergesort")
    ys = y[order]; ps = p[order]
    # choose threshold to keep FPR <= budget assuming all scores accepted down to threshold; ties handled at accepted threshold
    pos = int(y.sum()); neg = len(y) - pos
    best = 0.0
    for i in range(len(ys)):
        if i + 1 < len(ys) and ps[i + 1] == ps[i]:
            continue
        tp = int(ys[:i + 1].sum()); fp = (i + 1) - tp
        if neg > 0 and fp / neg <= budget:
            best = max(best, tp / pos)
    return float(best)


def pinball(y, qpred, q):
    y = np.asarray(y, float); qpred = np.asarray(qpred, float)
    e = y - qpred
    return float(np.mean(np.maximum(q * e, (q - 1) * e)))


def cluster_bootstrap_indices(trajectory_ids, seed, n_boot=1000):
    trajectory_ids = np.asarray(trajectory_ids)
    uniq = np.unique(trajectory_ids)
    rng = np.random.default_rng(seed)
    out = []
    for _ in range(n_boot):
        pick = rng.choice(uniq, size=len(uniq), replace=True)
        out.append(np.concatenate([np.flatnonzero(trajectory_ids == u) for u in pick]))
    return out, uniq


# ---------------------------------------------------------------------------
# file helpers
# ---------------------------------------------------------------------------
def dataset_path(cfg: dict, system: str) -> pathlib.Path:
    return ROOT / cfg["paths"]["data"] / f"{system}.npz"


def results_path(cfg: dict) -> pathlib.Path:
    return ROOT / cfg["paths"]["results"]


def ensure_dirs(cfg: dict):
    for k in ("data", "results", "figures"):
        (ROOT / cfg["paths"][k]).mkdir(parents=True, exist_ok=True)


def relpath(p):
    try:
        return str(pathlib.Path(p).resolve().relative_to(ROOT.resolve()))
    except Exception:
        return str(p)
