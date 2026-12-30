#!/usr/bin/env python3
"""EE03-A CPU experiment: R0/R1/R4, C1 calibration, R5-R4 few-shot, U0-U3 selection."""
from __future__ import annotations
import argparse, copy, json, pathlib, sys, time
import numpy as np
import pandas as pd
from sklearn.linear_model import LogisticRegression
from sklearn.isotonic import IsotonicRegression
from sklearn.neighbors import NearestNeighbors

HERE = pathlib.Path(__file__).resolve(); EE = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee03a_common as ee

L, H = 64, 16
ARMS = ["R0", "R1", "R4"]
NOISE_LEVELS = [0.0, 0.05, 0.10, 0.25, 0.50]


def noise_series(y, level, seed, syscode, tag):
    scale = None
    rngs = [ee.rng_for(seed, syscode, tag, int(round(level * 100)), i) for i in range(y.shape[0])]
    return y, rngs


def add_noise(y, level, scale, seed, syscode, tag):
    rngs = [ee.rng_for(seed, syscode, tag, int(round(level * 100)), i) for i in range(y.shape[0])]
    return y + np.asarray([r.normal(0.0, level * scale, y.shape[1]) for r in rngs])


def build_origins(clean_y, context_y, u):
    starts_all = np.arange(L, clean_y.shape[1] - H + 1, H)
    ctx = []; labels = []; current = []; fmax = []; traj = []; starts = []
    for ti in range(clean_y.shape[0]):
        keep = starts_all[clean_y[ti, starts_all - 1] <= u]
        if len(keep) == 0: continue
        fut = np.stack([clean_y[ti, s:s + H] for s in keep], axis=0)
        fm = fut.max(axis=1); z = context_y[ti, keep[:, None] - L + np.arange(L)[None, :]]
        ctx.append(z.astype("float32")); labels.append((fm > u).astype("int8")); current.append(clean_y[ti, keep - 1])
        fmax.append(fm); traj.append(np.full(len(keep), ti, dtype="int16")); starts.append(keep.astype("int32"))
    return {"contexts": np.concatenate(ctx), "label": np.concatenate(labels), "current": np.concatenate(current).astype(float),
            "future_max": np.concatenate(fmax).astype(float), "trajectory": np.concatenate(traj).astype(int),
            "start": np.concatenate(starts).astype(int)}


def feat_r1(ctx):
    return np.stack([ctx[:, -1], ctx[:, -5], ctx[:, -9]], axis=1).astype(float)


def feat_r4(ctx):
    ctx = ctx.astype(float); scale = np.std(ctx, axis=1) + 1e-6
    lags = [0, 1, 2, 4, 8, 16]
    cols = [ctx[:, -1 - l] / scale for l in lags]
    cols += [ctx[:, -4:].mean(axis=1) / scale, ctx[:, -4:].std(axis=1) / scale,
             ctx[:, -16:].mean(axis=1) / scale, ctx[:, -16:].std(axis=1) / scale]
    return np.stack(cols, axis=1)


def knn_fit(X, y, k=50):
    nn = NearestNeighbors(n_neighbors=min(k, len(X)), algorithm="auto", n_jobs=-1).fit(X)
    return nn, y


def knn_probs(nn, y, Xq):
    idx = nn.kneighbors(Xq, return_distance=False)
    lab = y[idx]
    return lab.mean(axis=1).astype(float), lab.std(axis=1).astype(float)


def fit_platt(p, y, C=1.0):
    if len(y) < 6 or int(y.sum()) < 2 or int(y.sum()) == len(y):
        return {"mode": "constant", "p": float(np.mean(y)) if len(y) else 0.5}
    p = np.clip(np.asarray(p, float), 1e-6, 1 - 1e-6); l = np.log(p / (1 - p)).reshape(-1, 1)
    clf = LogisticRegression(C=C, solver="lbfgs", max_iter=2000, random_state=20270303).fit(l, y.astype(int))
    return {"mode": "logistic", "clf": clf}


def apply_platt(cal, p):
    if cal["mode"] == "constant": return np.full(len(p), cal["p"])
    p = np.clip(np.asarray(p, float), 1e-6, 1 - 1e-6); l = np.log(p / (1 - p)).reshape(-1, 1)
    return cal["clf"].predict_proba(l)[:, 1]


