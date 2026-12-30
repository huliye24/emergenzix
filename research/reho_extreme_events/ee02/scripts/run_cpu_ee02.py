#!/usr/bin/env python3
"""EE02 CPU: R0/R1/R2, calibration C1/C2, frozen shift/source transfer probabilities."""
from __future__ import annotations
import argparse, json, pathlib, sys, time, gc, copy
import numpy as np
import pandas as pd
from sklearn.neighbors import NearestNeighbors
from sklearn.linear_model import LogisticRegression
from sklearn.isotonic import IsotonicRegression

HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee

NOMINAL = ["primary", "L32", "L128", "h4", "h64"]
SHIFTS = ["noise025", "noise050", "mech_mild", "mech_severe"]
SHIFT_FILE = {"noise025": "noise_025_sealed_y", "noise050": "noise_050_sealed_y",
              "mech_mild": "mech_mild_sealed_y", "mech_severe": "mech_severe_sealed_y"}
ARMS = ["R0", "R1", "R2", "R3", "R4"]
SPLIT_FILE = {"train": "train_y", "tune": "tune_y", "calibration": "calibration_y", "sealed": "sealed_y"}


def build_origins(y, u, L, h):
    ntraj, T = y.shape; starts_all = np.arange(L, T - h + 1, h)
    ctx = []; labels = []; current = []; fmax = []; traj = []; starts = []
    for ti in range(ntraj):
        keep = starts_all[y[ti, starts_all - 1] <= u]
        if len(keep) == 0: continue
        fm = np.stack([y[ti, s:s + h] for s in keep], axis=0).max(axis=1)
        z = y[ti, keep[:, None] - L + np.arange(L)[None, :]]
        ctx.append(z.astype("float32")); labels.append((fm > u).astype("int8")); current.append(y[ti, keep - 1])
        fmax.append(fm); traj.append(np.full(len(keep), ti, dtype="int16")); starts.append(keep.astype("int32"))
    return {"contexts": np.concatenate(ctx), "label": np.concatenate(labels), "current": np.concatenate(current).astype(float),
            "future_max": np.concatenate(fmax).astype(float), "trajectory": np.concatenate(traj).astype(int),
            "start": np.concatenate(starts).astype(int)}


def features(ctx, kind):
    last = ctx[:, -1].astype(float)
    if kind == "R1":
        return np.stack([last, ctx[:, -5].astype(float), ctx[:, -9].astype(float)], axis=1)
    lags = [0, 1, 2, 4, 8, 16]
    cols = [ctx[:, -1 - l].astype(float) for l in lags]
    cols.append(ctx[:, -4:].mean(axis=1).astype(float)); cols.append(ctx[:, -4:].std(axis=1).astype(float))
    cols.append(ctx[:, -16:].mean(axis=1).astype(float)); cols.append(ctx[:, -16:].std(axis=1).astype(float))
    return np.stack(cols, axis=1)


def fit_knn(Xtr, ytr, Xq, standardize=False):
    mu = Xtr.mean(axis=0); sd = Xtr.std(axis=0) + 1e-12
    if standardize:
        Xtr2 = (Xtr - mu) / sd; Xq2 = (Xq - mu) / sd
    else:
        Xtr2 = Xtr; Xq2 = Xq
    nn = NearestNeighbors(n_neighbors=min(50, len(Xtr)), algorithm="auto", n_jobs=-1).fit(Xtr2)
    idx = nn.kneighbors(Xq2, return_distance=False)
    return ytr[idx].mean(axis=1)


def logit(p, eps=1e-6):
    p = np.clip(np.asarray(p, float), eps, 1 - eps)
    return np.log(p / (1 - p))


class _ConstC1:
    def __init__(self, p): self.p = float(np.clip(p, 0.0, 1.0))
    def predict_proba(self, X):
        z = np.full(len(X), self.p); return np.column_stack([1 - z, z])


class _ConstC2:
    def __init__(self, p): self.p = float(np.clip(p, 0.0, 1.0))
    def predict(self, X): return np.full(len(X), self.p)


