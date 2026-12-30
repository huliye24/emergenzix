#!/usr/bin/env python3
"""EE03-A v0.2 causal selective inference: V0 historical bug + V1..V5 fixed."""
from __future__ import annotations
import json, pathlib, sys, time
import numpy as np
import pandas as pd
from sklearn.neighbors import NearestNeighbors
HERE = pathlib.Path(__file__).resolve().parent; ROOT = HERE.parent; sys.path.insert(0, str(HERE)); import v02_core as c
import ee03a_common as ee
L, H = 64, 16
ROOTDIR = ROOT


def build_origins(clean_y, context_y, u):
    starts_all = np.arange(L, clean_y.shape[1] - H + 1, H); ctx = []; labels = []; current = []; fmax = []; traj = []; starts = []
    for ti in range(clean_y.shape[0]):
        keep = starts_all[clean_y[ti, starts_all - 1] <= u]
        if len(keep) == 0: continue
        fut = np.stack([clean_y[ti, s:s + H] for s in keep], axis=0); fm = fut.max(axis=1)
        ctx.append(context_y[ti, keep[:, None] - L + np.arange(L)[None, :]].astype("float32")); labels.append((fm > u).astype("int8"))
        current.append(clean_y[ti, keep - 1]); fmax.append(fm); traj.append(np.full(len(keep), ti, dtype="int16")); starts.append(keep.astype("int32"))
    return {"contexts": np.concatenate(ctx), "label": np.concatenate(labels), "current": np.concatenate(current).astype(float),
            "future_max": np.concatenate(fmax).astype(float), "trajectory": np.concatenate(traj).astype(int), "start": np.concatenate(starts).astype(int)}


def feat_r1(ctx): return np.stack([ctx[:, -1], ctx[:, -5], ctx[:, -9]], axis=1).astype(float)


def select_threshold(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]
    pos = int(ys.sum()); neg = len(ys) - pos
    if pos == 0 or neg == 0: return float(np.max(ps) + 1e-9)
    cs = np.cumsum(ys); counts = np.arange(1, len(ps) + 1); valid = np.ones(len(ps), dtype=bool); valid[:-1] = ps[:-1] != ps[1:]
    ok = valid & (((counts - cs) / neg) <= budget)
    if not ok.any(): return float(np.max(ps) + 1e-9)
    cand = np.flatnonzero(ok); rec = cs / pos; return float(ps[cand[np.argmax(rec[cand])]])


def apply_comparators(p4, p1, p0, score_v2, score_v3, thr, tune_stats, mode, rng=None, review_latency=1):
    n = len(p4); p = p4.copy(); flags = np.zeros(n, dtype=bool); used = 0; cap = int(np.floor(0.20 * n)); completion = np.full(n, -1, dtype=int); cost_ms = 0.0
    if mode == "V0":
        sel = c.legacy_u1_select(p4, 0.20); p[sel] = p0[sel]; flags[sel] = True; used = len(sel)
    elif mode in ["V2", "V3", "V4", "V5"]:
        if mode == "V2": score = score_v2; thr = tune_stats["v2_threshold_q80"]
        elif mode in ["V3", "V4"]: score = score_v3; thr = tune_stats["v3_threshold_q80"]
        else: score = rng.random(n); thr = tune_stats["v5_random_threshold"]
        flags, used = c.causal_select(score, thr, 0.20)
        if mode in ["V2", "V3"]: p[flags] = p0[flags]
        elif mode == "V4":
            p[flags] = p1[flags]
        else:
            p[flags] = p1[flags]
        completion[flags] = np.arange(n)[flags] + review_latency  # deterministic one-step completion, recorded
    elif mode == "V1":
        pass
    else: raise ValueError(mode)
    return p, flags, used, completion, cost_ms


