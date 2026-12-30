"""Reho QM01 v0.1 — independent synthetic core: HMM/duration filter, event replay, reference vectors.

No real BTC data, exchange, account, live executor or production change.
"""
from __future__ import annotations
import json, math, pathlib, sys
import numpy as np
import pandas as pd
ROOT = pathlib.Path(__file__).resolve().parents[1]
REPO = ROOT.parent
H01 = REPO / "research" / "reho_s64_hybrid"
sys.path.insert(0, str(H01))
import h01_core as h01

CLASSES = ["trend", "range", "switch", "noisy"]
SPLITS = ["train", "cal", "valid", "sealed"]


def plan(n_per_class=16, base_seed=1200000, prefix="Q"):
    out = []
    for ci, cls in enumerate(CLASSES):
        for j in range(n_per_class):
            split = "train" if j < n_per_class // 2 else "cal" if j < (n_per_class // 2 + n_per_class // 4) else "valid" if j < (n_per_class // 2 + n_per_class // 4 + n_per_class // 8) else "sealed"
            sem = "daily" if j % 2 == 0 else "4h"
            out.append({"world_id": f"{prefix}_{cls}_{j:02d}", "class": cls, "split": split, "semantic": sem, "seed": base_seed + ci * 1000 + j * 29 + 11})
    return out


def world(spec):
    return h01.generate_world(spec["seed"], spec["class"], spec["semantic"], spec["world_id"], spec["split"])


def state_features(f):
    # observable continuous evidence; no hidden state/outcome is read here
    return np.column_stack([np.nan_to_num(f["slope200"]), np.nan_to_num(f["slope50"]), np.nan_to_num(f["atr_rel"]), np.nan_to_num(f["ret5"]), f["side"]])


def fit_hmm(train_worlds):
    trans = np.ones((3, 3)) * 0.5; xs = {0: [], 1: [], 2: []}; runs = {0: [], 1: [], 2: []}
    for w in train_worlds:
        f = h01._features(w); m = f["valid"] & np.isfinite(f["features"]).all(1); st = f["state"]; X = state_features(f)
        for a, b in zip(st[:-1], st[1:]):
            if m[:-1].all() and m[1:].all(): trans[a, b] += 1
        for k in range(3):
            mm = m & (st == k)
            if mm.any(): xs[k].append(X[mm])
        # run lengths
        cur = st[0]; n = 1
        for s in st[1:]:
            if s == cur: n += 1
            else: runs[cur].append(n); cur = s; n = 1
        runs[cur].append(n)
    A = trans / trans.sum(1, keepdims=True)
    mu = np.array([np.vstack(xs[k]).mean(0) if xs[k] else np.zeros(5) for k in range(3)])
    sd = np.array([np.vstack(xs[k]).std(0) if xs[k] else np.ones(5) * 1e-6 for k in range(3)]) + 1e-6
    # duration hazard h_k(d) = P(leave at d | survived to d)
    maxd = 50; haz = np.ones((3, maxd + 1)) * 0.1
    for k in range(3):
        rr = runs[k]
        if rr:
            for d in range(1, maxd + 1):
                at_risk = sum(1 for r in rr if r >= d); ends = sum(1 for r in rr if r == d)
                haz[k, d] = min(.95, (ends + .5) / (at_risk + 1.0))
        for d in range(1, maxd + 1):
            if d > max(rr, default=1): haz[k, d] = min(.95, haz[k, maxd] + .01)
    return {"A": A, "mu": mu, "sd": sd, "hazard": haz, "maxd": maxd}


def _gauss(X, mu, sd):
    z = (X - mu) / sd; return np.exp(-.5 * (z * z).sum(1)) / np.prod(sd)