def fit_calibrators(p_cal, y_cal, min_events=30, min_n=500):
    if len(y_cal) < min_n or int(y_cal.sum()) < min_events:
        return {"C1": None, "C2": None, "status": "HOLD_INSUFFICIENT_CALIBRATION", "n": int(len(y_cal)), "events": int(y_cal.sum())}
    # Constant-probability (R0) case: exact intercept-only L2 logistic Newton solve,
    # equivalent to a one-feature Platt fit with zero feature variance; isotonic gives the event rate.
    if float(np.ptp(p_cal)) < 1e-12:
        t = logit(p_cal)[0]; b = t; C = 1.0
        for _ in range(100):
            N = len(y_cal); z = 1.0 / (1.0 + np.exp(-np.clip(b, -500, 500))); g = b + C * np.sum(z - y_cal); h = 1.0 + C * N * z * (1 - z)
            step = g / h; b -= step
            if abs(step) < 1e-12: break
        c1 = _ConstC1(1.0 / (1.0 + np.exp(-np.clip(b, -500, 500)))); iso = _ConstC2(float(np.mean(y_cal)))
        return {"C1": c1, "C2": iso, "status": "FIT", "n": int(len(y_cal)), "events": int(y_cal.sum()),
                "C1_coef": 0.0, "C1_intercept": float(b)}
    c1 = LogisticRegression(C=1.0, solver="lbfgs", max_iter=2000, random_state=20270202)
    c1.fit(logit(p_cal).reshape(-1, 1), y_cal.astype(int))
    iso = IsotonicRegression(out_of_bounds="clip").fit(np.asarray(p_cal, float), y_cal.astype(float))
    return {"C1": c1, "C2": iso, "status": "FIT", "n": int(len(y_cal)), "events": int(y_cal.sum()),
            "C1_coef": float(c1.coef_[0, 0]), "C1_intercept": float(c1.intercept_[0])}