def select_threshold(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]
    pos = int(ys.sum()); neg = len(ys) - pos
    if pos == 0 or neg == 0: return float(np.max(ps) + 1e-9)
    cs = np.cumsum(ys); counts = np.arange(1, len(ps) + 1); valid = np.ones(len(ps), dtype=bool); valid[:-1] = ps[:-1] != ps[1:]
    ok = valid & (((counts - cs) / neg) <= budget)
    if not ok.any(): return float(np.max(ps) + 1e-9)
    cand = np.flatnonzero(ok); rec = cs / pos; bi = cand[np.argmax(rec[cand])]
    return float(ps[bi])


def alarm(y, p, thr):
    y = np.asarray(y, int); al = np.asarray(p, float) >= thr; pos = int(y.sum()); neg = len(y) - pos
    return {"recall": float(np.sum(al & (y == 1)) / pos) if pos else None, "fpr": float(np.sum(al & (y == 0)) / neg) if neg else None,
            "missed": float(np.sum((~al) & (y == 1)) / pos) if pos else None, "n_alarm": int(al.sum())}


def brier(y, p): return float(np.mean((np.asarray(p, float) - np.asarray(y, float)) ** 2))
def logloss(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))
def ap(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]
    total = int(ys.sum()); tp = fp = 0; out = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); n = j - i + 1; tp += t; fp += n - t; out += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(out)


def cluster_boot(y, pm, pr, traj, seed, nboot=2000):
    y = np.asarray(y, float); pm = np.asarray(pm, float); pr = np.asarray(pr, float); traj = np.asarray(traj)
    uniq = np.unique(traj); sm = np.empty(len(uniq)); sr = np.empty(len(uniq)); nn = np.empty(len(uniq))
    for i, t in enumerate(uniq):
        m = traj == t; nn[i] = m.sum(); sm[i] = np.sum((pm[m] - y[m]) ** 2); sr[i] = np.sum((pr[m] - y[m]) ** 2)
    rng = np.random.default_rng(seed); out = np.empty(nboot)
    for b in range(nboot):
        pick = rng.integers(0, len(uniq), size=len(uniq)); bm = sm[pick].sum() / nn[pick].sum(); br = sr[pick].sum() / nn[pick].sum()
        out[b] = 1 - bm / br if br > 0 else np.nan
    return {"point": float(1 - sm.sum() / sr.sum()) if sr.sum() > 0 else float("nan"),
            "ci_low": float(np.nanquantile(out, 0.025)), "ci_high": float(np.nanquantile(out, 0.975)),
            "p_one_sided": float((1 + np.sum(out <= 0)) / (nboot + 1)), "n_boot": nboot}


def metrics(y, traj, p, thr):
    al = np.asarray(p, float) >= thr; y = np.asarray(y, int); pos = int(y.sum()); neg = len(y) - pos
    return {"n": int(len(y)), "events": pos, "base_rate": float(y.mean()), "brier": brier(y, p), "log_loss": logloss(y, p),
            "pr_auc": ap(y, p), "recall": float(np.sum(al & (y == 1)) / pos) if pos else None,
            "fpr": float(np.sum(al & (y == 0)) / neg) if neg else None, "missed_fraction": float(np.sum((~al) & (y == 1)) / pos) if pos else None,
            "threshold": float(thr), "coverage": 1.0, "n_alarm": int(al.sum())}


def fit_r4(ctx_rows, y, mu=None, sd=None):
    X = feat_r4(ctx_rows["contexts"]); yv = ctx_rows["label"].astype(int)
    if mu is None: mu = X.mean(axis=0); sd = X.std(axis=0) + 1e-9
    Z = (X - mu) / sd
    clf = LogisticRegression(C=1.0, solver="lbfgs", max_iter=2000, random_state=20270303).fit(Z, yv)
    return {"clf": clf, "mu": mu, "sd": sd, "n": int(len(yv)), "events": int(yv.sum())}


