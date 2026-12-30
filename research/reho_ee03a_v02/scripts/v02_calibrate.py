#!/usr/bin/env python3
"""EE03-A v0.2 target-domain calibration C0..C5 with prior correction and natural sampling."""
from __future__ import annotations
import json, pathlib, sys
import numpy as np
import pandas as pd
from sklearn.linear_model import LogisticRegression
HERE = pathlib.Path(__file__).resolve().parent; ROOT = HERE.parent; sys.path.insert(0, str(HERE)); import v02_core as c
import ee03a_common as ee


def logit(p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); return np.log(p / (1 - p))

def sigmoid(z):
    z = np.clip(np.asarray(z, float), -700, 700); return 1.0 / (1.0 + np.exp(-z))

def fit_platt(p, y, weights=None, C=1.0):
    y = np.asarray(y, int); p = np.asarray(p, float); X = logit(p).reshape(-1, 1)
    if len(y) < 4 or int(y.sum()) < 2 or int((1 - y).sum()) < 2:
        return None
    clf = LogisticRegression(C=C, solver="lbfgs", max_iter=2000, random_state=20270415)
    clf.fit(X, y, sample_weight=weights)
    return clf

def apply_platt(clf, p):
    if clf is None: return None
    return clf.predict_proba(logit(p).reshape(-1, 1))[:, 1]

def select_threshold(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]
    pos = int(ys.sum()); neg = len(ys) - pos
    if pos == 0 or neg == 0: return float(np.max(ps) + 1e-9)
    cs = np.cumsum(ys); counts = np.arange(1, len(ps) + 1); valid = np.ones(len(ps), dtype=bool); valid[:-1] = ps[:-1] != ps[1:]
    ok = valid & (((counts - cs) / neg) <= budget)
    if not ok.any(): return float(np.max(ps) + 1e-9)
    cand = np.flatnonzero(ok); rec = cs / pos; return float(ps[cand[np.argmax(rec[cand])]])

def ap(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]
    total = int(ys.sum()); tp = fp = 0; out = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); n = j - i + 1; tp += t; fp += n - t; out += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(out)

def brier(y, p): return float(np.mean((p - y) ** 2))
def logloss(y, p):
    p = np.clip(p, 1e-12, 1 - 1e-12); return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))


def main():
    out = ROOT / "results"; sizes = [16, 64, 256, 1024]; seeds = [20270415, 20270416, 20270417, 20270418]
    dev = pd.read_csv(out / "predictions_dev_S03_ee03a_v02.csv"); seal = pd.read_csv(out / "predictions_ee03a_S03.csv")
    ydev = dev.label.to_numpy(int); yseal = seal.label.to_numpy(int); pi_target = float(ydev.mean())
    rows = []; pred_store = []
    for src in ["S01", "S02"]:
        p_dev = dev[f"R4_C1_{src}"].to_numpy(float); p_seal = seal[f"R4_C1_{src}"].to_numpy(float)
        pos_all = np.flatnonzero(ydev == 1); neg_all = np.flatnonzero(ydev == 0)
        for seed in seeds:
            rng = np.random.default_rng(seed)
            for N in sizes:
                # balanced attempt: positives up to N/2; remaining labels negatives; exact counts recorded
                pos_take = min(N // 2, len(pos_all)); neg_take = N - pos_take
                pos_idx = rng.choice(pos_all, size=pos_take, replace=False) if pos_take else np.array([], dtype=int)
                neg_idx = rng.choice(neg_all, size=min(neg_take, len(neg_all)), replace=False) if neg_take else np.array([], dtype=int)
                b_idx = np.concatenate([pos_idx, neg_idx]).astype(int); np.random.default_rng(seed).shuffle(b_idx)
                yb = ydev[b_idx]; pb = p_dev[b_idx]; pi_sample = float(yb.mean()) if len(yb) else 0.0
                nat_idx = rng.choice(len(ydev), size=N, replace=False) if N <= len(ydev) else np.array([], dtype=int)
                ynat = ydev[nat_idx]; pnat = p_dev[nat_idx]
                # C0
                preds = {"C0": (p_dev, p_seal)}
                # C1 balanced Platt
                clf = fit_platt(pb, yb)
                preds["C1"] = (apply_platt(clf, p_dev), apply_platt(clf, p_seal)) if clf is not None else (None, None)
                # C2 natural
                clf2 = fit_platt(pnat, ynat) if len(ynat) else None
                preds["C2"] = (apply_platt(clf2, p_dev), apply_platt(clf2, p_seal)) if clf2 is not None else (None, None)
                # C3 balanced + inverse-probability weights
                if clf is not None:
                    e = 1e-12; w = np.where(yb == 1, pi_target / max(pi_sample, e), (1 - pi_target) / max(1 - pi_sample, e))
                    clf3 = fit_platt(pb, yb, weights=w)
                    preds["C3"] = (apply_platt(clf3, p_dev), apply_platt(clf3, p_seal)) if clf3 is not None else (None, None)
                else: preds["C3"] = (None, None)
                # C4 balanced Platt + prior logit offset (primary formula)
                if clf is not None:
                    preds["C4"] = (c.prior_correct_logit(preds["C1"][0], pi_target, pi_sample), c.prior_correct_logit(preds["C1"][1], pi_target, pi_sample))
                else: preds["C4"] = (None, None)
                # C5 target base-rate constant
                preds["C5"] = (np.full(len(ydev), pi_target), np.full(len(yseal), pi_target))
                for grp, (pdv, psl) in preds.items():
                    status = "OK" if pdv is not None and psl is not None else "UNKNOWN"
                    rec = {"source": src, "seed": seed, "labels": N, "group": grp, "status": status,
                           "n_requested": N, "n_balanced": int(len(b_idx)), "balanced_pos": int(yb.sum()), "balanced_pi_sample": pi_sample,
                           "n_natural": int(len(nat_idx)), "natural_pos": int(ynat.sum()) if len(ynat) else 0,
                           "pi_target_dev": pi_target, "prob_mean": float(np.mean(psl)) if psl is not None else None,
                           "prob_sd": float(np.std(psl)) if psl is not None else None, "prob_min": float(np.min(psl)) if psl is not None else None,
                           "prob_max": float(np.max(psl)) if psl is not None else None}
                    if status == "OK":
                        thr = select_threshold(ydev, pdv, .05); al = psl >= thr; pos = max(int(yseal.sum()), 1); neg = max(len(yseal) - int(yseal.sum()), 1)
                        rec.update({"threshold_dev": thr, "brier": brier(yseal, psl), "log_loss": logloss(yseal, psl), "pr_auc": ap(yseal, psl),
                                    "recall": float(np.sum(al & (yseal == 1)) / pos), "fpr": float(np.sum(al & (yseal == 0)) / neg),
                                    "base_rate_sealed": float(yseal.mean())})
                    rows.append(rec)
                    if N == 1024 and seed == 20270415:
                        pred_store.append(pd.DataFrame({"source": src, "seed": seed, "labels": N, "group": grp, "label": yseal,
                                                        "p_source": p_seal, "p_calibrated": psl if psl is not None else np.nan}))
    pd.DataFrame(rows).to_csv(out / "calibration_groups_ee03a_v02.csv", index=False)
    pd.concat(pred_store, ignore_index=True).to_csv(out / "calibration_predictions_1024_primary_ee03a_v02.csv", index=False)
    print(json.dumps({"pi_target_dev": pi_target, "rows": len(rows), "unknown": int(sum(1 for r in rows if r["status"] == "UNKNOWN"))}, indent=2))


if __name__ == "__main__": main()