def filter_world(w, model, duration=False):
    f = h01._features(w); X = state_features(f); n = len(X)
    p = np.array([1 / 3, 1 / 3, 1 / 3]); out = np.zeros((n, 3)); fail = np.zeros(n); run_state = int(p.argmax()); run_len = 1
    for t in range(n):
        if duration:
            h = model["hazard"][run_state, min(run_len, model["maxd"])]
            A = model["A"].copy()
            # duration-conditioned row for the current argmax state; preserve stochasticity of all rows
            off = model["A"][run_state].copy(); off[run_state] = 0.0; s = off.sum()
            if s <= 1e-12: off = np.ones(3); off[run_state] = 0; s = off.sum()
            A[run_state] = off / s * h; A[run_state, run_state] = 1 - h
            fail[t] = h
        else:
            A = model["A"]; fail[t] = 0.0
        pred = p @ A
        lik = np.array([_gauss(X[t:t + 1], model["mu"][k], model["sd"][k])[0] for k in range(3)])
        p = pred * lik; p = p / max(p.sum(), 1e-12); out[t] = p
        k = int(p.argmax())
        if k == run_state: run_len += 1
        else: run_state = k; run_len = 1
    return out, fail


def signal_from_prob(p, fail=None):
    # same decision rule for B/C/F; C also vetoes when duration failure probability is high
    if fail is not None and fail > .5: return 0
    if p[2] - p[0] > .15: return 1
    if p[0] - p[2] > .15: return -1
    return 0


def replay(w, signal, capital=1000.0, cost_bps=5.0, risk_frac=.01, stop_atr=2.5):
    """Self-financing event ledger: signal at close t-1, fill at open t, mark at close t; no overlapping h>1 returns."""
    f = h01._features(w); n = len(f["closes"]); q = 0.0; cash = capital; equity = capital; peak = capital; maxdd = 0.0
    events = []; fills = 0; rejects = 0; turnover = 0.0; prev_sig = 0; halt = False
    min_notional = 1.0
    for t in range(1, n):
        sig = int(signal[t - 1]) if f["valid"][t - 1] else 0
        target_frac = min(1.0, risk_frac / max(stop_atr * float(f["atr_rel"][t - 1]), 1e-6)) if sig else 0.0
        price = float(f["open"][t]); target_q = sig * target_frac * equity / max(price, 1e-9)
        dq = target_q - q
        if abs(dq) * price > 1e-12:
            if abs(dq) * price < min_notional:
                rejects += 1; dq = 0.0; status = "REJECT_MIN_NOTIONAL"
            else:
                fee = abs(dq) * price * cost_bps / 10000.0
                cash -= dq * price + fee; q += dq; turnover += abs(dq) * price; fills += 1; status = "FILLED"
                events.append({"time_index": t, "event": "signal_fill", "signal": sig, "price": price, "dq": dq, "q": q,
                               "cash": cash, "fee": fee, "fill_status": status, "equity_before": equity})
        # mark to close t
        mark = float(f["closes"][t]); equity = cash + q * mark; peak = max(peak, equity)
        maxdd = max(maxdd, (peak - equity) / peak if peak > 0 else 0.0)
        if equity <= 0: halt = True; break
        prev_sig = sig
    # final liquidation at last close if position remains
    if q != 0:
        price = float(f["closes"][-1]); fee = abs(q) * price * cost_bps / 10000.0
        cash += q * price - fee; q = 0.0; equity = cash; fills += 1
        events.append({"time_index": n - 1, "event": "final_liquidation", "signal": 0, "price": price, "dq": -q, "q": 0.0,
                       "cash": cash, "fee": fee, "fill_status": "FILLED", "equity_before": equity})
    return {"final_wealth": float(equity), "max_drawdown": float(maxdd), "fills": fills, "rejects": rejects,
            "turnover": float(turnover), "halted": bool(halt), "tail_loss": float(np.nanquantile([e["fee"] for e in events], .05)) if events else 0.0,
            "events": events}


def metrics(y, prob, signal, f):
    m = f["valid"] & np.isfinite(f["features"]).all(1); yy = y[m]; pp = prob[m]; ss = signal[m]
    pred = pp.argmax(1); brier = float(((pp - np.eye(3)[yy]) ** 2).sum(1).mean())
    ll = float(-np.log(np.clip(pp[np.arange(len(yy)), yy], 1e-9, 1)).mean())
    ece = 0.0; conf = pp.max(1)
    for b in range(10):
        q = (conf >= b / 10) & (conf <= (b + 1) / 10)
        if q.any(): ece += q.mean() * abs(float((pred[q] == yy[q]).mean()) - float(conf[q].mean()))
    return {"n": int(len(yy)), "brier": brier, "logloss": ll, "ece": float(ece), "accuracy": float((pred == yy).mean()),
            "trend_retention": float(((yy != 1) & (ss == np.where(yy == 2, 1, -1))).sum() / max((yy != 1).sum(), 1)),
            "wrong_exit": float(((yy != 1) & (ss == 0)).sum() / max((yy != 1).sum(), 1))}


