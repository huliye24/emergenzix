#!/usr/bin/env python3
"""EE01 traditional baselines B0-B3 on S01/S02/S03.

Writes validation and sealed predictions. Baseline selection uses VALID for S01/S02 only;
S03 has no validation and is reported against a pre-declared B0 reference.
"""
from __future__ import annotations
import argparse, json, pathlib, sys, time
from collections import defaultdict
import numpy as np

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee

FEATURE_NAMES = ["last", "mean", "std", "q05", "q50", "q95", "max", "lag1_acf", "slope", "range"]


def contexts_and_meta(cfg, y, u, L, h):
    rows = ee.evaluation_origins(y, u, L, h, bool(cfg["evaluation"]["exclude_current_extreme"]))
    rows = [r for r in rows if r["eligible"]]
    if not rows:
        raise RuntimeError("no eligible origins")
    ctx = np.stack([y[r["trajectory"], r["start"] - L:r["start"]] for r in rows], axis=0).astype(np.float32)
    meta = {"trajectory": np.asarray([r["trajectory"] for r in rows], dtype=np.int16),
            "start": np.asarray([r["start"] for r in rows], dtype=np.int16),
            "label": np.asarray([r["label"] for r in rows], dtype=np.int8),
            "current": np.asarray([r["current"] for r in rows], dtype=np.float64),
            "future_max": np.asarray([r["future_max"] for r in rows], dtype=np.float64)}
    return ctx, meta


def features_from_contexts(ctx):
    ctx = np.asarray(ctx, dtype=np.float64)
    n = ctx.shape[1]
    last = ctx[:, -1]
    mean = ctx.mean(axis=1)
    std = ctx.std(axis=1) + 1e-12
    q05, q50, q95 = np.quantile(ctx, [0.05, 0.50, 0.95], axis=1)
    mx = ctx.max(axis=1); mn = ctx.min(axis=1)
    xc = ctx - mean[:, None]
    lag1 = np.sum(xc[:, :-1] * xc[:, 1:], axis=1) / np.maximum(np.sum(xc * xc, axis=1) * (n - 1) / n, 1e-12)
    t = np.arange(n, dtype=float); tc = t - t.mean()
    slope = np.sum(xc * tc[None, :], axis=1) / (np.sum(tc * tc) + 1e-12)
    return np.stack([last, mean, std, q05, q50, q95, mx, lag1, slope, mx - mn], axis=1)


def fit_ar_residual_paths(cfg, y, n_paths=64, block_length=4, seed_tag=801):
    ys = np.asarray(y, dtype=float)
    # fit pooled AR(1): y_t = c + phi*y_{t-1} + e_t on training trajectories
    x = ys[:, :-1].ravel(); yy = ys[:, 1:].ravel()
    xm = x.mean(); ym = yy.mean()
    phi = float(np.sum((x - xm) * (yy - ym)) / (np.sum((x - xm) ** 2) + 1e-12))
    phi = float(np.clip(phi, -0.99, 0.99))
    c = float(ym - phi * xm)
    resid = yy - (c + phi * x)
    rng = np.random.default_rng(int(seed_tag) + int(cfg["seed"]))
    n_blocks = int(np.ceil(16 / block_length))
    idx = rng.integers(0, len(resid) - block_length, size=(n_paths, n_blocks))
    paths = np.empty((n_paths, 16), dtype=float)
    for j in range(n_blocks):
        paths[:, j * block_length:(j + 1) * block_length] = np.stack([resid[i:i + block_length] for i in idx[:, j]], axis=0)
    return {"c": c, "phi": phi, "residual_paths": paths, "residual_sd": float(resid.std()), "n_train_obs": int(len(x))}


def b1_probability(current, residual_paths, c, phi, u):
    # vectorized over origins: current (N,), paths (P,H) shared residual bootstrap paths
    cur = current[:, None].astype(float)
    mx = np.full_like(cur, -np.inf)
    for j in range(residual_paths.shape[1]):
        cur = c + phi * cur + residual_paths[None, :, j]
        mx = np.maximum(mx, cur)
    return np.mean(mx > u, axis=1)