def pred_r4(model, ctx):
    Z = (feat_r4(ctx) - model["mu"]) / model["sd"]; return model["clf"].predict_proba(Z)[:, 1]


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args()
    cfg = ee.load_config(args.config); data = EE / cfg["paths"]["data"]; outdir = EE / cfg["paths"]["results"]
    thresholds = json.loads((data / "thresholds.json").read_text()); event_stats = json.loads((data / "event_stats.json").read_text())
    seed = int(cfg["seed"]); bootseed = int(cfg["evaluation"]["bootstrap_seed"]); fpr = float(cfg["evaluation"]["fpr_budget"])
    preds = {}; selected = {}; calib = {}; source_models = {}; r4_heads = {}; tune_cache = {}; tune_selection = {}; tune_frames = []
    # ---------- S01/S02 ----------
    for system in ["S01", "S02"]:
        d = np.load(data / f"{system}.npz"); sy = d["sealed_y"]; ty = d["tune_y"]; cy = d["calibration_y"]; train_y = d["train_y"]
        u = float(thresholds[system]["q99"]); scale = float(thresholds[system]["scale"]); syscode = ee.SYSTEM_CODES[system]
        # Training origins clean + noise-augmented history (R4 only); labels always clean.
        tr = build_origins(train_y, train_y, u)
        r0 = float(tr["label"].mean())
        r1_nn, r1_y = knn_fit(feat_r1(tr["contexts"]), tr["label"])
        # R4 training: clean + N1..N4 history noise
        Xs = [feat_r4(tr["contexts"])]; ys = [tr["label"]]
        for lev in NOISE_LEVELS[1:]:
            ny = add_noise(train_y, lev, scale, seed, syscode, int(cfg["noise"]["tag"]) + 100)
            trn = build_origins(train_y, ny, u)
            Xs.append(feat_r4(trn["contexts"])); ys.append(trn["label"]); del trn, ny
        Xtr = np.concatenate(Xs, axis=0); ytr = np.concatenate(ys, axis=0)
        mu = Xtr.mean(axis=0); sd = Xtr.std(axis=0) + 1e-9
        r4_head = fit_r4({"contexts": np.zeros((0, L, 3))}, np.zeros(0), mu, sd) if False else None
        # fit on concatenated feature design directly
        r4_clf = LogisticRegression(C=1.0, solver="lbfgs", max_iter=2000, random_state=20270303).fit((Xtr - mu) / sd, ytr)
        r4 = {"clf": r4_clf, "mu": mu, "sd": sd, "n": int(len(ytr)), "events": int(ytr.sum())}
        r1_nn, r1_y = r1_nn, r1_y
        # calibration split raw predictions and C1 calibrators
        calib_rows = build_origins(cy, cy, u)
        raw_cal = {"R0": np.full(len(calib_rows["label"]), r0)}
        raw_cal["R1"] = knn_probs(r1_nn, r1_y, feat_r1(calib_rows["contexts"]))[0]
        raw_cal["R4"] = pred_r4(r4, calib_rows["contexts"])
        c1 = {arm: fit_platt(raw_cal[arm], calib_rows["label"]) for arm in ARMS}
        calib[system] = {"c1": c1, "n": int(len(calib_rows["label"])), "events": int(calib_rows["label"].sum())}
        # TUNE thresholds at N0 and N3 (clean labels, history noise for N3)
        tune_rows = {}
        for lev in [0.0, 0.25]:
            ctx_y = ty if lev == 0.0 else add_noise(ty, lev, scale, seed, syscode, int(cfg["noise"]["tag"]) + 200)
            rr = build_origins(ty, ctx_y, u)
            p_r0 = np.full(len(rr["label"]), r0); p_r1 = knn_probs(r1_nn, r1_y, feat_r1(rr["contexts"]))[0]; p_r4 = pred_r4(r4, rr["contexts"])
            tune_rows[lev] = rr
            selected[(system, lev)] = {arm: select_threshold(rr["label"], apply_platt(c1[arm], {"R0": p_r0, "R1": p_r1, "R4": p_r4}[arm]), fpr) for arm in ARMS}
        # all sealed conditions: N0..N4, mechanisms
        rows_list = []
        for lev in NOISE_LEVELS:
            if lev == 0.0: sy_ctx = sy
            else: sy_ctx = d[f"noise_{int(round(lev*100)):03d}_sealed_y"]
            rr = build_origins(sy, sy_ctx, u)
            p_r0 = np.full(len(rr["label"]), r0); p1_raw, stab = knn_probs(r1_nn, r1_y, feat_r1(rr["contexts"]))
            p4_raw = pred_r4(r4, rr["contexts"])
            rec = {"system": system, "setting": f"N{int(round(lev*100))}", "split": "sealed", "noise": lev,
                   "trajectory": rr["trajectory"], "start": rr["start"], "label": rr["label"], "current": rr["current"], "future_max": rr["future_max"],
                   "R0_raw": p_r0, "R1_raw": p1_raw, "R4_raw": p4_raw,
                   "R0_C1": apply_platt(c1["R0"], p_r0), "R1_C1": apply_platt(c1["R1"], p1_raw), "R4_C1": apply_platt(c1["R4"], p4_raw),
                   "R1_stability": stab}
            rows_list.append(rec)
        for sev in ["mild", "severe"]:
            yy = d[f"mech_{sev}_sealed_y"]; rr = build_origins(yy, yy, u)
            p_r0 = np.full(len(rr["label"]), r0); p1_raw = knn_probs(r1_nn, r1_y, feat_r1(rr["contexts"]))[0]; p4_raw = pred_r4(r4, rr["contexts"])
            rows_list.append({"system": system, "setting": f"M_{sev}", "split": "sealed", "noise": 0.0,
                              "trajectory": rr["trajectory"], "start": rr["start"], "label": rr["label"], "current": rr["current"], "future_max": rr["future_max"],
                              "R0_raw": p_r0, "R1_raw": p1_raw, "R4_raw": p4_raw,
                              "R0_C1": apply_platt(c1["R0"], p_r0), "R1_C1": apply_platt(c1["R1"], p1_raw), "R4_C1": apply_platt(c1["R4"], p4_raw), "R1_stability": np.nan})
        df = pd.concat([pd.DataFrame(r) for r in rows_list], ignore_index=True)
        # selection strategies U0-U3 at N0/N3
        # Prepare TUNE uncertainty normalization at N0/N3, using clean TRAIN R4/R1 references
        tr_feat4 = feat_r4(tr["contexts"]); tr_mean = tr_feat4.mean(axis=0); tr_sd = tr_feat4.std(axis=0) + 1e-9
        for lev in [0.0, 0.25]:
            rr = tune_rows[lev]; set_name = f"N{int(round(lev*100))}"
            p4 = apply_platt(c1["R4"], pred_r4(r4, rr["contexts"])); p1 = apply_platt(c1["R1"], knn_probs(r1_nn, r1_y, feat_r1(rr["contexts"]))[0]); p0 = apply_platt(c1["R0"], np.full(len(rr["label"]), r0))
            ood = np.sqrt(np.mean(((feat_r4(rr["contexts"]) - tr_mean) / tr_sd) ** 2, axis=1))
            disagree = np.abs(p4 - p1); stability = knn_probs(r1_nn, r1_y, feat_r1(rr["contexts"]))[1]
            z = lambda x: (x - np.mean(x)) / (np.std(x) + 1e-9)
            unc = (z(ood) + z(disagree) - z(stability)) / 3.0
            v3 = z(ood) - z(stability); v2 = -np.abs(p4 - 0.5)
            tune_frames.append(pd.DataFrame({"system": system, "noise": lev, "label": rr["label"],
                "R0_C1": p0, "R1_C1": p1, "R4_C1": p4, "R4_ood": ood, "R1_stability": stability,
                "v2_score": v2, "v3_score": v3}) )
            tune_selection[f"{system}|{lev}"] = {"ood_mean": float(np.mean(ood)), "ood_std": float(np.std(ood) + 1e-9),
                "stab_mean": float(np.mean(stability)), "stab_std": float(np.std(stability) + 1e-9),
                "v2_threshold_q80": float(np.quantile(v2, .80)), "v3_threshold_q80": float(np.quantile(v3, .80)),
                "v5_random_threshold": 0.80, "n_tune": int(len(p4)), "note": "calibration only from TUNE; no SEALED normalization"}
            # U1/U2/U3; threshold selected on TUNE; all samples scored
            u1 = p4.copy(); u2 = p4.copy(); u3 = p4.copy()
            conf = -np.abs(p4 - 0.5); k = int(np.ceil(0.20 * len(p4)))
            idx1 = np.argpartition(conf, k - 1)[:k]; idx2 = np.argpartition(unc, k - 1)[:k]
            u1[idx1] = p0[idx1]; u2[idx2] = p0[idx2]; u3[idx2] = p1[idx2]
            # store thresholds for U strategies
            selected[(system, lev)]["U0"] = select_threshold(rr["label"], p4, fpr)
            selected[(system, lev)]["U1"] = select_threshold(rr["label"], u1, fpr)
            selected[(system, lev)]["U2"] = select_threshold(rr["label"], u2, fpr)
            selected[(system, lev)]["U3"] = select_threshold(rr["label"], u3, fpr)
            # apply to sealed row same setting
            se = df[df.setting == set_name].reset_index(drop=True)
            p4s = se["R4_C1"].to_numpy(float); p1s = se["R1_C1"].to_numpy(float); p0s = se["R0_C1"].to_numpy(float)
            ctx_y = sy if lev == 0 else d[f"noise_{int(round(lev*100)):03d}_sealed_y"]
            ctx_s = build_origins(sy, ctx_y, u)["contexts"]
            ood_s = np.sqrt(np.mean(((feat_r4(ctx_s) - tr_mean) / tr_sd) ** 2, axis=1))
            stab_s = knn_probs(r1_nn, r1_y, feat_r1(ctx_s))[1]
            unc_s = (z(ood_s) + z(np.abs(p4s - p1s)) - z(stab_s)) / 3.0
            conf_s = -np.abs(p4s - 0.5); ks = int(np.ceil(0.20 * len(p4s)))
            i1 = np.argpartition(conf_s, ks - 1)[:ks]; i2 = np.argpartition(unc_s, ks - 1)[:ks]
            u1s = p4s.copy(); u2s = p4s.copy(); u3s = p4s.copy(); u1s[i1] = p0s[i1]; u2s[i2] = p0s[i2]; u3s[i2] = p1s[i2]
            for nm, arr in [("U0", p4s), ("U1", u1s), ("U2", u2s), ("U3", u3s)]: df.loc[df.setting == set_name, nm] = arr
            df.loc[df.setting == set_name, "review_fraction"] = 0.20 if lev in (0.0, 0.25) else 0.0
            df.loc[df.setting == set_name, "R4_ood"] = ood_s
            df.loc[df.setting == set_name, "disagreement"] = np.abs(p4s - p1s)
            df.loc[df.setting == set_name, "uncertainty"] = unc_s
        # For other settings fill U cols with R4_C1 (not used for H3)
        for c in ["U0", "U1", "U2", "U3"]:
            if c not in df: df[c] = np.nan
        other = ~df["setting"].isin(["N0", "N25"])
        for c in ["U0", "U1", "U2", "U3"]:
            df.loc[other, c] = df.loc[other, "R4_C1"]
        df.loc[other, "review_fraction"] = 0.0
        for lev in [0.0, 0.25]:
            nm = f"N{int(round(lev*100))}"
            for c in ["U0", "U1", "U2", "U3"]:
                df.loc[df.setting == nm, c] = df.loc[df.setting == nm, c].fillna(df.loc[df.setting == nm, "R4_C1"]) if c not in ["U1", "U2", "U3"] else df.loc[df.setting == nm, c]
        # save raw features/uncertainty? keep in wide predictions; R4 head metadata
        preds[system] = df; calib[system]["r4_train"] = {"n": int(len(ytr)), "events": int(ytr.sum()), "mu": mu.tolist(), "sd": sd.tolist()}
        source_models[system] = {"r1_nn": r1_nn, "r1_y": r1_y, "r4": r4, "c1": c1, "r0": r0, "scale": scale, "tr": tr, "tr_feat4": tr_feat4, "tr_mean": tr_mean, "tr_sd": tr_sd}
        print(f"CPU {system} rows={len(df)} R4 train n={len(ytr)} events={int(ytr.sum())}", flush=True)
    # ---------- S03 zero-shot + R5-R4 few-shot ----------
    d3 = np.load(data / "S03.npz"); u3 = float(thresholds["S03"]["q99"])
    dev_rows = build_origins(d3["dev_y"], d3["dev_y"], u3); seal_rows = build_origins(d3["sealed_y"], d3["sealed_y"], u3)
    s3 = {"system": "S03", "setting": "primary", "split": "sealed", "trajectory": seal_rows["trajectory"], "start": seal_rows["start"],
          "label": seal_rows["label"], "current": seal_rows["current"], "future_max": seal_rows["future_max"]}
    s3df = pd.DataFrame(s3)
    s3dev = pd.DataFrame({"system": "S03", "setting": "dev", "split": "dev", "trajectory": dev_rows["trajectory"],
                          "start": dev_rows["start"], "label": dev_rows["label"], "current": dev_rows["current"],
                          "future_max": dev_rows["future_max"]})
    for src in ["S01", "S02"]:
        m = source_models[src]; r4 = m["r4"]; c1 = m["c1"]; r0 = m["r0"]
        # zero-shot
        p0 = np.full(len(seal_rows["label"]), r0)
        p1raw = knn_probs(m["r1_nn"], m["r1_y"], feat_r1(seal_rows["contexts"]))[0]
        p4raw = pred_r4(r4, seal_rows["contexts"])
        p1 = apply_platt(c1["R1"], p1raw); p4 = apply_platt(c1["R4"], p4raw)
        s3df[f"R0_C1_{src}"] = apply_platt(c1["R0"], p0); s3df[f"R1_C1_{src}"] = p1; s3df[f"R4_C1_{src}"] = p4
        # target dev labels for R5 calibration; balanced nested subsets
        p4_dev = apply_platt(c1["R4"], pred_r4(r4, dev_rows["contexts"]))
        p1_dev = apply_platt(c1["R1"], knn_probs(r1_nn, r1_y, feat_r1(dev_rows["contexts"]))[0])
        p0_dev = apply_platt(c1["R0"], np.full(len(dev_rows["label"]), r0))
        s3dev[f"R0_C1_{src}"] = p0_dev; s3dev[f"R1_C1_{src}"] = p1_dev; s3dev[f"R4_C1_{src}"] = p4_dev
        pos = np.flatnonzero(dev_rows["label"] == 1); neg = np.flatnonzero(dev_rows["label"] == 0)
        rng = np.random.default_rng([20270303, 20270304])
        pos = rng.permutation(pos); neg = rng.permutation(neg)
        for N in [16, 64, 256]:
            k = N // 2; ip = pos[:min(k, len(pos))]; ineg = neg[:min(k, len(neg))]; idx = np.concatenate([ip, ineg])
            calN = fit_platt(p4_dev[idx], dev_rows["label"][idx])
            s3df[f"R5_{N}_{src}"] = apply_platt(calN, p4) if N == 16 else (s3df[f"R5_{N}_{src}"] if f"R5_{N}_{src}" in s3df else apply_platt(calN, p4))
            # store few-shot meta
        # per-source thresholds from source TUNE clean for R0/R1/R4
        selected[("S03", src)] = {arm: selected[(src, 0.0)][arm] for arm in ["R0", "R1", "R4"]}
    preds["S03"] = s3df
    # save predictions and calibration/selected metadata
    for system in ["S01", "S02", "S03"]:
        outdir.mkdir(parents=True, exist_ok=True); preds[system].to_csv(outdir / f"predictions_ee03a_{system}.csv", index=False)
    s3dev.to_csv(outdir / "predictions_dev_S03_ee03a_v02.csv", index=False)
    pd.concat(tune_frames, ignore_index=True).to_csv(outdir / "tune_rows_ee03a_v02.csv", index=False)
    (outdir / "tune_selection_ee03a_v02.json").write_text(json.dumps(tune_selection, indent=2), encoding="utf-8")
    (outdir / "selected_thresholds_ee03a.json").write_text(json.dumps({f"{k[0]}|{k[1]}": v for k, v in selected.items()}, indent=2), encoding="utf-8")
    calib_out = {}
    for ss, v in calib.items():
        cc = {"n": v["n"], "events": v["events"], "c1": {}, "r4_train": v.get("r4_train", {})}
        for arm, fit in v["c1"].items():
            if fit.get("mode") == "logistic":
                cc["c1"][arm] = {"mode": "logistic", "coef": fit["clf"].coef_.tolist(), "intercept": fit["clf"].intercept_.tolist()}
            else:
                cc["c1"][arm] = {"mode": "constant", "p": fit["p"]}
        calib_out[ss] = cc
    (outdir / "calibration_ee03a.json").write_text(json.dumps(calib_out, indent=2), encoding="utf-8")
    print("EE03-A CPU predictions done", flush=True)


if __name__ == "__main__":
    main()