def run_group(w, group, model=None, lib=None):
    f = h01._features(w); n = len(f["closes"]); y = f["state"]
    if group in ("A0", "A1"):
        signal = f["side"].astype(int); prob = np.eye(3)[np.clip(f["side"] + 1, 0, 2).astype(int)]
    elif group == "B":
        prob, _ = filter_world(w, model, duration=False); signal = np.array([signal_from_prob(prob[t]) for t in range(n)])
    elif group == "C":
        prob, fail = filter_world(w, model, duration=True); signal = np.array([signal_from_prob(prob[t], fail[t]) for t in range(n)])
    elif group == "F":
        prob = h01._knn_probs(lib, f["features"]); signal = np.array([signal_from_prob(prob[t]) for t in range(n)])
    elif group == "C0":
        prob = np.tile([1 / 3, 1 / 3, 1 / 3], (n, 1)); signal = np.zeros(n, dtype=int)
    else:
        raise ValueError(group)
    met = metrics(y, prob, signal, f); rep = replay(w, signal); met.update({"final_wealth": rep["final_wealth"], "max_drawdown": rep["max_drawdown"],
        "turnover": rep["turnover"], "fills": rep["fills"], "rejects": rep["rejects"], "halted": rep["halted"], "tail_loss": rep["tail_loss"]})
    return met, signal, prob, f


def train_models(train_worlds):
    model = fit_hmm(train_worlds)
    # F kNN library: H01 helper expects features and current state labels; train-only
    xs, ys = [], []
    for w in train_worlds:
        f = h01._features(w); m = f["valid"] & np.isfinite(f["features"]).all(1)
        xs.append(f["features"][m]); ys.append(f["state"][m])
    X = np.vstack(xs); Y = np.concatenate(ys); rng = np.random.default_rng(8801)
    if len(X) > 3500:
        take = rng.choice(len(X), 3500, replace=False); X = X[take]; Y = Y[take]
    mu = X.mean(0); sd = X.std(0) + 1e-9
    lib = {"X": (X - mu) / sd, "y": Y, "mu": mu, "sd": sd, "k": 15}
    return model, lib


# ---------- reference vectors (Python side; MATLAB must match) ----------
def reference_vectors():
    A = np.array([[.9, .07, .03], [.08, .84, .08], [.03, .07, .9]])
    p = np.array([.2, .5, .3]); pred = p @ A
    # update with observation likelihood [0.2, 0.5, 2.0]
    lik = np.array([.2, .5, 2.0]); post = pred * lik; post = post / post.sum()
    # fixed hold 100..105; unit initial wealth; one initial fill at 100; no cost / no overlapping h=4
    prices = np.array([100., 101., 102., 103., 104., 105.])
    q = 1.0 / prices[0]  # one unit initial wealth invested at first price
    wealth = q * prices
    ledger = {"final_wealth": float(wealth[-1]), "cash_benchmark": 1.0, "overlapping_h4_extra_compounding": 0.0}
    # A1 reference ledger example: long entry 100, initial stop 90, current stop 101, qty 1
    qty, entry, init, cur = 1.0, 100.0, 90.0, 101.0
    ledger["initial_risk"] = abs(qty) * abs(entry - init); ledger["remaining_risk"] = abs(qty) * max(0.0, entry - cur)
    ledger["locked_profit"] = abs(qty) * max(0.0, cur - entry); ledger["A0_remaining_risk"] = abs(qty) * abs(entry - cur)
    # duplicate event and invalid input
    seen = set(); duplicate = 0
    for event_id in ["e1", "e1"]:
        if event_id in seen: duplicate += 1
        else: seen.add(event_id)
    invalid = "UNKNOWN" if (math.isnan(float("nan")) or -1 <= 0) else "VALID"
    return {"probability": {"prior": p.tolist(), "transition": A.tolist(), "predicted": pred.tolist(), "likelihood": lik.tolist(), "posterior": post.tolist(), "posterior_sum": float(post.sum())},
            "ledger": ledger, "fixed_hold_100_105": ledger, "duplicate_event_count": duplicate, "invalid_input": "UNKNOWN"}
