"""EE03-A v0.2 causal selection and prior-correction primitives (fixed + legacy audit)."""
from __future__ import annotations
import numpy as np

def legacy_u1_select(p, budget_fraction=0.20):
    """v0.1 bug: conf=-|p-.5|; argpartition lowest conf selects the MOST confident rows."""
    p = np.asarray(p, float); k = int(np.ceil(budget_fraction * len(p)))
    conf = -np.abs(p - 0.5)
    return np.argpartition(conf, k - 1)[:k]

def legacy_u2_select(unc, budget_fraction=0.20):
    """v0.1 bug: select the LOWEST uncertainty rows (global ranking)."""
    unc = np.asarray(unc, float); k = int(np.ceil(budget_fraction * len(unc)))
    return np.argpartition(unc, k - 1)[:k]

def select_top(score, budget_fraction=0.20):
    score = np.asarray(score, float); k = int(np.ceil(budget_fraction * len(score)))
    return np.argpartition(-score, k - 1)[:k]

def causal_select(score, threshold, budget_fraction=0.20):
    """Process rows in the given chronological order; never use future rows or future ranking."""
    score = np.asarray(score, float); n = len(score); cap = int(np.floor(budget_fraction * n))
    flags = np.zeros(n, dtype=bool); used = 0
    for i in range(n):
        if used < cap and score[i] >= threshold:
            flags[i] = True; used += 1
    return flags, used

def causal_random_select(rng, n, threshold=0.80, budget_fraction=0.20):
    score = rng.random(n); flags, used = causal_select(score, threshold, budget_fraction)
    return flags, used, score

def prior_offset(pi_target, pi_sample):
    """C4 offset: logit(pi_target)-logit(pi_sample)."""
    e = 1e-12
    pi_target = float(np.clip(pi_target, e, 1 - e)); pi_sample = float(np.clip(pi_sample, e, 1 - e))
    return float(np.log(pi_target / (1 - pi_target)) - np.log(pi_sample / (1 - pi_sample)))

def prior_correct_logit(p, pi_target, pi_sample):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); logit = np.log(p / (1 - p)) + prior_offset(pi_target, pi_sample)
    return 1.0 / (1.0 + np.exp(-np.clip(logit, -700, 700)))

def causal_brier_compare(y, p_fixed, p_ref, trajectory, seed=20270402, nboot=2000):
    """Trajectory-cluster paired bootstrap for relative Brier skill of fixed vs ref."""
    y = np.asarray(y, float); p_fixed = np.asarray(p_fixed, float); p_ref = np.asarray(p_ref, float); tr = np.asarray(trajectory)
    u = np.unique(tr); sm = np.empty(len(u)); sr = np.empty(len(u)); nn = np.empty(len(u))
    for i, t in enumerate(u):
        m = tr == t; nn[i] = m.sum(); sm[i] = np.sum((p_fixed[m] - y[m]) ** 2); sr[i] = np.sum((p_ref[m] - y[m]) ** 2)
    rng = np.random.default_rng(seed); bs = []
    for _ in range(nboot):
        q = rng.integers(0, len(u), len(u)); bs.append(1 - sm[q].sum() / nn[q].sum() / (sr[q].sum() / nn[q].sum()))
    return {"point": float(1 - sm.sum() / sr.sum()), "ci_low": float(np.quantile(bs, .025)), "ci_high": float(np.quantile(bs, .975))}