def apply_cal(cal, p, which):
    if cal is None or cal.get(which) is None:
        return np.full(len(p), np.nan)
    if which == "C1":
        return cal["C1"].predict_proba(logit(p).reshape(-1, 1))[:, 1]
    return cal["C2"].predict(np.asarray(p, float))


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args()
    cfg = ee.load_config(args.config); data = EE02 / cfg["paths"]["data"]; outdir = EE02 / cfg["paths"]["results"]
    thresholds = json.loads((data / "thresholds.json").read_text())
    gpu = {s: pd.read_csv(outdir / f"chronos_ee02_{s}.csv") for s in ["S01", "S02", "S03"]}
    # ---------- S01/S02 ----------
    cal_saved = {}; threshold_meta = {}
    for system in ["S01", "S02"]:
        d = np.load(data / f"{system}.npz"); u = float(thresholds[system]["q99"])
        rows = []; primary_models = {}; primary_cal = {}
        # --- nominal settings ---
        for setting in NOMINAL:
            st = cfg["evaluation"]["settings"][setting]; L = int(st["L"]); h = int(st["h"])
            arrays = {sp: build_origins(d[SPLIT_FILE[sp]], u, L, h) for sp in ["train", "tune", "calibration", "sealed"]}
            label_tr = arrays["train"]["label"]; r0 = float(label_tr.mean())
            # kNN models
            Xtr1 = features(arrays["train"]["contexts"], "R1"); Xtr2 = features(arrays["train"]["contexts"], "R2")
            raws = {sp: {"R0": np.full(len(arrays[sp]["label"]), r0)} for sp in ["tune", "calibration", "sealed"]}
            for sp in ["tune", "calibration", "sealed"]:
                Xq1 = features(arrays[sp]["contexts"], "R1"); Xq2 = features(arrays[sp]["contexts"], "R2")
                raws[sp]["R1"] = fit_knn(Xtr1, label_tr, Xq1, standardize=False)
                raws[sp]["R2"] = fit_knn(Xtr2, label_tr, Xq2, standardize=True)
            # merge R3/R4 from GPU for nominal splits
            gp = gpu[system]; gp = gp[(gp.setting == setting) & (gp.split.isin(["tune", "calibration", "sealed"]))]
            for sp, spg in [("tune", "tune"), ("calibration", "calibration"), ("sealed", "sealed")]:
                g = gp[gp.split == spg].set_index(["trajectory", "start"])
                key = pd.MultiIndex.from_arrays([arrays[sp]["trajectory"], arrays[sp]["start"]])
                g = g.reindex(key)
                if g["R3_p"].isna().any() or g["R4_p"].isna().any():
                    raise RuntimeError(f"GPU coverage failure {system} {setting} {sp}")
                if not np.allclose(g["label"].to_numpy(float), arrays[sp]["label"]) or not np.allclose(g["current"].to_numpy(float), arrays[sp]["current"]):
                    raise RuntimeError(f"GPU key/label mismatch {system} {setting} {sp}")
                raws[sp]["R3"] = g["R3_p"].to_numpy(float); raws[sp]["R4"] = g["R4_p"].to_numpy(float)
            # calibrators fit on CALIBRATION for each arm
            cal = {}
            for arm in ARMS:
                c = fit_calibrators(raws["calibration"][arm], arrays["calibration"]["label"],
                                    int(cfg["evaluation"]["calibration_min_events"]), int(cfg["evaluation"]["calibration_min_eligible"]))
                cal[arm] = c
                for sp in ["tune", "calibration", "sealed"]:
                    raws[sp][arm + "_C1"] = apply_cal(c, raws[sp][arm], "C1")
                    raws[sp][arm + "_C2"] = apply_cal(c, raws[sp][arm], "C2")
            if setting == "primary":
                primary_models = {"L": L, "h": h, "r0": r0, "Xtr1": Xtr1, "Xtr2": Xtr2, "label_tr": label_tr}
                primary_cal = cal
                cal_saved[system] = {arm: {"status": cal[arm]["status"], "n": cal[arm]["n"], "events": cal[arm]["events"],
                                           "C1_coef": cal[arm].get("C1_coef"), "C1_intercept": cal[arm].get("C1_intercept"),
                                           "C2_x": (getattr(cal[arm]["C2"], "X_thresholds_", None).tolist() if cal[arm].get("C2") is not None and getattr(cal[arm]["C2"], "X_thresholds_", None) is not None else None),
                                           "C2_y": (getattr(cal[arm]["C2"], "y_thresholds_", None).tolist() if cal[arm].get("C2") is not None and getattr(cal[arm]["C2"], "y_thresholds_", None) is not None else None)}
                                      for arm in ARMS}
            # wide rows for nominal splits
            for sp in ["tune", "calibration", "sealed"]:
                df = pd.DataFrame({"system": system, "setting": setting, "split": sp,
                                   "trajectory": arrays[sp]["trajectory"], "start": arrays[sp]["start"],
                                   "label": arrays[sp]["label"], "current": arrays[sp]["current"], "future_max": arrays[sp]["future_max"]})
                for arm in ARMS:
                    df[arm + "_raw"] = raws[sp][arm]
                    df[arm + "_C1"] = raws[sp][arm + "_C1"]; df[arm + "_C2"] = raws[sp][arm + "_C2"]
                rows.append(df)
            print(f"CPU {system} {setting} done; R0={r0:.6f}; tune/calib/sealed rows={sum(len(arrays[x]['label']) for x in ['tune','calibration','sealed'])}", flush=True)
            del arrays; gc.collect()
        # calibrator model summary (C2 full thresholds stored in calibration_manifest)
        # --- shifts: frozen primary models/calibrators ---
        for setting in SHIFTS:
            y = d[SHIFT_FILE[setting]]; L = 64; h = 16; arr = build_origins(y, u, L, h)
            df = pd.DataFrame({"system": system, "setting": setting, "split": "sealed", "trajectory": arr["trajectory"],
                               "start": arr["start"], "label": arr["label"], "current": arr["current"], "future_max": arr["future_max"]})
            raws = {"R0": np.full(len(arr["label"]), primary_models["r0"])}
            raws["R1"] = fit_knn(primary_models["Xtr1"], primary_models["label_tr"], features(arr["contexts"], "R1"), standardize=False)
            raws["R2"] = fit_knn(primary_models["Xtr2"], primary_models["label_tr"], features(arr["contexts"], "R2"), standardize=True)
            g = gpu[system]; g = g[(g.setting == setting) & (g.split == "sealed")].set_index(["trajectory", "start"]).reindex(
                pd.MultiIndex.from_arrays([arr["trajectory"], arr["start"]]))
            if g["R3_p"].isna().any() or g["R4_p"].isna().any(): raise RuntimeError(f"GPU shift coverage failure {system} {setting}")
            raws["R3"] = g["R3_p"].to_numpy(float); raws["R4"] = g["R4_p"].to_numpy(float)
            for arm in ARMS:
                df[arm + "_raw"] = raws[arm]
                df[arm + "_C1"] = apply_cal(primary_cal[arm], raws[arm], "C1")
                df[arm + "_C2"] = apply_cal(primary_cal[arm], raws[arm], "C2")
            rows.append(df)
            print(f"CPU {system} shift {setting} rows={len(arr['label'])} events={int(arr['label'].sum())}", flush=True)
        pd.concat(rows, ignore_index=True).to_csv(outdir / f"predictions_ee02_{system}.csv", index=False)
        (outdir / f"calibration_summary_{system}.json").write_text(json.dumps(cal_saved[system], indent=2), encoding="utf-8")
        threshold_meta[system] = {"primary_train_rate": primary_models["r0"], "L": 64, "h": 16}
        del primary_models, primary_cal; gc.collect()
    # ---------- S03 source transfer (no S03 fitting) ----------
    # need source primary kNN models and calibrators; recompute source primary training features for transfer
    d3 = np.load(data / "S03.npz"); u3 = float(thresholds["S03"]["q99"])
    arr3 = build_origins(d3["sealed_y"], u3, 64, 16)
    g3 = gpu["S03"][(gpu["S03"].setting == "primary") & (gpu["S03"].split == "sealed")].set_index(["trajectory", "start"]).reindex(
        pd.MultiIndex.from_arrays([arr3["trajectory"], arr3["start"]]))
    if g3["R3_p"].isna().any() or g3["R4_p_S01"].isna().any() or g3["R4_p_S02"].isna().any():
        raise RuntimeError("S03 GPU coverage failure")
    # Re-read source primary calibrators and refit source kNN (deterministic from TRAIN only) to transfer.
    s03 = {"system": "S03", "setting": "primary", "split": "sealed", "trajectory": arr3["trajectory"], "start": arr3["start"],
           "label": arr3["label"], "current": arr3["current"], "future_max": arr3["future_max"], "R3_raw": g3["R3_p"].to_numpy(float),
           "R3_C1_S01": np.nan, "R3_C2_S01": np.nan, "R3_C1_S02": np.nan, "R3_C2_S02": np.nan}
    # source-specific R1/R2 predictions and calibrators
    src_context = g3.index
    for src in ["S01", "S02"]:
        dsrc = np.load(data / f"{src}.npz"); us = float(thresholds[src]["q99"])
        atr = build_origins(dsrc["train_y"], us, 64, 16); acal = build_origins(dsrc["calibration_y"], us, 64, 16)
        Xtr1 = features(atr["contexts"], "R1"); Xtr2 = features(atr["contexts"], "R2")
        p1 = fit_knn(Xtr1, atr["label"], features(arr3["contexts"], "R1"), standardize=False)
        p2 = fit_knn(Xtr2, atr["label"], features(arr3["contexts"], "R2"), standardize=True)
        r0 = float(atr["label"].mean())
        # calibrators fit on source calibration; use source raw probabilities
        cal = {}
        cal["R0"] = fit_calibrators(np.full(len(acal["label"]), r0), acal["label"], 30, 500)
        cal["R1"] = fit_calibrators(fit_knn(Xtr1, atr["label"], features(acal["contexts"], "R1"), False), acal["label"], 30, 500)
        cal["R2"] = fit_calibrators(fit_knn(Xtr2, atr["label"], features(acal["contexts"], "R2"), True), acal["label"], 30, 500)
        # R3/R4 source calibrators from source GPU calibration rows
        gsrc_cal = gpu[src]; gsrc_cal = gsrc_cal[(gsrc_cal.setting == "primary") & (gsrc_cal.split == "calibration")].set_index(["trajectory", "start"]).reindex(
            pd.MultiIndex.from_arrays([acal["trajectory"], acal["start"]]))
        cal["R3"] = fit_calibrators(gsrc_cal["R3_p"].to_numpy(float), acal["label"], 30, 500)
        cal["R4"] = fit_calibrators(gsrc_cal["R4_p"].to_numpy(float), acal["label"], 30, 500)
        for arm, ps in [("R0", np.full(len(arr3["label"]), r0)), ("R1", p1), ("R2", p2), ("R3", g3["R3_p"].to_numpy(float)), ("R4", g3[f"R4_p_{src}"].to_numpy(float))]:
            s03[f"{arm}_raw_{src}"] = ps
            for which in ["C1", "C2"]:
                s03[f"{arm}_{which}_{src}"] = apply_cal(cal[arm], ps, which)
        for which in ["C1", "C2"]:
            s03[f"R3_{which}_{src}"] = apply_cal(cal["R3"], g3["R3_p"].to_numpy(float), which)
        print(f"CPU S03 transfer source {src} rows={len(arr3['label'])}", flush=True)
    pd.DataFrame(s03).to_csv(outdir / "predictions_ee02_S03.csv", index=False)
    (outdir / "threshold_metadata.json").write_text(json.dumps(threshold_meta, indent=2), encoding="utf-8")
    print("CPU EE02 done", flush=True)


if __name__ == "__main__":
    main()