def main():
    ap = argparse.ArgumentParser(description="EE01 traditional baselines")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config); root = ee.ROOT
    data_dir = root / cfg["paths"]["data"]; res_dir = root / cfg["paths"]["results"]
    u = json.loads((data_dir / "thresholds.json").read_text())
    t0 = time.time(); all_rows = []; sel = {}
    for system in ["S01", "S02", "S03"]:
        d = np.load(data_dir / f"{system}.npz")
        if system in ("S01", "S02"):
            train_y, valid_y, sealed_y = d["train_y"], d["valid_y"], d["sealed_y"]
            threshold = u[system]["q99"]
            tr_ctx, tr_meta = contexts_and_meta(cfg, train_y, threshold, 256, 16)
            va_ctx, va_meta = contexts_and_meta(cfg, valid_y, threshold, 256, 16)
            se_ctx, se_meta = contexts_and_meta(cfg, sealed_y, threshold, 256, 16)
        else:
            train_y, valid_y, sealed_y = d["reference_y"], None, d["sealed_y"]
            threshold = u[system]["q99"]
            tr_ctx, tr_meta = contexts_and_meta(cfg, train_y, threshold, 256, 16)
            va_ctx, va_meta = None, None
            se_ctx, se_meta = contexts_and_meta(cfg, sealed_y, threshold, 256, 16)
        # save sealed contexts for Chronos and future EE rows
        np.savez_compressed(data_dir / f"contexts_{system}_sealed.npz", contexts=se_ctx, **se_meta)
        if va_ctx is not None:
            np.savez_compressed(data_dir / f"contexts_{system}_valid.npz", contexts=va_ctx, **va_meta)
        tr_feat = features_from_contexts(tr_ctx); se_feat = features_from_contexts(se_ctx)
        # B0 constant TRAIN eligible event frequency
        b0_rate = float(tr_meta["label"].mean())
        # B1 AR residual block bootstrap
        ar = fit_ar_residual_paths(cfg, train_y, n_paths=64, block_length=4, seed_tag=801)
        b1_tr = b1_probability(tr_meta["current"], ar["residual_paths"], ar["c"], ar["phi"], threshold)
        b1_se = b1_probability(se_meta["current"], ar["residual_paths"], ar["c"], ar["phi"], threshold)
        b1_va = b1_probability(va_meta["current"], ar["residual_paths"], ar["c"], ar["phi"], threshold) if va_meta is not None else None
        # B2 logistic regression, standardized features fit on TRAIN
        from sklearn.linear_model import LogisticRegression
        from sklearn.preprocessing import StandardScaler
        from sklearn.neighbors import NearestNeighbors
        scaler = StandardScaler().fit(tr_feat)
        Xtr = scaler.transform(tr_feat); Xse = scaler.transform(se_feat)
        Xva = scaler.transform(features_from_contexts(va_ctx)) if va_ctx is not None else None
        clf = LogisticRegression(C=1.0, max_iter=3000, solver="lbfgs", random_state=int(cfg["seed"]))
        clf.fit(Xtr, tr_meta["label"])
        b2_tr = clf.predict_proba(Xtr)[:, 1]; b2_se = clf.predict_proba(Xse)[:, 1]
        b2_va = clf.predict_proba(Xva)[:, 1] if Xva is not None else None
        # B3 phase-space kNN, delay embedding dim=3, delay=4, k=50
        emb_tr = np.stack([tr_ctx[:, -1], tr_ctx[:, -1 - 4], tr_ctx[:, -1 - 8]], axis=1)
        emb_se = np.stack([se_ctx[:, -1], se_ctx[:, -1 - 4], se_ctx[:, -1 - 8]], axis=1)
        k = min(50, len(tr_meta["label"]))
        nn = NearestNeighbors(n_neighbors=k, algorithm="auto", n_jobs=1).fit(emb_tr)
        i_tr = nn.kneighbors(emb_tr, return_distance=False)
        i_se = nn.kneighbors(emb_se, return_distance=False)
        lab_tr = tr_meta["label"]
        b3_tr = lab_tr[i_tr].mean(axis=1); b3_se = lab_tr[i_se].mean(axis=1)
        if va_ctx is not None:
            emb_va = np.stack([va_ctx[:, -1], va_ctx[:, -1 - 4], va_ctx[:, -1 - 8]], axis=1)
            i_va = nn.kneighbors(emb_va, return_distance=False)
            b3_va = lab_tr[i_va].mean(axis=1)
        else:
            b3_va = None
        # write prediction rows
        for split, meta, preds in [("TRAIN", tr_meta, {"B0": np.full(len(tr_meta["label"]), b0_rate), "B1": b1_tr, "B2": b2_tr, "B3": b3_tr}),
                                    ("VALID", va_meta, {"B0": np.full(len(va_meta["label"]), b0_rate), "B1": b1_va, "B2": b2_va, "B3": b3_va} if va_meta is not None else None),
                                    ("SEALED", se_meta, {"B0": np.full(len(se_meta["label"]), b0_rate), "B1": b1_se, "B2": b2_se, "B3": b3_se})]:
            if meta is None or preds is None:
                continue
            for j in range(len(meta["label"])):
                row = {"system": system, "split": split, "trajectory": int(meta["trajectory"][j]), "start": int(meta["start"][j]),
                       "label": int(meta["label"][j]), "current": float(meta["current"][j]), "future_max": float(meta["future_max"][j])}
                for k2 in ["B0", "B1", "B2", "B3"]:
                    row[k2] = float(np.clip(preds[k2][j], 0.0, 1.0))
                all_rows.append(row)
        # validation selection for S01/S02 only
        if va_meta is not None:
            briers = {k2: float(np.mean((np.asarray({"B0": np.full(len(va_meta["label"]), b0_rate), "B1": b1_va, "B2": b2_va, "B3": b3_va}[k2]) - va_meta["label"]) ** 2)) for k2 in ["B0", "B1", "B2", "B3"]}
            best = min(briers, key=briers.get)
            sel[system] = {"selection_split": "VALID (only)", "eligible_origins": int(len(va_meta["label"])), "events": int(va_meta["label"].sum()),
                           "validation_brier": briers, "strongest_traditional_baseline": best, "selected_brier": float(briers[best])}
        else:
            sel[system] = {"selection_split": "NONE (S03 never used for training/selection)", "reference": "B0 (TRAIN/reference frequency) as pre-declared descriptive reference", "strongest_traditional_baseline": "B0", "validation_brier": None}
        print(system, "train eligible", len(tr_meta["label"]), "events", int(tr_meta["label"].sum()), "selection", sel[system].get("strongest_traditional_baseline"), "valid brier", sel[system].get("validation_brier"), flush=True)
    # write CSVs
    import csv
    p = res_dir / "baselines_predictions.csv"
    fields = ["system", "split", "trajectory", "start", "label", "current", "future_max", "B0", "B1", "B2", "B3"]
    with p.open("w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=fields); w.writeheader(); w.writerows(all_rows)
    ee.write_json(res_dir / "baseline_selection.json", {"schema": "REHO-EXTREME-EVENTS-BASELINE-SELECTION-v1", "u99": u,
                                                         "selection": sel, "feature_names": FEATURE_NAMES,
                                                         "ar_fit": {s: None for s in []}, "note": "Selection uses VALID only for S01/S02; S03 sealed was never used to select or tune. SEALED probabilities are written for evaluate.py; no sealed model selection is performed here."})
    ee.write_json(res_dir / "run_baselines_receipt.json", {"utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
                                                           "wall_seconds": round(time.time() - t0, 3), "rows": len(all_rows),
                                                           "systems": ["S01", "S02", "S03"], "selection": sel,
                                                           "outputs": {"predictions": "baselines_predictions.csv", "selection": "baseline_selection.json"}})
    print("baselines done", round(time.time() - t0, 1), "s rows", len(all_rows))


if __name__ == "__main__":
    main()