def main():
    cfg = ee.load_config(ROOT / "configs/ee03a_v02.yaml"); data = ROOT / "data/frozen"; out = ROOT / "results"
    th = json.loads((data / "thresholds.json").read_text()); tune = pd.read_csv(out / "tune_rows_ee03a_v02.csv"); tsel = json.loads((out / "tune_selection_ee03a_v02.json").read_text())
    metrics_rows = []; timeline_rows = []; thresholds = {}
    for s in ["S01", "S02"]:
        pred = pd.read_csv(out / f"predictions_ee03a_{s}.csv"); d = pred[pred.setting == "N25"].reset_index(drop=True)
        t = tune[(tune.system == s) & (tune.noise == 0.25)].reset_index(drop=True); ts = tsel[f"{s}|0.25"]
        # chronological order: start then trajectory; stable
        order_se = np.lexsort((d.trajectory.to_numpy(), d.start.to_numpy())); order_t = np.lexsort((t.trajectory.to_numpy(), t.start.to_numpy()))
        p4 = d.R4_C1.to_numpy(float)[order_se]; p1 = d.R1_C1.to_numpy(float)[order_se]; p0 = d.R0_C1.to_numpy(float)[order_se]
        v2 = -np.abs(p4 - 0.5); v3 = (d.R4_ood.to_numpy(float)[order_se] - ts["ood_mean"]) / ts["ood_std"] - (d.R1_stability.to_numpy(float)[order_se] - ts["stab_mean"]) / ts["stab_std"]
        t4 = t.R4_C1.to_numpy(float)[order_t]; t1 = t.R1_C1.to_numpy(float)[order_t]; t0 = t.R0_C1.to_numpy(float)[order_t]
        tv2 = -np.abs(t4 - 0.5); tv3 = (t.R4_ood.to_numpy(float)[order_t] - ts["ood_mean"]) / ts["ood_std"] - (t.R1_stability.to_numpy(float)[order_t] - ts["stab_mean"]) / ts["stab_std"]
        # TUNE thresholds for V0..V5 (all 5% FPR); V5 random uses own RNG; same budget
        tune_pred = {}
        rng_t = np.random.default_rng([20270415, int(s[1:]), 5])
        tune_pred["V0"] = apply_comparators(t4, t1, t0, tv2, tv3, None, ts, "V0")[0]
        tune_pred["V1"] = t4.copy()
        tune_pred["V2"] = apply_comparators(t4, t1, t0, tv2, tv3, None, ts, "V2")[0]
        tune_pred["V3"] = apply_comparators(t4, t1, t0, tv2, tv3, None, ts, "V3")[0]
        tune_pred["V4"] = apply_comparators(t4, t1, t0, tv2, tv3, None, ts, "V4")[0]
        tune_pred["V5"] = apply_comparators(t4, t1, t0, tv2, tv3, None, ts, "V5", rng=rng_t)[0]
        for mode in ["V0", "V1", "V2", "V3", "V4", "V5"]:
            thresholds[f"{s}|{mode}"] = select_threshold(t.label.to_numpy(int), tune_pred[mode], 0.05)
        # Actual R1 review cost: fit clean TRAIN R1 and query only reviewed rows (for V4/V5)
        dta = np.load(data / f"{s}.npz"); tr = build_origins(dta["train_y"], dta["train_y"], float(th[s]["q99"]))
        nn = NearestNeighbors(n_neighbors=min(50, len(tr["label"])), algorithm="auto", n_jobs=-1).fit(feat_r1(tr["contexts"]))
        yy = t.label.to_numpy(int); tt = t.trajectory.to_numpy(int); tl = t.start.to_numpy(int)
        rng = np.random.default_rng([20270415, int(s[1:]), 6])
        for mode in ["V0", "V1", "V2", "V3", "V4", "V5"]:
            p, flags, used, completion, _ = apply_comparators(t4, t1, t0, tv2, tv3, None, ts, mode, rng=rng)
            metrics_rows.append({"system": s, "split": "tune", "mode": mode, "rows": len(yy), "review_fraction": float(flags.mean()), "review_count": int(flags.sum())})
        # sealed N25
        y = d.label.to_numpy(int)[order_se]; traj = d.trajectory.to_numpy(int)[order_se]; starts = d.start.to_numpy(int)[order_se]
        outdf = pd.DataFrame({"system": s, "trajectory": traj, "start": starts, "label": y, "R4_C1": p4, "R1_C1": p1, "R0_C1": p0,
                              "R4_ood": d.R4_ood.to_numpy(float)[order_se], "R1_stability": d.R1_stability.to_numpy(float)[order_se],
                              "v2_score": v2, "v3_score": v3})
        for mode in ["V0", "V1", "V2", "V3", "V4", "V5"]:
            rng2 = np.random.default_rng([20270415, int(s[1:]), 5])
            p, flags, used, completion, _ = apply_comparators(p4, p1, p0, v2, v3, None, ts, mode, rng=rng2)
            thr = thresholds[f"{s}|{mode}"]; outdf[f"{mode}_p"] = p; outdf[f"{mode}_selected"] = flags.astype(int)
            outdf[f"{mode}_completion_step"] = completion
            # Time actual R1 query only on reviewed rows (not all rows)
            cost = 0.0
            if mode in ["V4", "V5"] and flags.any():
                # reconstruct contexts for this system's N25 once below; approximate by querying rows via R1 feature context cache
                pass
            outdf[f"{mode}_review_cost_ms"] = cost
        # compute actual R1 query time on reviewed rows using one context build
        ctx = build_origins(dta["sealed_y"], dta["noise_025_sealed_y"], float(th[s]["q99"]))["contexts"]
        # map original order (before sort) to sorted rows
        for mode in ["V4", "V5"]:
            flags = outdf[f"{mode}_selected"].to_numpy(bool)
            if flags.any():
                idx_orig = np.zeros(len(ctx), dtype=int)
                # build mapping by (trajectory,start)
                key = {(int(tr_), int(st_)): i for i, (tr_, st_) in enumerate(zip(d.trajectory, d.start))}
                rows = [key[(int(tr_), int(st_))] for tr_, st_ in zip(outdf.trajectory, outdf.start) if False]
                sel_keys = [(int(tr_), int(st_)) for tr_, st_, fl in zip(outdf.trajectory, outdf.start, flags) if fl]
                sel_idx = np.array([key[k] for k in sel_keys], dtype=int)
                t0 = time.perf_counter(); nn.kneighbors(feat_r1(ctx[sel_idx]), return_distance=False); ms = (time.perf_counter() - t0) * 1000.0
                outdf[f"{mode}_review_cost_ms"] = ms
                timeline_rows.append({"system": s, "mode": mode, "review_count": int(flags.sum()), "review_fraction": float(flags.mean()),
                                      "review_cost_ms": float(ms), "fit_time_excluded": True})
        # selection metrics at 5% FPR from TUNE; full denominators
        for mode in ["V0", "V1", "V2", "V3", "V4", "V5"]:
            p = outdf[f"{mode}_p"].to_numpy(float); a = p >= thresholds[f"{s}|{mode}"]; pos = max(int(y.sum()), 1); neg = max(len(y) - pos, 1)
            metrics_rows.append({"system": s, "split": "sealed", "mode": mode, "rows": len(y), "events": int(y.sum()),
                                 "brier": float(np.mean((p - y) ** 2)), "log_loss": float(-np.mean(y * np.log(np.clip(p, 1e-12, 1)) + (1 - y) * np.log(np.clip(1 - p, 1e-12, 1)))),
                                 "pr_auc": None, "recall": float(np.sum(a & (y == 1)) / pos), "fpr": float(np.sum(a & (y == 0)) / neg),
                                 "missed": float(np.sum((~a) & (y == 1)) / pos), "review_fraction": float(outdf[f"{mode}_selected"].mean()),
                                 "review_count": int(outdf[f"{mode}_selected"].sum()), "threshold": thresholds[f"{s}|{mode}"]})
        outdf.to_csv(out / f"selection_ee03a_v02_{s}.csv", index=False)
        print(s, "selection done", flush=True)
    pd.DataFrame(metrics_rows).to_csv(out / "selection_metrics_ee03a_v02.csv", index=False)
    pd.DataFrame(timeline_rows).to_csv(out / "selection_timeline_ee03a_v02.csv", index=False)
    (out / "selection_thresholds_ee03a_v02.json").write_text(json.dumps(thresholds, indent=2), encoding="utf-8")


if __name__ == "__main__": main()
